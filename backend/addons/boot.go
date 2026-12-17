package addons

import (
	"app/addons/base"
	"app/addons/crm"
	"app/odoo/kernel"
)

func RegisterAll(k *kernel.Kernel) {
	k.Modules.Register(base.New())
	k.Modules.Register(crm.New())
}
