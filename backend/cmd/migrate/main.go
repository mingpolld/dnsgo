package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"godns-backend/models"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var migrationTables = []string{
	"users",
	"system_configs",
	"business_categories",
	"domain_categories",
	"provider_accounts",
	"alert_channels",
	"domains",
	"alert_logs",
	"check_logs",
}

func main() {
	mysqlDSN := flag.String("mysql", os.Getenv("MYSQL_DSN"), "Source MySQL DSN")
	sqlitePath := flag.String("sqlite", os.Getenv("SQLITE_PATH"), "Target SQLite file path")
	flag.Parse()

	if strings.TrimSpace(*mysqlDSN) == "" || strings.TrimSpace(*sqlitePath) == "" {
		log.Fatalf("Usage: migrate -mysql <dsn> -sqlite <path>")
	}

	// Ensure target directory exists and start from a clean file
	if err := os.MkdirAll(filepath.Dir(*sqlitePath), 0755); err != nil {
		log.Fatalf("Failed to create target directory: %v", err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(*sqlitePath + suffix)
	}

	log.Println("[Migrate] Connecting to source MySQL...")
	srcGorm, err := gorm.Open(mysql.Open(*mysqlDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	srcSQL, err := srcGorm.DB()
	if err != nil {
		log.Fatalf("Failed to get MySQL sql.DB: %v", err)
	}
	defer srcSQL.Close()

	log.Printf("[Migrate] Creating target SQLite database at %s...", *sqlitePath)
	dstGorm, err := gorm.Open(sqlite.Open(*sqlitePath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("Failed to open SQLite: %v", err)
	}
	dstSQL, err := dstGorm.DB()
	if err != nil {
		log.Fatalf("Failed to get SQLite sql.DB: %v", err)
	}
	defer dstSQL.Close()
	dstSQL.SetMaxOpenConns(1)

	dstGorm.Exec("PRAGMA journal_mode=WAL;")
	dstGorm.Exec("PRAGMA synchronous=NORMAL;")
	dstGorm.Exec("PRAGMA busy_timeout=10000;")

	// Create exact GORM schema in SQLite
	if err := dstGorm.AutoMigrate(
		&models.Domain{},
		&models.ProviderAccount{},
		&models.AlertChannel{},
		&models.AlertLog{},
		&models.CheckLog{},
		&models.User{},
		&models.SystemConfig{},
		&models.BusinessCategory{},
		&models.DomainCategory{},
	); err != nil {
		log.Fatalf("AutoMigrate on target SQLite failed: %v", err)
	}

	startAll := time.Now()
	for _, table := range migrationTables {
		if err := migrateTable(srcSQL, dstSQL, table); err != nil {
			log.Fatalf("Migration failed on table %s: %v", table, err)
		}
	}

	// Ensure default values for newly introduced columns
	if _, err := dstSQL.Exec("UPDATE `users` SET `auth_source` = 'local' WHERE `auth_source` = '' OR `auth_source` IS NULL"); err != nil {
		log.Fatalf("Failed to backfill users.auth_source: %v", err)
	}
	if _, err := dstSQL.Exec("UPDATE `domains` SET `domain_category` = '未分类' WHERE `domain_category` = '' OR `domain_category` IS NULL"); err != nil {
		log.Fatalf("Failed to backfill domains.domain_category: %v", err)
	}

	// Verify integrity and GORM deserialization
	var integrity string
	if err := dstSQL.QueryRow("PRAGMA integrity_check;").Scan(&integrity); err != nil || integrity != "ok" {
		log.Fatalf("SQLite integrity_check failed: %q (err=%v)", integrity, err)
	}

	verifyWithGORM(dstGorm)

	// Flush WAL into main .db file cleanly
	if _, err := dstSQL.Exec("PRAGMA wal_checkpoint(TRUNCATE);"); err != nil {
		log.Fatalf("WAL checkpoint failed: %v", err)
	}

	log.Printf("[Migrate] All tables migrated and verified successfully in %v!", time.Since(startAll).Round(time.Millisecond))
}

func migrateTable(srcSQL, dstSQL *sql.DB, table string) error {
	dstCols, err := getSQLiteColumns(dstSQL, table)
	if err != nil {
		return fmt.Errorf("read target columns: %w", err)
	}
	srcCols, err := getMySQLColumns(srcSQL, table)
	if err != nil {
		return fmt.Errorf("read source columns: %w", err)
	}

	dstSet := make(map[string]bool, len(dstCols))
	for _, c := range dstCols {
		dstSet[c] = true
	}

	var commonCols []string
	for _, c := range srcCols {
		if dstSet[c] {
			commonCols = append(commonCols, c)
		}
	}
	if len(commonCols) == 0 {
		return fmt.Errorf("no common columns found for table %s", table)
	}

	quotedCols := make([]string, len(commonCols))
	placeholders := make([]string, len(commonCols))
	for i, c := range commonCols {
		quotedCols[i] = "`" + c + "`"
		placeholders[i] = "?"
	}

	selectQuery := fmt.Sprintf("SELECT %s FROM `%s`", strings.Join(quotedCols, ", "), table)
	// For users table, skip soft-deleted rows if legacy MySQL table had deleted_at
	if table == "users" && containsString(srcCols, "deleted_at") && !dstSet["deleted_at"] {
		selectQuery += " WHERE `deleted_at` IS NULL"
	}

	rows, err := srcSQL.Query(selectQuery)
	if err != nil {
		return fmt.Errorf("query source: %w", err)
	}
	defer rows.Close()

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return fmt.Errorf("column types: %w", err)
	}

	insertQuery := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)",
		table, strings.Join(quotedCols, ", "), strings.Join(placeholders, ", "))

	tx, err := dstSQL.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	stmt, err := tx.Prepare(insertQuery)
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	rawVals := make([]any, len(commonCols))
	scanPtrs := make([]any, len(commonCols))
	for i := range rawVals {
		scanPtrs[i] = &rawVals[i]
	}

	var migrated int64
	for rows.Next() {
		for i := range rawVals {
			rawVals[i] = nil
		}
		if err := rows.Scan(scanPtrs...); err != nil {
			return fmt.Errorf("scan row %d: %w", migrated+1, err)
		}

		bindVals := make([]any, len(commonCols))
		for i, v := range rawVals {
			bindVals[i] = normalizeValue(v, colTypes[i].DatabaseTypeName())
		}

		if _, err := stmt.Exec(bindVals...); err != nil {
			return fmt.Errorf("insert row %d: %w", migrated+1, err)
		}
		migrated++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate rows: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	tx = nil

	// Exact count verification
	var srcCount, dstCount int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM `%s`", table)
	if table == "users" && containsString(srcCols, "deleted_at") && !dstSet["deleted_at"] {
		countQuery += " WHERE `deleted_at` IS NULL"
	}
	if err := srcSQL.QueryRow(countQuery).Scan(&srcCount); err != nil {
		return fmt.Errorf("count source: %w", err)
	}
	if err := dstSQL.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM `%s`", table)).Scan(&dstCount); err != nil {
		return fmt.Errorf("count target: %w", err)
	}
	if srcCount != dstCount || migrated != dstCount {
		return fmt.Errorf("count mismatch on %s: source=%d migrated=%d target=%d", table, srcCount, migrated, dstCount)
	}

	log.Printf("[Migrate] %-20s : %d rows verified OK", table, dstCount)
	return nil
}

func normalizeValue(v any, dbTypeName string) any {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case []byte:
		upper := strings.ToUpper(dbTypeName)
		if strings.Contains(upper, "INT") {
			if n, err := strconv.ParseInt(string(val), 10, 64); err == nil {
				return n
			}
		}
		return string(val)
	case uint64:
		return int64(val)
	default:
		return val
	}
}

func getSQLiteColumns(db *sql.DB, table string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(`%s`)", table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func getMySQLColumns(db *sql.DB, table string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf("SHOW COLUMNS FROM `%s`", table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []string
	for rows.Next() {
		var field, ctype, nullStr, keyStr string
		var dflt, extra sql.NullString
		if err := rows.Scan(&field, &ctype, &nullStr, &keyStr, &dflt, &extra); err != nil {
			return nil, err
		}
		cols = append(cols, field)
	}
	return cols, rows.Err()
}

func containsString(items []string, target string) bool {
	for _, it := range items {
		if it == target {
			return true
		}
	}
	return false
}

func verifyWithGORM(db *gorm.DB) {
	var domainCount, providerCount, userCount, cfgCount, logCount int64
	db.Model(&models.Domain{}).Count(&domainCount)
	db.Model(&models.ProviderAccount{}).Count(&providerCount)
	db.Model(&models.User{}).Count(&userCount)
	db.Model(&models.SystemConfig{}).Count(&cfgCount)
	db.Model(&models.CheckLog{}).Count(&logCount)

	var sampleDomain models.Domain
	if err := db.Order("id ASC").First(&sampleDomain).Error; err != nil && domainCount > 0 {
		log.Fatalf("GORM sample Domain read failed: %v", err)
	}
	var users []models.User
	if err := db.Find(&users).Error; err != nil {
		log.Fatalf("GORM User read failed: %v", err)
	}
	var configs []models.SystemConfig
	if err := db.Find(&configs).Error; err != nil {
		log.Fatalf("GORM SystemConfig read failed: %v", err)
	}

	log.Printf("[Verify] GORM readback OK: active domains=%d (sample=%q exp=%v), providers=%d, users=%d, system_configs=%d, check_logs=%d",
		domainCount, sampleDomain.DomainName, sampleDomain.ExpirationDate, providerCount, userCount, cfgCount, logCount)
}
