package model

import "time"

const VerificationPurposeRegister = "register"

// EmailVerification keeps the latest challenge for an email address and purpose.
type EmailVerification struct {
	Email        string `gorm:"primaryKey" json:"-"`
	Purpose      string `gorm:"primaryKey"`
	CodeDigest   []byte `json:"-"`
	AttemptCount int
	SentAt       time.Time
	ExpiresAt    time.Time
	UsedAt       *time.Time
}
