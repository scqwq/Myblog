package logic

import (
	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

func profileOf(user *model.User) *types.Profile {
	return &types.Profile{Nickname: user.Nickname, Bio: user.Bio}
}
