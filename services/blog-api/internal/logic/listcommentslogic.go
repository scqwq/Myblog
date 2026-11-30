// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"strconv"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCommentsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCommentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCommentsLogic {
	return &ListCommentsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCommentsLogic) ListComments(req *types.ListCommentsRequest, viewerID int64) (*types.ListCommentsResponse, error) {
	result, err := l.svcCtx.Comments.ListComments(l.ctx, &commentpb.ListCommentsRequest{Slug: req.Slug})
	if err != nil {
		return nil, err
	}
	comments := make([]types.Comment, 0, len(result.GetComments()))
	for _, comment := range result.GetComments() {
		comments = append(comments, toComment(comment, viewerID))
	}
	return &types.ListCommentsResponse{Comments: comments}, nil
}

func toComment(comment *commentpb.Comment, viewerID int64) types.Comment {
	return types.Comment{
		ID:        strconv.FormatInt(comment.GetId(), 10),
		Slug:      comment.GetSlug(),
		Author:    comment.GetAuthor(),
		Body:      comment.GetBody(),
		CreatedAt: comment.GetCreatedAt(),
		EditedAt:  comment.GetEditedAt(),
		CanEdit:   viewerID > 0 && comment.GetUserId() == viewerID,
	}
}
