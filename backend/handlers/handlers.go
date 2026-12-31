package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"godns-backend/config"
	"godns-backend/database"
	"godns-backend/middlewares"
	"godns-backend/models"
	"godns-backend/services/cron"
	"godns-backend/services/notifier"
	"godns-backend/services/sso"
	"godns-backend/services/whois"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/websocket"
)

type Handler struct {
	Config *config.Config
	SSO    *sso.Service
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		Config: cfg,
		SSO:    sso.NewService(cfg.SSO),
	}
}

func (h *Handler) issueJWT(user models.User) (string, map[string]any, error) {
	authSource := user.AuthSource
	if authSource == "" {
		authSource = "local"
	}

	claims := middlewares.Claims{
		UserID:     user.ID,
		Username:   user.Username,
		Role:       user.Role,
		AuthSource: authSource,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.Config.JWTSecret))
	if err != nil {
		return "", nil, err
	}

	userPayload := map[string]any{
		"id":          user.ID,
		"username":    user.Username,
		"role":        user.Role,
		"email":       user.Email,
		"auth_source": authSource,
	}
	return tokenString, userPayload, nil
}

// Login authentication
func (h *Handler) Login(c *gin.Context) {
	if h.Config.SSO.IsLocalLoginDisabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "系统已启用仅 SSO 登录，已禁用本地账号密码登录"})
		return
	}

	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	if user.AuthSource == "sso" {
		c.JSON(http.StatusForbidden, gin.H{"error": "该账号为 SSO 账号，请使用 SSO 统一登录"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	tokenString, userPayload, err := h.issueJWT(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
		"user":  userPayload,
	})
}

// ChangePassword allows an authenticated user to change their password
func (h *Handler) ChangePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权的访问"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if user.AuthSource == "sso" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "SSO 登录账号不支持在本地修改密码，请前往身份认证平台修改"})
		return
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "原密码不正确"})
		return
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	// Update password
	if err := database.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功！"})
}

func (h *Handler) GetCurrentUser(c *gin.Context) {
	username, _ := c.Get("username")
	role, _ := c.Get("role")
	userID, _ := c.Get("userID")
	authSource, _ := c.Get("authSource")

	c.JSON(http.StatusOK, gin.H{
		"id":          userID,
		"username":    username,
		"role":        role,
		"auth_source": authSource,
	})
}

// DashboardStats returns system summary metrics
func (h *Handler) GetDashboardStats(c *gin.Context) {
	var stats models.DashboardStats

	database.DB.Model(&models.Domain{}).Count(&stats.TotalDomains)
	database.DB.Model(&models.Domain{}).Where("health_status = ?", "normal").Count(&stats.NormalCount)
	database.DB.Model(&models.Domain{}).Where("days_remaining >= 0 AND days_remaining <= 30").Count(&stats.Expiring30)
	database.DB.Model(&models.Domain{}).Where("days_remaining >= 0 AND days_remaining <= 7").Count(&stats.Expiring7)
	database.DB.Model(&models.Domain{}).Where("health_status = ?", "expired").Count(&stats.ExpiredCount)
	database.DB.Model(&models.Domain{}).Where("health_status = ?", "check_failed").Count(&stats.CheckFailed)
	database.DB.Model(&models.Domain{}).Where("health_status = ?", "unregistered").Count(&stats.Unregistered)
	database.DB.Model(&models.AlertChannel{}).Where("enabled = ?", true).Count(&stats.ActiveChannels)
	database.DB.Model(&models.AlertLog{}).Count(&stats.TotalAlerts)
	database.DB.Model(&models.ProviderAccount{}).Where("enabled = ?", true).Count(&stats.TotalProviders)

	c.JSON(http.StatusOK, stats)
}

// ListDomains returns domain records
func (h *Handler) ListDomains(c *gin.Context) {
	var domains []models.Domain
	query := database.DB.Model(&models.Domain{})

	groupName := c.Query("group_name")
	if groupName != "" {
		query = query.Where("group_name = ?", groupName)
	}

	search := c.Query("search")
	if search != "" {
		query = query.Where("domain_name LIKE ?", "%"+search+"%")
	}

	status := c.Query("status")
	if status != "" {
		query = query.Where("health_status = ?", status)
	}

	useStatus := c.Query("use_status")
	if useStatus != "" {
		query = query.Where("use_status = ?", useStatus)
	}

	if err := query.Order("days_remaining ASC, id DESC").Find(&domains).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch domains"})
		return
	}

	var groups []string
	database.DB.Model(&models.Domain{}).Distinct("group_name").Pluck("group_name", &groups)

	c.JSON(http.StatusOK, gin.H{
		"domains": domains,
		"groups":  groups,
	})
}

type SubCategoryStat struct {
	SubName       string `json:"sub_name"`
	FullName      string `json:"full_name"`
	TotalCount    int64  `json:"total_count"`
	NormalCount   int64  `json:"normal_count"`
	ExpiringCount int64  `json:"expiring_count"`
	ExpiredCount  int64  `json:"expired_count"`
}

type ParentCategoryStat struct {
	ParentName    string            `json:"parent_name"`
	TotalCount    int64             `json:"total_count"`
	NormalCount   int64             `json:"normal_count"`
	ExpiringCount int64             `json:"expiring_count"`
	ExpiredCount  int64             `json:"expired_count"`
	SubCategories []SubCategoryStat `json:"sub_categories"`
}

func (h *Handler) GetGroupStats(c *gin.Context) {
	// 1. Sync active domain group_names into business_categories table for 100% consistency
	var activeGroups []string
	database.DB.Model(&models.Domain{}).Where("deleted_at IS NULL").Distinct("group_name").Pluck("group_name", &activeGroups)
	for _, gName := range activeGroups {
		gName = strings.TrimSpace(gName)
		if gName == "" {
			continue
		}
		parts := strings.SplitN(gName, "/", 2)
		pName := strings.TrimSpace(parts[0])
		sName := "全量节点"
		if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
			sName = strings.TrimSpace(parts[1])
		}

		var count int64
		database.DB.Model(&models.BusinessCategory{}).Where("parent_name = ? AND sub_name = ? AND deleted_at IS NULL", pName, sName).Count(&count)
		if count == 0 {
			database.DB.Create(&models.BusinessCategory{
				ParentName: pName,
				SubName:    sName,
				FullName:   gName,
			})
		}
	}

	// 2. Fetch all persisted business_categories from database
	var dbCats []models.BusinessCategory
	database.DB.Where("deleted_at IS NULL").Find(&dbCats)

	parentMap := make(map[string]*ParentCategoryStat)

	for _, cat := range dbCats {
		groupKey := cat.FullName
		if groupKey == "" {
			groupKey = cat.ParentName
		}
		if groupKey == "" {
			continue
		}

		parts := strings.SplitN(groupKey, "/", 2)
		parentName := strings.TrimSpace(parts[0])
		subName := "全量节点"
		if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
			subName = strings.TrimSpace(parts[1])
		}

		var total, normal, expiring, expired int64
		database.DB.Model(&models.Domain{}).Where("group_name = ? AND deleted_at IS NULL", groupKey).Count(&total)
		database.DB.Model(&models.Domain{}).Where("group_name = ? AND health_status = 'normal' AND deleted_at IS NULL", groupKey).Count(&normal)
		database.DB.Model(&models.Domain{}).Where("group_name = ? AND health_status = 'expiring_soon' AND deleted_at IS NULL", groupKey).Count(&expiring)
		database.DB.Model(&models.Domain{}).Where("group_name = ? AND health_status = 'expired' AND deleted_at IS NULL", groupKey).Count(&expired)

		subStat := SubCategoryStat{
			SubName:       subName,
			FullName:      groupKey,
			TotalCount:    total,
			NormalCount:   normal,
			ExpiringCount: expiring,
			ExpiredCount:  expired,
		}

		if p, exists := parentMap[parentName]; exists {
			p.TotalCount += total
			p.NormalCount += normal
			p.ExpiringCount += expiring
			p.ExpiredCount += expired

			// Only append sub-categories if it's not the internal root placeholder "全量节点"
			if subName != "全量节点" && groupKey != parentName {
				alreadyHasSub := false
				for _, existingSub := range p.SubCategories {
					if existingSub.FullName == groupKey {
						alreadyHasSub = true
						break
					}
				}
				if !alreadyHasSub {
					p.SubCategories = append(p.SubCategories, subStat)
				}
			}
		} else {
			initialSubs := make([]SubCategoryStat, 0)
			if subName != "全量节点" && groupKey != parentName {
				initialSubs = append(initialSubs, subStat)
			}

			parentMap[parentName] = &ParentCategoryStat{
				ParentName:    parentName,
				TotalCount:    total,
				NormalCount:   normal,
				ExpiringCount: expiring,
				ExpiredCount:  expired,
				SubCategories: initialSubs,
			}
		}
	}

	result := make([]ParentCategoryStat, 0)
	for _, p := range parentMap {
		result = append(result, *p)
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) AddCategory(c *gin.Context) {
	var input struct {
		ParentName string `json:"parent_name" binding:"required"`
		SubName    string `json:"sub_name"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	parent := strings.TrimSpace(input.ParentName)
	sub := strings.TrimSpace(input.SubName)

	// Ensure parent root node exists
	var parentRoot models.BusinessCategory
	if err := database.DB.Where("full_name = ?", parent).First(&parentRoot).Error; err != nil {
		database.DB.Create(&models.BusinessCategory{
			ParentName: parent,
			SubName:    "全量节点",
			FullName:   parent,
		})
	}

	if sub != "" {
		fullName := fmt.Sprintf("%s/%s", parent, sub)
		var existing models.BusinessCategory
		if err := database.DB.Where("full_name = ?", fullName).First(&existing).Error; err == nil {
			c.JSON(http.StatusOK, existing)
			return
		}

		cat := models.BusinessCategory{
			ParentName: parent,
			SubName:    sub,
			FullName:   fullName,
		}

		if err := database.DB.Create(&cat).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create category"})
			return
		}
		c.JSON(http.StatusOK, cat)
		return
	}

	c.JSON(http.StatusOK, parentRoot)
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	parent := strings.TrimSpace(c.Query("parent_name"))
	sub := strings.TrimSpace(c.Query("sub_name"))

	if parent == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parent category name is required"})
		return
	}

	if sub != "" && sub != "全量节点" {
		// --- Scenario A: Delete specified sub-category ---
		fullName := fmt.Sprintf("%s/%s", parent, sub)

		// Rule 1: Cannot delete sub-category if it contains active domains
		var domainCount int64
		database.DB.Model(&models.Domain{}).Where("group_name = ? AND deleted_at IS NULL", fullName).Count(&domainCount)
		if domainCount > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("无法删除二级分类 [%s]：该分类下仍存在 %d 个域名，请先清理或迁移域名！", sub, domainCount),
			})
			return
		}

		// Physical purge for target sub-category
		database.DB.Unscoped().Where("parent_name = ? AND sub_name = ?", parent, sub).Delete(&models.BusinessCategory{})
		database.DB.Unscoped().Where("full_name = ?", fullName).Delete(&models.BusinessCategory{})

		// GUARANTEE: Ensure parent root placeholder is created/retained so parent category NEVER auto-disappears
		var parentRootCount int64
		database.DB.Model(&models.BusinessCategory{}).Where("parent_name = ? AND (sub_name = '全量节点' OR full_name = ?)", parent, parent).Count(&parentRootCount)
		if parentRootCount == 0 {
			database.DB.Create(&models.BusinessCategory{
				ParentName: parent,
				SubName:    "全量节点",
				FullName:   parent,
			})
		}

		c.JSON(http.StatusOK, gin.H{"message": "Sub-category deleted successfully"})
		return
	}

	// --- Scenario B: Delete parent category completely ---
	// Rule 2: Cannot delete parent category if it has custom sub-categories
	var dbSubs []models.BusinessCategory
	database.DB.Where("parent_name = ? AND sub_name != '全量节点' AND sub_name != '默认节点' AND full_name != ? AND deleted_at IS NULL", parent, parent).Find(&dbSubs)
	if len(dbSubs) > 1 && parent != "通用业务" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("无法删除一级分类 [%s]：该分类下仍有 %d 个二级子分类，请先删除所有二级子分类！", parent, len(dbSubs)),
		})
		return
	}

	// Check if parent category contains any active domains directly or under any sub-path
	var parentDomainCount int64
	database.DB.Model(&models.Domain{}).
		Where("(group_name = ? OR group_name LIKE ?) AND deleted_at IS NULL", parent, parent+"/%").
		Count(&parentDomainCount)

	if parentDomainCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("无法删除一级分类 [%s]：该分类下仍存在 %d 个域名，请先移除或迁移域名！", parent, parentDomainCount),
		})
		return
	}

	// Complete physical purge of parent category and all placeholders
	database.DB.Unscoped().Where("parent_name = ? OR full_name = ? OR full_name LIKE ?", parent, parent, parent+"/%").Delete(&models.BusinessCategory{})

	c.JSON(http.StatusOK, gin.H{"message": "Parent category deleted completely"})
}

func (h *Handler) RenameCategory(c *gin.Context) {
	var input struct {
		ParentName  string `json:"parent_name" binding:"required"`
		OldSubName  string `json:"old_sub_name" binding:"required"`
		NewSubName  string `json:"new_sub_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}

	parent := strings.TrimSpace(input.ParentName)
	oldSub := strings.TrimSpace(input.OldSubName)
	newSub := strings.TrimSpace(input.NewSubName)

	if oldSub == "全量节点" || oldSub == "默认节点" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "系统保留分类无法改名！"})
		return
	}
	if newSub == "全量节点" || newSub == "默认节点" || newSub == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新分类名称无效！"})
		return
	}

	oldFullName := fmt.Sprintf("%s/%s", parent, oldSub)
	newFullName := fmt.Sprintf("%s/%s", parent, newSub)

	// Check if target name already exists
	var existingCount int64
	database.DB.Model(&models.BusinessCategory{}).Where("full_name = ? AND deleted_at IS NULL", newFullName).Count(&existingCount)
	if existingCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("二级分类 [%s] 已存在！", newFullName)})
		return
	}

	// Begin transaction
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Update business_categories
	if err := tx.Model(&models.BusinessCategory{}).
		Where("parent_name = ? AND sub_name = ?", parent, oldSub).
		Updates(map[string]interface{}{
			"sub_name": newSub,
			"full_name": newFullName,
		}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改分类名失败"})
		return
	}

	// 2. Update domains
	if err := tx.Model(&models.Domain{}).
		Where("group_name = ?", oldFullName).
		Updates(map[string]interface{}{
			"group_name": newFullName,
		}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "同步域名数据失败"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "二级分类修改成功！"})
}

func validateCategoryExists(groupName string) error {
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		return fmt.Errorf("请选择业务分类")
	}

	parts := strings.SplitN(groupName, "/", 2)
	parent := strings.TrimSpace(parts[0])
	sub := ""
	if len(parts) > 1 {
		sub = strings.TrimSpace(parts[1])
	}

	// 1. Check if parent category exists in business_categories
	var parentCount int64
	database.DB.Model(&models.BusinessCategory{}).Where("parent_name = ? AND deleted_at IS NULL", parent).Count(&parentCount)
	if parentCount == 0 {
		return fmt.Errorf("业务分类 [%s] 不存在，请先前往「业务分类管理」中添加！", parent)
	}

	// 2. Check if sub-category exists if provided and not '全量节点'
	if sub != "" && sub != "全量节点" {
		fullName := fmt.Sprintf("%s/%s", parent, sub)
		var subCount int64
		database.DB.Model(&models.BusinessCategory{}).Where("(full_name = ? OR (parent_name = ? AND sub_name = ?)) AND deleted_at IS NULL", fullName, parent, sub).Count(&subCount)
		if subCount == 0 {
			return fmt.Errorf("二级分类 [%s/%s] 不存在，请先前往「业务分类管理」中添加！", parent, sub)
		}
	}

	return nil
}

// AddDomain creates a single new domain entry
func (h *Handler) AddDomain(c *gin.Context) {
	var input struct {
		DomainName     string `json:"domain_name" binding:"required"`
		GroupName      string `json:"group_name" binding:"required"`
		DomainCategory string `json:"domain_category"`
		AutoRenew      bool   `json:"auto_renew"`
		NoticeDays     int    `json:"notice_days"`
		Remark         string `json:"remark"`
		Usage          string `json:"usage"`
		CdnConfig      string `json:"cdn_config"`
		OriginRedirect string `json:"origin_redirect"`
		UseStatus      string `json:"use_status"`
		DnsProviderID  *uint  `json:"dns_provider_id"`
		CdnProviderID  *uint  `json:"cdn_provider_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择有效的业务分类与填写域名！"})
		return
	}

	domainName := strings.TrimSpace(strings.ToLower(input.DomainName))
	if domainName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "域名名称不能为空！"})
		return
	}

	groupName := strings.TrimSpace(input.GroupName)
	if err := validateCategoryExists(groupName); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	noticeDays := input.NoticeDays
	if noticeDays <= 0 {
		noticeDays = 30
	}

	useStatus := input.UseStatus
	if useStatus != "blocked" {
		useStatus = "active"
	}

	domain := models.Domain{
		DomainName:     domainName,
		GroupName:      groupName,
		AutoRenew:      input.AutoRenew,
		NoticeDays:     noticeDays,
		Remark:         input.Remark,
		Usage:          input.Usage,
		CdnConfig:      input.CdnConfig,
		OriginRedirect: input.OriginRedirect,
		UseStatus:      useStatus,
		DnsProviderID:  input.DnsProviderID,
		CdnProviderID:  input.CdnProviderID,
		HealthStatus:   "checking",
	}

	// Fetch account names for quick display
	if input.DnsProviderID != nil && *input.DnsProviderID > 0 {
		var p models.ProviderAccount
		if err := database.DB.First(&p, *input.DnsProviderID).Error; err == nil {
			domain.DnsAccountName = p.AccountName
		}
	}

	if input.CdnProviderID != nil && *input.CdnProviderID > 0 {
		var p models.ProviderAccount
		if err := database.DB.First(&p, *input.CdnProviderID).Error; err == nil {
			domain.CdnAccountName = p.AccountName
		}
	}

	if strings.TrimSpace(input.DomainCategory) != "" {
		domain.DomainCategory = strings.TrimSpace(input.DomainCategory)
	} else {
		domain.DomainCategory = "未分类"
	}

	if err := database.DB.Create(&domain).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "域名已存在或数据库异常"})
		return
	}

	// Immediate asynchronous check
	go cron.CheckSingleDomain(&domain)

	c.JSON(http.StatusOK, domain)
}

// BatchAddDomains imports multiple domain records at once
func (h *Handler) BatchAddDomains(c *gin.Context) {
	var input struct {
		Content        string `json:"content" binding:"required"`
		GroupName      string `json:"group_name" binding:"required"`
		Usage          string `json:"usage"`
		CdnConfig      string `json:"cdn_config"`
		OriginRedirect string `json:"origin_redirect"`
		Remark         string `json:"remark"`
		UseStatus      string `json:"use_status"`
		DnsProviderID  *uint  `json:"dns_provider_id"`
		CdnProviderID  *uint  `json:"cdn_provider_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择有效的业务分类！"})
		return
	}

	groupName := strings.TrimSpace(input.GroupName)
	if err := validateCategoryExists(groupName); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var dnsAccountName string
	if input.DnsProviderID != nil && *input.DnsProviderID > 0 {
		var p models.ProviderAccount
		if err := database.DB.First(&p, *input.DnsProviderID).Error; err == nil {
			dnsAccountName = p.AccountName
		}
	}

	var cdnAccountName string
	if input.CdnProviderID != nil && *input.CdnProviderID > 0 {
		var p models.ProviderAccount
		if err := database.DB.First(&p, *input.CdnProviderID).Error; err == nil {
			cdnAccountName = p.AccountName
		}
	}

	useStatus := input.UseStatus
	if useStatus != "blocked" {
		useStatus = "active"
	}

	lines := strings.Split(input.Content, "\n")
	var addedDomains []*models.Domain

	for _, line := range lines {
		dName := strings.TrimSpace(strings.ToLower(line))
		dName = strings.TrimPrefix(dName, "http://")
		dName = strings.TrimPrefix(dName, "https://")
		if idx := strings.Index(dName, "/"); idx != -1 {
			dName = dName[:idx]
		}
		if idx := strings.Index(dName, ":"); idx != -1 {
			dName = dName[:idx]
		}

		if dName == "" || strings.HasPrefix(dName, "#") {
			continue
		}

		domain := &models.Domain{
			DomainName:     dName,
			GroupName:      groupName,
			NoticeDays:     30,
			Usage:          input.Usage,
			CdnConfig:      input.CdnConfig,
			OriginRedirect: input.OriginRedirect,
			Remark:         input.Remark,
			UseStatus:      useStatus,
			DnsProviderID:  input.DnsProviderID,
			DnsAccountName: dnsAccountName,
			CdnProviderID:  input.CdnProviderID,
			CdnAccountName: cdnAccountName,
			HealthStatus:   "checking",
		}

		if err := database.DB.Create(domain).Error; err == nil {
			addedDomains = append(addedDomains, domain)
			go cron.CheckSingleDomain(domain)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("批量导入完成，成功导入 %d 个域名", len(addedDomains)),
		"count":   len(addedDomains),
	})
}

// UpdateDomain modifies existing domain properties
func (h *Handler) UpdateDomain(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var domain models.Domain
	if err := database.DB.First(&domain, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Domain not found"})
		return
	}

	var input struct {
		GroupName      string `json:"group_name"`
		DomainCategory string `json:"domain_category"`
		AutoRenew      bool   `json:"auto_renew"`
		NoticeDays     int    `json:"notice_days"`
		Remark         string `json:"remark"`
		Usage          string `json:"usage"`
		CdnConfig      string `json:"cdn_config"`
		OriginRedirect string `json:"origin_redirect"`
		UseStatus      string `json:"use_status"`
		DnsProviderID  *uint  `json:"dns_provider_id"`
		CdnProviderID  *uint  `json:"cdn_provider_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.GroupName != "" {
		if err := validateCategoryExists(input.GroupName); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		domain.GroupName = input.GroupName
	}
	if strings.TrimSpace(input.DomainCategory) != "" {
		domain.DomainCategory = strings.TrimSpace(input.DomainCategory)
	}

	domain.AutoRenew = input.AutoRenew
	if input.NoticeDays > 0 {
		domain.NoticeDays = input.NoticeDays
	}
	domain.Remark = input.Remark
	domain.Usage = input.Usage
	domain.CdnConfig = input.CdnConfig
	domain.OriginRedirect = input.OriginRedirect
	if input.UseStatus == "blocked" || input.UseStatus == "active" {
		domain.UseStatus = input.UseStatus
	}

	domain.DnsProviderID = input.DnsProviderID
	if input.DnsProviderID != nil && *input.DnsProviderID > 0 {
		var p models.ProviderAccount
		if err := database.DB.First(&p, *input.DnsProviderID).Error; err == nil {
			domain.DnsAccountName = p.AccountName
		}
	} else {
		domain.DnsAccountName = ""
		domain.DnsProviderID = nil
	}

	domain.CdnProviderID = input.CdnProviderID
	if input.CdnProviderID != nil && *input.CdnProviderID > 0 {
		var p models.ProviderAccount
		if err := database.DB.First(&p, *input.CdnProviderID).Error; err == nil {
			domain.CdnAccountName = p.AccountName
		}
	} else {
		domain.CdnAccountName = ""
		domain.CdnProviderID = nil
	}

	database.DB.Save(&domain)
	c.JSON(http.StatusOK, domain)
}

func (h *Handler) DeleteDomain(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	if err := database.DB.Unscoped().Delete(&models.Domain{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete domain"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Domain deleted successfully"})
}

func (h *Handler) RefreshSingleDomain(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var domain models.Domain
	if err := database.DB.First(&domain, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Domain not found"})
		return
	}

	updatedDomain, err := cron.CheckSingleDomainInteractive(&domain)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "WHOIS check failed",
			"domain":  updatedDomain,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Domain refreshed successfully",
		"domain":  updatedDomain,
	})
}

func (h *Handler) RefreshAllDomains(c *gin.Context) {
	go cron.RunAllDomainsCheck()
	c.JSON(http.StatusOK, gin.H{"message": "All domain WHOIS inspection started in background"})
}

// Provider Accounts Endpoints (DNS / CDN Vendors)
func (h *Handler) ListProviders(c *gin.Context) {
	category := c.Query("category") // "dns" or "cdn"

	query := database.DB.Model(&models.ProviderAccount{})
	if category != "" {
		query = query.Where("category = ?", category)
	}

	var providers []models.ProviderAccount
	query.Order("id DESC").Find(&providers)
	c.JSON(http.StatusOK, providers)
}

func (h *Handler) AddProvider(c *gin.Context) {
	var provider models.ProviderAccount
	if err := c.ShouldBindJSON(&provider); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if provider.Category == "" {
		provider.Category = "dns"
	}

	if err := database.DB.Create(&provider).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create provider account"})
		return
	}

	c.JSON(http.StatusOK, provider)
}

func (h *Handler) UpdateProvider(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var provider models.ProviderAccount
	if err := database.DB.First(&provider, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Provider account not found"})
		return
	}

	var input models.ProviderAccount
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider.Category = input.Category
	provider.AccountName = input.AccountName
	provider.LoginURL = input.LoginURL
	provider.Enabled = input.Enabled
	provider.Remark = input.Remark

	database.DB.Save(&provider)
	c.JSON(http.StatusOK, provider)
}

func (h *Handler) DeleteProvider(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	database.DB.Delete(&models.ProviderAccount{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Provider account deleted successfully"})
}

// Notification Channel Endpoints
func (h *Handler) ListChannels(c *gin.Context) {
	var channels []models.AlertChannel
	database.DB.Order("id DESC").Find(&channels)
	c.JSON(http.StatusOK, channels)
}

func (h *Handler) AddChannel(c *gin.Context) {
	var channel models.AlertChannel
	if err := c.ShouldBindJSON(&channel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&channel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save alert channel"})
		return
	}

	c.JSON(http.StatusOK, channel)
}

func (h *Handler) UpdateChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var channel models.AlertChannel
	if err := database.DB.First(&channel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Channel not found"})
		return
	}

	var input models.AlertChannel
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	channel.Name = input.Name
	channel.Type = input.Type
	channel.Enabled = input.Enabled
	channel.ConfigJSON = input.ConfigJSON

	database.DB.Save(&channel)
	c.JSON(http.StatusOK, channel)
}

func (h *Handler) DeleteChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	database.DB.Delete(&models.AlertChannel{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Channel deleted successfully"})
}

func (h *Handler) TestChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var channel models.AlertChannel
	if err := database.DB.First(&channel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Channel not found"})
		return
	}

	err := notifier.TestNotification(&channel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Test notification failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Test notification sent successfully!"})
}

// Logs
func (h *Handler) ListAlertLogs(c *gin.Context) {
	var logs []models.AlertLog
	database.DB.Order("id DESC").Limit(100).Find(&logs)
	c.JSON(http.StatusOK, logs)
}

func (h *Handler) ListCheckLogs(c *gin.Context) {
	var logs []models.CheckLog
	database.DB.Order("id DESC").Limit(100).Find(&logs)
	c.JSON(http.StatusOK, logs)
}

func (h *Handler) DirectWhoisQuery(c *gin.Context) {
	domain := c.Query("domain")
	if domain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'domain' required"})
		return
	}

	res, err := whois.QueryWhoisInteractive(domain)
	if err != nil || res.ExpirationDate == nil {
		errMsg := "查询失败，未能取得域名到期数据"
		if err != nil {
			errMsg = err.Error()
		} else if res != nil && res.Error != "" {
			errMsg = res.Error
		}
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"error":   errMsg,
			"result":  res,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"result":  res,
	})
}

// autoEnsureCategory automatically creates business category if it doesn't exist yet
func autoEnsureCategory(groupName string) error {
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		return nil
	}

	parts := strings.SplitN(groupName, "/", 2)
	parent := strings.TrimSpace(parts[0])
	sub := ""
	if len(parts) > 1 {
		sub = strings.TrimSpace(parts[1])
	}

	// 1. Ensure parent category exists
	var parentCount int64
	database.DB.Model(&models.BusinessCategory{}).Where("parent_name = ? AND deleted_at IS NULL", parent).Count(&parentCount)
	if parentCount == 0 {
		database.DB.Create(&models.BusinessCategory{
			ParentName: parent,
			SubName:    "",
			FullName:   parent,
		})
	}

	// 2. Ensure sub category exists if present and not '全量节点'
	if sub != "" && sub != "全量节点" {
		fullName := fmt.Sprintf("%s/%s", parent, sub)
		var subCount int64
		database.DB.Model(&models.BusinessCategory{}).Where("(full_name = ? OR (parent_name = ? AND sub_name = ?)) AND deleted_at IS NULL", fullName, parent, sub).Count(&subCount)
		if subCount == 0 {
			database.DB.Create(&models.BusinessCategory{
				ParentName: parent,
				SubName:    sub,
				FullName:   fullName,
			})
		}
	}
	return nil
}

// autoEnsureProvider automatically checks if a DNS or CDN provider account exists by name.
// If it does not exist, it creates the ProviderAccount record in database automatically.
func autoEnsureProvider(accountName string, category string) (*uint, string) {
	accountName = strings.TrimSpace(accountName)
	if accountName == "" {
		return nil, ""
	}

	var provider models.ProviderAccount
	err := database.DB.Where("LOWER(account_name) = ? AND category = ? AND deleted_at IS NULL", strings.ToLower(accountName), category).First(&provider).Error
	if err == nil {
		return &provider.ID, provider.AccountName
	}

	// Not found, auto-create new provider account
	newProvider := models.ProviderAccount{
		Category:    category,
		AccountName: accountName,
		Enabled:     true,
		Remark:      "Excel批量导入自动创建账号商",
	}

	if err := database.DB.Create(&newProvider).Error; err == nil {
		return &newProvider.ID, newProvider.AccountName
	}

	return nil, accountName
}

// ExportDomainsExcel exports domains matching active filters to an Excel (.xlsx) file
func (h *Handler) ExportDomainsExcel(c *gin.Context) {
	searchTerm := strings.TrimSpace(c.Query("search"))
	parentGroup := strings.TrimSpace(c.Query("parent_group"))
	subGroup := strings.TrimSpace(c.Query("sub_group"))
	status := strings.TrimSpace(c.Query("status"))

	query := database.DB.Model(&models.Domain{})

	if searchTerm != "" {
		likePattern := "%" + strings.ToLower(searchTerm) + "%"
		query = query.Where(
			"LOWER(domain_name) LIKE ? OR LOWER(registrar) LIKE ? OR LOWER(dns_account_name) LIKE ? OR LOWER(cdn_account_name) LIKE ? OR LOWER(remark) LIKE ?",
			likePattern, likePattern, likePattern, likePattern, likePattern,
		)
	}

	if parentGroup != "" {
		if subGroup != "" {
			fullGroup := fmt.Sprintf("%s/%s", parentGroup, subGroup)
			query = query.Where("group_name = ?", fullGroup)
		} else {
			query = query.Where("group_name = ? OR group_name LIKE ?", parentGroup, parentGroup+"/%")
		}
	}

	if status != "" {
		query = query.Where("health_status = ?", status)
	} else {
		// Match frontend "全部域名状态" behavior: exclude expired & unregistered
		query = query.Where("health_status NOT IN ?", []string{"unregistered", "expired"})
	}

	useStatus := strings.TrimSpace(c.Query("use_status"))
	if useStatus != "" {
		query = query.Where("use_status = ?", useStatus)
	}

	domainCategory := strings.TrimSpace(c.Query("domain_category"))
	if domainCategory != "" {
		query = query.Where("domain_category = ?", domainCategory)
	}

	dnsAccount := strings.TrimSpace(c.Query("dns_account"))
	if dnsAccount != "" {
		query = query.Where("dns_account_name = ?", dnsAccount)
	}

	var domains []models.Domain
	if err := query.Order("id ASC").Find(&domains).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取域名列表失败"})
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	sheetName := "域名监控列表"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建 Excel 工作表失败"})
		return
	}
	f.SetActiveSheet(index)
	_ = f.DeleteSheet("Sheet1")

	// Set headers
	headers := []string{
		"序号", "域名", "域名状态", "一级业务分类", "二级子分类", "完整业务分类",
		"域名用途", "CDN配置/解析", "回源/跳转", "CDN账号商", "DNS账号商",
		"健康状态", "到期剩余天数", "到期日期", "创建时间", "注册商", "备注",
	}

	for colIdx, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		_ = f.SetCellValue(sheetName, cell, header)
	}

	// Create header style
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

	// Fill data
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

	colWidths := map[string]float64{
		"A": 8, "B": 24, "C": 14, "D": 16, "E": 16, "F": 22,
		"G": 18, "H": 20, "I": 20, "J": 24, "K": 24,
		"L": 14, "M": 14, "N": 14, "O": 14, "P": 20, "Q": 24,
	}
	for col, width := range colWidths {
		_ = f.SetColWidth(sheetName, col, col, width)
	}

	filename := fmt.Sprintf("GoDNS_Domains_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Header("File-Name", filename)

	_ = f.Write(c.Writer)
}

// DownloadExcelTemplate generates a template .xlsx file for domain import
func (h *Handler) DownloadExcelTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "域名批量导入模板"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建模板失败"})
		return
	}
	f.SetActiveSheet(index)
	_ = f.DeleteSheet("Sheet1")

	headers := []string{
		"域名 *", "域名状态", "一级业务分类", "二级子分类", "域名用途", "CDN配置/解析", "回源/跳转", "CDN账号商", "DNS账号商", "备注",
	}

	for cIdx, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(cIdx+1, 1)
		_ = f.SetCellValue(sheetName, cell, header)
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"2563EB"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err == nil {
		_ = f.SetRowStyle(sheetName, 1, 1, headerStyle)
	}

	samples := [][]interface{}{
		{"example.com", "使用中", "通用业务", "全量节点", "官方主站", "CNAME 智能解析", "回源 1.2.3.4", "阿里云 DCDN 账户", "Cloudflare 开发者账号", "主要入口示例"},
		{"api.example.com", "屏蔽", "通用业务", "API服务", "支付接口", "Cloudflare CDN", "301 跳转", "Cloudflare CDN", "AWS Route53", "测试组项目"},
	}

	for rIdx, row := range samples {
		rowNum := rIdx + 2
		for cIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rowNum)
			_ = f.SetCellValue(sheetName, cell, val)
		}
	}

	colWidths := map[string]float64{
		"A": 26, "B": 14, "C": 18, "D": 18, "E": 20, "F": 22, "G": 22, "H": 24, "I": 24, "J": 26,
	}
	for col, width := range colWidths {
		_ = f.SetColWidth(sheetName, col, col, width)
	}

	filename := "GoDNS_Domain_Import_Template.xlsx"
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Header("File-Name", filename)

	_ = f.Write(c.Writer)
}

// ImportDomainsExcel parses uploaded Excel (.xlsx/.xls) file and bulk adds domains
func (h *Handler) ImportDomainsExcel(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的 Excel 文件！"})
		return
	}

	fallbackGroupName := strings.TrimSpace(c.PostForm("group_name"))
	if fallbackGroupName == "" {
		fallbackGroupName = "通用业务"
	}

	var fallbackDnsProviderID *uint
	if dnsStr := c.PostForm("dns_provider_id"); dnsStr != "" {
		if id, err := strconv.Atoi(dnsStr); err == nil && id > 0 {
			uID := uint(id)
			fallbackDnsProviderID = &uID
		}
	}

	var fallbackCdnProviderID *uint
	if cdnStr := c.PostForm("cdn_provider_id"); cdnStr != "" {
		if id, err := strconv.Atoi(cdnStr); err == nil && id > 0 {
			uID := uint(id)
			fallbackCdnProviderID = &uID
		}
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法读取上传的文件"})
		return
	}
	defer file.Close()

	excelFile, err := excelize.OpenReader(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Excel 文件解析失败，请确保格式为标准的 .xlsx 文件！"})
		return
	}
	defer excelFile.Close()

	sheets := excelFile.GetSheetList()
	if len(sheets) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Excel 文件无工作表内容"})
		return
	}

	rows, err := excelFile.GetRows(sheets[0])
	if err != nil || len(rows) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Excel 内容为空"})
		return
	}

	// Smart column header matching
	domainCol := -1
	parentCatCol := -1
	subCatCol := -1
	fullCatCol := -1
	usageCol := -1
	cdnConfigCol := -1
	originRedirectCol := -1
	dnsProviderCol := -1
	cdnProviderCol := -1
	useStatusCol := -1
	remarkCol := -1

	// Check line 1 for header titles
	headerRow := rows[0]
	isHeaderPresent := false

	for idx, val := range headerRow {
		cleaned := strings.TrimSpace(strings.ToLower(val))
		if strings.Contains(cleaned, "用途") || strings.Contains(cleaned, "purpose") || strings.Contains(cleaned, "usage") {
			usageCol = idx
		} else if strings.Contains(cleaned, "一级") || cleaned == "业务分类" {
			parentCatCol = idx
		} else if strings.Contains(cleaned, "二级") || strings.Contains(cleaned, "子分类") {
			subCatCol = idx
		} else if strings.Contains(cleaned, "完整分类") || strings.Contains(cleaned, "完整业务分类") {
			fullCatCol = idx
		} else if strings.Contains(cleaned, "dns") || strings.Contains(cleaned, "域名账号") || strings.Contains(cleaned, "解析账号") || strings.Contains(cleaned, "dns账号") {
			dnsProviderCol = idx
		} else if strings.Contains(cleaned, "cdn账号") || strings.Contains(cleaned, "cdn服务商") || strings.Contains(cleaned, "cdn账号商") {
			cdnProviderCol = idx
		} else if strings.Contains(cleaned, "cdn配置") || strings.Contains(cleaned, "解析") || strings.Contains(cleaned, "resolution") {
			cdnConfigCol = idx
		} else if strings.Contains(cleaned, "回源") || strings.Contains(cleaned, "跳转") || strings.Contains(cleaned, "origin") {
			originRedirectCol = idx
		} else if strings.Contains(cleaned, "域名状态") || strings.Contains(cleaned, "使用状态") || cleaned == "状态" || cleaned == "use_status" {
			useStatusCol = idx
		} else if strings.Contains(cleaned, "备注") || strings.Contains(cleaned, "remark") {
			remarkCol = idx
		} else if strings.Contains(cleaned, "域名") || strings.Contains(cleaned, "domain") {
			domainCol = idx
			isHeaderPresent = true
		}
	}

	if domainCol == -1 {
		domainCol = 0
	}

	startRowIndex := 0
	if isHeaderPresent {
		startRowIndex = 1
	}

	var addedDomains []*models.Domain
	skippedCount := 0

	for i := startRowIndex; i < len(rows); i++ {
		row := rows[i]
		if len(row) <= domainCol {
			continue
		}

		dName := strings.TrimSpace(strings.ToLower(row[domainCol]))
		dName = strings.TrimPrefix(dName, "http://")
		dName = strings.TrimPrefix(dName, "https://")
		if idx := strings.Index(dName, "/"); idx != -1 {
			dName = dName[:idx]
		}
		if idx := strings.Index(dName, ":"); idx != -1 {
			dName = dName[:idx]
		}

		if dName == "" || strings.HasPrefix(dName, "#") {
			continue
		}

		targetGroupName := fallbackGroupName

		if fullCatCol >= 0 && len(row) > fullCatCol && strings.TrimSpace(row[fullCatCol]) != "" {
			targetGroupName = strings.TrimSpace(row[fullCatCol])
		} else if parentCatCol >= 0 && len(row) > parentCatCol && strings.TrimSpace(row[parentCatCol]) != "" {
			pName := strings.TrimSpace(row[parentCatCol])
			sName := ""
			if subCatCol >= 0 && len(row) > subCatCol {
				sName = strings.TrimSpace(row[subCatCol])
			}
			if sName != "" && sName != "全量节点" {
				targetGroupName = fmt.Sprintf("%s/%s", pName, sName)
			} else {
				targetGroupName = pName
			}
		}

		_ = autoEnsureCategory(targetGroupName)

		usageVal := ""
		if usageCol >= 0 && len(row) > usageCol {
			usageVal = strings.TrimSpace(row[usageCol])
		}

		cdnConfigVal := ""
		if cdnConfigCol >= 0 && len(row) > cdnConfigCol {
			cdnConfigVal = strings.TrimSpace(row[cdnConfigCol])
		}

		originRedirectVal := ""
		if originRedirectCol >= 0 && len(row) > originRedirectCol {
			originRedirectVal = strings.TrimSpace(row[originRedirectCol])
		}

		useStatusVal := "active"
		if useStatusCol >= 0 && len(row) > useStatusCol {
			stStr := strings.TrimSpace(row[useStatusCol])
			if stStr == "屏蔽" || strings.ToLower(stStr) == "blocked" || stStr == "禁用" {
				useStatusVal = "blocked"
			}
		}

		remarkVal := ""
		if remarkCol >= 0 && len(row) > remarkCol {
			remarkVal = strings.TrimSpace(row[remarkCol])
		}

		// Determine DNS provider account ID and name with auto-creation
		curDnsID := fallbackDnsProviderID
		curDnsName := ""
		if dnsProviderCol >= 0 && len(row) > dnsProviderCol {
			dnsAccountStr := strings.TrimSpace(row[dnsProviderCol])
			if dnsAccountStr != "" {
				curDnsID, curDnsName = autoEnsureProvider(dnsAccountStr, "dns")
			}
		}
		if curDnsID == nil && fallbackDnsProviderID != nil {
			var p models.ProviderAccount
			if err := database.DB.First(&p, *fallbackDnsProviderID).Error; err == nil {
				curDnsName = p.AccountName
				curDnsID = &p.ID
			}
		}

		// Determine CDN provider account ID and name with auto-creation
		curCdnID := fallbackCdnProviderID
		curCdnName := ""
		if cdnProviderCol >= 0 && len(row) > cdnProviderCol {
			cdnAccountStr := strings.TrimSpace(row[cdnProviderCol])
			if cdnAccountStr != "" {
				curCdnID, curCdnName = autoEnsureProvider(cdnAccountStr, "cdn")
			}
		}
		if curCdnID == nil && fallbackCdnProviderID != nil {
			var p models.ProviderAccount
			if err := database.DB.First(&p, *fallbackCdnProviderID).Error; err == nil {
				curCdnName = p.AccountName
				curCdnID = &p.ID
			}
		}

		domain := &models.Domain{
			DomainName:     dName,
			GroupName:      targetGroupName,
			NoticeDays:     30,
			Usage:          usageVal,
			CdnConfig:      cdnConfigVal,
			OriginRedirect: originRedirectVal,
			UseStatus:      useStatusVal,
			Remark:         remarkVal,
			DnsProviderID:  curDnsID,
			DnsAccountName: curDnsName,
			CdnProviderID:  curCdnID,
			CdnAccountName: curCdnName,
			HealthStatus:   "checking",
		}

		if err := database.DB.Create(domain).Error; err == nil {
			addedDomains = append(addedDomains, domain)
			go cron.CheckSingleDomain(domain)
		} else {
			log.Printf("[导入警告] 域名已存在或无效被跳过: %s\n", dName)
			skippedCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       fmt.Sprintf("Excel 批量导入完成，成功导入 %d 个域名 (跳过 %d 个重复/无效域名)", len(addedDomains), skippedCount),
		"added_count":   len(addedDomains),
		"skipped_count": skippedCount,
	})
}

// GetCronStatus returns current status of both independent scheduled tasks
func (h *Handler) GetCronStatus(c *gin.Context) {
	status := cron.GetCronStatus()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    status,
	})
}

// UpdateCronSchedule updates the WHOIS check cron expression and enabled flag
func (h *Handler) UpdateCronSchedule(c *gin.Context) {
	var req struct {
		Expression string `json:"expression"`
		Enabled    *bool  `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}
	enabledVal := true
	if req.Enabled != nil {
		enabledVal = *req.Enabled
	}
	if err := cron.UpdateWhoisSchedule(req.Expression, enabledVal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("WHOIS Cron 表达式无效: %v", err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "WHOIS 定时检测规则已更新生效！",
		"data":    cron.GetCronStatus(),
	})
}

// UpdateAlertSchedule updates the alert push cron expression and enabled flag
func (h *Handler) UpdateAlertSchedule(c *gin.Context) {
	var req struct {
		Expression string `json:"expression"`
		Enabled    *bool  `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}
	enabledVal := true
	if req.Enabled != nil {
		enabledVal = *req.Enabled
	}
	if err := cron.UpdateAlertSchedule(req.Expression, enabledVal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("告警 Cron 表达式无效: %v", err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "告警推送定时规则已更新生效！",
		"data":    cron.GetCronStatus(),
	})
}

// RunCronNow triggers immediate WHOIS batch check
func (h *Handler) RunCronNow(c *gin.Context) {
	go cron.RunAllDomainsCheck()
	c.JSON(http.StatusOK, gin.H{
		"message": "全量域名 WHOIS 批量更新已触发，系统将在后台以 5 秒/个 速率进行平滑同步！",
	})
}

// RunAlertNow triggers immediate alert push check
func (h *Handler) RunAlertNow(c *gin.Context) {
	go cron.RunAlertCheck(true)
	c.JSON(http.StatusOK, gin.H{
		"message": "告警推送检测已触发，系统正在扫描即将到期域名并推送通知！",
	})
}

// UpdateBackupSchedule updates backup cron
func (h *Handler) UpdateBackupSchedule(c *gin.Context) {
	var req struct {
		Expression string `json:"expression"`
		Enabled    bool   `json:"enabled"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}

	if err := cron.UpdateBackupSchedule(req.Expression, req.Enabled); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无效的 Cron 表达式: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "自动备份定时规则已更新生效！",
		"data":    cron.GetCronStatus(),
	})
}

// RunBackupNow triggers immediate backup export
func (h *Handler) RunBackupNow(c *gin.Context) {
	go cron.RunBackupCheck()
	c.JSON(http.StatusOK, gin.H{
		"message": "数据自动备份已触发，系统正在后台生成并导出 Excel 到 /data/godns 目录！",
	})
}

// ─────────────────────────────────────────────────────────────
// 业务域名分类管理 (Domain Categories)
// ─────────────────────────────────────────────────────────────

type DomainCategoryResponse struct {
	ID              uint      `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	EnableCertCheck bool      `json:"enable_cert_check"`
	DomainCount     int64     `json:"domain_count"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (h *Handler) ListDomainCategories(c *gin.Context) {
	var cats []models.DomainCategory
	database.DB.Order("id ASC").Find(&cats)

	res := make([]DomainCategoryResponse, 0, len(cats))
	for _, cat := range cats {
		var count int64
		database.DB.Model(&models.Domain{}).Where("domain_category = ? AND deleted_at IS NULL", cat.Name).Count(&count)
		res = append(res, DomainCategoryResponse{
			ID:              cat.ID,
			Name:            cat.Name,
			Description:     cat.Description,
			EnableCertCheck: cat.EnableCertCheck,
			DomainCount:     count,
			CreatedAt:       cat.CreatedAt,
			UpdatedAt:       cat.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) CreateDomainCategory(c *gin.Context) {
	var input struct {
		Name            string `json:"name" binding:"required"`
		Description     string `json:"description"`
		EnableCertCheck bool   `json:"enable_cert_check"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类名称不能为空"})
		return
	}

	name := strings.TrimSpace(input.Name)
	if name == "" || name == "未分类" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类名称无效或不能与默认分类「未分类」重名"})
		return
	}

	var existing int64
	database.DB.Model(&models.DomainCategory{}).Where("name = ? AND deleted_at IS NULL", name).Count(&existing)
	if existing > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该域名分类已存在"})
		return
	}

	cat := models.DomainCategory{
		Name:            name,
		Description:     strings.TrimSpace(input.Description),
		EnableCertCheck: input.EnableCertCheck,
	}
	if err := database.DB.Create(&cat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建域名分类失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, cat)
}

func (h *Handler) UpdateDomainCategory(c *gin.Context) {
	id := c.Param("id")
	var cat models.DomainCategory
	if err := database.DB.First(&cat, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "域名分类不存在"})
		return
	}

	var input struct {
		Name            string `json:"name" binding:"required"`
		Description     string `json:"description"`
		EnableCertCheck *bool  `json:"enable_cert_check"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类名称不能为空"})
		return
	}

	newName := strings.TrimSpace(input.Name)
	if newName == "" || newName == "未分类" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分类名称无效"})
		return
	}

	oldName := cat.Name
	cat.Name = newName
	cat.Description = strings.TrimSpace(input.Description)
	if input.EnableCertCheck != nil {
		cat.EnableCertCheck = *input.EnableCertCheck
	}
	if err := database.DB.Save(&cat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新域名分类失败: " + err.Error()})
		return
	}

	if oldName != newName {
		database.DB.Model(&models.Domain{}).Where("domain_category = ?", oldName).Update("domain_category", newName)
	}

	c.JSON(http.StatusOK, cat)
}

// CheckSingleDomainCert triggers immediate SSL certificate check for a single domain
func (h *Handler) CheckSingleDomainCert(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var domain models.Domain
	if err := database.DB.First(&domain, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Domain not found"})
		return
	}

	updatedDomain, err := cron.CheckSingleDomainCert(&domain)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "SSL 证书检测失败",
			"domain":  updatedDomain,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "SSL 证书检测完成",
		"domain":  updatedDomain,
	})
}

// RunCertCheckNow triggers background SSL certificate check for all enabled categories
func (h *Handler) RunCertCheckNow(c *gin.Context) {
	go cron.RunCertDomainsCheck()
	c.JSON(http.StatusOK, gin.H{
		"message": "已触发 SSL 证书后台巡检（仅检测已开启证书监控的业务域名分类）",
	})
}

// UpdateCertSchedule updates the SSL certificate monitoring cron schedule
func (h *Handler) UpdateCertSchedule(c *gin.Context) {
	var req struct {
		Expression string `json:"expression" binding:"required"`
		Enabled    bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	if err := cron.UpdateCertSchedule(req.Expression, req.Enabled); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "无效的 Cron 表达式: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "域名证书监控定时规则已更新生效！",
		"data":    cron.GetCronStatus(),
	})
}

// WebSocketKeepAlive handles /api/ws for frontend ping/pong keep-alive
func (h *Handler) WebSocketKeepAlive(c *gin.Context) {
	websocket.Handler(func(ws *websocket.Conn) {
		defer ws.Close()
		var msg string
		for {
			if err := websocket.Message.Receive(ws, &msg); err != nil {
				break
			}
			if msg == "ping" {
				if err := websocket.Message.Send(ws, "pong"); err != nil {
					break
				}
			}
		}
	}).ServeHTTP(c.Writer, c.Request)
}

func (h *Handler) DeleteDomainCategory(c *gin.Context) {
	id := c.Param("id")
	var cat models.DomainCategory
	if err := database.DB.First(&cat, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "域名分类不存在"})
		return
	}

	database.DB.Model(&models.Domain{}).Where("domain_category = ?", cat.Name).Update("domain_category", "未分类")
	database.DB.Unscoped().Delete(&cat)
	c.JSON(http.StatusOK, gin.H{"message": "域名分类已删除，关联域名已重置为「未分类」"})
}

