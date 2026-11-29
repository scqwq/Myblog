// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateCommentLogic) CreateComment(req *types.CreateCommentRequest) (*types.Comment, error) {
	comment, err := l.svcCtx.Comments.CreateComment(l.ctx, &commentpb.CreateCommentRequest{
		Slug:   req.Slug,
		Author: req.Author,
		Body:   req.Body,
	})
	if err != nil {
		return nil, err
	}
	result := toComment(comment)
	return &result, nil
}
