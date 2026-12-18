package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	extraaddons "app/extra_addons"
	"app/handlers/approvals"
	"app/handlers/auth"
	"app/handlers/chatter"
	"app/handlers/datasets"
	i18nhandler "app/handlers/i18n"
	"app/handlers/metadata"
	"app/handlers/modules"
	"app/odoo"
)

// API registers all routes under APIPrefix ("/api/v1") configured in bootstrap/app.go.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", func(*web.Request) *web.Response {
		return web.JSON(map[string]any{
			"ok":      true,
			"service": "ladoo-laravel-go-odoo",
			"laravel": laravel.Version,
			"version": "1.0.0",
		})
	})

	route.Post("/auth/login", auth.Store)

	// Protected Odoo Kernel API (Bearer token + Multi-Company + RBAC Environment)
	protected := route.Middleware(odoo.Authenticate{})

	protected.Get("/auth/session", auth.Session)

	// Metadata, Menus, Actions, Dynamic Studio Models, Security & Companies
	protected.Get("/menus", metadata.Menus)
	protected.Get("/actions/{xml_id}", metadata.Action)
	protected.Get("/models", metadata.Models)
	protected.Post("/models", metadata.StoreModel)
	protected.Get("/companies", metadata.Companies)
	protected.Get("/security/acls", metadata.AccessRules)
	protected.Get("/security/rules", metadata.RecordRules)

	// Odoo-style Language Packs (en_US canonical default + loadable packs like zh_CN, ja_JP)
	protected.Get("/i18n/languages", i18nhandler.Languages)
	protected.Get("/i18n/translations", i18nhandler.Translations)
	protected.Post("/i18n/languages/{code}/load", i18nhandler.LoadPack)
	protected.Post("/i18n/languages/{code}/unload", i18nhandler.UnloadPack)
	protected.Post("/i18n/switch", i18nhandler.Switch)

	// Modular Plugin Lifecycle (Apps Store)
	protected.Get("/modules", modules.Index)
	protected.Post("/modules/reload", modules.Reload)
	protected.Post("/modules/{name}/install", modules.Install)
	protected.Post("/modules/{name}/upgrade", modules.Upgrade)
	protected.Post("/modules/{name}/uninstall", modules.Uninstall)

	// Generic Odoo Dataset Engine (CRUD + Views + ReadGroup + Workflow call_kw)
	protected.Get("/dataset/{model}/views", datasets.Views)
	protected.Post("/dataset/{model}/search_read", datasets.SearchRead)
	protected.Post("/dataset/{model}/read_group", datasets.ReadGroup)
	protected.Post("/dataset/{model}/call_kw/{method}", datasets.CallKW)
	protected.Get("/dataset/{model}/{id}", datasets.Show)
	protected.Post("/dataset/{model}", datasets.Store)
	protected.Put("/dataset/{model}/{id}", datasets.Update)
	protected.Delete("/dataset/{model}/{id}", datasets.Destroy)

	// Chatter timeline messages per (model, res_id)
	protected.Get("/chatter/{model}/{id}/messages", chatter.Index)
	protected.Post("/chatter/{model}/{id}/messages", chatter.Store)

	// Durable Workflows (go.laravel.com/workflow) for CRM Deal & Sales Order Approval
	protected.Post("/workflows/crm/leads/{id}/approval", approvals.Store)
	protected.Post("/workflows/crm/leads/{id}/approval/decide", approvals.Decide)
	protected.Post("/workflows/sale/orders/{id}/approval", approvals.StoreSale)
	protected.Post("/workflows/sale/orders/{id}/approval/decide", approvals.DecideSale)

	// Custom protected API routes registered by compiled extra / private addons
	extraaddons.RegisterExtraRoutes(protected)
}
