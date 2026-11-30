package logic

import (
	"context"
	"strconv"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type EditCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEditCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EditCommentLogic {
	return &EditCommentLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *EditCommentLogic) EditComment(req *types.EditCommentRequest, userID int64) (*types.Comment, error) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id < 1 {
		return nil, status.Error(codes.InvalidArgument, "评论编号无效。")
	}
	comment, err := l.svcCtx.Comments.EditComment(l.svcCtx.CommentWriteContext(l.ctx), &commentpb.EditCommentRequest{
		Slug: req.Slug, Id: id, Body: req.Body, UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	result := toComment(comment, userID)
	return &result, nil
}
