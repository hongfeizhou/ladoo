package crm

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/odoo"
)

type Addon struct{}

func New() *Addon { return &Addon{} }

func (a *Addon) Manifest() odoo.Manifest {
	return odoo.Manifest{
		Name:        "crm",
		Title:       "CRM Pipeline & Leads",
		Version:     "1.1.0",
		Category:    "Sales / CRM",
		Source:      "official",
		Tags:        []string{"crm", "erp", "workflow", "kanban", "sales"},
		Summary:     "Official CRM addon: lead/opportunity conversion, stages & sales teams, one-click quotation bridge (sale_crm), Kanban drag-and-drop & durable approvals",
		Description: "Full Odoo-style CRM addon: crm.stage, crm.team, crm.lead (lead/opportunity conversion, won/lost, quotation generation).",
		Author:      "Ladoo Official",
		Depends:     []string{"base"},
		AutoInstall: true,
		Application: true,
		Icon:        "kanban",
		Color:       "#B45309",
	}
}

func (a *Addon) Models() []*odoo.ModelSpec {
	return []*odoo.ModelSpec{
		{
			Name:        "crm.stage",
			TableName:   "crm_stage",
			Description: "CRM Stages",
			RecName:     "name",
			Order:       "sequence asc, id asc",
			AuditTrack:  true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "sequence", Label: "Sequence", Type: odoo.FieldInteger, Store: true, Default: 10, Sortable: true},
				{Name: "name", Label: "Stage Name", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "code", Label: "Stage Code", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "probability", Label: "Default Probability (%)", Type: odoo.FieldInteger, Store: true, Default: 20},
				{Name: "is_won", Label: "Is Won Stage", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "fold", Label: "Folded in Kanban", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "crm.team",
			TableName:    "crm_team",
			Description:  "Sales Teams",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "name", Label: "Team Name", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "code", Label: "Team Code", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "leader_name", Label: "Team Leader", Type: odoo.FieldChar, Store: true},
				{Name: "invoiced_target", Label: "Invoicing Target", Type: odoo.FieldMonetary, Store: true, Default: 0.0, Sortable: true},
				{Name: "company_id", Label: "Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "crm.lead",
			TableName:    "crm_lead",
			Description:  "Leads & Opportunities",
			RecName:      "name",
			Order:        "id desc",
			MultiCompany: true,
			AuditTrack:   true,
			StateField:   "stage",
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "Opportunity", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{
					Name: "lead_type", Label: "Type", Type: odoo.FieldSelection, Store: true, Default: "opportunity", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "lead", Label: "Lead", Color: "slate"},
						{Key: "opportunity", Label: "Opportunity", Color: "indigo"},
					},
				},
				{Name: "partner_name", Label: "Customer", Type: odoo.FieldChar, Store: true, Sortable: true, Searchable: true},
				{Name: "partner_id", Label: "Contact", Type: odoo.FieldMany2One, Relation: "res.partner", Store: true},
				{Name: "team_id", Label: "Sales Team", Type: odoo.FieldMany2One, Relation: "crm.team", Store: true},
				{Name: "email_from", Label: "Email", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "phone", Label: "Phone", Type: odoo.FieldChar, Store: true},
				{
					Name: "stage", Label: "Stage", Type: odoo.FieldSelection, Store: true, Default: "new", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "new", Label: "New", Color: "slate"},
						{Key: "qualified", Label: "Qualified", Color: "blue"},
						{Key: "proposition", Label: "Proposition", Color: "amber"},
						{Key: "won", Label: "Won", Color: "emerald"},
						{Key: "lost", Label: "Lost", Color: "rose"},
					},
				},
				{Name: "expected_revenue", Label: "Expected Revenue", Type: odoo.FieldMonetary, Store: true, Default: 0.0, Sortable: true},
				{Name: "probability", Label: "Probability (%)", Type: odoo.FieldInteger, Store: true, Default: 20, Sortable: true},
				{
					Name: "weighted_revenue", Label: "Weighted Revenue", Type: odoo.FieldMonetary, Readonly: true, Store: false,
					Depends:     []string{"expected_revenue", "probability"},
					ComputeExpr: "round2(expected_revenue * probability / 100)",
				},
				{
					Name: "priority", Label: "Priority", Type: odoo.FieldSelection, Store: true, Default: "medium", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "low", Label: "Low", Color: "slate"},
						{Key: "medium", Label: "Medium", Color: "amber"},
						{Key: "high", Label: "High", Color: "rose"},
					},
				},
				{Name: "date_deadline", Label: "Expected Closing", Type: odoo.FieldChar, Store: true, Sortable: true},
				{Name: "quotation_count", Label: "Quotations", Type: odoo.FieldInteger, Readonly: true, Store: true, Default: 0},
				{Name: "lost_reason", Label: "Lost Reason", Type: odoo.FieldChar, Store: true},
				{Name: "tag", Label: "Tag", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "description", Label: "Internal Notes & Plan", Type: odoo.FieldText, Store: true},
				{Name: "user_id", Label: "Salesperson", Type: odoo.FieldMany2One, Relation: "res.users", Store: true},
				{Name: "company_id", Label: "Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
			Workflow: []odoo.StateAction{
				{Name: "action_convert_opportunity", Label: "Convert to Opportunity", FromStates: []string{"new"}, ToState: "qualified", Style: "primary"},
				{Name: "action_new_quotation", Label: "New Quotation", FromStates: []string{"new", "qualified", "proposition"}, ToState: "proposition", Style: "primary"},
				{Name: "action_propose", Label: "Send Proposition", FromStates: []string{"qualified"}, ToState: "proposition", Style: "secondary"},
				{Name: "action_set_won", Label: "Mark Won", FromStates: []string{"new", "qualified", "proposition"}, ToState: "won", Style: "success"},
				{Name: "action_set_lost", Label: "Mark Lost", FromStates: []string{"new", "qualified", "proposition"}, ToState: "lost", Style: "danger"},
				{Name: "action_reopen", Label: "Restore", FromStates: []string{"lost"}, ToState: "new", Style: "secondary"},
			},
			Hooks: &odoo.ModelHooks{
				AfterWrite: func(ctx context.Context, env *odoo.Env, ids []int64, vals map[string]any) error {
					stage, ok := vals["stage"]
					if !ok {
						return nil
					}
					if hasMsg, _ := schema.HasTable(ctx, "mail_message"); !hasMsg {
						return nil
					}
					author, uid := actorFrom(env)
					for _, id := range ids {
						_, _ = db.Exec(ctx, `
							INSERT INTO mail_message (model, res_id, author_name, author_uid, message_type, body, created_at, updated_at)
							VALUES ('crm.lead', ?, ?, ?, 'notification', ?, NOW(), NOW())
						`, id, author, uid, fmt.Sprintf("商机阶段已变更为 [%v]", stage))
					}
					return nil
				},
				Actions: map[string]odoo.ActionFunc{
					"action_convert_opportunity": actionConvertOpportunity,
					"action_set_won":             actionSetWon,
					"action_set_lost":            actionSetLost,
					"action_new_quotation":       actionNewQuotation,
				},
			},
		},
	}
}

func actionConvertOpportunity(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actorFrom(env)
	for _, id := range ids {
		_, err := db.Exec(ctx, `
			UPDATE crm_lead
			SET lead_type = 'opportunity', stage = 'qualified', probability = GREATEST(probability, 35), write_uid = ?, updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`, uid, id)
		if err != nil {
			return nil, err
		}
		logChatter(ctx, "crm.lead", id, author, uid, "已将线索转化为正式商机（stage=qualified, probability>=35%）。")
	}
	return map[string]any{"action": "action_convert_opportunity", "affected": len(ids)}, nil
}

func actionSetWon(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actorFrom(env)
	for _, id := range ids {
		_, err := db.Exec(ctx, `
			UPDATE crm_lead
			SET stage = 'won', probability = 100, lost_reason = NULL, write_uid = ?, updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`, uid, id)
		if err != nil {
			return nil, err
		}
		logChatter(ctx, "crm.lead", id, author, uid, "恭喜！商机已标记为赢单成交（probability=100%）。")
	}
	return map[string]any{"action": "action_set_won", "to_state": "won", "affected": len(ids)}, nil
}

func actionSetLost(ctx context.Context, env *odoo.Env, ids []int64, kwargs map[string]any) (any, error) {
	author, uid := actorFrom(env)
	reason := "客户预算或选型调整"
	if r, ok := kwargs["lost_reason"].(string); ok && r != "" {
		reason = r
	}
	for _, id := range ids {
		_, err := db.Exec(ctx, `
			UPDATE crm_lead
			SET stage = 'lost', probability = 0, lost_reason = ?, write_uid = ?, updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`, reason, uid, id)
		if err != nil {
			return nil, err
		}
		logChatter(ctx, "crm.lead", id, author, uid, fmt.Sprintf("商机已标记为丢单（原因：%s）。", reason))
	}
	return map[string]any{"action": "action_set_lost", "to_state": "lost", "affected": len(ids)}, nil
}

// actionNewQuotation implements Odoo's sale_crm bridge: creates a linked sale.order from a crm.lead.
func actionNewQuotation(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("lead id is required")
	}
	if hasSale, _ := schema.HasTable(ctx, "sale_order"); !hasSale {
		return nil, fmt.Errorf("sale module tables are not migrated yet")
	}

	leadID := ids[0]
	type leadRow struct {
		ID              int64   `db:"id"`
		Name            string  `db:"name"`
		PartnerID       *int64  `db:"partner_id"`
		PartnerName     string  `db:"partner_name"`
		TeamID          *int64  `db:"team_id"`
		ExpectedRevenue float64 `db:"expected_revenue"`
		CompanyID       int64   `db:"company_id"`
	}
	lead, err := db.SelectOne[leadRow](ctx, `
		SELECT id, name, partner_id, COALESCE(partner_name, '') AS partner_name, team_id,
		       COALESCE(expected_revenue, 0) AS expected_revenue, COALESCE(company_id, 1) AS company_id
		FROM crm_lead WHERE id = ? AND deleted_at IS NULL
	`, leadID)
	if err != nil || lead.ID == 0 {
		return nil, fmt.Errorf("crm.lead #%d not found", leadID)
	}

	author, uid := actorFrom(env)
	var seq int64
	_ = db.From(ctx).QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM sale_order`).Scan(&seq)
	orderName := fmt.Sprintf("SO%d-%04d", time.Now().Year(), seq)
	today := time.Now().Format("2006-01-02")
	validity := time.Now().AddDate(0, 0, 30).Format("2006-01-02")

	untaxed := lead.ExpectedRevenue
	tax := untaxed * 0.13
	total := untaxed + tax

	var orderID int64
	err = db.From(ctx).QueryRowContext(ctx, `
		INSERT INTO sale_order (name, partner_id, partner_name, opportunity_id, team_id, state, date_order, validity_date,
			payment_term, currency, amount_untaxed, amount_tax, amount_total, note, user_id, company_id, active, create_uid, write_uid, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'draft', $6, $7, '30天账期', 'CNY', $8, $9, $10, $11, $12, $13, true, $12, $12, NOW(), NOW())
		RETURNING id
	`, orderName, lead.PartnerID, lead.PartnerName, lead.ID, lead.TeamID, today, validity,
		untaxed, tax, total, fmt.Sprintf("由商机 [%s] 自动生成的销售报价单。", lead.Name), uid, lead.CompanyID).Scan(&orderID)
	if err != nil {
		return nil, err
	}

	// Create an initial sale_order_line mirroring the opportunity's scope & revenue.
	if untaxed > 0 {
		_, _ = db.Exec(ctx, `
			INSERT INTO sale_order_line (order_id, sequence, name, product_uom_qty, uom_name, price_unit, discount, tax_rate,
				price_subtotal, price_tax, price_total, company_id, create_uid, write_uid, created_at, updated_at)
			VALUES (?, 10, ?, 1, '套', ?, 0, 13, ?, ?, ?, ?, ?, ?, NOW(), NOW())
		`, orderID, lead.Name, untaxed, untaxed, tax, total, lead.CompanyID, uid, uid)
	}

	// Advance lead to proposition stage and increment quotation_count.
	_, _ = db.Exec(ctx, `
		UPDATE crm_lead
		SET stage = CASE WHEN stage IN ('new', 'qualified') THEN 'proposition' ELSE stage END,
		    lead_type = 'opportunity',
		    quotation_count = COALESCE(quotation_count, 0) + 1,
		    write_uid = ?,
		    updated_at = NOW()
		WHERE id = ?
	`, uid, lead.ID)

	logChatter(ctx, "crm.lead", lead.ID, author, uid, fmt.Sprintf("已由商机生成销售报价单 [%s]（含税总额 ¥%.0f）。", orderName, total))
	logChatter(ctx, "sale.order", orderID, author, uid, fmt.Sprintf("报价单已创建，关联商机 #%d [%s]。", lead.ID, lead.Name))

	return map[string]any{
		"action":      "action_new_quotation",
		"open_action": "sale.action_orders",
		"open_model":  "sale.order",
		"open_id":     orderID,
		"order_name":  orderName,
	}, nil
}

func actorFrom(env *odoo.Env) (string, int64) {
	if env == nil {
		return "System", 0
	}
	return env.UserName, env.UID
}

func logChatter(ctx context.Context, model string, resID int64, author string, uid int64, body string) {
	if ok, _ := schema.HasTable(ctx, "mail_message"); !ok {
		return
	}
	_, _ = db.Exec(ctx, `
		INSERT INTO mail_message (model, res_id, author_name, author_uid, message_type, body, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'notification', ?, NOW(), NOW())
	`, model, resID, author, uid, body)
}

func (a *Addon) Views() []odoo.ViewSpec {
	return []odoo.ViewSpec{
		{
			XMLID: "crm.view_lead_kanban", Name: "crm.lead.kanban", Model: "crm.lead", Type: odoo.ViewKanban, Priority: 10,
			Arch: map[string]any{
				"group_by":     "stage",
				"sum_field":    "expected_revenue",
				"title_field":  "name",
				"badge_field":  "priority",
				"amount_field": "expected_revenue",
				"card_fields":  []string{"partner_name", "tag", "probability", "date_deadline"},
				"draggable":    true,
			},
		},
		{
			XMLID: "crm.view_lead_list", Name: "crm.lead.list", Model: "crm.lead", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{
				"columns": []string{"name", "lead_type", "partner_name", "stage", "expected_revenue", "probability", "weighted_revenue", "quotation_count", "priority", "date_deadline", "company_id"},
				"filters": []map[string]any{
					{"name": "opportunities", "label": "Opportunities", "domain": []any{[]any{"lead_type", "=", "opportunity"}}},
					{"name": "leads", "label": "Leads", "domain": []any{[]any{"lead_type", "=", "lead"}}},
					{"name": "open", "label": "Open", "domain": []any{[]any{"stage", "in", []any{"new", "qualified", "proposition"}}}},
					{"name": "won", "label": "Won", "domain": []any{[]any{"stage", "=", "won"}}},
					{"name": "high_priority", "label": "High Priority", "domain": []any{[]any{"priority", "=", "high"}}},
				},
			},
		},
		{
			XMLID: "crm.view_lead_form", Name: "crm.lead.form", Model: "crm.lead", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field":    "name",
				"subtitle_field": "partner_name",
				"statusbar":      "stage",
				"groups": []map[string]any{
					{"title": "Customer & Revenue", "fields": []string{"lead_type", "partner_name", "email_from", "phone", "expected_revenue", "probability", "weighted_revenue", "date_deadline"}},
					{"title": "Pipeline & Ownership", "fields": []string{"stage", "priority", "tag", "quotation_count", "lost_reason", "company_id", "active"}},
				},
				"tabs": []map[string]any{
					{"title": "Internal Notes & Plan", "fields": []string{"description"}},
				},
				"chatter": true,
			},
		},
		{
			XMLID: "crm.view_team_list", Name: "crm.team.list", Model: "crm.team", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"code", "name", "leader_name", "invoiced_target", "company_id", "active"}},
		},
		{
			XMLID: "crm.view_team_form", Name: "crm.team.form", Model: "crm.team", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Team Details", "fields": []string{"code", "leader_name", "invoiced_target"}},
					{"title": "Company & Status", "fields": []string{"company_id", "active"}},
				},
			},
		},
		{
			XMLID: "crm.view_stage_list", Name: "crm.stage.list", Model: "crm.stage", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"sequence", "code", "name", "probability", "is_won", "fold", "active"}},
		},
		{
			XMLID: "crm.view_stage_form", Name: "crm.stage.form", Model: "crm.stage", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Stage Definition", "fields": []string{"sequence", "code", "probability"}},
					{"title": "Kanban Options", "fields": []string{"is_won", "fold", "active"}},
				},
			},
		},
	}
}

func (a *Addon) Actions() []odoo.ActionSpec {
	return []odoo.ActionSpec{
		{
			XMLID:     "crm.action_pipeline",
			Name:      "Pipeline",
			ResModel:  "crm.lead",
			ViewModes: []odoo.ViewType{odoo.ViewKanban, odoo.ViewList, odoo.ViewForm},
			Help:      "Drag opportunity cards across stages, create quotations in one click, or launch durable approval workflows.",
		},
		{
			XMLID:     "crm.action_leads",
			Name:      "Leads",
			ResModel:  "crm.lead",
			ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm},
			Domain:    []any{[]any{"lead_type", "=", "lead"}},
		},
		{
			XMLID:     "crm.action_teams",
			Name:      "Sales Teams",
			ResModel:  "crm.team",
			ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm},
		},
		{
			XMLID:     "crm.action_stages",
			Name:      "Stages",
			ResModel:  "crm.stage",
			ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm},
		},
	}
}

func (a *Addon) Menus() []odoo.MenuSpec {
	return []odoo.MenuSpec{
		{XMLID: "crm.menu_root", Name: "CRM", ActionXMLID: "crm.action_pipeline", Sequence: 20, Icon: "kanban", WebIconColor: "#B45309"},
		{XMLID: "crm.menu_pipeline", Name: "Pipeline", ParentXMLID: "crm.menu_root", ActionXMLID: "crm.action_pipeline", Sequence: 10},
		{XMLID: "crm.menu_leads", Name: "Leads", ParentXMLID: "crm.menu_root", ActionXMLID: "crm.action_leads", Sequence: 20},
		{XMLID: "crm.menu_teams", Name: "Sales Teams", ParentXMLID: "crm.menu_root", ActionXMLID: "crm.action_teams", Sequence: 30},
		{XMLID: "crm.menu_stages", Name: "Stages", ParentXMLID: "crm.menu_root", ActionXMLID: "crm.action_stages", Sequence: 40, Groups: []string{"base.group_system"}},
	}
}

func (a *Addon) AccessRules() []odoo.AccessRuleSpec {
	return []odoo.AccessRuleSpec{
		{XMLID: "crm.acl_lead_user", Name: "crm.lead internal user", Model: "crm.lead", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "crm.acl_lead_mgr", Name: "crm.lead sales manager", Model: "crm.lead", GroupXMLID: "crm.group_sales_manager", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "crm.acl_team_user", Name: "crm.team read", Model: "crm.team", GroupXMLID: "base.group_user", PermRead: true},
		{XMLID: "crm.acl_team_mgr", Name: "crm.team manager", Model: "crm.team", GroupXMLID: "crm.group_sales_manager", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "crm.acl_stage_user", Name: "crm.stage read", Model: "crm.stage", GroupXMLID: "base.group_user", PermRead: true},
		{XMLID: "crm.acl_stage_sys", Name: "crm.stage admin", Model: "crm.stage", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
	}
}

func (a *Addon) RecordRules() []odoo.RecordRuleSpec {
	return []odoo.RecordRuleSpec{
		{
			XMLID:  "crm.rule_lead_multi_company",
			Name:   "CRM 商机多公司隔离规则",
			Model:  "crm.lead",
			Global: true,
			DomainForce: []any{
				"|",
				[]any{"company_id", "=", nil},
				[]any{"company_id", "in", "$company.allowed_ids"},
			},
			PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
		},
		{
			XMLID:  "crm.rule_team_multi_company",
			Name:   "CRM 销售团队多公司隔离规则",
			Model:  "crm.team",
			Global: true,
			DomainForce: []any{
				"|",
				[]any{"company_id", "=", nil},
				[]any{"company_id", "in", "$company.allowed_ids"},
			},
			PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
		},
	}
}

func (a *Addon) SeedData(ctx context.Context, env *odoo.Env) error {
	if ok, _ := schema.HasTable(ctx, "crm_stage"); ok {
		_, _ = db.Exec(ctx, `
			INSERT INTO crm_stage (sequence, name, code, probability, is_won, fold, active, created_at, updated_at)
			VALUES
				(10, '新建线索', 'new', 15, false, false, true, NOW(), NOW()),
				(20, '已确认需求', 'qualified', 40, false, false, true, NOW(), NOW()),
				(30, '方案报价', 'proposition', 70, false, false, true, NOW(), NOW()),
				(40, '赢单成交', 'won', 100, true, false, true, NOW(), NOW()),
				(50, '已丢单', 'lost', 0, false, true, true, NOW(), NOW())
			ON CONFLICT (code) DO NOTHING
		`)
	}

	if ok, _ := schema.HasTable(ctx, "crm_team"); ok {
		_, _ = db.Exec(ctx, `
			INSERT INTO crm_team (id, name, code, leader_name, invoiced_target, company_id, active, created_at, updated_at)
			VALUES
				(1, '华东大客户团队', 'TEAM-EAST', '陈明 (Admin)', 2000000, 1, true, NOW(), NOW()),
				(2, '华南跨境行业线', 'TEAM-SOUTH', '林悦 (华南业务)', 1500000, 2, true, NOW(), NOW())
			ON CONFLICT (code) DO NOTHING
		`)
		_, _ = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('crm_team', 'id'), COALESCE((SELECT MAX(id) FROM crm_team), 1))`)
	}

	if ok, _ := schema.HasTable(ctx, "crm_lead"); !ok {
		return nil
	}
	count, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM crm_lead`)
	if count > 0 {
		return nil
	}
	_, _ = db.Exec(ctx, `
		INSERT INTO crm_lead (name, lead_type, partner_name, team_id, email_from, phone, stage, expected_revenue, probability, priority, date_deadline, quotation_count, tag, description, user_id, company_id, active, created_at, updated_at)
		VALUES
			('星辰智造 ERP 私有化集群部署', 'opportunity', '星辰智造科技有限公司', 1, 'zhou.yh@xingchen.cn', '138-0021-4420', 'proposition', 480000, 75, 'high', '2027-01-15', 1, '制造业', '客户需要多工厂库存协同 + Go 高并发持久审批流替代原有旧系统。', 1, 1, true, NOW(), NOW()),
			('昆仑精密 MES 接口与采购协同', 'opportunity', '昆仑精密部件厂', 1, 'supply@kunlun-parts.cn', '0512-6290-3311', 'qualified', 220000, 50, 'medium', '2027-01-30', 0, '供应链', '已完成首轮技术架构对接，下周演示动态视图与销售报价模块。', 1, 1, true, NOW(), NOW()),
			('华东工业物联网数据中台', 'lead', '申通智联设备', 1, 'cto@st-iot.cn', '021-6011-7721', 'new', 160000, 20, 'medium', '2027-02-20', 0, 'IoT', '官网线索接入，待转化为正式商机。', 1, 1, true, NOW(), NOW()),
			('大湾区跨境云仓 OMS/WMS 一体化', 'opportunity', '大湾区跨境云仓集团', 2, 'xu.jh@gba-cloud.cn', '139-2280-7715', 'won', 650000, 100, 'high', '2026-12-28', 1, '跨境电商', '已签署正式合同并确认销售订单。', 2, 2, true, NOW(), NOW()),
			('深圳跨境独立站多币种财务对接', 'opportunity', '海帆出海贸易', 2, 'finance@haifan.io', '0755-8832-1190', 'qualified', 195000, 45, 'high', '2027-01-25', 0, '财务自动化', '需求明确：需要多公司报表合并与权限隔离。', 2, 2, true, NOW(), NOW())
	`)
	return nil
}
