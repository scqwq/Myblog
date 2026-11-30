package logic

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateCommentLogic) CreateComment(in *commentpb.CreateCommentRequest) (*commentpb.Comment, error) {
	if err := validateSlug(in.GetSlug()); err != nil {
		return nil, err
	}
	author, body := in.GetAuthor(), in.GetBody()
	if in.GetUserId() <= 0 || !validText(author, model.MaxAuthorLength) || !validText(body, model.MaxBodyLength) {
		return nil, status.Error(codes.InvalidArgument, "评论正文须为 1 至 2000 字。请确认登录账号已设置有效昵称。")
	}
	userID := in.GetUserId()
	comment := &model.Comment{
		PostSlug: in.GetSlug(),
		UserID:   &userID,
		Author:   strings.TrimSpace(author),
		Body:     strings.TrimSpace(body),
	}
	if err := l.svcCtx.Comments.Create(l.ctx, comment); err != nil {
		l.Errorf("create comment: %v", err)
		return nil, status.Error(codes.Internal, "Could not save comment.")
	}
	return toProto(comment), nil
}

func validText(text string, maxLength int) bool {
	return utf8.ValidString(text) && utf8.RuneCountInString(text) <= maxLength &&
		!strings.ContainsRune(text, 0) && strings.TrimSpace(text) != ""
}
