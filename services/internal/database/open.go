package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func OpenPostgres(ctx context.Context) (*gorm.DB, func() error, error) {
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" && os.Getenv("PGDATABASE") == "" {
		return nil, nil, errors.New("configure POSTGRES_DSN or PostgreSQL PG* environment variables")
	}
	if _, set := os.LookupEnv("PGPASSWORD"); !set {
		if password := os.Getenv("POSTGRES_PASSWORD"); password != "" {
			if err := os.Setenv("PGPASSWORD", password); err != nil {
				return nil, nil, errors.New("could not set PostgreSQL password")
			}
		}
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, errors.New("invalid PostgreSQL connection configuration")
	}
	pool, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("open database connection pool: %w", err)
	}
	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(2)
	pool.SetConnMaxLifetime(30 * time.Minute)

	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	if err := Migrate(ctx, db); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("migrate database: %w", err)
	}
	return db, pool.Close, nil
}
