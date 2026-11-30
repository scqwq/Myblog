package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
)

type CreateCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateCommentLogic) CreateComment(req *types.CreateCommentRequest, user *model.User) (*types.Comment, error) {
	comment, err := l.svcCtx.Comments.CreateComment(l.svcCtx.CommentWriteContext(l.ctx), &commentpb.CreateCommentRequest{
		Slug: req.Slug, Author: user.Nickname, Body: req.Body, UserId: user.ID,
	})
	if err != nil {
		return nil, err
	}
	result := toComment(comment, user.ID)
	return &result, nil
}
