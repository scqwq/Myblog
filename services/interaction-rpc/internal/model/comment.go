package model

import (
	"context"
	"time"
)

const (
	MaxSlugLength      = 120
	MaxAuthorLength    = 80
	MaxBodyLength      = 2000
	RecentCommentLimit = 50
)

type Comment struct {
	ID        int64     `gorm:"primaryKey;index:comments_slug_id,priority:2,sort:desc"`
	PostSlug  string    `gorm:"type:varchar(120);not null;index:comments_slug_id,priority:1"`
	Author    string    `gorm:"type:varchar(80);not null"`
	Body      string    `gorm:"type:varchar(2000);not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null"`
}

type CommentRepository interface {
	ListByPost(ctx context.Context, slug string) ([]Comment, error)
	Create(ctx context.Context, comment *Comment) error
}
