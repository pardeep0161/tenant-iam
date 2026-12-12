package database

import (
	"fmt"
	"time"

	"github.com/pardeep0161/tenant-iam/internal/config"
	"github.com/pardeep0161/tenant-iam/migrations"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect initializes a pooled GORM PostgreSQL connection and runs pending embedded migrations.
func Connect(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn), // Log slow queries and errors without noisy SQL dumps
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open postgres: %w", err)
	}

	// Access the underlying database/sql pool to configure connection limits.
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)  // Caps concurrent connections to prevent DB exhaustion
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)  // Keeps warm connections ready for low-latency queries
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // Recycles connections periodically to avoid stale sockets

	// Fail fast on startup if PostgreSQL is unreachable.
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	// Automatically apply any unapplied SQL migrations embedded in the binary.
	if err := migrations.Run(sqlDB); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return db, nil
}
