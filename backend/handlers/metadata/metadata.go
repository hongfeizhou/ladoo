package metadata

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/odoo"
	"app/services"
)

func Menus(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	return web.JSON(map[string]any{"ok": true, "data": services.From(r).Odoo.Registry.GetMenuTree(env)})
}

func Action(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	xmlID := r.PathValue("xml_id")
	act, ok := services.From(r).Odoo.Registry.GetActionForEnv(env, xmlID)
	if !ok {
		return web.JSON(map[string]any{"ok": false, "error": "action not found"}).WithStatus(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"ok": true, "data": act})
}

func Models(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"ok": true, "data": services.From(r).Odoo.Registry.ListModels()})
}

func StoreModel(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	spec, err := r.JSON[odoo.ModelSpec]()
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid model definition"}).WithStatus(http.StatusBadRequest)
	}
	if err := services.From(r).Odoo.Engine.CreateDynamicModel(r, env, &spec); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	return web.Created(map[string]any{"ok": true, "data": spec})
}

func AccessRules(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"ok": true, "data": services.From(r).Odoo.Registry.ListAllAccessRules()})
}

func RecordRules(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"ok": true, "data": services.From(r).Odoo.Registry.ListAllRecordRules()})
}

func Companies(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	type companyRow struct {
		ID       int64  `db:"id" json:"id"`
		Name     string `db:"name" json:"name"`
		Code     string `db:"code" json:"code"`
		Currency string `db:"currency" json:"currency"`
		Active   bool   `db:"active" json:"active"`
	}
	rows, _ := db.Select[companyRow](r, `SELECT id, name, COALESCE(code, '') AS code, COALESCE(currency, 'CNY') AS currency, active FROM res_company WHERE active = true AND deleted_at IS NULL ORDER BY id ASC`)
	if env != nil && !env.IsSuperuser && len(env.AllowedCompanyIDs) > 0 {
		allowed := make(map[int64]bool, len(env.AllowedCompanyIDs))
		for _, id := range env.AllowedCompanyIDs {
			allowed[id] = true
		}
		filtered := make([]companyRow, 0, len(rows))
		for _, row := range rows {
			if allowed[row.ID] {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	return web.JSON(map[string]any{"ok": true, "data": rows})
}
