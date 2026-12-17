package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createResLangTable(ctx context.Context) error {
	if exists, err := schema.HasTable(ctx, "res_lang"); err == nil && !exists {
		if err := schema.Create(ctx, "res_lang", func(table *schema.Blueprint) {
			table.ID()
			table.String("code").Length(16).Unique()
			table.String("name").Length(64)
			table.String("native_name").Length(64)
			table.String("direction").Length(8).Default("ltr")
			table.Boolean("active").Default(false)
			table.Boolean("is_default").Default(false)
			table.Timestamps()
			table.SoftDeletes()
		}); err != nil {
			return err
		}
	}

	_, _ = db.Exec(ctx, `
		INSERT INTO res_lang (code, name, native_name, direction, active, is_default, created_at, updated_at)
		VALUES
			('en_US', 'English (US)', 'English (US)', 'ltr', true, true, NOW(), NOW()),
			('zh_CN', 'Chinese (Simplified)', '简体中文', 'ltr', false, false, NOW(), NOW()),
			('ja_JP', 'Japanese', '日本語', 'ltr', false, false, NOW(), NOW())
		ON CONFLICT (code) DO NOTHING
	`)

	// Align existing default users to Odoo's English-first default (en_US);
	// users can load and switch to zh_CN / ja_JP anytime from the Language Switcher.
	if hasUsers, err := schema.HasTable(ctx, "res_users"); err == nil && hasUsers {
		_, _ = db.Exec(ctx, `ALTER TABLE res_users ALTER COLUMN lang SET DEFAULT 'en_US'`)
		_, _ = db.Exec(ctx, `UPDATE res_users SET lang = 'en_US' WHERE lang IS NULL OR lang = 'zh_CN'`)
	}

	return nil
}
