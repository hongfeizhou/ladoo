package datasets

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/odoo"
	"app/services"
)

func Views(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	k := services.From(r).Odoo

	if err := k.Guard.CheckAccess(env, modelName, odoo.OpRead); err != nil {
		return errResp(err)
	}
	bundle, err := k.Registry.GetViews(env, modelName)
	if err != nil {
		return errResp(err)
	}
	return web.JSON(map[string]any{"ok": true, "data": bundle})
}

func SearchRead(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	params, _ := r.JSON[odoo.SearchReadParams]()

	res, err := services.From(r).Odoo.Engine.SearchRead(r, env, modelName, params)
	if err != nil {
		return errResp(err)
	}
	return web.JSON(map[string]any{"ok": true, "data": res})
}

type readGroupInput struct {
	Domain   []any  `json:"domain"`
	GroupBy  string `json:"group_by"`
	SumField string `json:"sum_field"`
}

func ReadGroup(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	req, err := r.JSON[readGroupInput]()
	if err != nil || req.GroupBy == "" {
		return web.JSON(map[string]any{"ok": false, "error": "group_by is required"}).WithStatus(http.StatusBadRequest)
	}

	res, err := services.From(r).Odoo.Engine.ReadGroup(r, env, modelName, req.Domain, req.GroupBy, req.SumField)
	if err != nil {
		return errResp(err)
	}
	return web.JSON(map[string]any{"ok": true, "data": res})
}

func Show(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	id, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid record id"}).WithStatus(http.StatusBadRequest)
	}

	rows, err := services.From(r).Odoo.Engine.Read(r, env, modelName, []int64{id}, nil)
	if err != nil {
		return errResp(err)
	}
	if len(rows) == 0 {
		return web.JSON(map[string]any{"ok": false, "error": "record not found"}).WithStatus(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"ok": true, "data": rows[0]})
}

func Store(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	vals, err := r.JSON[map[string]any]()
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid JSON payload"}).WithStatus(http.StatusBadRequest)
	}

	k := services.From(r).Odoo
	id, err := k.Engine.Create(r, env, modelName, vals)
	if err != nil {
		return errResp(err)
	}
	rows, _ := k.Engine.Read(r, env, modelName, []int64{id}, nil)
	var rec any = map[string]any{"id": id}
	if len(rows) > 0 {
		rec = rows[0]
	}
	return web.Created(map[string]any{"ok": true, "id": id, "data": rec})
}

func Update(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	id, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid record id"}).WithStatus(http.StatusBadRequest)
	}
	vals, err := r.JSON[map[string]any]()
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid JSON payload"}).WithStatus(http.StatusBadRequest)
	}

	k := services.From(r).Odoo
	affected, err := k.Engine.Write(r, env, modelName, []int64{id}, vals)
	if err != nil {
		return errResp(err)
	}
	rows, _ := k.Engine.Read(r, env, modelName, []int64{id}, nil)
	var rec any
	if len(rows) > 0 {
		rec = rows[0]
	}
	return web.JSON(map[string]any{
		"ok":   true,
		"data": map[string]any{"affected": affected, "record": rec},
	})
}

func Destroy(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	id, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid record id"}).WithStatus(http.StatusBadRequest)
	}

	affected, err := services.From(r).Odoo.Engine.Unlink(r, env, modelName, []int64{id})
	if err != nil {
		return errResp(err)
	}
	return web.JSON(map[string]any{"ok": true, "data": map[string]any{"affected": affected}})
}

type callKWInput struct {
	IDs    []int64        `json:"ids"`
	Kwargs map[string]any `json:"kwargs"`
}

func CallKW(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	method := r.PathValue("method")
	req, err := r.JSON[callKWInput]()
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid call_kw payload"}).WithStatus(http.StatusBadRequest)
	}

	res, err := services.From(r).Odoo.Engine.CallMethod(r, env, modelName, method, req.IDs, req.Kwargs)
	if err != nil {
		return errResp(err)
	}
	return web.JSON(map[string]any{"ok": true, "data": res})
}

func errResp(err error) *web.Response {
	msg := strings.ToLower(err.Error())
	status := http.StatusInternalServerError
	switch {
	case strings.Contains(msg, "access denied"):
		status = http.StatusForbidden
	case strings.Contains(msg, "not found"), strings.Contains(msg, "not registered"):
		status = http.StatusNotFound
	case strings.Contains(msg, "required"), strings.Contains(msg, "invalid"):
		status = http.StatusBadRequest
	}
	return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(status)
}
