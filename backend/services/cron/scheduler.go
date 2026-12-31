package cron

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"godns-backend/config"
	"godns-backend/database"
	"godns-backend/models"
	"godns-backend/services/notifier"
	"godns-backend/services/ssl"
	"godns-backend/services/whois"

	"github.com/robfig/cron/v3"
	"github.com/xuri/excelize/v2"
)

var (
	CronScheduler  *cron.Cron
	schedulerMutex sync.Mutex

	// ── WHOIS 检测定时任务 ───────────────────────────────────
	whoisEntryID    cron.EntryID
	whoisEnabled    bool   = true
	whoisSchedule   string = "@daily"
	isChecking      bool
	lastWhoisTime   *time.Time

	// ── 告警推送定时任务 ────────────────────────────────────
	alertEntryID    cron.EntryID
	alertEnabled    bool   = true
	alertSchedule   string = "0 8 * * *" // 每天早上 8 点推送
	isAlerting      bool
	lastAlertTime   *time.Time

	// ── 数据自动备份定时任务 ────────────────────────────────────
	backupEntryID    cron.EntryID
	backupEnabled    bool   = true
	backupSchedule   string = "0 2 * * *" // 每天凌晨 2 点备份
	isBackingUp      bool
	lastBackupTime   *time.Time

	// ── SSL 证书监控定时任务 ────────────────────────────────────
	certEntryID    cron.EntryID
	certEnabled    bool   = true
	certSchedule   string = "0 9 * * *" // 每天早上 9 点检测证书
	isCheckingCert bool
	lastCertTime   *time.Time
)

// CronStatusResponse is the full status of independent cron jobs
type CronStatusResponse struct {
	// WHOIS 检测定时任务
	WhoisEnabled    bool       `json:"whois_enabled"`
	WhoisExpression string     `json:"whois_expression"`
	IsRunningWhois  bool       `json:"is_running_whois"`
	LastWhoisTime   *time.Time `json:"last_whois_time"`
	NextWhoisTime   *time.Time `json:"next_whois_time"`
	RateLimitSeconds int       `json:"rate_limit_seconds"`

	// 告警推送定时任务
	AlertEnabled    bool       `json:"alert_enabled"`
	AlertExpression string     `json:"alert_expression"`
	IsRunningAlert  bool       `json:"is_running_alert"`
	LastAlertTime   *time.Time `json:"last_alert_time"`
	NextAlertTime   *time.Time `json:"next_alert_time"`

	// 数据自动备份定时任务
	BackupEnabled    bool       `json:"backup_enabled"`
	BackupExpression string     `json:"backup_expression"`
	IsRunningBackup  bool       `json:"is_running_backup"`
	LastBackupTime   *time.Time `json:"last_backup_time"`
	NextBackupTime   *time.Time `json:"next_backup_time"`

	// SSL 证书监控定时任务
	CertEnabled    bool       `json:"cert_enabled"`
	CertExpression string     `json:"cert_expression"`
	IsRunningCert  bool       `json:"is_running_cert"`
	LastCertTime   *time.Time `json:"last_cert_time"`
	NextCertTime   *time.Time `json:"next_cert_time"`
}

// ─────────────────────────────────────────────────────────────
// Init
// ─────────────────────────────────────────────────────────────

func InitScheduler(defaultExpression string) {
	schedulerMutex.Lock()
	defer schedulerMutex.Unlock()

	CronScheduler = cron.New()

	// Load WHOIS schedule config
	var whoisExprCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "cron_expression").First(&whoisExprCfg).Error; err == nil && whoisExprCfg.Value != "" {
		whoisSchedule = whoisExprCfg.Value
	} else {
		whoisSchedule = defaultExpression
	}
	var whoisEnCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "cron_enabled").First(&whoisEnCfg).Error; err == nil {
		whoisEnabled = whoisEnCfg.Value != "false"
	}

	// Load Alert schedule config
	var alertExprCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "alert_expression").First(&alertExprCfg).Error; err == nil && alertExprCfg.Value != "" {
		alertSchedule = alertExprCfg.Value
	}
	var alertEnCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "alert_enabled").First(&alertEnCfg).Error; err == nil {
		alertEnabled = alertEnCfg.Value != "false"
	}

	// Load Backup schedule config
	var backupExprCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "backup_expression").First(&backupExprCfg).Error; err == nil && backupExprCfg.Value != "" {
		backupSchedule = backupExprCfg.Value
	}
	var backupEnCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "backup_enabled").First(&backupEnCfg).Error; err == nil {
		backupEnabled = backupEnCfg.Value != "false"
	}

	if whoisEnabled {
		applyWhoisScheduleLocked(whoisSchedule)
	}
	if alertEnabled {
		applyAlertScheduleLocked(alertSchedule)
	}
	if backupEnabled {
		applyBackupScheduleLocked(backupSchedule)
	}

	// Load SSL Cert schedule config
	var certExprCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "cert_expression").First(&certExprCfg).Error; err == nil && certExprCfg.Value != "" {
		certSchedule = certExprCfg.Value
	}
	var certEnCfg models.SystemConfig
	if err := database.DB.Where("key = ?", "cert_enabled").First(&certEnCfg).Error; err == nil {
		certEnabled = certEnCfg.Value != "false"
	}
	if certEnabled {
		applyCertScheduleLocked(certSchedule)
	}

	CronScheduler.Start()
	log.Printf("Triple Cron initialized — WHOIS: [%s enabled=%v] | Alert: [%s enabled=%v] | Backup: [%s enabled=%v]",
		whoisSchedule, whoisEnabled, alertSchedule, alertEnabled, backupSchedule, backupEnabled)
}

// ─────────────────────────────────────────────────────────────
// WHOIS 检测定时任务
// ─────────────────────────────────────────────────────────────

func applyWhoisScheduleLocked(expression string) error {
	if whoisEntryID > 0 {
		CronScheduler.Remove(whoisEntryID)
		whoisEntryID = 0
	}
	id, err := CronScheduler.AddFunc(expression, func() {
		log.Println("[WHOIS Cron] Starting scheduled WHOIS check...")
		RunAllDomainsCheck()
	})
	if err != nil {
		log.Printf("[WHOIS Cron] Invalid expression (%s): %v. Falling back to @daily", expression, err)
		id, _ = CronScheduler.AddFunc("@daily", RunAllDomainsCheck)
		whoisEntryID = id
		return err
	}
	whoisEntryID = id
	return nil
}

func UpdateWhoisSchedule(expr string, enabled bool) error {
	schedulerMutex.Lock()
	defer schedulerMutex.Unlock()

	expr = strings.TrimSpace(expr)
	if expr == "" {
		expr = "@daily"
	}

	enabledStr := "true"
	if !enabled {
		enabledStr = "false"
	}
	database.DB.Save(&models.SystemConfig{Key: "cron_expression", Value: expr})
	database.DB.Save(&models.SystemConfig{Key: "cron_enabled", Value: enabledStr})

	whoisSchedule = expr
	whoisEnabled = enabled

	if whoisEntryID > 0 {
		CronScheduler.Remove(whoisEntryID)
		whoisEntryID = 0
	}
	if !enabled {
		return nil
	}
	return applyWhoisScheduleLocked(expr)
}

func RunAllDomainsCheck() {
	schedulerMutex.Lock()
	if isChecking {
		schedulerMutex.Unlock()
		log.Println("[WHOIS Cron] Already running, skip duplicate.")
		return
	}
	isChecking = true
	now := time.Now()
	lastWhoisTime = &now
	schedulerMutex.Unlock()

	defer func() {
		schedulerMutex.Lock()
		isChecking = false
		schedulerMutex.Unlock()
	}()

	var domains []models.Domain
	if err := database.DB.Find(&domains).Error; err != nil {
		log.Printf("[WHOIS Cron] DB error: %v", err)
		return
	}

	log.Printf("[WHOIS Cron] Checking %d domains (5s rate limit)...", len(domains))
	for _, d := range domains {
		CheckSingleDomain(&d)
		time.Sleep(5 * time.Second)
	}
	log.Println("[WHOIS Cron] Completed.")
}

// ─────────────────────────────────────────────────────────────
// 告警推送定时任务
// ─────────────────────────────────────────────────────────────

func applyAlertScheduleLocked(expression string) error {
	if alertEntryID > 0 {
		CronScheduler.Remove(alertEntryID)
		alertEntryID = 0
	}
	id, err := CronScheduler.AddFunc(expression, func() {
		log.Println("[Alert Cron] Starting scheduled alert push check...")
		RunAlertCheck(false)
	})
	if err != nil {
		log.Printf("[Alert Cron] Invalid expression (%s): %v. Falling back to 0 8 * * *", expression, err)
		id, _ = CronScheduler.AddFunc("0 8 * * *", func() {
			RunAlertCheck(false)
		})
		alertEntryID = id
		return err
	}
	alertEntryID = id
	return nil
}

func UpdateAlertSchedule(expr string, enabled bool) error {
	schedulerMutex.Lock()
	defer schedulerMutex.Unlock()

	expr = strings.TrimSpace(expr)
	if expr == "" {
		expr = "0 8 * * *"
	}

	enabledStr := "true"
	if !enabled {
		enabledStr = "false"
	}
	database.DB.Save(&models.SystemConfig{Key: "alert_expression", Value: expr})
	database.DB.Save(&models.SystemConfig{Key: "alert_enabled", Value: enabledStr})

	alertSchedule = expr
	alertEnabled = enabled

	if alertEntryID > 0 {
		CronScheduler.Remove(alertEntryID)
		alertEntryID = 0
	}
	if !enabled {
		return nil
	}
	return applyAlertScheduleLocked(expr)
}

// RunAlertCheck reads current domain data from DB and pushes alerts for expiring domains.
// It does NOT perform WHOIS queries — it only reads already-updated data.
func RunAlertCheck(force bool) {
	schedulerMutex.Lock()
	if isAlerting {
		schedulerMutex.Unlock()
		log.Println("[Alert Cron] Already running, skip duplicate.")
		return
	}
	isAlerting = true
	now := time.Now()
	lastAlertTime = &now
	schedulerMutex.Unlock()

	defer func() {
		schedulerMutex.Lock()
		isAlerting = false
		schedulerMutex.Unlock()
	}()

	var domains []models.Domain
	if err := database.DB.Find(&domains).Error; err != nil {
		log.Printf("[Alert Cron] DB error: %v", err)
		return
	}

	alertCount := 0
	for _, d := range domains {
		if d.DaysRemaining <= d.NoticeDays && !d.AutoRenew {
			triggerDomainAlert(&d, force)
			alertCount++
		}
	}
	log.Printf("[Alert Cron] Completed. Sent alerts for %d domains.", alertCount)
}

// ─────────────────────────────────────────────────────────────
// Status
// ─────────────────────────────────────────────────────────────

func GetCronStatus() CronStatusResponse {
	schedulerMutex.Lock()
	defer schedulerMutex.Unlock()

	var nextWhois *time.Time
	if whoisEntryID > 0 && whoisEnabled {
		e := CronScheduler.Entry(whoisEntryID)
		if !e.Next.IsZero() {
			n := e.Next
			nextWhois = &n
		}
	}

	var nextAlert *time.Time
	if alertEntryID > 0 && alertEnabled {
		e := CronScheduler.Entry(alertEntryID)
		if !e.Next.IsZero() {
			n := e.Next
			nextAlert = &n
		}
	}

	var nextBackup *time.Time
	if backupEntryID > 0 && backupEnabled {
		e := CronScheduler.Entry(backupEntryID)
		if !e.Next.IsZero() {
			n := e.Next
			nextBackup = &n
		}
	}

	var nextCert *time.Time
	if certEntryID > 0 && certEnabled {
		e := CronScheduler.Entry(certEntryID)
		if !e.Next.IsZero() {
			n := e.Next
			nextCert = &n
		}
	}

	return CronStatusResponse{
		WhoisEnabled:     whoisEnabled,
		WhoisExpression:  whoisSchedule,
		IsRunningWhois:   isChecking,
		LastWhoisTime:    lastWhoisTime,
		NextWhoisTime:    nextWhois,
		RateLimitSeconds: 5,

		AlertEnabled:    alertEnabled,
		AlertExpression: alertSchedule,
		IsRunningAlert:  isAlerting,
		LastAlertTime:   lastAlertTime,
		NextAlertTime:   nextAlert,

		BackupEnabled:    backupEnabled,
		BackupExpression: backupSchedule,
		IsRunningBackup:  isBackingUp,
		LastBackupTime:   lastBackupTime,
		NextBackupTime:   nextBackup,

		CertEnabled:    certEnabled,
		CertExpression: certSchedule,
		IsRunningCert:  isCheckingCert,
		LastCertTime:   lastCertTime,
		NextCertTime:   nextCert,
	}
}

// ─────────────────────────────────────────────────────────────
// Single domain check (called by WHOIS cron + manual refresh)
// ─────────────────────────────────────────────────────────────

// CheckSingleDomain performs a single domain check using the background queue (concurrency 2)
func CheckSingleDomain(domain *models.Domain) (*models.Domain, error) {
	return checkSingleDomainInternal(domain, false)
}

// CheckSingleDomainInteractive performs a single domain check using the temporary real-time queue for frontend queries
func CheckSingleDomainInteractive(domain *models.Domain) (*models.Domain, error) {
	return checkSingleDomainInternal(domain, true)
}

func checkSingleDomainInternal(domain *models.Domain, isInteractive bool) (*models.Domain, error) {
	now := time.Now()
	var result *whois.WhoisResult
	var err error
	if isInteractive {
		result, err = whois.QueryWhoisInteractive(domain.DomainName)
	} else {
		result, err = whois.QueryWhois(domain.DomainName)
	}

	if err != nil || result.ExpirationDate == nil {
		if (result != nil && result.HealthStatus == "unregistered") ||
			(err != nil && (strings.Contains(err.Error(), "未注册") || strings.Contains(err.Error(), "not found in registry"))) ||
			(result != nil && (strings.Contains(result.Error, "未注册") || strings.Contains(result.Error, "not found in registry"))) {
			domain.HealthStatus = "unregistered"
		} else {
			domain.HealthStatus = "check_failed"
		}
		domain.LastCheckAt = &now
		if result != nil && result.RawText != "" {
			domain.RawWhois = result.RawText
		}
		errMsg := "未能获取域名到期数据"
		if err != nil {
			errMsg = err.Error()
		} else if result != nil && result.Error != "" {
			errMsg = result.Error
		}
		database.DB.Save(domain)
		database.DB.Create(&models.CheckLog{
			DomainID:   domain.ID,
			DomainName: domain.DomainName,
			Status:     "failed",
			ExpiryDays: domain.DaysRemaining,
			Details:    fmt.Sprintf("Query WHOIS failed: %s", errMsg),
			CheckedAt:  now,
		})
		return domain, fmt.Errorf("%s", errMsg)
	}

	domain.ExpirationDate = result.ExpirationDate
	if result.CreationDate != nil {
		domain.CreationDate = result.CreationDate
	}
	if result.UpdatedDate != nil {
		domain.UpdatedDate = result.UpdatedDate
	}
	if result.Registrar != "" {
		domain.Registrar = result.Registrar
	}
	if len(result.NameServers) > 0 {
		domain.NameServers = strings.Join(result.NameServers, ", ")
	}
	if len(result.Status) > 0 {
		domain.Status = strings.Join(result.Status, ", ")
	}

	domain.DaysRemaining = result.DaysRemaining
	domain.HealthStatus = result.HealthStatus
	domain.LastCheckAt = &now
	domain.RawWhois = result.RawText
	database.DB.Save(domain)

	database.DB.Create(&models.CheckLog{
		DomainID:   domain.ID,
		DomainName: domain.DomainName,
		Status:     "success",
		ExpiryDays: result.DaysRemaining,
		Details:    fmt.Sprintf("Expiration: %s, Days remaining: %d", result.ExpirationDate.Format("2006-01-02"), result.DaysRemaining),
		CheckedAt:  now,
	})

	return domain, nil
}

// CheckSingleDomainCert checks the SSL/TLS certificate of a single domain
func CheckSingleDomainCert(domain *models.Domain) (*models.Domain, error) {
	now := time.Now()
	noticeDays := domain.CertNoticeDays
	if noticeDays <= 0 {
		noticeDays = 14
	}
	res, err := ssl.CheckCert(domain.DomainName, noticeDays)
	domain.CertLastCheckAt = &now
	if err != nil || res == nil {
		domain.CertStatus = "check_failed"
		domain.CertDaysRemaining = -1
		database.DB.Save(domain)
		return domain, err
	}

	domain.CertExpiryDate = res.ExpiryDate
	domain.CertDaysRemaining = res.DaysRemaining
	domain.CertIssuer = res.Issuer
	domain.CertStatus = res.Status
	database.DB.Save(domain)
	return domain, nil
}

// RunCertDomainsCheck checks SSL certificates only for domains in categories with enable_cert_check = true
func RunCertDomainsCheck() {
	schedulerMutex.Lock()
	if isCheckingCert {
		schedulerMutex.Unlock()
		log.Println("[SSL Cron] Already running, skip duplicate.")
		return
	}
	isCheckingCert = true
	now := time.Now()
	lastCertTime = &now
	schedulerMutex.Unlock()

	defer func() {
		schedulerMutex.Lock()
		isCheckingCert = false
		schedulerMutex.Unlock()
	}()

	var enabledCats []string
	database.DB.Model(&models.DomainCategory{}).
		Where("enable_cert_check = ? AND deleted_at IS NULL", true).
		Pluck("name", &enabledCats)

	if len(enabledCats) == 0 {
		log.Println("[SSL Cron] No domain categories have SSL cert monitoring enabled, skipping.")
		return
	}

	var domains []models.Domain
	if err := database.DB.Where("domain_category IN ? AND health_status != ?", enabledCats, "unregistered").Find(&domains).Error; err != nil {
		log.Printf("[SSL Cron] DB error: %v", err)
		return
	}

	log.Printf("[SSL Cron] Checking SSL certificates for %d domains across %d enabled categories...", len(domains), len(enabledCats))
	for _, d := range domains {
		_, _ = CheckSingleDomainCert(&d)
		time.Sleep(1 * time.Second) // Gentle rate limit to avoid CDN throttling
	}
	log.Println("[SSL Cron] Completed.")
}

func applyCertScheduleLocked(expression string) error {
	if certEntryID > 0 {
		CronScheduler.Remove(certEntryID)
		certEntryID = 0
	}
	id, err := CronScheduler.AddFunc(expression, func() {
		log.Println("[SSL Cron] Starting scheduled SSL certificate check...")
		RunCertDomainsCheck()
	})
	if err != nil {
		log.Printf("[SSL Cron] Invalid expression (%s): %v. Falling back to 0 9 * * *", expression, err)
		id, _ = CronScheduler.AddFunc("0 9 * * *", RunCertDomainsCheck)
		certEntryID = id
		return err
	}
	certEntryID = id
	return nil
}

func UpdateCertSchedule(expr string, enabled bool) error {
	schedulerMutex.Lock()
	defer schedulerMutex.Unlock()

	expr = strings.TrimSpace(expr)
	if expr == "" {
		expr = "0 9 * * *"
	}

	enabledStr := "true"
	if !enabled {
		enabledStr = "false"
	}
	database.DB.Save(&models.SystemConfig{Key: "cert_expression", Value: expr})
	database.DB.Save(&models.SystemConfig{Key: "cert_enabled", Value: enabledStr})

	certSchedule = expr
	certEnabled = enabled

	if certEntryID > 0 {
		CronScheduler.Remove(certEntryID)
		certEntryID = 0
	}
	if !enabled {
		return nil
	}
	return applyCertScheduleLocked(expr)
}

// ─────────────────────────────────────────────────────────────
// Alert sender (shared by alert cron + CheckSingleDomain context)
// ─────────────────────────────────────────────────────────────

func triggerDomainAlert(domain *models.Domain, force bool) {
	// Deduplicate: max one alert per domain per 20 hours
	if !force {
		var lastAlert models.AlertLog
		threshold := time.Now().Add(-20 * time.Hour)
		if err := database.DB.Where("domain_id = ? AND sent_at > ? AND status = ?", domain.ID, threshold, "success").First(&lastAlert).Error; err == nil {
			return
		}
	}

	var channels []models.AlertChannel
	database.DB.Where("enabled = ?", true).Find(&channels)
	if len(channels) == 0 {
		return
	}

	expStr := "未知"
	if domain.ExpirationDate != nil {
		expStr = domain.ExpirationDate.Format("2006-01-02 15:04:05")
	}

	req := &notifier.NotificationRequest{
		DomainName:    domain.DomainName,
		GroupName:     domain.GroupName,
		DaysRemaining: domain.DaysRemaining,
		ExpirationStr: expStr,
		Registrar:     domain.Registrar,
		Message:       notifier.FormatNoticeMessage(domain.DomainName, domain.DaysRemaining, domain.ExpirationDate),
	}

	for _, ch := range channels {
		sendErr := notifier.SendNotification(&ch, req)
		status := "success"
		errMsg := ""
		if sendErr != nil {
			status = "failed"
			errMsg = sendErr.Error()
		}
		database.DB.Create(&models.AlertLog{
			DomainID:    domain.ID,
			DomainName:  domain.DomainName,
			ChannelName: ch.Name,
			ChannelType: ch.Type,
			ExpiryDays:  domain.DaysRemaining,
			Message:     req.Message,
			Status:      status,
			ErrorMsg:    errMsg,
			SentAt:      time.Now(),
		})
	}
}

// ─────────────────────────────────────────────────────────────
// 数据自动备份定时任务
// ─────────────────────────────────────────────────────────────

func applyBackupScheduleLocked(expression string) error {
	if backupEntryID > 0 {
		CronScheduler.Remove(backupEntryID)
		backupEntryID = 0
	}
	id, err := CronScheduler.AddFunc(expression, func() {
		log.Println("[Backup Cron] Starting scheduled domain backup...")
		RunBackupCheck()
	})
	if err != nil {
		log.Printf("[Backup Cron] Invalid expression (%s): %v. Falling back to 0 2 * * *", expression, err)
		id, _ = CronScheduler.AddFunc("0 2 * * *", RunBackupCheck)
		backupEntryID = id
		return err
	}
	backupEntryID = id
	return nil
}

func UpdateBackupSchedule(expr string, enabled bool) error {
	schedulerMutex.Lock()
	defer schedulerMutex.Unlock()

	expr = strings.TrimSpace(expr)
	if expr == "" {
		expr = "0 2 * * *"
	}

	enabledStr := "true"
	if !enabled {
		enabledStr = "false"
	}
	database.DB.Save(&models.SystemConfig{Key: "backup_expression", Value: expr})
	database.DB.Save(&models.SystemConfig{Key: "backup_enabled", Value: enabledStr})

	backupSchedule = expr
	backupEnabled = enabled

	if backupEntryID > 0 {
		CronScheduler.Remove(backupEntryID)
		backupEntryID = 0
	}
	if !enabled {
		return nil
	}
	return applyBackupScheduleLocked(expr)
}

func RunBackupCheck() {
	schedulerMutex.Lock()
	if isBackingUp {
		schedulerMutex.Unlock()
		log.Println("[Backup Cron] Already running, skip duplicate.")
		return
	}
	isBackingUp = true
	now := time.Now()
	lastBackupTime = &now
	schedulerMutex.Unlock()

	defer func() {
		schedulerMutex.Lock()
		isBackingUp = false
		schedulerMutex.Unlock()
	}()

	var domains []models.Domain
	if err := database.DB.Order("id ASC").Find(&domains).Error; err != nil {
		log.Printf("[Backup Cron] DB error: %v", err)
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "域名监控列表"
	index, _ := f.NewSheet(sheetName)
	f.SetActiveSheet(index)
	_ = f.DeleteSheet("Sheet1")

	headers := []string{
		"序号", "域名", "域名状态", "一级业务分类", "二级子分类", "完整业务分类",
		"域名用途", "CDN配置/解析", "回源/跳转", "CDN账号商", "DNS账号商",
		"健康状态", "到期剩余天数", "到期日期", "创建时间", "注册商", "备注",
	}

	for colIdx, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		_ = f.SetCellValue(sheetName, cell, header)
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err == nil {
		_ = f.SetRowStyle(sheetName, 1, 1, headerStyle)
	}

	statusMap := map[string]string{
		"normal":        "状态正常",
		"expiring_soon": "即将到期",
		"expired":       "已过期",
		"check_failed":  "查询失败",
		"unregistered":  "未注册",
		"unknown":       "未知",
	}

	for rIdx, d := range domains {
		rowNum := rIdx + 2

		parts := strings.SplitN(d.GroupName, "/", 2)
		parent := parts[0]
		sub := "全量节点"
		if len(parts) > 1 && parts[1] != "" {
			sub = parts[1]
		}

		healthStr := statusMap[d.HealthStatus]
		if healthStr == "" {
			healthStr = d.HealthStatus
		}

		expStr := ""
		if d.ExpirationDate != nil {
			expStr = d.ExpirationDate.Format("2006-01-02")
		}

		createStr := d.CreatedAt.Format("2006-01-02")

		useStatusStr := "使用中"
		if d.UseStatus == "blocked" {
			useStatusStr = "屏蔽"
		}

		rowValues := []interface{}{
			rIdx + 1,
			d.DomainName,
			useStatusStr,
			parent,
			sub,
			d.GroupName,
			d.Usage,
			d.CdnConfig,
			d.OriginRedirect,
			d.CdnAccountName,
			d.DnsAccountName,
			healthStr,
			d.DaysRemaining,
			expStr,
			createStr,
			d.Registrar,
			d.Remark,
		}

		for cIdx, val := range rowValues {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rowNum)
			_ = f.SetCellValue(sheetName, cell, val)
		}
	}

	// 确保备份目录存在（优先使用 BACKUP_DIR 环境变量或配置，默认落在持久化目录）
	backupDir := "/app/databases/backups"
	if config.GlobalConfig != nil && strings.TrimSpace(config.GlobalConfig.BackupDir) != "" {
		backupDir = strings.TrimSpace(config.GlobalConfig.BackupDir)
	} else if envDir := strings.TrimSpace(os.Getenv("BACKUP_DIR")); envDir != "" {
		backupDir = envDir
	}
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		log.Printf("[Backup Cron] Failed to create backup directory: %v", err)
		return
	}

	timestamp := time.Now().Format("20060102_150405")
	filename := filepath.Join(backupDir, fmt.Sprintf("godns_backup_%s.xlsx", timestamp))

	if err := f.SaveAs(filename); err != nil {
		log.Printf("[Backup Cron] Failed to save backup file: %v", err)
	} else {
		log.Printf("[Backup Cron] Successfully exported %d domains to %s", len(domains), filename)
	}
}

// StopScheduler stops scheduled cron jobs cleanly during K8s Pod graceful shutdown.
func StopScheduler() {
	schedulerMutex.Lock()
	sched := CronScheduler
	schedulerMutex.Unlock()
	if sched == nil {
		return
	}
	ctx := sched.Stop()
	select {
	case <-ctx.Done():
		log.Println("[Cron] Scheduler stopped cleanly.")
	case <-time.After(5 * time.Second):
		log.Println("[Cron] Scheduler stop wait timed out after 5s, proceeding with shutdown.")
	}
}
