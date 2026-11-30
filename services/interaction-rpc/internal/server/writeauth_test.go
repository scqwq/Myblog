package server

import (
	"context"
	"testing"

	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/repository"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/svc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthenticatedCommentOwner(t *testing.T) {
	ctx := t.Context()
	server := NewInteractionServer(svc.NewServiceContext(repository.NewMemoryComments()))
	checkKey := RequireWriteKey("test-key")
	create := &commentpb.CreateCommentRequest{Slug: "start-here", UserId: 123, Author: "Reader", Body: "Original"}
	info := &grpc.UnaryServerInfo{FullMethod: commentpb.Interaction_CreateComment_FullMethodName}
	handle := func(ctx context.Context, req any) (any, error) {
		return server.CreateComment(ctx, req.(*commentpb.CreateCommentRequest))
	}
	if _, err := checkKey(ctx, create, info, handle); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("write without API identity: %v", err)
	}
	trusted := metadata.NewIncomingContext(ctx, metadata.Pairs("myblog-comment-key", "test-key"))
	result, err := checkKey(trusted, create, info, handle)
	if err != nil {
		t.Fatal(err)
	}
	comment := result.(*commentpb.Comment)
	badEdit := &commentpb.EditCommentRequest{Slug: comment.Slug, Id: comment.Id, UserId: 456, Body: "Changed"}
	if _, err := server.EditComment(ctx, badEdit); status.Code(err) != codes.NotFound {
		t.Fatalf("edit by a different author: %v", err)
	}
	badEdit.UserId, badEdit.Slug = comment.UserId, "different-post"
	if _, err := server.EditComment(ctx, badEdit); status.Code(err) != codes.NotFound {
		t.Fatalf("edit against a different article: %v", err)
	}
	badEdit.Slug = comment.Slug
	updated, err := server.EditComment(ctx, badEdit)
	if err != nil || updated.GetBody() != "Changed" || updated.GetEditedAt() == "" || updated.GetAuthor() != comment.Author {
		t.Fatalf("edit by original author failed: %v", err)
	}
}
