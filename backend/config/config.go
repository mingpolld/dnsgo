package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type SSOConfig struct {
	Enabled             bool
	ProviderName        string
	Issuer              string
	ClientID            string
	ClientSecret        string
	RedirectURL         string
	AuthURL             string
	TokenURL            string
	UserInfoURL         string
	JWKSURL             string
	LogoutURL           string
	Scopes              string
	UsernameClaim       string
	EmailClaim          string
	DisplayNameClaim    string
	DefaultRole         string
	DisableLocalLogin   bool
	AutoRedirect        bool
	AllowedEmailDomains string
	PKCEMode            string // "auto", "true", "false"
	TokenAuthMethod     string // "auto", "client_secret_post", "client_secret_basic"
	InsecureSkipVerify  bool
}

type Config struct {
	Port            string
	DBDriver        string // "sqlite", "mysql", "postgres"
	DBSource        string // Connection string or file path
	BackupDir       string // Directory for scheduled Excel backups
	JWTSecret       string
	CronSchedule    string // e.g. "0 2 * * *" (Every day at 02:00 AM)
	FlareSolverrURL string // e.g. "http://flaresolverr:8191/v1"
	SSO             SSOConfig
}

var GlobalConfig *Config

func LoadConfig() *Config {
	// 尝试从 config.ini 或 .env 加载环境变量（如果文件存在则加载，不存在则忽略）
	if err := godotenv.Load("config.ini"); err != nil {
		godotenv.Load(".env") // fallback to .env if needed
	}

	port := getEnv("PORT", "8080")
	dbDriver := getEnv("DB_DRIVER", "sqlite")
	dbSource := getEnv("DB_SOURCE", "/app/databases/godns.db")
	backupDir := getEnv("BACKUP_DIR", "/app/databases/backups")

	// Support MYSQL environment variables if set
	mysqlHost := os.Getenv("MYSQL_HOST")
	if mysqlHost != "" && dbDriver == "sqlite" {
		dbDriver = "mysql"
		mysqlPort := getEnv("MYSQL_PORT", "3306")
		mysqlUser := getEnv("MYSQL_USER", "root")
		mysqlPass := getEnv("MYSQL_PASSWORD", "123456")
		mysqlDB := getEnv("MYSQL_DATABASE", "godns")
		dbSource = mysqlUser + ":" + mysqlPass + "@tcp(" + mysqlHost + ":" + mysqlPort + ")/" + mysqlDB + "?charset=utf8mb4&parseTime=True&loc=Local"
	}

	jwtSecret := getEnv("JWT_SECRET", "godns-secret-key-2026-secure")
	cronSchedule := getEnv("CRON_SCHEDULE", "0 8 * * *") // Default daily at 8:00 AM
	flareSolverrURL := getEnv("FLARESOLVERR_URL", "http://flaresolverr:8191/v1")

	ssoCfg := SSOConfig{
		Enabled:             getEnvBool("SSO_ENABLED", false),
		ProviderName:        getEnv("SSO_PROVIDER_NAME", "SSO 统一登录"),
		Issuer:              strings.TrimSpace(getEnv("SSO_ISSUER", "")),
		ClientID:            strings.TrimSpace(getEnv("SSO_CLIENT_ID", "")),
		ClientSecret:        strings.TrimSpace(getEnv("SSO_CLIENT_SECRET", "")),
		RedirectURL:         strings.TrimSpace(getEnv("SSO_REDIRECT_URL", "")),
		AuthURL:             strings.TrimSpace(getEnv("SSO_AUTH_URL", "")),
		TokenURL:            strings.TrimSpace(getEnv("SSO_TOKEN_URL", "")),
		UserInfoURL:         strings.TrimSpace(getEnv("SSO_USERINFO_URL", "")),
		JWKSURL:             strings.TrimSpace(getEnv("SSO_JWKS_URL", "")),
		LogoutURL:           strings.TrimSpace(getEnv("SSO_LOGOUT_URL", "")),
		Scopes:              strings.TrimSpace(getEnv("SSO_SCOPES", "openid profile email")),
		UsernameClaim:       strings.TrimSpace(getEnv("SSO_USERNAME_CLAIM", "preferred_username")),
		EmailClaim:          strings.TrimSpace(getEnv("SSO_EMAIL_CLAIM", "email")),
		DisplayNameClaim:    strings.TrimSpace(getEnv("SSO_DISPLAY_NAME_CLAIM", "name")),
		DefaultRole:         strings.TrimSpace(getEnv("SSO_DEFAULT_ROLE", "admin")),
		DisableLocalLogin:   getEnvBool("SSO_DISABLE_LOCAL_LOGIN", false),
		AutoRedirect:        getEnvBool("SSO_AUTO_REDIRECT", false),
		AllowedEmailDomains: strings.TrimSpace(getEnv("SSO_ALLOWED_EMAIL_DOMAINS", "")),
		PKCEMode:            strings.ToLower(strings.TrimSpace(getEnv("SSO_USE_PKCE", "auto"))),
		TokenAuthMethod:     strings.ToLower(strings.TrimSpace(getEnv("SSO_TOKEN_AUTH_METHOD", "auto"))),
		InsecureSkipVerify:  getEnvBool("SSO_INSECURE_SKIP_VERIFY", false),
	}

	cfg := &Config{
		Port:            port,
		DBDriver:        dbDriver,
		DBSource:        dbSource,
		BackupDir:       backupDir,
		JWTSecret:       jwtSecret,
		CronSchedule:    cronSchedule,
		FlareSolverrURL: flareSolverrURL,
		SSO:             ssoCfg,
	}
	GlobalConfig = cfg
	return cfg
}

// Validate checks whether the SSO configuration has the minimum required fields when enabled.
func (s SSOConfig) Validate() error {
	if !s.Enabled {
		return nil
	}
	if strings.TrimSpace(s.ClientID) == "" {
		return fmt.Errorf("SSO_CLIENT_ID is required when SSO_ENABLED=true")
	}
	hasIssuer := strings.TrimSpace(s.Issuer) != ""
	hasManualEndpoints := strings.TrimSpace(s.AuthURL) != "" && strings.TrimSpace(s.TokenURL) != ""
	if !hasIssuer && !hasManualEndpoints {
		return fmt.Errorf("either SSO_ISSUER (OIDC) or both SSO_AUTH_URL and SSO_TOKEN_URL (OAuth2) must be configured")
	}
	if !hasIssuer && strings.TrimSpace(s.UserInfoURL) == "" && strings.TrimSpace(s.JWKSURL) == "" {
		return fmt.Errorf("SSO_USERINFO_URL (or SSO_JWKS_URL) is required when SSO_ISSUER is not configured")
	}
	return nil
}

// IsActive returns true only when SSO is enabled and validly configured.
func (s SSOConfig) IsActive() bool {
	return s.Enabled && s.Validate() == nil
}

// IsLocalLoginDisabled returns true when local password login should be disabled.
// It safeguards against locking out administrators if SSO is misconfigured.
func (s SSOConfig) IsLocalLoginDisabled() bool {
	return s.IsActive() && s.DisableLocalLogin
}

// ScopeList parses space- or comma-separated scopes.
func (s SSOConfig) ScopeList() []string {
	raw := strings.ReplaceAll(s.Scopes, ",", " ")
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return []string{"openid", "profile", "email"}
	}
	return fields
}

// HasOpenIDScope returns true if the configured scopes include "openid".
func (s SSOConfig) HasOpenIDScope() bool {
	for _, sc := range s.ScopeList() {
		if sc == "openid" {
			return true
		}
	}
	return false
}

// AllowedDomains parses comma-separated allowed email domains in lowercase.
func (s SSOConfig) AllowedDomains() []string {
	if strings.TrimSpace(s.AllowedEmailDomains) == "" {
		return nil
	}
	parts := strings.Split(s.AllowedEmailDomains, ",")
	domains := make([]string, 0, len(parts))
	for _, p := range parts {
		d := strings.ToLower(strings.TrimSpace(p))
		d = strings.TrimPrefix(d, "@")
		if d != "" {
			domains = append(domains, d)
		}
	}
	return domains
}

// ProviderKey returns a stable provider identifier derived from Issuer or AuthURL.
func (s SSOConfig) ProviderKey() string {
	raw := strings.TrimSpace(s.Issuer)
	if raw == "" {
		raw = strings.TrimSpace(s.AuthURL)
	}
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return strings.ToLower(u.Host)
	}
	if s.ProviderName != "" {
		return s.ProviderName
	}
	return "sso"
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		switch strings.ToLower(strings.TrimSpace(val)) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return fallback
}

func GetEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
