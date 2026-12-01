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

type GetOwnerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetOwnerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOwnerLogic {
	return &GetOwnerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetOwnerLogic) GetOwner() (*types.OwnerProfile, error) {
	owner, err := l.svcCtx.Accounts.Owner(l.ctx)
	if err != nil || owner == nil {
		return &types.OwnerProfile{}, err
	}
	return &types.OwnerProfile{Nickname: owner.Nickname, Bio: owner.Bio, AvatarURL: avatar.URL(owner.AvatarKey)}, nil
}
