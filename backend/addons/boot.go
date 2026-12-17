package addons

import (
	"app/addons/base"
	"app/addons/crm"
	"app/odoo/kernel"
)

// RegisterOfficial registers all first-party official Ladoo modules.
func RegisterOfficial(k *kernel.Kernel) {
	k.Modules.Register(base.New())
	k.Modules.Register(crm.New())
}
