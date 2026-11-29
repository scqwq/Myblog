package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type PostgresComments struct {
	db *gorm.DB
}

var _ model.CommentRepository = (*PostgresComments)(nil)

func OpenPostgres(ctx context.Context, dsn string) (*PostgresComments, func() error, error) {
	if dsn == "" && os.Getenv("PGDATABASE") == "" {
		return nil, nil, errors.New("configure POSTGRES_DSN or PostgreSQL PG* environment variables")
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
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(1045013911)").Error; err != nil {
			return err
		}
		return tx.AutoMigrate(&model.Comment{})
	}); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("migrate comments table: %w", err)
	}
	return &PostgresComments{db: db}, pool.Close, nil
}

func (r *PostgresComments) ListByPost(ctx context.Context, slug string) ([]model.Comment, error) {
	var comments []model.Comment
	err := r.db.WithContext(ctx).
		Where("post_slug = ?", slug).
		Order("id DESC").
		Limit(model.RecentCommentLimit).
		Find(&comments).Error
	return comments, err
}

func (r *PostgresComments) Create(ctx context.Context, comment *model.Comment) error {
	return r.db.WithContext(ctx).Create(comment).Error
}
