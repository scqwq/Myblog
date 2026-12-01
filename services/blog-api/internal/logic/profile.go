package logic

import (
	"github.com/scqwq/myblog/services/blog-api/internal/avatar"
	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

func profileOf(user *model.User) *types.Profile {
	return &types.Profile{
		Nickname: user.Nickname, Bio: user.Bio, AvatarURL: avatar.URL(user.AvatarKey), IsAdmin: user.IsAdmin,
	}
}

func appearanceOf(preference *model.AppearancePreference) *types.Appearance {
	if preference == nil {
		return nil
	}
	return &types.Appearance{ColorMode: preference.ColorMode, Font: preference.Font, ReadingTheme: preference.ReadingTheme}
}
