package kernel

import (
	"context"

	"app/odoo"
	"app/odoo/engine"
	"app/odoo/i18n"
	"app/odoo/module"
	"app/odoo/registry"
	"app/odoo/security"
)

// Kernel holds the Odoo runtime engines and is wired explicitly into Laravel's services.Services.
type Kernel struct {
	Registry *registry.Registry
	Guard    *security.Guard
	Modules  *module.Manager
	Engine   *engine.Engine
	I18n     *i18n.Manager
}

func New() *Kernel {
	i18nMgr := i18n.NewManager()
	reg := registry.New()
	reg.SetTranslator(i18nMgr.Translate)

	guard := security.NewGuard(reg.GetAccessRules, reg.GetRecordRules)
	mgr := module.NewManager(reg)
	mgr.SetTranslator(i18nMgr.Translate)
	mgr.SetInlineTranslationSink(i18nMgr.RegisterInlineTranslations)

	eng := engine.New(reg, guard)

	return &Kernel{
		Registry: reg,
		Guard:    guard,
		Modules:  mgr,
		Engine:   eng,
		I18n:     i18nMgr,
	}
}

func SuperuserEnv(ctx context.Context, companyID int64) *odoo.Env {
	if companyID <= 0 {
		companyID = 1
	}
	return &odoo.Env{
		Ctx:               ctx,
		UID:               1,
		UserLogin:         "admin",
		UserName:          "Administrator",
		IsSuperuser:       true,
		CompanyID:         companyID,
		AllowedCompanyIDs: []int64{companyID},
		GroupXMLIDs:       []string{"base.group_system", "base.group_user"},
		Lang:              i18n.DefaultLang,
	}
}
