// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateAppearanceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateAppearanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAppearanceLogic {
	return &UpdateAppearanceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateAppearanceLogic) UpdateAppearance(userID int64, req *types.UpdateAppearanceRequest) (*types.Appearance, error) {
	preference, err := l.svcCtx.Accounts.UpdateAppearance(l.ctx, userID, req.ColorMode, req.Font, req.ReadingTheme)
	return appearanceOf(preference), err
}
