package workflows

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

// SaleOrderApprovalToken builds the typed workflow resume token for a given sale.order.
func SaleOrderApprovalToken(orderID int64) workflow.Token[ApprovalDecision] {
	return workflow.Token[ApprovalDecision](fmt.Sprintf("sale.order.%d.approval", orderID))
}

// ApproveSaleOrder is a Laravel for Go Durable Workflow for high-value sales quotation approval.
type ApproveSaleOrder struct {
	OrderID       int64  `json:"order_id"`
	RequesterName string `json:"requester_name"`
}

func (ApproveSaleOrder) WorkflowName() string {
	return "odoo.sale.approve_order"
}

func (a ApproveSaleOrder) Handle(run *workflow.Run) (string, error) {
	run.SetAttribute("model", "sale.order")
	run.SetAttribute("res_id", fmt.Sprintf("%d", a.OrderID))
	run.SetAttribute("phase", "awaiting_approval")

	if err := run.Do("log sale approval request", a.logChatter(
		fmt.Sprintf("已发起销售订单持久化审批（Run %s），等待审批决策（72小时内有效）。", run.ID()),
	)); err != nil {
		return "", err
	}

	decision, decided, err := run.WaitWithin(SaleOrderApprovalToken(a.OrderID), 72*time.Hour)
	if err != nil {
		return "", err
	}

	if !decided {
		run.SetAttribute("phase", "escalated")
		if err := run.Do("log sale timeout", a.logChatter("销售订单审批超时（72小时未响应），工作流已自动升级提醒。")); err != nil {
			return "", err
		}
		return "escalated", nil
	}

	if decision.Approved {
		run.SetAttribute("phase", "approved")
		if err := run.Do("confirm sale order", a.confirmOrder); err != nil {
			return "", err
		}
		note := fmt.Sprintf("订单审批已通过（审批人：%s），订单已自动确认为销售订单 [sale]。", decision.ApproverName)
		if decision.Comment != "" {
			note += " 意见：" + decision.Comment
		}
		if err := run.Do("log sale approved", a.logChatter(note)); err != nil {
			return "", err
		}
		return "approved", nil
	}

	run.SetAttribute("phase", "rejected")
	note := fmt.Sprintf("订单审批被驳回（审批人：%s）。", decision.ApproverName)
	if decision.Comment != "" {
		note += " 原因：" + decision.Comment
	}
	if err := run.Do("log sale rejected", a.logChatter(note)); err != nil {
		return "", err
	}
	return "rejected", nil
}

func (a ApproveSaleOrder) confirmOrder(ctx context.Context) error {
	if _, err := db.Exec(ctx, `UPDATE sale_order SET state = 'sale', updated_at = NOW() WHERE id = ? AND state IN ('draft', 'sent')`, a.OrderID); err != nil {
		return err
	}
	type oppRef struct {
		OpportunityID *int64 `db:"opportunity_id"`
	}
	ref, err := db.SelectOne[oppRef](ctx, `SELECT opportunity_id FROM sale_order WHERE id = ?`, a.OrderID)
	if err == nil && ref.OpportunityID != nil && *ref.OpportunityID > 0 {
		_, _ = db.Exec(ctx, `UPDATE crm_lead SET stage = 'won', probability = 100, updated_at = NOW() WHERE id = ?`, *ref.OpportunityID)
	}
	return nil
}

func (a ApproveSaleOrder) logChatter(body string) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			INSERT INTO mail_message (model, res_id, author_name, message_type, body, created_at, updated_at)
			VALUES ('sale.order', ?, ?, 'notification', ?, NOW(), NOW())
		`, a.OrderID, a.RequesterName, body)
		return err
	}
}
