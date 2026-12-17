package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/odoo/kernel"
	"app/services"
)

type OdooInit struct{}

func (*OdooInit) Name() string { return "odoo:init" }
func (*OdooInit) Description() string {
	return "Sync Gooo addons, install base & crm modules, and seed initial PostgreSQL demo data"
}

func (*OdooInit) Run(ctx context.Context, c *console.Console) error {
	k := services.From(ctx).Odoo

	c.Info("==> [1/2] Syncing Gooo addon registry with PostgreSQL...")
	if err := k.Modules.SyncFromDB(ctx); err != nil {
		return fmt.Errorf("sync modules: %w", err)
	}

	c.Info("==> [2/2] Installing 'base' and 'crm' addons & seeding demo data...")
	env := kernel.SuperuserEnv(ctx, 1)
	for _, modName := range []string{"base", "crm"} {
		installed, err := k.Modules.Install(ctx, env, modName)
		if err != nil {
			return fmt.Errorf("install %s: %w", modName, err)
		}
		c.Line(fmt.Sprintf("    Module %-8s ready (newly installed: %v)", modName, installed))
	}

	c.Success("Gooo (Laravel for Go) initialization complete! Login: admin/admin123 or demo/demo123")
	return nil
}
