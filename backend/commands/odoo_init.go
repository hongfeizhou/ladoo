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
	return "Sync Ladoo addons, install auto-install modules (base, crm, sale, etc.), and seed initial PostgreSQL data"
}

func (*OdooInit) Run(ctx context.Context, c *console.Console) error {
	k := services.From(ctx).Odoo

	c.Info("==> [1/2] Syncing Ladoo addon registry with PostgreSQL...")
	if err := k.Modules.SyncFromDB(ctx); err != nil {
		return fmt.Errorf("sync modules: %w", err)
	}

	targets := []string{"base", "crm", "sale"}
	seen := map[string]bool{"base": true, "crm": true, "sale": true}
	for _, mod := range k.Modules.ListModules() {
		if mod.AutoInstall && !seen[mod.Name] {
			targets = append(targets, mod.Name)
			seen[mod.Name] = true
		}
	}

	c.Info(fmt.Sprintf("==> [2/2] Installing auto-install addons %v & seeding initial data...", targets))
	env := kernel.SuperuserEnv(ctx, 1)
	for _, modName := range targets {
		installed, err := k.Modules.Install(ctx, env, modName)
		if err != nil {
			return fmt.Errorf("install %s: %w", modName, err)
		}
		c.Line(fmt.Sprintf("    Module %-12s ready (newly installed: %v)", modName, installed))
	}

	c.Success("Ladoo (Laravel for Go x Odoo) initialization complete! Login: admin/admin123 or demo/demo123")
	return nil
}
