package sso

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"godns-backend/config"

	"github.com/golang-jwt/jwt/v5"
)

func TestOIDCCompleteFlowWithPKCEAndRS256JWKS(t *testing.T) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	const keyID = "test-rsa-key-1"

	var serverURL string
	var capturedChallenge string
	var capturedNonce string

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                serverURL,
			"authorization_endpoint":                serverURL + "/authorize",
			"token_endpoint":                        serverURL + "/token",
			"userinfo_endpoint":                     serverURL + "/userinfo",
			"jwks_uri":                              serverURL + "/jwks",
			"code_challenge_methods_supported":      []string{"S256"},
			"token_endpoint_auth_methods_supported": []string{"client_secret_post"},
		})
	})

	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		eBytes := big.NewInt(int64(privKey.PublicKey.E)).Bytes()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{
				{
					"kty": "RSA",
					"use": "sig",
					"kid": keyID,
					"alg": "RS256",
					"n":   base64.RawURLEncoding.EncodeToString(privKey.PublicKey.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(eBytes),
				},
			},
		})
	})

	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		if r.FormValue("client_id") != "godns-client" || r.FormValue("client_secret") != "top-secret" {
			http.Error(w, "invalid client credentials", http.StatusUnauthorized)
			return
		}
		verifier := r.FormValue("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != capturedChallenge {
			http.Error(w, "PKCE verification failed", http.StatusBadRequest)
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
			"iss":                serverURL,
			"sub":                "oidc-user-42",
			"aud":                "godns-client",
			"exp":                time.Now().Add(5 * time.Minute).Unix(),
			"iat":                time.Now().Unix(),
			"nonce":              capturedNonce,
			"preferred_username": "alice",
			"email":              "alice@corp.example.com",
			"name":               "Alice Chen",
		})
		token.Header["kid"] = keyID
		signedIDToken, err := token.SignedString(privKey)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "mock-access-token",
			"id_token":     signedIDToken,
			"token_type":   "Bearer",
		})
	})

	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mock-access-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sub":                "oidc-user-42",
			"preferred_username": "alice",
			"email":              "alice@corp.example.com",
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()
	serverURL = ts.URL

	svc := NewService(config.SSOConfig{
		Enabled:             true,
		ProviderName:        "Keycloak",
		Issuer:              serverURL,
		ClientID:            "godns-client",
		ClientSecret:        "top-secret",
		Scopes:              "openid profile email",
		UsernameClaim:       "preferred_username",
		EmailClaim:          "email",
		DisplayNameClaim:    "name",
		AllowedEmailDomains: "corp.example.com",
		PKCEMode:            "auto",
		TokenAuthMethod:     "auto",
	})

	authURLStr, cookieToken, err := svc.BeginAuth(context.Background(), "https://godns.local/api/auth/sso/callback")
	if err != nil {
		t.Fatalf("BeginAuth failed: %v", err)
	}

	parsed, err := url.Parse(authURLStr)
	if err != nil {
		t.Fatalf("invalid auth URL: %v", err)
	}
	q := parsed.Query()
	state := q.Get("state")
	capturedChallenge = q.Get("code_challenge")
	capturedNonce = q.Get("nonce")

	if capturedChallenge == "" || q.Get("code_challenge_method") != "S256" {
		t.Fatalf("expected PKCE S256 challenge, got %q", capturedChallenge)
	}
	if capturedNonce == "" {
		t.Fatalf("expected non-empty nonce for openid scope")
	}

	// Wrong cookie token must fail CSRF protection
	if _, err := svc.CompleteAuth(context.Background(), "auth-code-1", state, "wrong-cookie"); err == nil {
		t.Fatalf("expected CSRF cookie mismatch error")
	}

	// Re-initiate and succeed
	authURLStr, cookieToken, err = svc.BeginAuth(context.Background(), "https://godns.local/api/auth/sso/callback")
	if err != nil {
		t.Fatalf("BeginAuth second attempt failed: %v", err)
	}
	q = mustParseQuery(t, authURLStr)
	state = q.Get("state")
	capturedChallenge = q.Get("code_challenge")
	capturedNonce = q.Get("nonce")

	identity, err := svc.CompleteAuth(context.Background(), "auth-code-2", state, cookieToken)
	if err != nil {
		t.Fatalf("CompleteAuth failed: %v", err)
	}
	if identity.Subject != "oidc-user-42" || identity.Username != "alice" || identity.Email != "alice@corp.example.com" {
		t.Fatalf("unexpected identity: %+v", identity)
	}

	// Replaying the same state must fail
	if _, err := svc.CompleteAuth(context.Background(), "auth-code-2", state, cookieToken); err == nil {
		t.Fatalf("expected state replay to be rejected")
	}
}

func TestPureOAuth2WithNestedDataAndEmailDomainFilter(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": map[string]any{
				"access_token": "feishu-token-123",
			},
		})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			http.Error(w, "missing User-Agent", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": map[string]any{
				"open_id": "ou_998877",
				"en_name": "bob.li",
				"name":    "Bob Li",
				"email":   "bob@other.com",
			},
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Case 1: Allowed domain mismatch should reject
	svcBlocked := NewService(config.SSOConfig{
		Enabled:             true,
		ProviderName:        "飞书",
		ClientID:            "cli_xxx",
		ClientSecret:        "sec_xxx",
		AuthURL:             ts.URL + "/authorize",
		TokenURL:            ts.URL + "/token",
		UserInfoURL:         ts.URL + "/userinfo",
		Scopes:              "contact:user.base:readonly",
		UsernameClaim:       "en_name",
		AllowedEmailDomains: "allowed.com",
	})

	authURL, cookie, err := svcBlocked.BeginAuth(context.Background(), "http://localhost:8080/api/auth/sso/callback")
	if err != nil {
		t.Fatalf("BeginAuth failed: %v", err)
	}
	state := mustParseQuery(t, authURL).Get("state")
	if _, err := svcBlocked.CompleteAuth(context.Background(), "code-1", state, cookie); err == nil || !strings.Contains(err.Error(), "白名单") {
		t.Fatalf("expected email domain allowlist rejection, got: %v", err)
	}

	// Case 2: Matching domain succeeds and parses nested data claims
	svcAllowed := NewService(config.SSOConfig{
		Enabled:             true,
		ProviderName:        "飞书",
		ClientID:            "cli_xxx",
		ClientSecret:        "sec_xxx",
		AuthURL:             ts.URL + "/authorize",
		TokenURL:            ts.URL + "/token",
		UserInfoURL:         ts.URL + "/userinfo",
		Scopes:              "contact:user.base:readonly",
		UsernameClaim:       "en_name",
		AllowedEmailDomains: "other.com",
	})
	authURL, cookie, err = svcAllowed.BeginAuth(context.Background(), "http://localhost:8080/api/auth/sso/callback")
	if err != nil {
		t.Fatalf("BeginAuth failed: %v", err)
	}
	state = mustParseQuery(t, authURL).Get("state")
	identity, err := svcAllowed.CompleteAuth(context.Background(), "code-2", state, cookie)
	if err != nil {
		t.Fatalf("CompleteAuth failed: %v", err)
	}
	if identity.Subject != "ou_998877" || identity.Username != "bob.li" || identity.Email != "bob@other.com" {
		t.Fatalf("unexpected Feishu identity: %+v", identity)
	}
}

func TestOneTimeTicketExchange(t *testing.T) {
	svc := NewService(config.SSOConfig{Enabled: true})
	ticket, err := svc.IssueTicket(TicketPayload{
		Token: "jwt-token-xyz",
		User:  map[string]any{"username": "alice", "auth_source": "sso"},
	})
	if err != nil {
		t.Fatalf("IssueTicket failed: %v", err)
	}

	payload, err := svc.ConsumeTicket(ticket)
	if err != nil {
		t.Fatalf("ConsumeTicket failed: %v", err)
	}
	if payload.Token != "jwt-token-xyz" {
		t.Fatalf("unexpected token: %s", payload.Token)
	}

	// Second consumption must fail
	if _, err := svc.ConsumeTicket(ticket); err == nil {
		t.Fatalf("expected ticket replay to fail")
	}
}

func mustParseQuery(t *testing.T, rawURL string) url.Values {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse URL %q: %v", rawURL, err)
	}
	return u.Query()
}
