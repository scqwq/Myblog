package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
)

type LogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *LogoutLogic) Logout(token string) error {
	return l.svcCtx.Accounts.Logout(l.ctx, token)
}
