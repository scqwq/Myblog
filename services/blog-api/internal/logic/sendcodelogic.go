package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

type SendCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *SendCodeLogic) SendCode(req *types.SendCodeRequest) error {
	return l.svcCtx.Accounts.SendCode(l.ctx, req.Email)
}
