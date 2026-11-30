package repository

import (
	"context"
	"sync"
	"time"

	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
)

// MemoryComments holds comments for the lifetime of the local RPC process.
type MemoryComments struct {
	mu     sync.RWMutex
	nextID int64
	byPost map[string][]model.Comment
}

var _ model.CommentRepository = (*MemoryComments)(nil)

func NewMemoryComments() *MemoryComments {
	return &MemoryComments{byPost: make(map[string][]model.Comment)}
}

func (r *MemoryComments) Create(ctx context.Context, comment *model.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}

	r.nextID++
	comment.ID = r.nextID
	comment.CreatedAt = time.Now().UTC()
	r.byPost[comment.PostSlug] = append(r.byPost[comment.PostSlug], *comment)
	return nil
}

func (r *MemoryComments) Edit(ctx context.Context, slug string, id, userID int64, body string) (*model.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	comments := r.byPost[slug]
	for i := range comments {
		comment := &comments[i]
		if comment.ID == id && comment.UserID != nil && *comment.UserID == userID {
			now := time.Now().UTC()
			comment.Body, comment.EditedAt = body, &now
			result := *comment
			return &result, nil
		}
	}
	return nil, model.ErrCommentNotFound
}

func (r *MemoryComments) ListByPost(ctx context.Context, slug string) ([]model.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	stored := r.byPost[slug]
	latest := make([]model.Comment, min(len(stored), model.RecentCommentLimit))
	for i := range latest {
		latest[i] = stored[len(stored)-1-i]
	}
	return latest, nil
}
