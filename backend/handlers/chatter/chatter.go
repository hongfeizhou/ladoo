package chatter

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/odoo"
	"app/services"
)

type messageRow struct {
	ID          int64     `db:"id" json:"id"`
	Model       string    `db:"model" json:"model"`
	ResID       int64     `db:"res_id" json:"res_id"`
	AuthorName  string    `db:"author_name" json:"author_name"`
	AuthorUID   *int64    `db:"author_uid" json:"author_uid"`
	MessageType string    `db:"message_type" json:"message_type"`
	Body        string    `db:"body" json:"body"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	resID, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid record id"}).WithStatus(http.StatusBadRequest)
	}
	if err := services.From(r).Odoo.Guard.CheckAccess(env, modelName, odoo.OpRead); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusForbidden)
	}

	messages, err := db.Select[messageRow](r, `
		SELECT id, model, res_id, author_name, author_uid, message_type, body, created_at
		FROM mail_message
		WHERE model = ? AND res_id = ?
		ORDER BY id DESC
		LIMIT 50
	`, modelName, resID)
	if err != nil {
		messages = []messageRow{}
	}
	return web.JSON(map[string]any{"ok": true, "data": messages})
}

type storeInput struct {
	Body        string `json:"body"`
	MessageType string `json:"message_type"`
}

func Store(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	modelName := r.PathValue("model")
	resID, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid record id"}).WithStatus(http.StatusBadRequest)
	}
	if err := services.From(r).Odoo.Guard.CheckAccess(env, modelName, odoo.OpWrite); err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(http.StatusForbidden)
	}

	req, err := r.JSON[storeInput]()
	if err != nil || strings.TrimSpace(req.Body) == "" {
		return web.JSON(map[string]any{"ok": false, "error": "message body is required"}).WithStatus(http.StatusBadRequest)
	}
	msgType := req.MessageType
	if msgType == "" {
		msgType = "comment"
	}

	var msgID int64
	err = db.From(r).QueryRowContext(r, `
		INSERT INTO mail_message (model, res_id, author_name, author_uid, message_type, body, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id
	`, modelName, resID, env.UserName, env.UID, msgType, strings.TrimSpace(req.Body)).Scan(&msgID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"ok": true,
		"data": map[string]any{
			"id":           msgID,
			"model":        modelName,
			"res_id":       resID,
			"author_name":  env.UserName,
			"author_uid":   env.UID,
			"message_type": msgType,
			"body":         strings.TrimSpace(req.Body),
		},
	})
}
