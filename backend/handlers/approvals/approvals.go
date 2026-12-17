package approvals

import (
	"fmt"
	"net/http"

	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/odoo"
	"app/workflows"
)

// Store starts a durable Laravel for Go approval workflow for a CRM lead (idempotent via StartOnce).
func Store(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	leadID, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid lead id"}).WithStatus(http.StatusBadRequest)
	}

	key := fmt.Sprintf("crm.lead.%d.approval", leadID)
	started, err := workflow.StartOnce(r, key, workflows.ApproveLead{
		LeadID:        leadID,
		RequesterName: env.UserName,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"run_id":  started.ID,
			"outcome": started.Outcome,
			"lead_id": leadID,
		},
	}).WithStatus(http.StatusAccepted)
}

type decideInput struct {
	Approved bool   `json:"approved"`
	Comment  string `json:"comment"`
}

// Decide resumes a suspended ApproveLead durable workflow run with an approval/rejection decision.
func Decide(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("crm.group_sales_manager")) {
		return web.JSON(map[string]any{"ok": false, "error": "only Sales Managers can decide approvals"}).
			WithStatus(http.StatusForbidden)
	}

	leadID, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid lead id"}).WithStatus(http.StatusBadRequest)
	}
	req, err := r.JSON[decideInput]()
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid decision payload"}).WithStatus(http.StatusBadRequest)
	}

	resumed, err := workflow.Resume(r, workflows.LeadApprovalToken(leadID), workflows.ApprovalDecision{
		Approved:     req.Approved,
		ApproverName: env.UserName,
		Comment:      req.Comment,
	})
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		return web.JSON(map[string]any{"ok": false, "error": "no pending approval workflow for this lead"}).
			WithStatus(http.StatusNotFound)
	}

	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"resumed":  resumed,
			"approved": req.Approved,
			"lead_id":  leadID,
		},
	})
}

// StoreSale starts a durable approval workflow for a sale.order.
func StoreSale(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	orderID, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid order id"}).WithStatus(http.StatusBadRequest)
	}

	key := fmt.Sprintf("sale.order.%d.approval", orderID)
	started, err := workflow.StartOnce(r, key, workflows.ApproveSaleOrder{
		OrderID:       orderID,
		RequesterName: env.UserName,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"run_id":   started.ID,
			"outcome":  started.Outcome,
			"order_id": orderID,
		},
	}).WithStatus(http.StatusAccepted)
}

// DecideSale resumes a suspended ApproveSaleOrder durable workflow run.
func DecideSale(r *web.Request) *web.Response {
	env, _ := odoo.EnvFrom(r)
	if env == nil || (!env.IsSuperuser && !env.HasGroup("crm.group_sales_manager")) {
		return web.JSON(map[string]any{"ok": false, "error": "only Sales Managers can decide order approvals"}).
			WithStatus(http.StatusForbidden)
	}

	orderID, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid order id"}).WithStatus(http.StatusBadRequest)
	}
	req, err := r.JSON[decideInput]()
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "invalid decision payload"}).WithStatus(http.StatusBadRequest)
	}

	resumed, err := workflow.Resume(r, workflows.SaleOrderApprovalToken(orderID), workflows.ApprovalDecision{
		Approved:     req.Approved,
		ApproverName: env.UserName,
		Comment:      req.Comment,
	})
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		return web.JSON(map[string]any{"ok": false, "error": "no pending approval workflow for this order"}).
			WithStatus(http.StatusNotFound)
	}

	return web.JSON(map[string]any{
		"ok": true,
		"data": map[string]any{
			"resumed":  resumed,
			"approved": req.Approved,
			"order_id": orderID,
		},
	})
}
