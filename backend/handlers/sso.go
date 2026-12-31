package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"godns-backend/database"
	"godns-backend/models"
	"godns-backend/services/sso"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const ssoStateCookieName = "godns_sso_state"

// GetSSOConfig returns public (non-sensitive) SSO login settings for the frontend login page.
func (h *Handler) GetSSOConfig(c *gin.Context) {
	cfg := h.Config.SSO
	active := cfg.IsActive()

	c.JSON(http.StatusOK, gin.H{
		"enabled":             active,
		"provider_name":       cfg.ProviderName,
		"disable_local_login": cfg.IsLocalLoginDisabled(),
		"auto_redirect":       active && cfg.AutoRedirect,
		"login_url":           "/api/auth/sso/login",
		"logout_url":          cfg.LogoutURL,
	})
}

// SSOLogin initiates the OIDC / OAuth2 authorization code redirect flow.
func (h *Handler) SSOLogin(c *gin.Context) {
	redirectURI := h.resolveSSORedirectURI(c)

	authURL, cookieToken, err := h.SSO.BeginAuth(c.Request.Context(), redirectURI)
	if err != nil {
		log.Printf("[SSO] BeginAuth failed: %v", err)
		redirectSSOError(c, err.Error())
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     ssoStateCookieName,
		Value:    cookieToken,
		Path:     "/api/auth/sso",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   isRequestHTTPS(c, redirectURI),
		SameSite: http.SameSiteLaxMode,
	})

	c.Redirect(http.StatusFound, authURL)
}

// SSOCallback handles the IdP redirect callback, provisions or links the local user,
// and redirects back to the SPA with a short-lived single-use exchange ticket.
func (h *Handler) SSOCallback(c *gin.Context) {
	redirectURI := h.resolveSSORedirectURI(c)
	// Always clear the state binding cookie immediately
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     ssoStateCookieName,
		Value:    "",
		Path:     "/api/auth/sso",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isRequestHTTPS(c, redirectURI),
		SameSite: http.SameSiteLaxMode,
	})

	if errCode := strings.TrimSpace(c.Query("error")); errCode != "" {
		errDesc := strings.TrimSpace(c.Query("error_description"))
		msg := errCode
		if errDesc != "" {
			msg = errDesc
		}
		log.Printf("[SSO] Provider returned error: %s (%s)", errCode, errDesc)
		redirectSSOError(c, "SSO 认证未完成: "+msg)
		return
	}

	code := strings.TrimSpace(c.Query("code"))
	state := strings.TrimSpace(c.Query("state"))
	cookieToken, _ := c.Cookie(ssoStateCookieName)

	identity, err := h.SSO.CompleteAuth(c.Request.Context(), code, state, cookieToken)
	if err != nil {
		log.Printf("[SSO] CompleteAuth failed: %v", err)
		redirectSSOError(c, err.Error())
		return
	}

	user, err := h.findOrCreateSSOUser(identity)
	if err != nil {
		log.Printf("[SSO] Failed to provision/link user (sub=%s): %v", identity.Subject, err)
		redirectSSOError(c, "创建或关联本地账号失败，请联系管理员")
		return
	}

	tokenString, userPayload, err := h.issueJWT(*user)
	if err != nil {
		log.Printf("[SSO] Failed to issue JWT for user %s: %v", user.Username, err)
		redirectSSOError(c, "签发登录令牌失败，请重试")
		return
	}

	ticket, err := h.SSO.IssueTicket(sso.TicketPayload{
		Token: tokenString,
		User:  userPayload,
	})
	if err != nil {
		log.Printf("[SSO] Failed to issue exchange ticket: %v", err)
		redirectSSOError(c, "生成 SSO 登录凭证失败，请重试")
		return
	}

	c.Redirect(http.StatusFound, "/#sso_ticket="+url.QueryEscape(ticket))
}

// SSOExchange redeems a short-lived one-time SSO ticket for the GoDNS JWT and user profile.
func (h *Handler) SSOExchange(c *gin.Context) {
	var req struct {
		Ticket string `json:"ticket" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少有效的 SSO 登录凭证"})
		return
	}

	payload, err := h.SSO.ConsumeTicket(req.Ticket)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": payload.Token,
		"user":  payload.User,
	})
}

func (h *Handler) findOrCreateSSOUser(identity *sso.UserIdentity) (*models.User, error) {
	var user models.User

	// 1. Match existing user by SSO subject
	err := database.DB.Where("sso_subject = ?", identity.Subject).First(&user).Error
	if err == nil {
		updates := map[string]any{}
		if identity.Email != "" && identity.Email != user.Email {
			updates["email"] = identity.Email
			user.Email = identity.Email
		}
		if identity.ProviderKey != "" && identity.ProviderKey != user.SSOProvider {
			updates["sso_provider"] = identity.ProviderKey
			user.SSOProvider = identity.ProviderKey
		}
		if len(updates) > 0 {
			updates["updated_at"] = time.Now()
			database.DB.Model(&user).Updates(updates)
		}
		return &user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 2. Match existing non-placeholder local user by verified email (link SSO subject)
	if identity.Email != "" && !strings.EqualFold(identity.Email, "admin@example.com") {
		err = database.DB.Where("LOWER(email) = ? AND (sso_subject = '' OR sso_subject IS NULL)", strings.ToLower(identity.Email)).First(&user).Error
		if err == nil {
			user.SSOSubject = identity.Subject
			user.SSOProvider = identity.ProviderKey
			if err := database.DB.Model(&user).Updates(map[string]any{
				"sso_subject":  user.SSOSubject,
				"sso_provider": user.SSOProvider,
				"updated_at":   time.Now(),
			}).Error; err != nil {
				return nil, err
			}
			log.Printf("[SSO] Linked SSO subject %q to existing user %q via email %q", identity.Subject, user.Username, user.Email)
			return &user, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	// 3. Auto-provision a new local user for first-time SSO login
	username, err := h.allocateUniqueUsername(identity.Username, identity.Subject)
	if err != nil {
		return nil, err
	}

	randomSecret := make([]byte, 32)
	if _, err := rand.Read(randomSecret); err != nil {
		return nil, err
	}
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(randomSecret)), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	role := strings.TrimSpace(h.Config.SSO.DefaultRole)
	if role == "" {
		role = "admin"
	}

	now := time.Now()
	newUser := models.User{
		Username:    username,
		Password:    string(hashedPass),
		Role:        role,
		Email:       identity.Email,
		AuthSource:  "sso",
		SSOSubject:  identity.Subject,
		SSOProvider: identity.ProviderKey,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := database.DB.Create(&newUser).Error; err != nil {
		return nil, err
	}
	log.Printf("[SSO] Auto-created user %q (role=%s, email=%s, provider=%s)", newUser.Username, newUser.Role, newUser.Email, newUser.SSOProvider)
	return &newUser, nil
}

func (h *Handler) allocateUniqueUsername(base, subject string) (string, error) {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "sso_user"
	}
	if runes := []rune(base); len(runes) > 70 {
		base = string(runes[:70])
	}

	exists := func(name string) (bool, error) {
		var count int64
		if err := database.DB.Model(&models.User{}).Where("username = ?", name).Count(&count).Error; err != nil {
			return false, err
		}
		return count > 0, nil
	}

	taken, err := exists(base)
	if err != nil {
		return "", err
	}
	if !taken {
		return base, nil
	}

	sum := sha256.Sum256([]byte(subject))
	shortHash := hex.EncodeToString(sum[:])[:6]

	candidates := []string{
		base + "_sso",
		base + "_" + shortHash,
	}
	for _, cand := range candidates {
		taken, err := exists(cand)
		if err != nil {
			return "", err
		}
		if !taken {
			return cand, nil
		}
	}

	for i := 2; i <= 99; i++ {
		cand := base + "_" + shortHash + "_" + strconv.Itoa(i)
		taken, err := exists(cand)
		if err != nil {
			return "", err
		}
		if !taken {
			return cand, nil
		}
	}
	return "", fmt.Errorf("unable to allocate unique username for %q", base)
}

func (h *Handler) resolveSSORedirectURI(c *gin.Context) string {
	if strings.TrimSpace(h.Config.SSO.RedirectURL) != "" {
		return strings.TrimSpace(h.Config.SSO.RedirectURL)
	}
	scheme := "http"
	if isRequestHTTPS(c, "") {
		scheme = "https"
	}
	host := firstForwardedValue(c.GetHeader("X-Forwarded-Host"))
	if host == "" {
		host = c.Request.Host
	}
	return fmt.Sprintf("%s://%s/api/auth/sso/callback", scheme, host)
}

func isRequestHTTPS(c *gin.Context, redirectURI string) bool {
	if c.Request.TLS != nil {
		return true
	}
	if strings.EqualFold(firstForwardedValue(c.GetHeader("X-Forwarded-Proto")), "https") {
		return true
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(redirectURI)), "https://")
}

func firstForwardedValue(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.Split(header, ",")
	return strings.TrimSpace(parts[0])
}

func redirectSSOError(c *gin.Context, message string) {
	c.Redirect(http.StatusFound, "/#sso_error="+url.QueryEscape(message))
}
