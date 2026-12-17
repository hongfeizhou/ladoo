package addons

import (
	"app/addons/base"
	"app/addons/crm"
	"app/addons/sale"
	"app/odoo/kernel"
)

// RegisterOfficial registers all first-party official Ladoo modules.
func RegisterOfficial(k *kernel.Kernel) {
	k.Modules.Register(base.New())
	k.Modules.Register(crm.New())
	k.Modules.Register(sale.New())
}
