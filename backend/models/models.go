package models

import (
	"time"

	"gorm.io/gorm"
)

// Domain represents a domain tracked for expiration
type Domain struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	DomainName     string         `gorm:"size:255;not null;uniqueIndex" json:"domain_name"`
	GroupName      string         `gorm:"size:100;default:'默认分组'" json:"group_name"`
	DomainCategory string         `gorm:"size:100;default:'未分类'" json:"domain_category"`
	ExpirationDate *time.Time     `json:"expiration_date"`
	CreationDate   *time.Time     `json:"creation_date"`
	UpdatedDate    *time.Time     `json:"updated_date"`
	Registrar      string         `gorm:"size:255" json:"registrar"`
	NameServers    string         `gorm:"type:text" json:"name_servers"`
	Status         string         `gorm:"size:255" json:"status"`
	DaysRemaining  int            `gorm:"default:-1" json:"days_remaining"`
	HealthStatus   string         `gorm:"size:50;default:'unknown'" json:"health_status"` // normal, expiring_soon, expired, check_failed, unregistered, unknown
	UseStatus      string         `gorm:"size:20;default:'active'" json:"use_status"`   // active (使用中), blocked (屏蔽)
	AutoRenew      bool           `gorm:"default:false" json:"auto_renew"`
	NoticeDays     int            `gorm:"default:30" json:"notice_days"`
	LastCheckAt    *time.Time     `json:"last_check_at"`
	RawWhois       string         `gorm:"type:text" json:"raw_whois"`
	Remark         string         `gorm:"size:500" json:"remark"`
	Usage          string         `gorm:"size:255;default:''" json:"usage"`           // Domain Purpose / Usage
	CdnConfig      string         `gorm:"size:500;default:''" json:"cdn_config"`       // CDN / DNS Resolution config
	OriginRedirect string         `gorm:"size:500;default:''" json:"origin_redirect"`   // Origin IP / Redirect config

	// Linked Provider Accounts
	DnsProviderID  *uint  `gorm:"default:null" json:"dns_provider_id"`
	DnsAccountName string `gorm:"size:100" json:"dns_account_name"`
	CdnProviderID  *uint  `gorm:"default:null" json:"cdn_provider_id"`
	CdnAccountName string `gorm:"size:100" json:"cdn_account_name"`

	// SSL Certificate Monitoring
	CertExpiryDate    *time.Time `json:"cert_expiry_date"`
	CertDaysRemaining int        `gorm:"default:-1" json:"cert_days_remaining"`
	CertIssuer        string     `gorm:"size:255" json:"cert_issuer"`
	CertStatus        string     `gorm:"size:50;default:'unchecked'" json:"cert_status"` // unchecked, normal, expiring_soon, expired, check_failed
	CertLastCheckAt   *time.Time `json:"cert_last_check_at"`
	CertNoticeDays    int        `gorm:"default:14" json:"cert_notice_days"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// ProviderAccount represents DNS or CDN vendor with login URL
type ProviderAccount struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Category    string         `gorm:"size:20;not null" json:"category"` // "dns" or "cdn"
	Vendor      string         `gorm:"size:50;default:''" json:"vendor,omitempty"`
	AccountName string         `gorm:"size:100;not null" json:"account_name"`
	LoginURL    string         `gorm:"size:500" json:"login_url"`        // Service provider login URL
	Enabled     bool           `gorm:"default:true" json:"enabled"`
	Remark      string         `gorm:"size:500" json:"remark"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// AlertChannel represents a notification output channel
type AlertChannel struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Name       string         `gorm:"size:100;not null" json:"name"`
	Type       string         `gorm:"size:50;not null" json:"type"`
	Enabled    bool           `gorm:"default:true" json:"enabled"`
	ConfigJSON string         `gorm:"type:text" json:"config_json"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// AlertLog logs outgoing notifications
type AlertLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	DomainID    uint      `json:"domain_id"`
	DomainName  string    `gorm:"size:255" json:"domain_name"`
	ChannelName string    `gorm:"size:100" json:"channel_name"`
	ChannelType string    `gorm:"size:50" json:"channel_type"`
	ExpiryDays  int       `json:"expiry_days"`
	Message     string    `gorm:"type:text" json:"message"`
	Status      string    `gorm:"size:50" json:"status"`
	ErrorMsg    string    `gorm:"type:text" json:"error_msg"`
	SentAt      time.Time `json:"sent_at"`
}

// CheckLog logs WHOIS inspection history
type CheckLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	DomainID   uint      `json:"domain_id"`
	DomainName string    `gorm:"size:255" json:"domain_name"`
	Status     string    `gorm:"size:50" json:"status"`
	ExpiryDays int       `json:"expiry_days"`
	Details    string    `gorm:"type:text" json:"details"`
	CheckedAt  time.Time `json:"checked_at"`
}

// User represents admin and SSO users
type User struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Username    string    `gorm:"size:100;not null;uniqueIndex" json:"username"`
	Password    string    `gorm:"size:255;not null" json:"-"`
	Role        string    `gorm:"size:50;default:'admin'" json:"role"`
	Email       string    `gorm:"size:255" json:"email"`
	AuthSource  string    `gorm:"size:50;default:'local'" json:"auth_source"` // "local" or "sso"
	SSOSubject  string    `gorm:"size:255;index" json:"sso_subject,omitempty"`
	SSOProvider string    `gorm:"size:100" json:"sso_provider,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SystemConfig stores key-value system settings
type SystemConfig struct {
	Key   string `gorm:"primaryKey;size:100" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

type BusinessCategory struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	ParentName string         `gorm:"size:100;not null" json:"parent_name"`
	SubName    string         `gorm:"size:100;default:'全量节点'" json:"sub_name"`
	FullName   string         `gorm:"size:200;uniqueIndex;not null" json:"full_name"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// DomainCategory represents a manual business domain category (业务域名分类)
type DomainCategory struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Description     string         `gorm:"size:500;default:''" json:"description"`
	EnableCertCheck bool           `gorm:"default:false" json:"enable_cert_check"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// DashboardStats represents aggregated dashboard summary data
type DashboardStats struct {
	TotalDomains   int64 `json:"total_domains"`
	NormalCount    int64 `json:"normal_count"`
	Expiring30     int64 `json:"expiring_30"`
	Expiring7      int64 `json:"expiring_7"`
	ExpiredCount   int64 `json:"expired_count"`
	CheckFailed    int64 `json:"check_failed"`
	Unregistered   int64 `json:"unregistered"`
	ActiveChannels int64 `json:"active_channels"`
	TotalAlerts    int64 `json:"total_alerts"`
	TotalProviders int64 `json:"total_providers"`
}
