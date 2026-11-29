package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"

	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrate applies the project's SQL migrations in filename order.
func Migrate(ctx context.Context, db *gorm.DB) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Reuse the lock used by the previous comments AutoMigrate.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(1045013911)").Error; err != nil {
			return fmt.Errorf("lock migrations: %w", err)
		}
		if err := tx.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
			version text PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`).Error; err != nil {
			return fmt.Errorf("create migration history: %w", err)
		}

		var versions []string
		if err := tx.Table("schema_migrations").Pluck("version", &versions).Error; err != nil {
			return fmt.Errorf("read migration history: %w", err)
		}
		applied := make(map[string]bool, len(versions))
		for _, version := range versions {
			applied[version] = true
		}

		for _, file := range files {
			version := path.Base(file)
			if applied[version] {
				continue
			}
			script, err := migrations.ReadFile(file)
			if err != nil {
				return fmt.Errorf("read %s: %w", version, err)
			}
			if err := tx.Exec(string(script)).Error; err != nil {
				return fmt.Errorf("apply %s: %w", version, err)
			}
			if err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version).Error; err != nil {
				return fmt.Errorf("record %s: %w", version, err)
			}
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
}
