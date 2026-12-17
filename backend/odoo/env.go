package odoo

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type envContextKey struct{}

// TokenPayload is encrypted with Laravel's AES-256-CBC + MAC encrypter (go.laravel.com/crypt).
type TokenPayload struct {
	UID int64 `json:"uid"`
	Exp int64 `json:"exp"`
}

func IssueToken(ctx context.Context, uid int64, ttl time.Duration) (string, error) {
	payload := TokenPayload{
		UID: uid,
		Exp: date.Now(ctx).Add(ttl).Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return crypt.EncryptString(ctx, string(raw))
}

func ParseToken(ctx context.Context, token string) (TokenPayload, error) {
	plain, err := crypt.DecryptString(ctx, token)
	if err != nil {
		return TokenPayload{}, err
	}
	var payload TokenPayload
	if err := json.Unmarshal([]byte(plain), &payload); err != nil {
		return TokenPayload{}, err
	}
	return payload, nil
}

func WithEnv(ctx context.Context, env *Env) context.Context {
	return context.WithValue(ctx, envContextKey{}, env)
}

func EnvFrom(ctx context.Context) (*Env, bool) {
	env, ok := ctx.Value(envContextKey{}).(*Env)
	return env, ok && env != nil
}

// Authenticate is a Laravel for Go web.Middleware that verifies Bearer tokens,
// loads res_users + RBAC res_groups, and resolves X-Company-Id / X-Allowed-Company-Ids headers.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	token := strings.TrimSpace(r.BearerToken())
	if token == "" {
		return web.JSON(map[string]any{"ok": false, "error": "missing Authorization Bearer token"}).
			WithStatus(http.StatusUnauthorized)
	}

	claims, err := ParseToken(r, token)
	if err != nil || claims.UID <= 0 || claims.Exp < date.Now(r).Unix() {
		return web.JSON(map[string]any{"ok": false, "error": "invalid or expired token"}).
			WithStatus(http.StatusUnauthorized)
	}

	type userRow struct {
		ID                int64  `db:"id"`
		Login             string `db:"login"`
		Name              string `db:"name"`
		IsSuperuser       bool   `db:"is_superuser"`
		Active            bool   `db:"active"`
		CompanyID         int64  `db:"company_id"`
		AllowedCompanyIDs string `db:"allowed_company_ids"`
		Lang              string `db:"lang"`
	}

	user, err := db.SelectOne[userRow](r,
		`SELECT id, login, name, is_superuser, active, company_id, COALESCE(allowed_company_ids::text, '[1]') AS allowed_company_ids, COALESCE(lang, 'en_US') AS lang
		 FROM res_users
		 WHERE id = ? AND deleted_at IS NULL`,
		claims.UID,
	)
	if err != nil || user.ID == 0 {
		return web.JSON(map[string]any{"ok": false, "error": "authenticated user not found"}).
			WithStatus(http.StatusUnauthorized)
	}
	if !user.Active {
		return web.JSON(map[string]any{"ok": false, "error": "user account is inactive"}).
			WithStatus(http.StatusForbidden)
	}

	type groupRow struct {
		ID    int64  `db:"id"`
		XMLID string `db:"xml_id"`
	}
	groups, _ := db.Select[groupRow](r, `
		SELECT g.id, g.xml_id
		FROM res_groups g
		INNER JOIN res_groups_users_rel rel ON rel.gid = g.id
		WHERE rel.uid = ? AND g.deleted_at IS NULL
	`, user.ID)

	groupIDs := make([]int64, 0, len(groups))
	groupXMLIDs := make([]string, 0, len(groups))
	for _, g := range groups {
		groupIDs = append(groupIDs, g.ID)
		groupXMLIDs = append(groupXMLIDs, g.XMLID)
	}

	var userAllowed []int64
	_ = json.Unmarshal([]byte(user.AllowedCompanyIDs), &userAllowed)
	if len(userAllowed) == 0 && user.CompanyID > 0 {
		userAllowed = []int64{user.CompanyID}
	}

	activeCompanyID := user.CompanyID
	if rawCID := strings.TrimSpace(r.Header.Get("X-Company-Id")); rawCID != "" {
		if cid, err := strconv.ParseInt(rawCID, 10, 64); err == nil && cid > 0 {
			if user.IsSuperuser || containsInt64(userAllowed, cid) {
				activeCompanyID = cid
			}
		}
	}

	allowedCompanies := userAllowed
	if rawAllowed := strings.TrimSpace(r.Header.Get("X-Allowed-Company-Ids")); rawAllowed != "" {
		var requested []int64
		for _, part := range strings.Split(rawAllowed, ",") {
			if cid, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && cid > 0 {
				if user.IsSuperuser || containsInt64(userAllowed, cid) {
					requested = append(requested, cid)
				}
			}
		}
		if len(requested) > 0 {
			allowedCompanies = requested
			if !containsInt64(allowedCompanies, activeCompanyID) {
				activeCompanyID = allowedCompanies[0]
			}
		}
	}

	activeLang := strings.TrimSpace(user.Lang)
	if activeLang == "" {
		activeLang = "en_US"
	}
	if headerLang := strings.TrimSpace(r.Header.Get("X-Lang")); headerLang != "" {
		activeLang = headerLang
	}

	env := &Env{
		Ctx:               r.Context(),
		UID:               user.ID,
		UserLogin:         user.Login,
		UserName:          user.Name,
		IsSuperuser:       user.IsSuperuser,
		CompanyID:         activeCompanyID,
		AllowedCompanyIDs: allowedCompanies,
		GroupIDs:          groupIDs,
		GroupXMLIDs:       groupXMLIDs,
		Lang:              activeLang,
	}

	return next(r.WithContext(WithEnv(r.Context(), env)))
}

func containsInt64(list []int64, target int64) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
