package extraaddons

import (
	"strings"

	partnerrating "app/extra_addons/partner_rating"
	"app/odoo"
	"app/odoo/kernel"
	"app/odoo/module"
)

// RegisterExtra registers compiled Go third-party plugins filtered by LADOO_EXTRA_ADDONS config.
// Supported values:
//   - "*" (default): register all compiled extra addons
//   - "" or "none": disable all compiled extra addons
//   - "partner_rating,my_wms": register only the listed addon names
func RegisterExtra(k *kernel.Kernel, enabledConfig string) {
	raw := strings.TrimSpace(enabledConfig)
	if raw == "" || strings.EqualFold(raw, "none") {
		return
	}

	compiled := []odoo.Addon{
		partnerrating.New(),
	}

	if raw == "*" {
		for _, addon := range compiled {
			k.Modules.Register(addon)
		}
		return
	}

	allowed := make(map[string]bool)
	for _, name := range module.ParseCSVConfig(raw) {
		allowed[name] = true
	}
	for _, addon := range compiled {
		if allowed[addon.Manifest().Name] {
			k.Modules.Register(addon)
		}
	}
}
