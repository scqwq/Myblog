package account

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/scqwq/myblog/services/blog-api/internal/model"
)

func TestPostgresOwnerAndAppearance(t *testing.T) {
	dsn := os.Getenv("BLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set BLOG_TEST_POSTGRES_DSN to exercise owner and appearance storage")
	}
	db := openTestSchema(t, dsn)
	ctx := t.Context()
	service := New(db, nil, nil)
	users := []model.User{
		{Email: "owner@example.test", Nickname: "Owner", PasswordHash: "unused", EmailVerifiedAt: time.Now()},
		{Email: "reader@example.test", Nickname: "Reader", PasswordHash: "unused", EmailVerifiedAt: time.Now()},
	}
	if err := db.Create(&users).Error; err != nil {
		t.Fatal(err)
	}
	owner, err := service.FindOwnerTarget(ctx, " OWNER@EXAMPLE.TEST ")
	if err != nil || owner.ID != users[0].ID {
		t.Fatalf("look up registered user: %v", err)
	}
	if changed, err := service.ChangeOwner(ctx, owner, false); err != nil || !changed {
		t.Fatalf("grant: changed=%v err=%v", changed, err)
	}
	if changed, err := service.ChangeOwner(ctx, owner, false); err != nil || changed {
		t.Fatalf("repeated grant: changed=%v err=%v", changed, err)
	}
	if _, err := service.ChangeOwner(ctx, &users[1], false); !errors.Is(err, ErrOwnerExists) {
		t.Fatalf("second grant should be refused: %v", err)
	}
	if err := db.Model(&users[1]).Update("is_admin", true).Error; err == nil {
		t.Fatal("database accepted a second owner")
	}
	updated, err := service.UpdateProfile(ctx, owner.ID, "Updated owner", "Public bio")
	if err != nil || !updated.IsAdmin || updated.Nickname != "Updated owner" {
		t.Fatalf("updated profile should keep its role: %v", err)
	}
	if _, err := service.ChangeOwner(ctx, &users[1], true); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	public, err := service.Owner(ctx)
	if err != nil || public == nil || public.Nickname != "Reader" || public.Email != "" {
		t.Fatalf("public owner after transfer: %+v, %v", public, err)
	}

	mode, theme, font := "true", "paper", "serif"
	if _, err := service.UpdateAppearance(ctx, users[0].ID, &mode, nil, &theme); err != nil {
		t.Fatal(err)
	}
	preference, err := service.UpdateAppearance(ctx, users[0].ID, nil, &font, nil)
	if err != nil || preference.ColorMode != mode || preference.Font != font || preference.ReadingTheme != theme {
		t.Fatalf("partial updates must preserve the other fields: %+v, %v", preference, err)
	}
	if preference, err := service.Appearance(ctx, users[1].ID); err != nil || preference != nil {
		t.Fatalf("preferences must be private to each user: %+v, %v", preference, err)
	}
	invalid := "unknown"
	if _, err := service.UpdateAppearance(ctx, users[0].ID, nil, nil, &invalid); !errors.Is(err, ErrAppearance) {
		t.Fatalf("invalid appearance should be refused: %v", err)
	}
}
