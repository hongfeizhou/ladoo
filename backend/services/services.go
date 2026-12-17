package services

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/addons"
	extraaddons "app/extra_addons"
	"app/odoo/kernel"
)

type Services struct {
	Odoo *kernel.Kernel
}

func New(env *config.Env, app *laravel.App) Services {
	k := kernel.New()
	addons.RegisterOfficial(k)
	extraaddons.RegisterExtra(k)

	// Rebuild registry from AutoInstall addons immediately; sync DB states gracefully if migrated.
	if err := k.Modules.SyncFromDB(app.Context(context.Background())); err != nil {
		slog.Warn("ladoo kernel db sync skipped before migration", "err", err)
		_ = k.Modules.RebuildRegistry()
	}

	return Services{Odoo: k}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
