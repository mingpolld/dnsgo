package sso

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"godns-backend/config"

	"github.com/golang-jwt/jwt/v5"
)

const (
	stateTTL        = 10 * time.Minute
	ticketTTL       = 60 * time.Second
	discoveryTTL    = 1 * time.Hour
	jwksTTL         = 1 * time.Hour
	maxPendingItems = 10000
	userAgentHeader = "GoDNS-SSO/1.0"
)

// DiscoveryDocument represents an OIDC provider metadata document.
type DiscoveryDocument struct {
	Issuer                            string   `json:"issuer"`
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	UserInfoEndpoint                  string   `json:"userinfo_endpoint"`
	JWKSURI                           string   `json:"jwks_uri"`
	EndSessionEndpoint                string   `json:"end_session_endpoint"`
	CodeChallengeMethodsSupported     []string `json:"code_challenge_methods_supported"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
}

// ResolvedEndpoints holds the effective OIDC/OAuth2 endpoints after applying manual overrides.
type ResolvedEndpoints struct {
	Issuer          string
	AuthURL         string
	TokenURL        string
	UserInfoURL     string
	JWKSURL         string
	EndSessionURL   string
	UsePKCE         bool
	TokenAuthMethod string
}

// UserIdentity holds the normalized user attributes extracted from SSO claims.
type UserIdentity struct {
	Subject     string
	Username    string
	Email       string
	DisplayName string
	ProviderKey string
	RawClaims   map[string]any
}

// TicketPayload stores the auth payload bound to a short-lived one-time exchange ticket.
type TicketPayload struct {
	Token string         `json:"token"`
	User  map[string]any `json:"user"`
}

type stateEntry struct {
	CookieToken  string
	Nonce        string
	CodeVerifier string
	RedirectURI  string
	ExpiresAt    time.Time
}

type ticketEntry struct {
	Payload   TicketPayload
	ExpiresAt time.Time
}

type jwkKey struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type jwksDocument struct {
	Keys []jwkKey `json:"keys"`
}

// Service implements standard OIDC and OAuth2 SSO login flows.
type Service struct {
	cfg        config.SSOConfig
	httpClient *http.Client

	mu            sync.Mutex
	states        map[string]stateEntry
	tickets       map[string]ticketEntry
	discoveryDoc  *DiscoveryDocument
	discoveryAt   time.Time
	jwksKeys      []jwkKey
	jwksFetchedAt time.Time
}

// NewService constructs a new SSO service for the given configuration.
func NewService(cfg config.SSOConfig) *Service {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.InsecureSkipVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &Service{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout:   15 * time.Second,
			Transport: transport,
		},
		states:  make(map[string]stateEntry),
		tickets: make(map[string]ticketEntry),
	}
}

// Config returns the active SSO configuration.
func (s *Service) Config() config.SSOConfig {
	return s.cfg
}

// BeginAuth prepares state/nonce/PKCE, stores the pending session, and returns the IdP authorization URL and cookie binding token.
func (s *Service) BeginAuth(ctx context.Context, redirectURI string) (authURL string, cookieToken string, err error) {
	if !s.cfg.Enabled {
		return "", "", errors.New("SSO 未启用")
	}
	if err := s.cfg.Validate(); err != nil {
		return "", "", fmt.Errorf("SSO 配置不完整: %w", err)
	}

	endpoints, err := s.resolveEndpoints(ctx)
	if err != nil {
		return "", "", err
	}

	state, err := randomToken(32)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate state: %w", err)
	}
	cookieToken, err = randomToken(32)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate cookie token: %w", err)
	}

	var nonce string
	if s.cfg.HasOpenIDScope() {
		nonce, err = randomToken(32)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate nonce: %w", err)
		}
	}

	var codeVerifier, codeChallenge string
	if endpoints.UsePKCE {
		codeVerifier, err = randomToken(32)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate PKCE verifier: %w", err)
		}
		sum := sha256.Sum256([]byte(codeVerifier))
		codeChallenge = base64.RawURLEncoding.EncodeToString(sum[:])
	}

	parsedAuthURL, err := url.Parse(endpoints.AuthURL)
	if err != nil {
		return "", "", fmt.Errorf("invalid SSO authorization URL: %w", err)
	}

	q := parsedAuthURL.Query()
	q.Set("response_type", "code")
	q.Set("client_id", s.cfg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", strings.Join(s.cfg.ScopeList(), " "))
	q.Set("state", state)
	if nonce != "" {
		q.Set("nonce", nonce)
	}
	if codeChallenge != "" {
		q.Set("code_challenge", codeChallenge)
		q.Set("code_challenge_method", "S256")
	}
	parsedAuthURL.RawQuery = q.Encode()

	now := time.Now()
	s.mu.Lock()
	s.pruneLocked(now)
	if len(s.states) >= maxPendingItems {
		s.mu.Unlock()
		return "", "", errors.New("too many pending SSO logins, please retry later")
	}
	s.states[state] = stateEntry{
		CookieToken:  cookieToken,
		Nonce:        nonce,
		CodeVerifier: codeVerifier,
		RedirectURI:  redirectURI,
		ExpiresAt:    now.Add(stateTTL),
	}
	s.mu.Unlock()

	return parsedAuthURL.String(), cookieToken, nil
}

// CompleteAuth validates the callback state + cookie, exchanges the authorization code, verifies user identity, and returns normalized UserIdentity.
func (s *Service) CompleteAuth(ctx context.Context, code, state, cookieToken string) (*UserIdentity, error) {
	if !s.cfg.Enabled {
		return nil, errors.New("SSO 未启用")
	}
	if err := s.cfg.Validate(); err != nil {
		return nil, fmt.Errorf("SSO 配置不完整: %w", err)
	}
	if strings.TrimSpace(code) == "" || strings.TrimSpace(state) == "" {
		return nil, errors.New("缺少 SSO 回调授权码或状态参数")
	}

	entry, err := s.consumeState(state, cookieToken)
	if err != nil {
		return nil, err
	}

	endpoints, err := s.resolveEndpoints(ctx)
	if err != nil {
		return nil, err
	}

	tokenResp, err := s.exchangeCode(ctx, endpoints, code, entry.RedirectURI, entry.CodeVerifier)
	if err != nil {
		return nil, err
	}

	mergedClaims := make(map[string]any)
	verifiedIDToken := false
	var idTokenSub string

	// 1. Verify OIDC ID Token if present and verifiable (JWKS or HMAC client_secret)
	if tokenResp.IDToken != "" && (endpoints.JWKSURL != "" || s.cfg.ClientSecret != "") {
		idClaims, err := s.verifyIDToken(ctx, endpoints, tokenResp.IDToken, entry.Nonce)
		if err != nil {
			// If JWKS/OIDC verification fails when Issuer or JWKSURL is explicitly configured, reject immediately.
			if endpoints.JWKSURL != "" || endpoints.Issuer != "" {
				return nil, fmt.Errorf("ID Token 校验失败: %w", err)
			}
		} else {
			verifiedIDToken = true
			for k, v := range idClaims {
				mergedClaims[k] = v
			}
			idTokenSub = extractClaimString(idClaims, "sub")
		}
	}

	// 2. Fetch UserInfo if endpoint is configured and access_token is available
	if endpoints.UserInfoURL != "" && tokenResp.AccessToken != "" {
		userInfoClaims, err := s.fetchUserInfo(ctx, endpoints.UserInfoURL, tokenResp.AccessToken)
		if err != nil {
			if !verifiedIDToken {
				return nil, fmt.Errorf("获取 SSO 用户信息失败: %w", err)
			}
		} else {
			if verifiedIDToken && idTokenSub != "" {
				if uiSub := extractClaimString(userInfoClaims, "sub"); uiSub != "" && uiSub != idTokenSub {
					return nil, errors.New("OIDC UserInfo sub 与 ID Token sub 不一致")
				}
			}
			for k, v := range userInfoClaims {
				if v != nil && v != "" {
					mergedClaims[k] = v
				}
			}
		}
	}

	if len(mergedClaims) == 0 {
		return nil, errors.New("未能从 SSO 平台获取到有效的用户身份信息")
	}

	identity, err := s.buildUserIdentity(mergedClaims)
	if err != nil {
		return nil, err
	}
	return identity, nil
}

// IssueTicket creates a short-lived single-use opaque ticket for delivering the GoDNS JWT to the SPA.
func (s *Service) IssueTicket(payload TicketPayload) (string, error) {
	ticket, err := randomToken(32)
	if err != nil {
		return "", err
	}
	now := time.Now()
	s.mu.Lock()
	s.pruneLocked(now)
	if len(s.tickets) >= maxPendingItems {
		s.mu.Unlock()
		return "", errors.New("too many pending SSO tickets")
	}
	s.tickets[ticket] = ticketEntry{
		Payload:   payload,
		ExpiresAt: now.Add(ticketTTL),
	}
	s.mu.Unlock()
	return ticket, nil
}

// ConsumeTicket redeems and deletes a one-time exchange ticket.
func (s *Service) ConsumeTicket(ticket string) (*TicketPayload, error) {
	ticket = strings.TrimSpace(ticket)
	if ticket == "" {
		return nil, errors.New("无效的 SSO 登录凭证")
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(now)

	entry, ok := s.tickets[ticket]
	if !ok {
		return nil, errors.New("SSO 登录凭证无效或已过期，请重新登录")
	}
	delete(s.tickets, ticket)
	if now.After(entry.ExpiresAt) {
		return nil, errors.New("SSO 登录凭证已过期，请重新登录")
	}
	payload := entry.Payload
	return &payload, nil
}

func (s *Service) consumeState(state, cookieToken string) (stateEntry, error) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(now)

	entry, ok := s.states[state]
	if !ok {
		return stateEntry{}, errors.New("SSO 登录状态无效或已过期，请重新发起登录")
	}
	delete(s.states, state)

	if now.After(entry.ExpiresAt) {
		return stateEntry{}, errors.New("SSO 登录已超时，请重新发起登录")
	}
	if cookieToken == "" || subtle.ConstantTimeCompare([]byte(entry.CookieToken), []byte(cookieToken)) != 1 {
		return stateEntry{}, errors.New("SSO 会话校验失败（CSRF 保护），请重试")
	}
	return entry, nil
}

func (s *Service) pruneLocked(now time.Time) {
	for k, v := range s.states {
		if now.After(v.ExpiresAt) {
			delete(s.states, k)
		}
	}
	for k, v := range s.tickets {
		if now.After(v.ExpiresAt) {
			delete(s.tickets, k)
		}
	}
}

func (s *Service) resolveEndpoints(ctx context.Context) (*ResolvedEndpoints, error) {
	var doc *DiscoveryDocument
	if s.cfg.Issuer != "" {
		var err error
		doc, err = s.getDiscoveryDocument(ctx)
		if err != nil {
			// If manual AuthURL and TokenURL are both configured, fall back gracefully.
			if s.cfg.AuthURL == "" || s.cfg.TokenURL == "" {
				return nil, fmt.Errorf("OIDC 自动发现失败 (%s): %w", s.cfg.Issuer, err)
			}
		}
	}

	res := &ResolvedEndpoints{
		Issuer:        s.cfg.Issuer,
		AuthURL:       s.cfg.AuthURL,
		TokenURL:      s.cfg.TokenURL,
		UserInfoURL:   s.cfg.UserInfoURL,
		JWKSURL:       s.cfg.JWKSURL,
		EndSessionURL: s.cfg.LogoutURL,
	}

	if doc != nil {
		if doc.Issuer != "" {
			res.Issuer = doc.Issuer
		}
		if res.AuthURL == "" {
			res.AuthURL = doc.AuthorizationEndpoint
		}
		if res.TokenURL == "" {
			res.TokenURL = doc.TokenEndpoint
		}
		if res.UserInfoURL == "" {
			res.UserInfoURL = doc.UserInfoEndpoint
		}
		if res.JWKSURL == "" {
			res.JWKSURL = doc.JWKSURI
		}
		if res.EndSessionURL == "" {
			res.EndSessionURL = doc.EndSessionEndpoint
		}
	}

	if res.AuthURL == "" || res.TokenURL == "" {
		return nil, errors.New("未能解析 SSO 授权端点或令牌端点，请检查 SSO_ISSUER 或手动配置 SSO_AUTH_URL / SSO_TOKEN_URL")
	}

	// Determine PKCE mode
	switch s.cfg.PKCEMode {
	case "true", "1", "yes", "on":
		res.UsePKCE = true
	case "false", "0", "no", "off":
		res.UsePKCE = false
	default: // "auto"
		if doc != nil && containsFold(doc.CodeChallengeMethodsSupported, "S256") {
			res.UsePKCE = true
		}
	}

	// Determine token auth method
	switch s.cfg.TokenAuthMethod {
	case "client_secret_basic", "basic":
		res.TokenAuthMethod = "client_secret_basic"
	case "client_secret_post", "post":
		res.TokenAuthMethod = "client_secret_post"
	default: // "auto"
		res.TokenAuthMethod = "client_secret_post"
		if doc != nil && len(doc.TokenEndpointAuthMethodsSupported) > 0 &&
			!containsFold(doc.TokenEndpointAuthMethodsSupported, "client_secret_post") &&
			containsFold(doc.TokenEndpointAuthMethodsSupported, "client_secret_basic") {
			res.TokenAuthMethod = "client_secret_basic"
		}
	}

	return res, nil
}

func (s *Service) getDiscoveryDocument(ctx context.Context) (*DiscoveryDocument, error) {
	s.mu.Lock()
	if s.discoveryDoc != nil && time.Since(s.discoveryAt) < discoveryTTL {
		doc := *s.discoveryDoc
		s.mu.Unlock()
		return &doc, nil
	}
	s.mu.Unlock()

	issuer := strings.TrimRight(s.cfg.Issuer, "/")
	discoveryURL := issuer
	if !strings.HasSuffix(discoveryURL, "/.well-known/openid-configuration") {
		discoveryURL = issuer + "/.well-known/openid-configuration"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgentHeader)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncateString(string(body), 200))
	}

	var doc DiscoveryDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("invalid discovery JSON: %w", err)
	}

	s.mu.Lock()
	s.discoveryDoc = &doc
	s.discoveryAt = time.Now()
	s.mu.Unlock()

	return &doc, nil
}

type tokenResponse struct {
	AccessToken      string `json:"access_token"`
	IDToken          string `json:"id_token"`
	TokenType        string `json:"token_type"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	Data             *struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
		TokenType   string `json:"token_type"`
	} `json:"data"`
}

func (s *Service) exchangeCode(ctx context.Context, endpoints *ResolvedEndpoints, code, redirectURI, codeVerifier string) (*tokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	if codeVerifier != "" {
		form.Set("code_verifier", codeVerifier)
	}

	useBasic := endpoints.TokenAuthMethod == "client_secret_basic" && s.cfg.ClientSecret != ""
	if !useBasic {
		form.Set("client_id", s.cfg.ClientID)
		if s.cfg.ClientSecret != "" {
			form.Set("client_secret", s.cfg.ClientSecret)
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoints.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgentHeader)

	if useBasic {
		creds := url.QueryEscape(s.cfg.ClientID) + ":" + url.QueryEscape(s.cfg.ClientSecret)
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(creds)))
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 SSO 令牌接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("读取 SSO 令牌响应失败: %w", err)
	}

	var tr tokenResponse
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/x-www-form-urlencoded") {
		vals, parseErr := url.ParseQuery(string(body))
		if parseErr != nil {
			return nil, fmt.Errorf("解析 SSO 令牌响应失败: %w", parseErr)
		}
		tr.AccessToken = vals.Get("access_token")
		tr.IDToken = vals.Get("id_token")
		tr.TokenType = vals.Get("token_type")
		tr.Error = vals.Get("error")
		tr.ErrorDescription = vals.Get("error_description")
	} else {
		if err := json.Unmarshal(body, &tr); err != nil {
			// Fallback to form query parsing for providers omitting Content-Type
			if vals, qErr := url.ParseQuery(string(body)); qErr == nil && (vals.Get("access_token") != "" || vals.Get("error") != "") {
				tr.AccessToken = vals.Get("access_token")
				tr.IDToken = vals.Get("id_token")
				tr.TokenType = vals.Get("token_type")
				tr.Error = vals.Get("error")
				tr.ErrorDescription = vals.Get("error_description")
			} else {
				return nil, fmt.Errorf("SSO 令牌响应解析失败 (HTTP %d): %s", resp.StatusCode, truncateString(string(body), 200))
			}
		}
	}

	if tr.Data != nil {
		if tr.AccessToken == "" {
			tr.AccessToken = tr.Data.AccessToken
		}
		if tr.IDToken == "" {
			tr.IDToken = tr.Data.IDToken
		}
		if tr.TokenType == "" {
			tr.TokenType = tr.Data.TokenType
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 || tr.Error != "" {
		errMsg := tr.ErrorDescription
		if errMsg == "" {
			errMsg = tr.Error
		}
		if errMsg == "" {
			errMsg = truncateString(string(body), 200)
		}
		return nil, fmt.Errorf("SSO 令牌交换失败 (HTTP %d): %s", resp.StatusCode, errMsg)
	}

	if tr.AccessToken == "" && tr.IDToken == "" {
		return nil, errors.New("SSO 令牌响应中未包含 access_token 或 id_token")
	}

	return &tr, nil
}

func (s *Service) verifyIDToken(ctx context.Context, endpoints *ResolvedEndpoints, rawIDToken, expectedNonce string) (map[string]any, error) {
	parserOpts := []jwt.ParserOption{
		jwt.WithAudience(s.cfg.ClientID),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30 * time.Second),
		jwt.WithJSONNumber(),
	}

	keyFunc := func(token *jwt.Token) (any, error) {
		switch token.Method.(type) {
		case *jwt.SigningMethodHMAC:
			if s.cfg.ClientSecret == "" {
				return nil, errors.New("HMAC ID Token requires SSO_CLIENT_SECRET")
			}
			return []byte(s.cfg.ClientSecret), nil
		case *jwt.SigningMethodRSA, *jwt.SigningMethodRSAPSS:
			if endpoints.JWKSURL == "" {
				return nil, errors.New("RSA ID Token requires JWKS endpoint")
			}
			kid, _ := token.Header["kid"].(string)
			return s.resolveJWKKey(ctx, endpoints.JWKSURL, kid, "RSA", token.Method.Alg())
		case *jwt.SigningMethodECDSA:
			if endpoints.JWKSURL == "" {
				return nil, errors.New("ECDSA ID Token requires JWKS endpoint")
			}
			kid, _ := token.Header["kid"].(string)
			return s.resolveJWKKey(ctx, endpoints.JWKSURL, kid, "EC", token.Method.Alg())
		default:
			return nil, fmt.Errorf("unsupported ID Token signing method: %s", token.Method.Alg())
		}
	}

	parsed, err := jwt.Parse(rawIDToken, keyFunc, parserOpts...)
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("invalid ID Token: %w", err)
	}

	mapClaims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid ID Token claims format")
	}

	// Verify issuer if configured or discovered
	if endpoints.Issuer != "" {
		iss, _ := mapClaims["iss"].(string)
		if strings.TrimRight(iss, "/") != strings.TrimRight(endpoints.Issuer, "/") {
			return nil, fmt.Errorf("ID Token issuer mismatch: got %q, want %q", iss, endpoints.Issuer)
		}
	}

	// Verify nonce if sent in authorization request
	if expectedNonce != "" {
		nonce, _ := mapClaims["nonce"].(string)
		if subtle.ConstantTimeCompare([]byte(nonce), []byte(expectedNonce)) != 1 {
			return nil, errors.New("ID Token nonce mismatch")
		}
	}

	result := make(map[string]any, len(mapClaims))
	for k, v := range mapClaims {
		result[k] = v
	}
	return result, nil
}

func (s *Service) resolveJWKKey(ctx context.Context, jwksURL, kid, kty, alg string) (any, error) {
	keys, err := s.getJWKS(ctx, jwksURL, false)
	if err != nil {
		return nil, err
	}
	if key, found := selectJWK(keys, kid, kty, alg); found {
		return parseJWKPublicKey(key)
	}

	// Force refresh once in case IdP rotated signing keys
	keys, err = s.getJWKS(ctx, jwksURL, true)
	if err != nil {
		return nil, err
	}
	if key, found := selectJWK(keys, kid, kty, alg); found {
		return parseJWKPublicKey(key)
	}
	return nil, fmt.Errorf("no matching JWK found (kid=%q, kty=%q)", kid, kty)
}

func (s *Service) getJWKS(ctx context.Context, jwksURL string, forceRefresh bool) ([]jwkKey, error) {
	if !forceRefresh {
		s.mu.Lock()
		if len(s.jwksKeys) > 0 && time.Since(s.jwksFetchedAt) < jwksTTL {
			copied := make([]jwkKey, len(s.jwksKeys))
			copy(copied, s.jwksKeys)
			s.mu.Unlock()
			return copied, nil
		}
		s.mu.Unlock()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgentHeader)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS HTTP %d: %s", resp.StatusCode, truncateString(string(body), 200))
	}

	var doc jwksDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("invalid JWKS JSON: %w", err)
	}

	s.mu.Lock()
	s.jwksKeys = doc.Keys
	s.jwksFetchedAt = time.Now()
	s.mu.Unlock()

	return doc.Keys, nil
}

func selectJWK(keys []jwkKey, kid, kty, alg string) (jwkKey, bool) {
	var candidates []jwkKey
	for _, k := range keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		if k.Kty != kty {
			continue
		}
		if kid != "" {
			if k.Kid == kid {
				return k, true
			}
			continue
		}
		if k.Alg != "" && alg != "" && k.Alg != alg {
			continue
		}
		candidates = append(candidates, k)
	}
	if len(candidates) == 1 {
		return candidates[0], true
	}
	return jwkKey{}, false
}

func parseJWKPublicKey(k jwkKey) (any, error) {
	switch k.Kty {
	case "RSA":
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, fmt.Errorf("invalid RSA modulus: %w", err)
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, fmt.Errorf("invalid RSA exponent: %w", err)
		}
		n := new(big.Int).SetBytes(nBytes)
		e := int(new(big.Int).SetBytes(eBytes).Int64())
		if n.Sign() <= 0 || e <= 1 {
			return nil, errors.New("invalid RSA public key parameters")
		}
		return &rsa.PublicKey{N: n, E: e}, nil

	case "EC":
		var curve elliptic.Curve
		switch k.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		case "P-521":
			curve = elliptic.P521()
		default:
			return nil, fmt.Errorf("unsupported EC curve: %s", k.Crv)
		}
		xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, fmt.Errorf("invalid EC X coordinate: %w", err)
		}
		yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, fmt.Errorf("invalid EC Y coordinate: %w", err)
		}
		x := new(big.Int).SetBytes(xBytes)
		y := new(big.Int).SetBytes(yBytes)
		if !curve.IsOnCurve(x, y) {
			return nil, errors.New("EC public key point is not on curve")
		}
		return &ecdsa.PublicKey{Curve: curve, X: x, Y: y}, nil

	default:
		return nil, fmt.Errorf("unsupported JWK key type: %s", k.Kty)
	}
}

func (s *Service) fetchUserInfo(ctx context.Context, userInfoURL, accessToken string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userInfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgentHeader)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncateString(string(body), 200))
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var claims map[string]any
	if err := dec.Decode(&claims); err != nil {
		return nil, fmt.Errorf("invalid UserInfo JSON: %w", err)
	}
	return claims, nil
}

func (s *Service) buildUserIdentity(claims map[string]any) (*UserIdentity, error) {
	subject := firstClaim(claims, "sub", "id", "user_id", "userid", "open_id", "union_id", "uid")
	email := firstClaim(claims, s.cfg.EmailClaim, "email", "mail", "upn")
	displayName := firstClaim(claims, s.cfg.DisplayNameClaim, "name", "display_name", "nickname", "en_name")
	username := firstClaim(claims, s.cfg.UsernameClaim, "preferred_username", "username", "login", "en_name", "nickname", "name")

	if username == "" && email != "" {
		if parts := strings.SplitN(email, "@", 2); len(parts) == 2 && strings.TrimSpace(parts[0]) != "" {
			username = strings.TrimSpace(parts[0])
		} else {
			username = email
		}
	}
	if subject == "" {
		// Fall back to email or username if provider omitted sub/id
		subject = email
		if subject == "" {
			subject = username
		}
	}
	if subject == "" {
		return nil, errors.New("SSO 用户信息中缺少唯一标识 (sub/id)")
	}
	if username == "" {
		username = subject
	}
	if runes := []rune(username); len(runes) > 80 {
		username = string(runes[:80])
	}

	// Enforce allowed email domains if configured
	if allowedDomains := s.cfg.AllowedDomains(); len(allowedDomains) > 0 {
		parts := strings.SplitN(email, "@", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
			return nil, errors.New("SSO 用户未返回有效邮箱，无法通过邮箱域名白名单校验")
		}
		emailDomain := strings.ToLower(strings.TrimSpace(parts[1]))
		matched := false
		for _, d := range allowedDomains {
			if emailDomain == d {
				matched = true
				break
			}
		}
		if !matched {
			return nil, fmt.Errorf("邮箱域名 %s 不在允许的 SSO 登录白名单内", emailDomain)
		}
	}

	return &UserIdentity{
		Subject:     subject,
		Username:    username,
		Email:       email,
		DisplayName: displayName,
		ProviderKey: s.cfg.ProviderKey(),
		RawClaims:   claims,
	}, nil
}

func firstClaim(claims map[string]any, keys ...string) string {
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if val := extractClaimString(claims, k); val != "" {
			return val
		}
	}
	return ""
}

func extractClaimString(claims map[string]any, path string) string {
	if claims == nil || path == "" {
		return ""
	}
	if raw, ok := claims[path]; ok {
		if s := scalarToString(raw); s != "" {
			return s
		}
	}
	if strings.Contains(path, ".") {
		cur := any(claims)
		for _, part := range strings.Split(path, ".") {
			m, ok := cur.(map[string]any)
			if !ok {
				cur = nil
				break
			}
			cur = m[part]
		}
		if s := scalarToString(cur); s != "" {
			return s
		}
	}
	// Fallback into top-level "data" envelope (used by Feishu and some enterprise OAuth2 gateways)
	if dataMap, ok := claims["data"].(map[string]any); ok {
		if raw, exists := dataMap[path]; exists {
			if s := scalarToString(raw); s != "" {
				return s
			}
		}
	}
	return ""
}

func scalarToString(v any) string {
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case json.Number:
		return strings.TrimSpace(val.String())
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	default:
		return ""
	}
}

func randomToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func containsFold(items []string, target string) bool {
	for _, it := range items {
		if strings.EqualFold(it, target) {
			return true
		}
	}
	return false
}

func truncateString(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
