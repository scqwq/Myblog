package svc

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/account"
	"github.com/scqwq/myblog/services/blog-api/internal/avatar"
	"github.com/scqwq/myblog/services/interaction-rpc/interaction"
	"google.golang.org/grpc/metadata"
)

type ServiceContext struct {
	Comments        interaction.Interaction
	Accounts        *account.Service
	Avatars         avatar.Store
	SecureCookie    bool
	CommentWriteKey string
}

func (s *ServiceContext) CommentWriteContext(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "myblog-comment-key", s.CommentWriteKey)
}
