package logic

import (
	"context"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

type UpdateProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateProfileLogic) UpdateProfile(userID int64, req *types.UpdateProfileRequest) (*types.Profile, error) {
	user, err := l.svcCtx.Accounts.UpdateProfile(l.ctx, userID, req.Nickname, req.Bio)
	if err != nil {
		return nil, err
	}
	return profileOf(user), nil
}
