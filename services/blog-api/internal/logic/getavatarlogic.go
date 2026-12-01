package logic

import (
	"os"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
)

type GetAvatarLogic struct {
	svcCtx *svc.ServiceContext
}

func NewGetAvatarLogic(svcCtx *svc.ServiceContext) *GetAvatarLogic {
	return &GetAvatarLogic{svcCtx: svcCtx}
}

func (l *GetAvatarLogic) GetAvatar(key string) (*os.File, error) {
	return l.svcCtx.Avatars.Open(key)
}
