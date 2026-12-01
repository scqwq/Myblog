package account

import (
	"context"
	"errors"

	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"gorm.io/gorm"
)

var (
	ErrOwnerTarget = errors.New("没有找到该邮箱的已验证账号")
	ErrOwnerExists = errors.New("已有其他站主，请使用 transfer 命令")
	ErrNoOwner     = errors.New("还没有站主，请先使用 grant 命令")
)

func (s *Service) FindOwnerTarget(ctx context.Context, email string) (*model.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	var user model.User
	err = s.db.WithContext(ctx).Select("id", "email", "nickname").
		Where("email = ? AND email_verified_at <= CURRENT_TIMESTAMP", email).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOwnerTarget
	}
	return &user, err
}

func (s *Service) ChangeOwner(ctx context.Context, target *model.User, transfer bool) (bool, error) {
	changed := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize grants and transfers even when the database has no owner yet.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", 1045013912).Error; err != nil {
			return err
		}
		var current model.User
		err := tx.Select("id").Where("is_admin = ?", true).Take(&current).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if current.ID == target.ID {
			return nil
		}
		if current.ID != 0 && !transfer {
			return ErrOwnerExists
		}
		if current.ID == 0 && transfer {
			return ErrNoOwner
		}
		var previousID *int64
		if current.ID != 0 {
			if err := tx.Model(&model.User{}).Where("id = ?", current.ID).Update("is_admin", false).Error; err != nil {
				return err
			}
			previousID = &current.ID
		}
		result := tx.Model(&model.User{}).
			Where("id = ? AND email = ? AND email_verified_at <= CURRENT_TIMESTAMP", target.ID, target.Email).
			Update("is_admin", true)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrOwnerTarget
		}
		if err := tx.Exec("INSERT INTO owner_role_changes (previous_user_id, user_id) VALUES (?, ?)", previousID, target.ID).Error; err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed, err
}

func HashOperatorPassword(password string) (string, error) {
	if !validPassword(password) {
		return "", ErrPassword
	}
	return hashPassword(password)
}

func CheckOperatorPassword(password, hash string) bool {
	return validPassword(password) && checkPassword(password, hash)
}
