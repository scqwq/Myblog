package model

import (
	"context"
	"errors"
	"time"
)

const (
	MaxSlugLength      = 120
	MaxAuthorLength    = 80
	MaxBodyLength      = 2000
	RecentCommentLimit = 50
)

type Comment struct {
	ID        int64
	PostSlug  string
	UserID    *int64 // Legacy anonymous comments have no account owner.
	Author    string // Display name at the time of posting.
	Body      string
	CreatedAt time.Time
	EditedAt  *time.Time
}

var ErrCommentNotFound = errors.New("comment not found for this article and owner")

type CommentRepository interface {
	ListByPost(ctx context.Context, slug string) ([]Comment, error)
	Create(ctx context.Context, comment *Comment) error
	Edit(ctx context.Context, slug string, id, userID int64, body string) (*Comment, error)
}
