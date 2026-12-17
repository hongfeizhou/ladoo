package i18n

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"app/odoo"
	"app/services"
)

// Languages lists all available & loaded language packs (res.lang).
func Languages(r *web.Request) *web.Response {
	k := services.From(r).Odoo
	return web.JSON(map[string]any{
		"ok":   true,
		"data": k.I18n.ListLanguages(),
	})
}

// Translations returns the loaded translation catalog for the requested or active user language.
func Translations(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	lang := strings.TrimSpace(r.URL.Query().Get("lang"))
	if lang == "" && env != nil {
		lang = env.Lang
	}
	if lang == "" {
		lang = "en_US"
	}
	k := services.From(r).Odoo
	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"lang":     lang,
			"messages": k.I18n.Messages(lang),
		},
	})
}

// LoadPack installs/activates an Odoo-style language pack from core i18n/ and addons i18n/.
func LoadPack(r *web.Request) *web.Response {
	code := strings.TrimSpace(r.PathValue("code"))
	k := services.From(r).Odoo
	info, err := k.I18n.LoadPack(r, code)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"language":     info,
			"languages":    k.I18n.ListLanguages(),
			"translations": k.I18n.Messages(info.Code),
		},
	})
}

// UnloadPack deactivates a non-default language pack.
func UnloadPack(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("base.group_system")) {
		return web.JSON(map[string]any{"ok": false, "error": "only System Administrators can unload language packs"}).
			WithStatus(http.StatusForbidden)
	}
	code := strings.TrimSpace(r.PathValue("code"))
	k := services.From(r).Odoo
	if err := k.I18n.UnloadPack(r, code); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	return web.JSON(map[string]any{
		"ok":   true,
		"data": k.I18n.ListLanguages(),
	})
}

type switchInput struct {
	Lang string `json:"lang"`
}

// Switch updates the authenticated user's preferred language (auto-loading the pack if needed)
// and returns refreshed localized menus, actions, and UI translations in one round-trip.
func Switch(r *web.Request) *web.Response {
	env, ok := odoo.EnvFrom(r)
	if !ok {
		return web.JSON(map[string]any{"ok": false, "error": "unauthenticated"}).WithStatus(http.StatusUnauthorized)
	}
	in, err := r.JSON[switchInput]()
	if err != nil || strings.TrimSpace(in.Lang) == "" {
		return web.JSON(map[string]any{"ok": false, "error": "lang is required"}).WithStatus(http.StatusBadRequest)
	}
	target := strings.TrimSpace(in.Lang)
	k := services.From(r).Odoo

	if target != "en_US" {
		if _, err := k.I18n.LoadPack(r, target); err != nil {
			return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
		}
	}

	if hasUsers, _ := schema.HasTable(r, "res_users"); hasUsers && env.UID > 0 {
		_, _ = db.Exec(r, `UPDATE res_users SET lang = ?, updated_at = NOW() WHERE id = ?`, target, env.UID)
	}

	nextEnv := *env
	nextEnv.Lang = target

	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"lang":         target,
			"languages":    k.I18n.ListLanguages(),
			"translations": k.I18n.Messages(target),
			"menus":        k.Registry.GetMenuTree(&nextEnv),
			"actions":      k.Registry.ListActionsForEnv(&nextEnv),
		},
	})
}
