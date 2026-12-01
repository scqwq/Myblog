package model

import "time"

// User holds verified account data. HTTP responses use separate profile types.
type User struct {
	ID              int64
	Email           string `json:"-"`
	PasswordHash    string `json:"-"`
	Nickname        string
	Bio             string
	AvatarKey       string `json:"-"`
	IsAdmin         bool   `json:"-"`
	EmailVerifiedAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AppearancePreference struct {
	UserID       int64 `gorm:"primaryKey"`
	ColorMode    string
	Font         string
	ReadingTheme string
}
