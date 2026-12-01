// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/avatar"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadAvatarLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadAvatarLogic {
	return &UploadAvatarLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UploadAvatarLogic) UploadAvatar(userID int64, data []byte) (*types.AvatarResponse, error) {
	key, err := l.svcCtx.Avatars.Save(data)
	if err != nil {
		return nil, err
	}
	previous, err := l.svcCtx.Accounts.ReplaceAvatar(l.ctx, userID, key)
	if err != nil {
		l.svcCtx.Avatars.Remove(key)
		return nil, err
	}
	l.svcCtx.Avatars.Remove(previous)
	return &types.AvatarResponse{AvatarURL: avatar.URL(key)}, nil
}
