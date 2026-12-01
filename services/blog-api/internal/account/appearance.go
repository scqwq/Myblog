package account

import (
	"context"
	"errors"
	"slices"

	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrAppearance = errors.New("请选择有效的外观设置。")

func (s *Service) Appearance(ctx context.Context, userID int64) (*model.AppearancePreference, error) {
	var preference model.AppearancePreference
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&preference).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &preference, err
}

func (s *Service) UpdateAppearance(ctx context.Context, userID int64, mode, font, theme *string) (*model.AppearancePreference, error) {
	values := map[string]any{"user_id": userID}
	columns := make([]string, 0, 3)
	for _, field := range []struct {
		column  string
		value   *string
		allowed []string
	}{
		{"color_mode", mode, []string{"auto", "false", "true"}},
		{"font", font, []string{"system", "sans", "serif"}},
		{"reading_theme", theme, []string{"cyberpunk", "reimu", "paper", "focus"}},
	} {
		if field.value == nil {
			continue
		}
		if !slices.Contains(field.allowed, *field.value) {
			return nil, ErrAppearance
		}
		values[field.column] = *field.value
		columns = append(columns, field.column)
	}
	if len(columns) == 0 {
		return nil, ErrAppearance
	}
	var preference model.AppearancePreference
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AppearancePreference{}).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns(columns),
		}).Create(values).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ?", userID).Take(&preference).Error
	})
	return &preference, err
}

func (s *Service) Owner(ctx context.Context) (*model.User, error) {
	if s == nil {
		return nil, nil
	}
	var owner model.User
	err := s.db.WithContext(ctx).Select("nickname", "bio", "avatar_key").
		Where("is_admin = ?", true).Take(&owner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &owner, err
}

func (s *Service) ReplaceAvatar(ctx context.Context, userID int64, key string) (string, error) {
	var user model.User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Select("id", "avatar_key").Where("id = ?", userID).
			Clauses(clause.Locking{Strength: "UPDATE"}).Take(&user).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", userID).Update("avatar_key", key).Error
	})
	return user.AvatarKey, err
}
