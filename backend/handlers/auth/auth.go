package auth

import (
	"encoding/json"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/odoo"
	"app/services"
)

type LoginInput struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (f *LoginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Login, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[LoginInput]()
	if err != nil {
		return web.Fail(err)
	}

	type userRow struct {
		ID                int64  `db:"id"`
		Login             string `db:"login"`
		Name              string `db:"name"`
		Email             string `db:"email"`
		PasswordHash      string `db:"password_hash"`
		IsSuperuser       bool   `db:"is_superuser"`
		CompanyID         int64  `db:"company_id"`
		AllowedCompanyIDs string `db:"allowed_company_ids"`
		Lang              string `db:"lang"`
		AvatarColor       string `db:"avatar_color"`
	}

	user, err := db.SelectOne[userRow](r, `
		SELECT id, login, name, COALESCE(email, '') AS email, password_hash, is_superuser, company_id,
		       COALESCE(allowed_company_ids::text, '[1]') AS allowed_company_ids,
		       COALESCE(lang, 'en_US') AS lang, COALESCE(avatar_color, '#714B67') AS avatar_color
		FROM res_users
		WHERE login = ? AND active = true AND deleted_at IS NULL
	`, form.Login)
	if err != nil || user.ID == 0 || !hash.Check(form.Password, user.PasswordHash) {
		return web.JSON(map[string]any{"ok": false, "error": "invalid login or password"}).
			WithStatus(http.StatusUnauthorized)
	}

	token, err := odoo.IssueToken(r, user.ID, 24*time.Hour)
	if err != nil {
		return web.Fail(err)
	}

	var allowed []int64
	_ = json.Unmarshal([]byte(user.AllowedCompanyIDs), &allowed)

	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"token": token,
			"user": map[string]any{
				"id":                  user.ID,
				"login":               user.Login,
				"name":                user.Name,
				"email":               user.Email,
				"is_superuser":        user.IsSuperuser,
				"company_id":          user.CompanyID,
				"allowed_company_ids": allowed,
				"lang":                user.Lang,
				"avatar_color":        user.AvatarColor,
			},
		},
	})
}

func Session(r *web.Request) *web.Response {
	env, ok := odoo.EnvFrom(r)
	if !ok {
		return web.JSON(map[string]any{"ok": false, "error": "unauthenticated"}).WithStatus(http.StatusUnauthorized)
	}

	type companyRow struct {
		ID       int64  `db:"id" json:"id"`
		Name     string `db:"name" json:"name"`
		Code     string `db:"code" json:"code"`
		Currency string `db:"currency" json:"currency"`
		Email    string `db:"email" json:"email"`
		Phone    string `db:"phone" json:"phone"`
		City     string `db:"city" json:"city"`
		Active   bool   `db:"active" json:"active"`
	}

	companies, _ := db.Select[companyRow](r, `
		SELECT id, name, COALESCE(code, '') AS code, COALESCE(currency, 'CNY') AS currency,
		       COALESCE(email, '') AS email, COALESCE(phone, '') AS phone, COALESCE(city, '') AS city, active
		FROM res_company
		WHERE active = true AND deleted_at IS NULL
		ORDER BY id ASC
	`)

	visible := companies
	if !env.IsSuperuser && len(env.AllowedCompanyIDs) > 0 {
		allowedSet := make(map[int64]bool, len(env.AllowedCompanyIDs))
		for _, id := range env.AllowedCompanyIDs {
			allowedSet[id] = true
		}
		visible = make([]companyRow, 0, len(companies))
		for _, c := range companies {
			if allowedSet[c.ID] {
				visible = append(visible, c)
			}
		}
	}

	k := services.From(r).Odoo
	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"uid":                 env.UID,
			"login":               env.UserLogin,
			"name":                env.UserName,
			"is_superuser":        env.IsSuperuser,
			"company_id":          env.CompanyID,
			"allowed_company_ids": env.AllowedCompanyIDs,
			"groups":              env.GroupXMLIDs,
			"lang":                env.Lang,
			"languages":           k.I18n.ListLanguages(),
			"translations":        k.I18n.Messages(env.Lang),
			"companies":           visible,
			"menus":               k.Registry.GetMenuTree(env),
			"actions":             k.Registry.ListActionsForEnv(env),
		},
	})
}
