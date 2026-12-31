package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"godns-backend/config"
	"godns-backend/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB       *gorm.DB
	dbDriver string
)

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	dbDriver = cfg.DBDriver

	switch cfg.DBDriver {
	case "mysql":
		dialector = mysql.Open(cfg.DBSource)
	case "postgres":
		dialector = postgres.Open(cfg.DBSource)
	case "sqlite":
		fallthrough
	default:
		if cfg.DBSource != ":memory:" && !strings.HasPrefix(cfg.DBSource, "file::memory:") {
			dbDir := filepath.Dir(cfg.DBSource)
			if dbDir != "" && dbDir != "." {
				if err := os.MkdirAll(dbDir, 0755); err != nil {
					return nil, fmt.Errorf("failed to create sqlite directory %s: %v", dbDir, err)
				}
			}
		}
		dialector = sqlite.Open(cfg.DBSource)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database (%s): %v", cfg.DBDriver, err)
	}

	if cfg.DBDriver != "mysql" && cfg.DBDriver != "postgres" {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.SetMaxOpenConns(1)
		}
		db.Exec("PRAGMA journal_mode=WAL;")
		db.Exec("PRAGMA busy_timeout=10000;")
		db.Exec("PRAGMA synchronous=NORMAL;")
	}

	// Auto Migration
	err = db.AutoMigrate(
		&models.Domain{},
		&models.ProviderAccount{},
		&models.AlertChannel{},
		&models.AlertLog{},
		&models.CheckLog{},
		&models.User{},
		&models.SystemConfig{},
		&models.BusinessCategory{},
		&models.DomainCategory{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to auto migrate database: %v", err)
	}

	// Ensure existing domains without domain_category default to '未分类'
	db.Model(&models.Domain{}).Where("domain_category = '' OR domain_category IS NULL").Update("domain_category", "未分类")
	// Ensure existing users without auth_source default to 'local'
	db.Model(&models.User{}).Where("auth_source = '' OR auth_source IS NULL").Update("auth_source", "local")

	DB = db
	log.Println("Database connection established successfully with driver:", cfg.DBDriver)

	initSeedData(db)

	return db, nil
}

// PingDB verifies that the underlying SQL database connection is reachable (used by K8s /readyz probe).
func PingDB() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// CloseDB flushes SQLite WAL (if applicable) and cleanly closes the database connection on shutdown.
func CloseDB() {
	if DB == nil {
		return
	}
	if dbDriver != "mysql" && dbDriver != "postgres" {
		if err := DB.Exec("PRAGMA wal_checkpoint(TRUNCATE);").Error; err != nil {
			log.Printf("[DB] SQLite WAL checkpoint warning: %v", err)
		} else {
			log.Println("[DB] SQLite WAL checkpoint flushed cleanly.")
		}
	}
	if sqlDB, err := DB.DB(); err == nil {
		if err := sqlDB.Close(); err != nil {
			log.Printf("[DB] Close warning: %v", err)
		}
	}
}

func initSeedData(db *gorm.DB) {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count == 0 {
		hashedPass, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := models.User{
			Username:   "admin",
			Password:   string(hashedPass),
			Role:       "admin",
			Email:      "admin@example.com",
			AuthSource: "local",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		db.Create(&admin)
		log.Println("Seeded default admin user (username: admin, password: admin123)")
	}
}
