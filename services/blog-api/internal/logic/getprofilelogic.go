package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

type GetProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *GetProfileLogic) GetProfile(token string) (*types.Profile, error) {
	user, err := l.svcCtx.Accounts.User(l.ctx, token)
	if err != nil {
		return nil, err
	}
	return profileOf(user), nil
}
