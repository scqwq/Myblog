package logic

import (
	"context"
	"errors"
	"strings"

	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type EditCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewEditCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EditCommentLogic {
	return &EditCommentLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *EditCommentLogic) EditComment(in *commentpb.EditCommentRequest) (*commentpb.Comment, error) {
	if err := validateSlug(in.GetSlug()); err != nil {
		return nil, err
	}
	if in.GetId() <= 0 || in.GetUserId() <= 0 || !validText(in.GetBody(), model.MaxBodyLength) {
		return nil, status.Error(codes.InvalidArgument, "评论正文须为 1 至 2000 字。")
	}
	comment, err := l.svcCtx.Comments.Edit(l.ctx, in.GetSlug(), in.GetId(), in.GetUserId(), strings.TrimSpace(in.GetBody()))
	switch {
	case errors.Is(err, model.ErrCommentNotFound):
		return nil, status.Error(codes.NotFound, "这条评论不存在或无法编辑。")
	case err != nil:
		l.Errorf("edit comment: %v", err)
		return nil, status.Error(codes.Internal, "无法保存评论。")
	default:
		return toProto(comment), nil
	}
}
