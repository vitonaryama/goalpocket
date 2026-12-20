package database

import (
	"database/sql"
	"fmt"
	"log"
	"regexp"
	"time"

	"goalpocket-backend/config"
	"goalpocket-backend/models"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

var validDBName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// ensureDatabaseExists membuat database jika belum ada di MySQL/XAMPP.
func ensureDatabaseExists(cfg *config.Config) error {
	if !validDBName.MatchString(cfg.DBName) {
		return fmt.Errorf("nama database tidak valid: %q", cfg.DBName)
	}

	rootDSN := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/?charset=%s&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBCharset,
	)

	sqlDB, err := sql.Open("mysql", rootDSN)
	if err != nil {
		return fmt.Errorf("gagal membuka koneksi awal MySQL: %w", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("ping MySQL gagal (pastikan MySQL di XAMPP aktif): %w", err)
	}

	query := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		cfg.DBName,
	)
	if _, err := sqlDB.Exec(query); err != nil {
		return fmt.Errorf("gagal membuat database %s: %w", cfg.DBName, err)
	}

	log.Printf("Database '%s' siap digunakan.", cfg.DBName)
	return nil
}

// Connect membuka koneksi ke database MySQL menggunakan GORM.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	if err := ensureDatabaseExists(cfg); err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBCharset,
	)

	logLevel := logger.Info
	if cfg.AppEnv == "production" {
		logLevel = logger.Error
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("gagal terhubung ke MySQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gagal mendapatkan instance sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping MySQL gagal: %w", err)
	}

	DB = db
	log.Printf("Koneksi database MySQL '%s' berhasil.", cfg.DBName)
	return db, nil
}

// Migrate menjalankan migrasi terkontrol GORM AutoMigrate untuk seluruh tabel GoalPocket.
func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("koneksi database belum tersedia")
	}

	err := db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci").
		AutoMigrate(
			&models.User{},
			&models.SavingsGoal{},
			&models.SavingsTransaction{},
			&models.FinancialRecord{},
			&models.SavingsReminder{},
		)
	if err != nil {
		return fmt.Errorf("gagal menjalankan AutoMigrate: %w", err)
	}

	log.Println("Migrasi tabel GoalPocket berhasil (users, savings_goals, savings_transactions, financial_records, savings_reminders).")
	return nil
}

// CheckStatus memeriksa apakah koneksi database aktif.
func CheckStatus() string {
	if DB == nil {
		return "disconnected"
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return "disconnected"
	}
	if err := sqlDB.Ping(); err != nil {
		return "disconnected"
	}
	return "connected"
}
