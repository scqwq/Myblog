package account

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	SessionDuration = 7 * 24 * time.Hour
	maxAttempts     = 5
)

var (
	ErrEmail       = errors.New("请输入有效的邮箱地址。")
	ErrPassword    = errors.New("密码至少 8 个字符，最多 256 字节。")
	ErrProfile     = errors.New("昵称须为 1 至 80 字，简介最多 500 字。")
	ErrCode        = errors.New("验证码无效或已过期，请重新获取。")
	ErrCredentials = errors.New("邮箱或密码错误。")
	ErrSession     = errors.New("请先登录。")
	ErrTooSoon     = errors.New("请求过于频繁，请稍后再试。")
	ErrMail        = errors.New("暂时无法发送验证码，请稍后再试。")
	ErrUnavailable = errors.New("账号功能尚未配置。")
)

type Service struct {
	db            *gorm.DB
	secret        []byte
	mailer        Mailer
	mailRate      *rate.Limiter
	passwordSlots chan struct{}
}

func New(db *gorm.DB, secret []byte, mailer Mailer) *Service {
	return &Service{
		db: db, secret: secret, mailer: mailer,
		mailRate:      rate.NewLimiter(rate.Every(6*time.Second), 5),
		passwordSlots: make(chan struct{}, 2),
	}
}

func normalizeEmail(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) == 0 || len(value) > 254 || strings.ContainsAny(value, "<>\r\n \t") ||
		strings.IndexFunc(value, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return "", ErrEmail
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return "", ErrEmail
	}
	return value, nil
}

func normalizeProfile(nickname, bio string) (string, string, error) {
	nickname, bio = strings.TrimSpace(nickname), strings.TrimSpace(bio)
	if nickname == "" || utf8.RuneCountInString(nickname) > 80 || utf8.RuneCountInString(bio) > 500 ||
		!utf8.ValidString(nickname) || !utf8.ValidString(bio) || strings.ContainsRune(nickname+bio, 0) {
		return "", "", ErrProfile
	}
	return nickname, bio, nil
}

func (s *Service) digestCode(email, code string) []byte {
	digest := hmac.New(sha256.New, s.secret)
	digest.Write([]byte("myblog-register-v1\x00" + email + "\x00" + code))
	return digest.Sum(nil)
}

func (s *Service) SendCode(ctx context.Context, email string) error {
	if s == nil || len(s.secret) == 0 || s.mailer == nil {
		return ErrUnavailable
	}
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	if !s.mailRate.Allow() {
		return ErrTooSoon
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", number.Int64())
	result := s.db.WithContext(ctx).Exec(`
		INSERT INTO email_verifications (email, purpose, code_digest, sent_at, expires_at)
		SELECT ?, ?, ?, statement_timestamp(), statement_timestamp() + INTERVAL '10 minutes'
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = ?)
		ON CONFLICT (email, purpose) DO UPDATE SET
			code_digest = EXCLUDED.code_digest, sent_at = EXCLUDED.sent_at,
			expires_at = EXCLUDED.expires_at, attempt_count = 0, used_at = NULL
		WHERE email_verifications.sent_at <= EXCLUDED.sent_at - INTERVAL '1 minute'
			AND email_verifications.used_at IS NULL
	`, email, model.VerificationPurposeRegister, s.digestCode(email, code), email)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		return ErrTooSoon
	}
	if err := s.mailer.SendCode(ctx, email, code); err != nil {
		return ErrMail
	}
	return nil
}

func (s *Service) Register(ctx context.Context, email, code, password, nickname string) error {
	if s == nil || len(s.secret) == 0 {
		return ErrUnavailable
	}
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	nickname, _, err = normalizeProfile(nickname, "")
	if err != nil {
		return err
	}
	if !validPassword(password) {
		return ErrPassword
	}
	if len(code) != 6 || strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ErrCode
	}

	var verificationError error
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var verification model.EmailVerification
		err := tx.Where("email = ? AND purpose = ?", email, model.VerificationPurposeRegister).
			Clauses(clause.Locking{Strength: "UPDATE"}).Take(&verification).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCode
		}
		if err != nil {
			return err
		}
		var now time.Time
		if err := tx.Raw("SELECT clock_timestamp()").Scan(&now).Error; err != nil {
			return err
		}
		if verification.UsedAt != nil || !now.Before(verification.ExpiresAt) || verification.AttemptCount >= maxAttempts {
			return ErrCode
		}
		if !hmac.Equal(verification.CodeDigest, s.digestCode(email, code)) {
			verificationError = ErrCode
			return tx.Model(&verification).Update("attempt_count", verification.AttemptCount+1).Error
		}
		select {
		case s.passwordSlots <- struct{}{}:
			defer func() { <-s.passwordSlots }()
		default:
			return ErrTooSoon
		}
		hash, err := hashPassword(password)
		if err != nil {
			return err
		}
		user := model.User{Email: email, Nickname: nickname, PasswordHash: hash, EmailVerifiedAt: now}
		result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).Create(&user)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrCode
		}
		return tx.Model(&verification).Update("used_at", now).Error
	})
	if err != nil {
		return err
	}
	return verificationError
}

func (s *Service) Login(ctx context.Context, email, password string) (*model.User, string, error) {
	if s == nil {
		return nil, "", ErrUnavailable
	}
	email, err := normalizeEmail(email)
	if err != nil || !validPassword(password) {
		return nil, "", ErrCredentials
	}
	select {
	case s.passwordSlots <- struct{}{}:
		defer func() { <-s.passwordSlots }()
	default:
		return nil, "", ErrTooSoon
	}
	var user model.User
	err = s.db.WithContext(ctx).Where("email = ?", email).Take(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", err
	}
	if !checkPassword(password, user.PasswordHash) || err != nil {
		return nil, "", ErrCredentials
	}
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return nil, "", err
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken)
	now := time.Now()
	session := model.Session{TokenDigest: tokenDigest(token), UserID: user.ID, CreatedAt: now, ExpiresAt: now.Add(SessionDuration)}
	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return nil, "", err
	}
	return &user, token, nil
}

func tokenDigest(token string) []byte {
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

func (s *Service) User(ctx context.Context, token string) (*model.User, error) {
	if s == nil {
		return nil, ErrUnavailable
	}
	if len(token) != base64.RawURLEncoding.EncodedLen(32) {
		return nil, ErrSession
	}
	var user model.User
	err := s.db.WithContext(ctx).Model(&model.User{}).
		Select("users.id", "users.nickname", "users.bio", "users.avatar_key", "users.is_admin").
		Joins("JOIN sessions ON sessions.user_id = users.id").
		Where("sessions.token_digest = ? AND sessions.revoked_at IS NULL AND sessions.expires_at > CURRENT_TIMESTAMP", tokenDigest(token)).
		Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSession
	}
	return &user, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if s == nil || len(token) != base64.RawURLEncoding.EncodedLen(32) {
		return nil
	}
	return s.db.WithContext(ctx).Model(&model.Session{}).
		Where("token_digest = ? AND revoked_at IS NULL", tokenDigest(token)).
		Update("revoked_at", gorm.Expr("GREATEST(CURRENT_TIMESTAMP, created_at)")).Error
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, nickname, bio string) (*model.User, error) {
	nickname, bio, err := normalizeProfile(nickname, bio)
	if err != nil {
		return nil, err
	}
	user := model.User{ID: userID}
	result := s.db.WithContext(ctx).Model(&user).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "nickname"}, {Name: "bio"}, {Name: "avatar_key"}, {Name: "is_admin"}}}).
		Updates(map[string]any{"nickname": nickname, "bio": bio})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrSession
	}
	return &user, nil
}
