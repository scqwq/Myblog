package account

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"regexp"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"github.com/scqwq/myblog/services/internal/database"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestPasswordHash(t *testing.T) {
	password := "正确的测试密码123"
	first, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !checkPassword(password, first) || checkPassword("错误的测试密码123", first) {
		t.Fatal("password hash did not use distinct salts or verify the original password")
	}
}

type testMailer map[string]string

func (m testMailer) SendCode(_ context.Context, email, code string) error {
	m[email] = code
	return nil
}

func TestPostgresAccountLifecycle(t *testing.T) {
	dsn := os.Getenv("BLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set BLOG_TEST_POSTGRES_DSN to exercise the PostgreSQL account lifecycle")
	}
	db := openTestSchema(t, dsn)
	ctx := t.Context()
	mail := testMailer{}
	secret := bytes.Repeat([]byte{1}, 32)
	service := New(db, secret, mail)
	email, password := "account@example.test", "example password"
	if err := service.SendCode(ctx, " ACCOUNT@example.TEST "); err != nil {
		t.Fatal(err)
	}
	code := mail[email]
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
		t.Fatal("expected a six-digit code")
	}
	if err := service.SendCode(ctx, email); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("send cooldown: %v", err)
	}
	wrongCode := "999999"
	if wrongCode == code {
		wrongCode = "000000"
	}
	if err := service.Register(ctx, email, wrongCode, password, "Reader"); !errors.Is(err, ErrCode) {
		t.Fatalf("wrong code: %v", err)
	}
	var challenge model.EmailVerification
	if err := db.Where("email = ?", email).Take(&challenge).Error; err != nil {
		t.Fatal(err)
	}
	if challenge.AttemptCount != 1 || bytes.Equal(challenge.CodeDigest, []byte(code)) {
		t.Fatal("wrong attempt must persist and plaintext code must not be stored")
	}

	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range cap(results) {
		wg.Go(func() { results <- service.Register(ctx, email, code, password, "Reader") })
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case !errors.Is(err, ErrCode):
			t.Fatalf("concurrent registration rejected for an unexpected reason: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent registrations accepted: %d", successes)
	}
	if err := service.Register(ctx, email, code, password, "Reader"); !errors.Is(err, ErrCode) {
		t.Fatalf("code reuse: %v", err)
	}

	expiredEmail := "expired@example.test"
	if err := service.SendCode(ctx, expiredEmail); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`UPDATE email_verifications
		SET sent_at = CURRENT_TIMESTAMP - INTERVAL '11 minutes', expires_at = CURRENT_TIMESTAMP - INTERVAL '1 minute'
		WHERE email = ?`, expiredEmail).Error; err != nil {
		t.Fatal(err)
	}
	if err := service.Register(ctx, expiredEmail, mail[expiredEmail], password, "Reader"); !errors.Is(err, ErrCode) {
		t.Fatalf("expired code: %v", err)
	}

	user, token, err := service.Login(ctx, email, password)
	if err != nil || user.ID == 0 || token == "" {
		t.Fatalf("login did not issue a session: %v", err)
	}
	service = New(db, secret, mail)
	profile, err := service.User(ctx, token)
	if err != nil || profile.ID != user.ID {
		t.Fatalf("session did not survive reopening the service: %v", err)
	}
	if _, err := service.UpdateProfile(ctx, profile.ID, "Updated", "Bio"); err != nil {
		t.Fatal(err)
	}
	profile, err = service.User(ctx, token)
	if err != nil || profile.Nickname != "Updated" || profile.Bio != "Bio" {
		t.Fatalf("profile update was not persisted: %v", err)
	}
	if err := service.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := service.User(ctx, token); !errors.Is(err, ErrSession) {
		t.Fatalf("revoked session accepted: %v", err)
	}
}

func openTestSchema(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid BLOG_TEST_POSTGRES_DSN")
	}
	admin := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = admin.Close() })
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "myblog_test_" + hex.EncodeToString(suffix[:])
	if _, err := admin.ExecContext(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create isolated test schema: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Errorf("clean up isolated test schema: %v", err)
		}
	})
	cfg.RuntimeParams["search_path"] = schema
	pool := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = pool.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	return db
}
