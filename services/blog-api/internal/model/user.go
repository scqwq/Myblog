package model

import "time"

// User holds verified account data. HTTP responses use separate profile types.
type User struct {
	ID              int64
	Email           string `json:"-"`
	PasswordHash    string `json:"-"`
	Nickname        string
	Bio             string
	EmailVerifiedAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
