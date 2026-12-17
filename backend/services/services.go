package services

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/addons"
	extraaddons "app/extra_addons"
	"app/odoo/kernel"
	"app/odoo/module"
)

type Services struct {
	Odoo *kernel.Kernel
}

func New(env *config.Env, app *laravel.App) Services {
	k := kernel.New()

	// 1. Register first-party official modules (backend/addons/).
	addons.RegisterOfficial(k)

	// 2. Register compiled third-party Go modules enabled via LADOO_EXTRA_ADDONS config.
	extraaddons.RegisterExtra(k, env.String("LADOO_EXTRA_ADDONS", "*"))

	// 3. Scan zero-compile declarative addons (*/manifest.json) from LADOO_ADDONS_PATHS.
	addonsPaths := module.ParseCSVConfig(env.String("LADOO_ADDONS_PATHS", "./extra_addons"))
	if err := k.Modules.ConfigurePaths(addonsPaths); err != nil {
		slog.Warn("ladoo declarative addons scan warning", "paths", addonsPaths, "err", err)
	}

	// 4. Configure Odoo-style i18n language packs (default en_US; loadable packs in ./i18n and addons i18n/).
	if err := k.I18n.Configure(env.String("LADOO_I18N_PATH", "./i18n"), addonsPaths); err != nil {
		slog.Warn("ladoo i18n pack discovery warning", "err", err)
	}

	// 5. Sync installation & language pack states with PostgreSQL (falls back gracefully before migration).
	bootCtx := app.Context(context.Background())
	if err := k.Modules.SyncFromDB(bootCtx); err != nil {
		slog.Warn("ladoo kernel db sync skipped before migration", "err", err)
		_ = k.Modules.RebuildRegistry()
	}
	if err := k.I18n.SyncFromDB(bootCtx); err != nil {
		slog.Warn("ladoo i18n db sync skipped before migration", "err", err)
	}

	return Services{Odoo: k}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
