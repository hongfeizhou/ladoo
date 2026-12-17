package extraaddons

import (
	partnerrating "app/extra_addons/partner_rating"
	"app/odoo/kernel"
)

// RegisterExtra registers all third-party, community, and custom addons.
// External Go module plugins (e.g. `go get github.com/org/ladoo-cms`) are registered here too.
func RegisterExtra(k *kernel.Kernel) {
	k.Modules.Register(partnerrating.New())
}
