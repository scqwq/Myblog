package repository

import (
	"context"

	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PostgresComments struct {
	db *gorm.DB
}

var _ model.CommentRepository = (*PostgresComments)(nil)

func NewPostgresComments(db *gorm.DB) *PostgresComments {
	return &PostgresComments{db: db}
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

func (r *PostgresComments) Edit(ctx context.Context, slug string, id, userID int64, body string) (*model.Comment, error) {
	var comment model.Comment
	result := r.db.WithContext(ctx).Model(&comment).
		Clauses(clause.Returning{}).
		Where("post_slug = ? AND id = ? AND user_id = ?", slug, id, userID).
		Updates(map[string]any{"body": body, "edited_at": gorm.Expr("GREATEST(clock_timestamp(), created_at)")})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, model.ErrCommentNotFound
	}
	return &comment, nil
}
