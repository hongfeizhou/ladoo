package workflows

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

type ApprovalDecision struct {
	Approved     bool   `json:"approved"`
	ApproverName string `json:"approver_name"`
	Comment      string `json:"comment,omitempty"`
}

// LeadApprovalToken builds the typed workflow resume token for a given CRM lead.
func LeadApprovalToken(leadID int64) workflow.Token[ApprovalDecision] {
	return workflow.Token[ApprovalDecision](fmt.Sprintf("crm.lead.%d.approval", leadID))
}

// ApproveLead is a Laravel for Go Durable Workflow for multi-day deal approval.
// It survives process restarts and deploys while waiting up to 72 hours for a manager's decision.
type ApproveLead struct {
	LeadID        int64  `json:"lead_id"`
	RequesterName string `json:"requester_name"`
}

func (ApproveLead) WorkflowName() string {
	return "odoo.crm.approve_lead"
}

func (a ApproveLead) Handle(run *workflow.Run) (string, error) {
	run.SetAttribute("model", "crm.lead")
	run.SetAttribute("res_id", fmt.Sprintf("%d", a.LeadID))
	run.SetAttribute("phase", "awaiting_approval")

	if err := run.Do("log approval request", a.logChatter(
		fmt.Sprintf("已发起持久化审批流程（Run %s），等待销售经理审批（72小时内有效）。", run.ID()),
	)); err != nil {
		return "", err
	}

	decision, decided, err := run.WaitWithin(LeadApprovalToken(a.LeadID), 72*time.Hour)
	if err != nil {
		return "", err
	}

	if !decided {
		run.SetAttribute("phase", "escalated")
		if err := run.Do("log timeout escalation", a.logChatter("审批超过 72 小时未响应，工作流已自动升级提醒。")); err != nil {
			return "", err
		}
		return "escalated", nil
	}

	if decision.Approved {
		run.SetAttribute("phase", "approved")
		if err := run.Do("mark lead won", a.markWon); err != nil {
			return "", err
		}
		note := fmt.Sprintf("审批已通过（审批人：%s），商机已自动流转至 [won]。", decision.ApproverName)
		if decision.Comment != "" {
			note += " 意见：" + decision.Comment
		}
		if err := run.Do("log approved", a.logChatter(note)); err != nil {
			return "", err
		}
		return "approved", nil
	}

	run.SetAttribute("phase", "rejected")
	note := fmt.Sprintf("审批被驳回（审批人：%s）。", decision.ApproverName)
	if decision.Comment != "" {
		note += " 原因：" + decision.Comment
	}
	if err := run.Do("log rejected", a.logChatter(note)); err != nil {
		return "", err
	}
	return "rejected", nil
}

func (a ApproveLead) markWon(ctx context.Context) error {
	_, err := db.Exec(ctx, `UPDATE crm_lead SET stage = 'won', probability = 100, updated_at = NOW() WHERE id = ?`, a.LeadID)
	return err
}

func (a ApproveLead) logChatter(body string) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			INSERT INTO mail_message (model, res_id, author_name, message_type, body, created_at, updated_at)
			VALUES ('crm.lead', ?, ?, 'notification', ?, NOW(), NOW())
		`, a.LeadID, a.RequesterName, body)
		return err
	}
}
