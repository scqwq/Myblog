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
	if !validText(author, model.MaxAuthorLength) || !validText(body, model.MaxBodyLength) {
		return nil, status.Error(codes.InvalidArgument, "Provide a nonblank author (at most 80 characters) and body (at most 2000 characters), without NUL characters.")
	}
	comment := &model.Comment{
		PostSlug: in.GetSlug(),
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
