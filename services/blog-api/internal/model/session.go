package model

import "time"

// Session stores the digest of an opaque login token so it can be revoked on logout.
type Session struct {
	TokenDigest []byte `gorm:"primaryKey" json:"-"`
	UserID      int64
	CreatedAt   time.Time
	ExpiresAt   time.Time
	RevokedAt   *time.Time
}
