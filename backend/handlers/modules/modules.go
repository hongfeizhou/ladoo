package modules

import (
	"net/http"

	"go.laravel.com/web"

	"app/odoo"
	"app/services"
)

func langFrom(env *odoo.Env) string {
	if env == nil || env.Lang == "" {
		return "en_US"
	}
	return env.Lang
}

func Index(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	return web.JSON(map[string]any{
		"ok":   true,
		"data": services.From(r).Odoo.Modules.ListModulesForLang(langFrom(env)),
	})
}

// Reload rescans LADOO_ADDONS_PATHS on disk for new/updated declarative manifest.json addons.
func Reload(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("base.group_system")) {
		return web.JSON(map[string]any{"ok": false, "error": "only System Administrators can reload module paths"}).
			WithStatus(http.StatusForbidden)
	}
	k := services.From(r).Odoo
	if err := k.Modules.ReloadFromPaths(r); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	_ = k.I18n.SyncFromDB(r)
	return web.JSON(map[string]any{
		"ok":   true,
		"data": k.Modules.ListModulesForLang(langFrom(env)),
	})
}

func Install(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("base.group_system")) {
		return web.JSON(map[string]any{"ok": false, "error": "only System Administrators can install modules"}).
			WithStatus(http.StatusForbidden)
	}
	name := r.PathValue("name")
	k := services.From(r).Odoo
	installed, err := k.Modules.Install(r, env, name)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"installed": installed,
			"modules":   k.Modules.ListModulesForLang(langFrom(env)),
			"menus":     k.Registry.GetMenuTree(env),
		},
	})
}

func Upgrade(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("base.group_system")) {
		return web.JSON(map[string]any{"ok": false, "error": "only System Administrators can upgrade modules"}).
			WithStatus(http.StatusForbidden)
	}
	name := r.PathValue("name")
	k := services.From(r).Odoo
	if err := k.Modules.Upgrade(r, env, name); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"upgraded": name,
			"modules":  k.Modules.ListModulesForLang(langFrom(env)),
		},
	})
}

func Uninstall(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("base.group_system")) {
		return web.JSON(map[string]any{"ok": false, "error": "only System Administrators can uninstall modules"}).
			WithStatus(http.StatusForbidden)
	}
	name := r.PathValue("name")
	k := services.From(r).Odoo
	if err := k.Modules.Uninstall(r, name); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"uninstalled": name,
			"modules":     k.Modules.ListModulesForLang(langFrom(env)),
			"menus":       k.Registry.GetMenuTree(env),
		},
	})
}
