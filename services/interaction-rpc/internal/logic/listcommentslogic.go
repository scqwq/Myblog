package logic

import (
	"context"
	"regexp"
	"time"

	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListCommentsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCommentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCommentsLogic {
	return &ListCommentsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListCommentsLogic) ListComments(in *commentpb.ListCommentsRequest) (*commentpb.ListCommentsResponse, error) {
	if err := validateSlug(in.GetSlug()); err != nil {
		return nil, err
	}
	comments, err := l.svcCtx.Comments.ListByPost(l.ctx, in.GetSlug())
	if err != nil {
		l.Errorf("list comments: %v", err)
		return nil, status.Error(codes.Internal, "Could not read comments.")
	}
	result := &commentpb.ListCommentsResponse{Comments: make([]*commentpb.Comment, 0, len(comments))}
	for i := range comments {
		result.Comments = append(result.Comments, toProto(&comments[i]))
	}
	return result, nil
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validateSlug(slug string) error {
	if len(slug) > model.MaxSlugLength || !slugPattern.MatchString(slug) {
		return status.Error(codes.InvalidArgument, "文章标识须为 1 至 120 个小写字母、数字或组间连字符。")
	}
	return nil
}

func toProto(comment *model.Comment) *commentpb.Comment {
	result := &commentpb.Comment{
		Id:        comment.ID,
		Slug:      comment.PostSlug,
		Author:    comment.Author,
		Body:      comment.Body,
		CreatedAt: comment.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	if comment.UserID != nil {
		result.UserId = *comment.UserID
	}
	if comment.EditedAt != nil {
		result.EditedAt = comment.EditedAt.UTC().Format(time.RFC3339Nano)
	}
	return result
}
