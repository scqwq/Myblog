package server

import (
	"context"
	"crypto/subtle"

	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func RequireWriteKey(key string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		switch info.FullMethod {
		case commentpb.Interaction_CreateComment_FullMethodName, commentpb.Interaction_EditComment_FullMethodName:
			if key == "" {
				return nil, status.Error(codes.Unavailable, "评论写入尚未配置。")
			}
			values := metadata.ValueFromIncomingContext(ctx, "myblog-comment-key")
			if len(values) != 1 || subtle.ConstantTimeCompare([]byte(values[0]), []byte(key)) != 1 {
				return nil, status.Error(codes.PermissionDenied, "评论写入需要可信的 API 服务。")
			}
		}
		return handler(ctx, req)
	}
}
