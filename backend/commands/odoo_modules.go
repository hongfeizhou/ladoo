package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"

	"app/odoo/kernel"
	"app/services"
)

type OdooModules struct {
	install   string
	upgrade   string
	uninstall string
}

func (*OdooModules) Name() string { return "odoo:modules" }
func (*OdooModules) Description() string {
	return "List or manage Gooo addons (--install=name, --upgrade=name, --uninstall=name)"
}

func (cmd *OdooModules) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.install, "install", "", "Install a module and its dependencies")
	flags.StringVar(&cmd.upgrade, "upgrade", "", "Upgrade an installed module")
	flags.StringVar(&cmd.uninstall, "uninstall", "", "Uninstall a module")
}

func (cmd *OdooModules) Run(ctx context.Context, c *console.Console) error {
	k := services.From(ctx).Odoo
	env := kernel.SuperuserEnv(ctx, 1)

	if name := strings.TrimSpace(cmd.install); name != "" {
		installed, err := k.Modules.Install(ctx, env, name)
		if err != nil {
			return err
		}
		c.Successf("Installed %s (order: %v)", name, installed)
		return nil
	}
	if name := strings.TrimSpace(cmd.upgrade); name != "" {
		if err := k.Modules.Upgrade(ctx, env, name); err != nil {
			return err
		}
		c.Successf("Upgraded module %s", name)
		return nil
	}
	if name := strings.TrimSpace(cmd.uninstall); name != "" {
		if err := k.Modules.Uninstall(ctx, name); err != nil {
			return err
		}
		c.Successf("Uninstalled module %s", name)
		return nil
	}

	c.Info("Registered Gooo Addons:")
	for _, m := range k.Modules.ListModules() {
		c.Line(fmt.Sprintf("  %-12s  v%-6s  [%-11s]  depends=%v  %s", m.Name, m.Version, m.State, m.Depends, m.Title))
	}
	return nil
}
