package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (*types.Profile, string, error) {
	user, token, err := l.svcCtx.Accounts.Login(l.ctx, req.Email, req.Password)
	if err != nil {
		return nil, "", err
	}
	return profileOf(user), token, nil
}
