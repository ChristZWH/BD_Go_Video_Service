package database

import (
	"fmt"
	"time"

	"go-video-server/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Note: tables already exist (created from tmp.txt SQL).
	// AutoMigrate is disabled to avoid foreign key type mismatch errors
	// between Gorm's default bigint and the existing int columns.

	// Seed data if tables are empty
	if err := SeedIfEmpty(db); err != nil {
		return nil, fmt.Errorf("failed to seed: %w", err)
	}

	return db, nil
}
