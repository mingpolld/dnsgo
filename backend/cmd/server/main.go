package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"godns-backend/config"
	"godns-backend/database"
	"godns-backend/handlers"
	"godns-backend/middlewares"
	"godns-backend/services/cron"
	"godns-backend/webui"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting GoDNS Domain Expiration Reminder Server...")

	// 1. Load Configurations
	cfg := config.LoadConfig()
	if cfg.SSO.Enabled {
		if err := cfg.SSO.Validate(); err != nil {
			log.Printf("[WARN] SSO is enabled but misconfigured (SSO will remain inactive until fixed): %v", err)
		} else {
			log.Printf("[INFO] SSO enabled (provider: %s, disable_local_login: %v, auto_redirect: %v)",
				cfg.SSO.ProviderName, cfg.SSO.DisableLocalLogin, cfg.SSO.AutoRedirect)
		}
	}

	// 2. Initialize Database Connection & Auto Migration
	_, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// 3. Initialize Cron Scheduler for domain checks & alerts
	cron.InitScheduler(cfg.CronSchedule)

	// 4. Setup Gin Web Server
	r := gin.Default()

	// Enable CORS for frontend Vite development server (port 5173 / 3000 / etc.)
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(corsConfig))

	h := handlers.NewHandler(cfg)

	// API Routes
	api := r.Group("/api")
	{
		// Public Auth
		api.POST("/auth/login", h.Login)
		api.GET("/auth/sso/config", h.GetSSOConfig)
		api.GET("/auth/sso/login", h.SSOLogin)
		api.GET("/auth/sso/callback", h.SSOCallback)
		api.POST("/auth/sso/exchange", h.SSOExchange)
		api.GET("/ws", h.WebSocketKeepAlive)

		// Public Direct WHOIS lookup tool
		api.GET("/whois/query", h.DirectWhoisQuery)

		// Protected or general routes (Support mock/bearer auth)
		auth := api.Group("")
		auth.Use(middlewares.AuthMiddleware(cfg))
		{
			auth.GET("/auth/me", h.GetCurrentUser)
			auth.POST("/auth/change-password", h.ChangePassword)
		}

		// Domain Management Routes
		domains := api.Group("/domains")
		{
			domains.GET("", h.ListDomains)
			domains.POST("", h.AddDomain)
			domains.POST("/batch", h.BatchAddDomains)
			domains.GET("/export-excel", h.ExportDomainsExcel)
			domains.GET("/excel-template", h.DownloadExcelTemplate)
			domains.POST("/import-excel", h.ImportDomainsExcel)
			domains.PUT("/:id", h.UpdateDomain)
			domains.DELETE("/:id", h.DeleteDomain)
			domains.POST("/:id/refresh", h.RefreshSingleDomain)
			domains.POST("/:id/check-cert", h.CheckSingleDomainCert)
			domains.POST("/refresh-all", h.RefreshAllDomains)
		}

		// Dashboard & Business Categories Routes
		api.GET("/dashboard/stats", h.GetDashboardStats)
		api.GET("/groups/stats", h.GetGroupStats)
		api.POST("/categories", h.AddCategory)
		api.PUT("/categories", h.RenameCategory)
		api.DELETE("/categories", h.DeleteCategory)

		// Domain Categories (业务域名分类管理)
		api.GET("/domain-categories", h.ListDomainCategories)
		api.POST("/domain-categories", h.CreateDomainCategory)
		api.PUT("/domain-categories/:id", h.UpdateDomainCategory)
		api.DELETE("/domain-categories/:id", h.DeleteDomainCategory)

		// Alert Notification Channels
		channels := api.Group("/channels")
		{
			channels.GET("", h.ListChannels)
			channels.POST("", h.AddChannel)
			channels.PUT("/:id", h.UpdateChannel)
			channels.DELETE("/:id", h.DeleteChannel)
			channels.POST("/:id/test", h.TestChannel)
		}

		// DNS & CDN Provider Accounts
		providers := api.Group("/providers")
		{
			providers.GET("", h.ListProviders)
			providers.POST("", h.AddProvider)
			providers.PUT("/:id", h.UpdateProvider)
			providers.DELETE("/:id", h.DeleteProvider)
		}

		// Logs
		logs := api.Group("/logs")
		{
			logs.GET("/alerts", h.ListAlertLogs)
			logs.GET("/checks", h.ListCheckLogs)
		}

		// Scheduled Tasks — WHOIS check cron & Alert push cron (fully independent)
		cronRoutes := api.Group("/cron")
		{
			cronRoutes.GET("/status", h.GetCronStatus)
			// WHOIS 检测定时任务
			cronRoutes.POST("/schedule", h.UpdateCronSchedule)
			cronRoutes.POST("/run-now", h.RunCronNow)
			cronRoutes.POST("/cert-schedule", h.UpdateCertSchedule)
			cronRoutes.POST("/run-cert-now", h.RunCertCheckNow)
			// 告警推送定时任务
			cronRoutes.POST("/alert-schedule", h.UpdateAlertSchedule)
			cronRoutes.POST("/run-alert-now", h.RunAlertNow)
			// 数据自动备份定时任务
			cronRoutes.POST("/backup-schedule", h.UpdateBackupSchedule)
			cronRoutes.POST("/run-backup-now", h.RunBackupNow)
		}
	}

	// Health & Readiness Endpoints (Kubernetes Probes)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "godns-app"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		if err := database.PingDB(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready", "database": "ok"})
	})

	// Serve Embedded Frontend Static Assets & SPA Fallback (single binary)
	distFS, err := webui.DistFS()
	if err != nil {
		log.Fatalf("Failed to load embedded frontend assets: %v", err)
	}
	indexHTML, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		log.Fatalf("Failed to read embedded index.html: %v", err)
	}
	fileServer := http.FileServer(http.FS(distFS))

	serveIndex := func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	}
	r.GET("/", serveIndex)
	r.HEAD("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Status(http.StatusOK)
	})
	r.NoRoute(func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
			return
		}

		cleanPath := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
		if cleanPath == "" || cleanPath == "index.html" {
			serveIndex(c)
			return
		}

		if info, err := fs.Stat(distFS, cleanPath); err == nil && !info.IsDir() {
			if strings.HasPrefix(cleanPath, "assets/") {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		if strings.HasPrefix(cleanPath, "assets/") {
			c.Status(http.StatusNotFound)
			return
		}

		// SPA fallback for client-side routes
		serveIndex(c)
	})

	srv := &http.Server{
		Addr:              "0.0.0.0:" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	quitCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("GoDNS Server (with embedded Web UI) listening on 0.0.0.0:%s...", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed to run: %v", err)
		}
	}()

	<-quitCtx.Done()
	log.Println("Received shutdown signal, starting graceful shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server forced to shutdown: %v", err)
	}

	cron.StopScheduler()
	database.CloseDB()
	log.Println("GoDNS Server exited cleanly.")
}
