package database

import (
	"fmt"
	"os"
	"time"

	"github.com/sakran2/krapao/internal/logger"
	"github.com/sakran2/krapao/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	// ใช้ DATABASE_URL หรือ fallback ไปใช้ค่าแยก
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PORT"),
		)
	}

	// ตั้งค่า GORM logger
	gormLogLevel := gormlogger.Warn
	if os.Getenv("APP_ENV") == "development" {
		gormLogLevel = gormlogger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// ตั้งค่า connection pool เพื่อลด latency
	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to get database instance")
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	logger.Info().Msg("Database connected successfully")

	// Auto Migration: สร้าง/อัปเดตตารางตาม Struct ใน models
	err = db.AutoMigrate(&models.Transaction{})
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to migrate database")
	}

	logger.Info().Msg("Database migration completed")

	DB = db
}
