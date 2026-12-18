package sale

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/odoo"
)

// Addon implements Odoo's official Sales Management module (product.template, sale.order, sale.order.line).
type Addon struct{}

func New() *Addon { return &Addon{} }

func (a *Addon) Manifest() odoo.Manifest {
	return odoo.Manifest{
		Name:        "sale",
		Title:       "Sales Management",
		Version:     "1.0.0",
		Category:    "Sales / ERP",
		Source:      "official",
		Tags:        []string{"sale", "erp", "crm", "quotation", "workflow"},
		Summary:     "Official Sales addon: product catalog (product.template), quotations & orders (sale.order), auto-computed order lines (sale.order.line), and CRM sync",
		Description: "Official Odoo-style Sales addon with automatic sequence numbering, line tax/subtotal computation, order confirmation, and CRM won synchronization.",
		Author:      "Ladoo Official",
		Depends:     []string{"base", "crm"},
		AutoInstall: true,
		Application: true,
		Icon:        "shopping-bag",
		Color:       "#0369A1",
	}
}

func (a *Addon) Models() []*odoo.ModelSpec {
	return []*odoo.ModelSpec{
		{
			Name:         "product.template",
			TableName:    "product_template",
			Description:  "Products",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "default_code", Label: "Internal Reference", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "name", Label: "Product Name", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{
					Name: "product_type", Label: "Product Type", Type: odoo.FieldSelection, Store: true, Default: "service", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "service", Label: "Service", Color: "indigo"},
						{Key: "goods", Label: "Storable Product", Color: "emerald"},
						{Key: "consu", Label: "Consumable", Color: "amber"},
					},
				},
				{Name: "category_name", Label: "Product Category", Type: odoo.FieldChar, Store: true, Default: "Software", Searchable: true},
				{Name: "list_price", Label: "Sales Price", Type: odoo.FieldMonetary, Store: true, Default: 0.0, Sortable: true},
				{Name: "standard_price", Label: "Cost", Type: odoo.FieldMonetary, Store: true, Default: 0.0, Sortable: true},
				{
					Name: "margin", Label: "Gross Margin", Type: odoo.FieldMonetary, Readonly: true, Store: false,
					Depends:     []string{"list_price", "standard_price"},
					ComputeExpr: "round2(list_price - standard_price)",
				},
				{
					Name: "margin_rate", Label: "Margin (%)", Type: odoo.FieldFloat, Readonly: true, Store: false,
					Depends:     []string{"list_price", "standard_price"},
					ComputeExpr: "round2((list_price - standard_price) / list_price * 100)",
				},
				{Name: "tax_rate", Label: "Tax Rate (%)", Type: odoo.FieldFloat, Store: true, Default: 13.0},
				{Name: "uom_name", Label: "Unit of Measure", Type: odoo.FieldChar, Store: true, Default: "Unit"},
				{Name: "sale_ok", Label: "Can be Sold", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "description_sale", Label: "Sales Description", Type: odoo.FieldText, Store: true},
				{Name: "company_id", Label: "Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "sale.order",
			TableName:    "sale_order",
			Description:  "Sales Orders",
			RecName:      "name",
			Order:        "id desc",
			MultiCompany: true,
			AuditTrack:   true,
			StateField:   "state",
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "Order Reference", Type: odoo.FieldChar, Store: true, Sortable: true, Searchable: true},
				{Name: "partner_id", Label: "Customer ID", Type: odoo.FieldMany2One, Relation: "res.partner", Store: true},
				{Name: "partner_name", Label: "Customer", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "opportunity_id", Label: "Opportunity", Type: odoo.FieldMany2One, Relation: "crm.lead", Store: true},
				{Name: "team_id", Label: "Sales Team", Type: odoo.FieldMany2One, Relation: "crm.team", Store: true},
				{
					Name: "state", Label: "Status", Type: odoo.FieldSelection, Store: true, Default: "draft", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "draft", Label: "Quotation", Color: "slate"},
						{Key: "sent", Label: "Quotation Sent", Color: "blue"},
						{Key: "sale", Label: "Sales Order", Color: "emerald"},
						{Key: "done", Label: "Locked", Color: "indigo"},
						{Key: "cancel", Label: "Cancelled", Color: "rose"},
					},
				},
				{Name: "date_order", Label: "Order Date", Type: odoo.FieldChar, Store: true, Sortable: true},
				{Name: "validity_date", Label: "Expiration", Type: odoo.FieldChar, Store: true},
				{Name: "payment_term", Label: "Payment Terms", Type: odoo.FieldChar, Store: true, Default: "30 Days"},
				{Name: "currency", Label: "Currency", Type: odoo.FieldChar, Store: true, Default: "CNY"},
				{
					Name: "amount_untaxed", Label: "Untaxed Amount", Type: odoo.FieldMonetary, Readonly: true, Store: true, Default: 0.0, Sortable: true,
					Depends: []string{"sale.order.line:order_id.price_subtotal"},
					Compute: "compute_order_totals",
				},
				{
					Name: "amount_tax", Label: "Taxes", Type: odoo.FieldMonetary, Readonly: true, Store: true, Default: 0.0,
					Depends: []string{"sale.order.line:order_id.price_tax"},
					Compute: "compute_order_totals",
				},
				{
					Name: "amount_total", Label: "Total", Type: odoo.FieldMonetary, Readonly: true, Store: true, Default: 0.0, Sortable: true,
					Depends: []string{"sale.order.line:order_id.price_total"},
					Compute: "compute_order_totals",
				},
				{Name: "note", Label: "Terms and Conditions", Type: odoo.FieldText, Store: true},
				{Name: "company_id", Label: "Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
			Workflow: []odoo.StateAction{
				{Name: "action_quotation_send", Label: "Send Quotation", FromStates: []string{"draft"}, ToState: "sent", Style: "secondary"},
				{Name: "action_confirm", Label: "Confirm Order", FromStates: []string{"draft", "sent"}, ToState: "sale", Style: "primary"},
				{Name: "action_lock", Label: "Lock", FromStates: []string{"sale"}, ToState: "done", Style: "success"},
				{Name: "action_cancel", Label: "Cancel", FromStates: []string{"draft", "sent", "sale"}, ToState: "cancel", Style: "danger"},
				{Name: "action_draft", Label: "Set to Quotation", FromStates: []string{"cancel"}, ToState: "draft", Style: "secondary"},
			},
			Hooks: &odoo.ModelHooks{
				BeforeCreate: func(ctx context.Context, env *odoo.Env, vals map[string]any) error {
					if name, _ := vals["name"].(string); name == "" || name == "New" {
						var seq int64
						_ = db.From(ctx).QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM sale_order`).Scan(&seq)
						vals["name"] = fmt.Sprintf("SO%d-%04d", time.Now().Year(), seq)
					}
					if v, _ := vals["date_order"].(string); v == "" {
						vals["date_order"] = time.Now().Format("2006-01-02")
					}
					if v, _ := vals["validity_date"].(string); v == "" {
						vals["validity_date"] = time.Now().AddDate(0, 0, 30).Format("2006-01-02")
					}
					return nil
				},
				Actions: map[string]odoo.ActionFunc{
					"action_quotation_send": actionQuotationSend,
					"action_confirm":        actionConfirmOrder,
					"action_lock":           actionLockOrder,
					"action_cancel":         actionCancelOrder,
					"action_draft":          actionResetDraft,
				},
				Computes: map[string]odoo.ComputeFunc{
					"compute_order_totals": computeOrderTotalsBatch,
				},
			},
		},
		{
			Name:         "sale.order.line",
			TableName:    "sale_order_line",
			Description:  "Order Lines",
			RecName:      "name",
			Order:        "sequence asc, id asc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "order_id", Label: "Order", Type: odoo.FieldMany2One, Relation: "sale.order", Required: true, Store: true},
				{Name: "sequence", Label: "Sequence", Type: odoo.FieldInteger, Store: true, Default: 10},
				{Name: "product_id", Label: "Product", Type: odoo.FieldMany2One, Relation: "product.template", Store: true},
				{Name: "name", Label: "Description", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "product_uom_qty", Label: "Quantity", Type: odoo.FieldFloat, Store: true, Default: 1.0},
				{Name: "uom_name", Label: "UoM", Type: odoo.FieldChar, Store: true, Default: "Unit"},
				{Name: "price_unit", Label: "Unit Price", Type: odoo.FieldMonetary, Store: true, Default: 0.0},
				{Name: "discount", Label: "Discount (%)", Type: odoo.FieldFloat, Store: true, Default: 0.0},
				{Name: "tax_rate", Label: "Tax (%)", Type: odoo.FieldFloat, Store: true, Default: 13.0},
				{
					Name: "price_subtotal", Label: "Subtotal", Type: odoo.FieldMonetary, Readonly: true, Store: true, Default: 0.0,
					Depends:     []string{"product_uom_qty", "price_unit", "discount"},
					ComputeExpr: "round2(product_uom_qty * price_unit * (1 - discount / 100))",
				},
				{
					Name: "price_tax", Label: "Tax Amount", Type: odoo.FieldMonetary, Readonly: true, Store: true, Default: 0.0,
					Depends:     []string{"price_subtotal", "tax_rate"},
					ComputeExpr: "round2(price_subtotal * tax_rate / 100)",
				},
				{
					Name: "price_total", Label: "Total", Type: odoo.FieldMonetary, Readonly: true, Store: true, Default: 0.0,
					Depends:     []string{"price_subtotal", "price_tax"},
					ComputeExpr: "round2(price_subtotal + price_tax)",
				},
				{Name: "company_id", Label: "Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
			},
			Hooks: &odoo.ModelHooks{
				BeforeCreate: func(ctx context.Context, env *odoo.Env, vals map[string]any) error {
					hydrateLineFromProduct(ctx, vals)
					return nil
				},
				BeforeWrite: func(ctx context.Context, env *odoo.Env, ids []int64, vals map[string]any) error {
					hydrateLineFromProduct(ctx, vals)
					return nil
				},
			},
		},
	}
}

// computeOrderTotalsBatch computes amount_untaxed/amount_tax/amount_total for a batch of sale.order records
// in ONE aggregated SQL query (triggered automatically by kernel cross-model Depends on sale.order.line).
func computeOrderTotalsBatch(ctx context.Context, _ *odoo.Env, records []map[string]any) error {
	if len(records) == 0 {
		return nil
	}
	ids := make([]any, 0, len(records))
	placeholders := make([]string, 0, len(records))
	for _, rec := range records {
		rec["amount_untaxed"] = 0.0
		rec["amount_tax"] = 0.0
		rec["amount_total"] = 0.0
		if id := toInt64(rec["id"]); id > 0 {
			ids = append(ids, id)
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(ids)))
		}
	}
	if len(ids) == 0 {
		return nil
	}

	q := fmt.Sprintf(`
		SELECT order_id,
		       COALESCE(SUM(price_subtotal), 0),
		       COALESCE(SUM(price_tax), 0),
		       COALESCE(SUM(price_total), 0)
		FROM sale_order_line
		WHERE order_id IN (%s) AND deleted_at IS NULL
		GROUP BY order_id
	`, strings.Join(placeholders, ", "))

	rows, err := db.From(ctx).QueryContext(ctx, q, ids...)
	if err != nil {
		return err
	}
	defer rows.Close()

	type totals struct{ untaxed, tax, total float64 }
	byOrder := make(map[int64]totals, len(ids))
	for rows.Next() {
		var oid int64
		var u, t, tot float64
		if err := rows.Scan(&oid, &u, &t, &tot); err == nil {
			byOrder[oid] = totals{round2(u), round2(t), round2(tot)}
		}
	}
	for _, rec := range records {
		if agg, ok := byOrder[toInt64(rec["id"])]; ok {
			rec["amount_untaxed"] = agg.untaxed
			rec["amount_tax"] = agg.tax
			rec["amount_total"] = agg.total
		}
	}
	return nil
}

// RecalculateOrderTotals sums all active sale_order_line rows into parent sale_order totals (Odoo _amount_all).
func RecalculateOrderTotals(ctx context.Context, orderID int64) error {
	return recalculateOrderTotalsExcluding(ctx, orderID, 0)
}

func recalculateOrderTotalsExcluding(ctx context.Context, orderID int64, excludeLineID int64) error {
	type agg struct {
		Untaxed float64 `db:"untaxed"`
		Tax     float64 `db:"tax"`
		Total   float64 `db:"total"`
	}
	res, err := db.SelectOne[agg](ctx, `
		SELECT COALESCE(SUM(price_subtotal), 0) AS untaxed,
		       COALESCE(SUM(price_tax), 0) AS tax,
		       COALESCE(SUM(price_total), 0) AS total
		FROM sale_order_line
		WHERE order_id = ? AND id != ? AND deleted_at IS NULL
	`, orderID, excludeLineID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		UPDATE sale_order
		SET amount_untaxed = ?, amount_tax = ?, amount_total = ?, updated_at = NOW()
		WHERE id = ?
	`, round2(res.Untaxed), round2(res.Tax), round2(res.Total), orderID)
	return err
}

func hydrateLineFromProduct(ctx context.Context, vals map[string]any) {
	pid := toInt64(vals["product_id"])
	if pid <= 0 {
		return
	}
	type prodRow struct {
		Name     string  `db:"name"`
		List     float64 `db:"list_price"`
		TaxRate  float64 `db:"tax_rate"`
		UomName  string  `db:"uom_name"`
	}
	p, err := db.SelectOne[prodRow](ctx, `SELECT name, list_price, tax_rate, uom_name FROM product_template WHERE id = ?`, pid)
	if err != nil || p.Name == "" {
		return
	}
	if s, _ := vals["name"].(string); s == "" {
		vals["name"] = p.Name
	}
	if toFloat(vals["price_unit"]) == 0 {
		vals["price_unit"] = p.List
	}
	if _, ok := vals["tax_rate"]; !ok {
		vals["tax_rate"] = p.TaxRate
	}
	if s, _ := vals["uom_name"].(string); s == "" {
		vals["uom_name"] = p.UomName
	}
}

func actionQuotationSend(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actor(env)
	for _, id := range ids {
		if _, err := db.Exec(ctx, `UPDATE sale_order SET state = 'sent', write_uid = ?, updated_at = NOW() WHERE id = ? AND state = 'draft'`, uid, id); err != nil {
			return nil, err
		}
		logMsg(ctx, "sale.order", id, author, uid, "报价单已发送给客户，状态流转为 [sent]。")
	}
	return map[string]any{"action": "action_quotation_send", "to_state": "sent", "affected": len(ids)}, nil
}

func actionConfirmOrder(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actor(env)
	for _, id := range ids {
		_ = RecalculateOrderTotals(ctx, id)
		if _, err := db.Exec(ctx, `UPDATE sale_order SET state = 'sale', write_uid = ?, updated_at = NOW() WHERE id = ? AND state IN ('draft', 'sent')`, uid, id); err != nil {
			return nil, err
		}
		logMsg(ctx, "sale.order", id, author, uid, "销售订单已确认生效（state=sale）。")

		// Odoo sale_crm behavior: confirming a linked quotation automatically marks the opportunity Won.
		type oppRef struct {
			Name          string `db:"name"`
			OpportunityID *int64 `db:"opportunity_id"`
		}
		order, err := db.SelectOne[oppRef](ctx, `SELECT name, opportunity_id FROM sale_order WHERE id = ?`, id)
		if err == nil && order.OpportunityID != nil && *order.OpportunityID > 0 {
			_, _ = db.Exec(ctx, `UPDATE crm_lead SET stage = 'won', probability = 100, updated_at = NOW() WHERE id = ? AND stage != 'won'`, *order.OpportunityID)
			logMsg(ctx, "crm.lead", *order.OpportunityID, author, uid, fmt.Sprintf("关联销售订单 [%s] 已确认，商机自动标记为赢单 [won]。", order.Name))
		}
	}
	return map[string]any{"action": "action_confirm", "to_state": "sale", "affected": len(ids)}, nil
}

func actionLockOrder(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actor(env)
	for _, id := range ids {
		if _, err := db.Exec(ctx, `UPDATE sale_order SET state = 'done', write_uid = ?, updated_at = NOW() WHERE id = ? AND state = 'sale'`, uid, id); err != nil {
			return nil, err
		}
		logMsg(ctx, "sale.order", id, author, uid, "销售订单已锁定归档（state=done）。")
	}
	return map[string]any{"action": "action_lock", "to_state": "done", "affected": len(ids)}, nil
}

func actionCancelOrder(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actor(env)
	for _, id := range ids {
		if _, err := db.Exec(ctx, `UPDATE sale_order SET state = 'cancel', write_uid = ?, updated_at = NOW() WHERE id = ? AND state IN ('draft', 'sent', 'sale')`, uid, id); err != nil {
			return nil, err
		}
		logMsg(ctx, "sale.order", id, author, uid, "销售订单已取消（state=cancel）。")
	}
	return map[string]any{"action": "action_cancel", "to_state": "cancel", "affected": len(ids)}, nil
}

func actionResetDraft(ctx context.Context, env *odoo.Env, ids []int64, _ map[string]any) (any, error) {
	author, uid := actor(env)
	for _, id := range ids {
		if _, err := db.Exec(ctx, `UPDATE sale_order SET state = 'draft', write_uid = ?, updated_at = NOW() WHERE id = ? AND state = 'cancel'`, uid, id); err != nil {
			return nil, err
		}
		logMsg(ctx, "sale.order", id, author, uid, "已重置为报价单草稿（state=draft）。")
	}
	return map[string]any{"action": "action_draft", "to_state": "draft", "affected": len(ids)}, nil
}

func (a *Addon) Views() []odoo.ViewSpec {
	return []odoo.ViewSpec{
		{
			XMLID: "sale.view_order_kanban", Name: "sale.order.kanban", Model: "sale.order", Type: odoo.ViewKanban, Priority: 10,
			Arch: map[string]any{
				"group_by":     "state",
				"sum_field":    "amount_total",
				"title_field":  "name",
				"badge_field":  "state",
				"amount_field": "amount_total",
				"card_fields":  []string{"partner_name", "date_order", "payment_term"},
				"draggable":    true,
			},
		},
		{
			XMLID: "sale.view_order_list", Name: "sale.order.list", Model: "sale.order", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{
				"columns": []string{"name", "partner_name", "date_order", "validity_date", "amount_untaxed", "amount_tax", "amount_total", "state", "company_id"},
				"filters": []map[string]any{
					{"name": "quotations", "label": "Quotations", "domain": []any{[]any{"state", "in", []any{"draft", "sent"}}}},
					{"name": "sales", "label": "Sales Orders", "domain": []any{[]any{"state", "in", []any{"sale", "done"}}}},
					{"name": "cancelled", "label": "Cancelled", "domain": []any{[]any{"state", "=", "cancel"}}},
				},
			},
		},
		{
			XMLID: "sale.view_order_form", Name: "sale.order.form", Model: "sale.order", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field":    "name",
				"subtitle_field": "partner_name",
				"statusbar":      "state",
				"groups": []map[string]any{
					{"title": "Customer & Terms", "fields": []string{"partner_name", "payment_term", "currency", "opportunity_id"}},
					{"title": "Dates & Ownership", "fields": []string{"date_order", "validity_date", "state", "company_id"}},
				},
				"one2many": map[string]any{
					"title":         "Order Lines (sale.order.line)",
					"model":         "sale.order.line",
					"inverse_field": "order_id",
					"product_model": "product.template",
					"columns":       []string{"product_id", "name", "product_uom_qty", "uom_name", "price_unit", "discount", "tax_rate", "price_subtotal", "price_total"},
				},
				"totals": []string{"amount_untaxed", "amount_tax", "amount_total"},
				"tabs": []map[string]any{
					{"title": "Terms and Conditions", "fields": []string{"note"}},
				},
				"chatter": true,
			},
		},
		{
			XMLID: "sale.view_order_line_list", Name: "sale.order.line.list", Model: "sale.order.line", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"order_id", "name", "product_uom_qty", "uom_name", "price_unit", "discount", "tax_rate", "price_subtotal", "price_total"}},
		},
		{
			XMLID: "sale.view_order_line_form", Name: "sale.order.line.form", Model: "sale.order.line", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Line Details", "fields": []string{"order_id", "product_id", "product_uom_qty", "uom_name"}},
					{"title": "Pricing & Tax", "fields": []string{"price_unit", "discount", "tax_rate", "price_subtotal", "price_total"}},
				},
			},
		},
		{
			XMLID: "sale.view_product_kanban", Name: "product.template.kanban", Model: "product.template", Type: odoo.ViewKanban, Priority: 10,
			Arch: map[string]any{
				"group_by":     "product_type",
				"title_field":  "name",
				"badge_field":  "product_type",
				"amount_field": "list_price",
				"card_fields":  []string{"default_code", "category_name", "uom_name"},
				"draggable":    false,
			},
		},
		{
			XMLID: "sale.view_product_list", Name: "product.template.list", Model: "product.template", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{
				"columns": []string{"default_code", "name", "product_type", "category_name", "list_price", "standard_price", "margin", "margin_rate", "tax_rate", "uom_name", "active"},
				"filters": []map[string]any{
					{"name": "services", "label": "Services", "domain": []any{[]any{"product_type", "=", "service"}}},
					{"name": "goods", "label": "Storable Products", "domain": []any{[]any{"product_type", "=", "goods"}}},
				},
			},
		},
		{
			XMLID: "sale.view_product_form", Name: "product.template.form", Model: "product.template", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field":    "name",
				"subtitle_field": "default_code",
				"groups": []map[string]any{
					{"title": "General Information", "fields": []string{"default_code", "product_type", "category_name", "uom_name", "sale_ok"}},
					{"title": "Pricing & Taxes", "fields": []string{"list_price", "standard_price", "margin", "margin_rate", "tax_rate", "company_id", "active"}},
				},
				"tabs": []map[string]any{
					{"title": "Sales Description", "fields": []string{"description_sale"}},
				},
			},
		},
	}
}

func (a *Addon) Actions() []odoo.ActionSpec {
	return []odoo.ActionSpec{
		{
			XMLID:     "sale.action_orders",
			Name:      "Quotations & Orders",
			ResModel:  "sale.order",
			ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewKanban, odoo.ViewForm},
			Help:      "Manage quotations, edit inline order lines with automatic tax/total calculation, and confirm sales orders.",
		},
		{
			XMLID:     "sale.action_order_lines",
			Name:      "Order Lines",
			ResModel:  "sale.order.line",
			ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm},
		},
		{
			XMLID:     "sale.action_products",
			Name:      "Products",
			ResModel:  "product.template",
			ViewModes: []odoo.ViewType{odoo.ViewKanban, odoo.ViewList, odoo.ViewForm},
		},
	}
}

func (a *Addon) Menus() []odoo.MenuSpec {
	return []odoo.MenuSpec{
		{XMLID: "sale.menu_root", Name: "Sales", ActionXMLID: "sale.action_orders", Sequence: 25, Icon: "shopping-bag", WebIconColor: "#0369A1"},
		{XMLID: "sale.menu_orders", Name: "Quotations", ParentXMLID: "sale.menu_root", ActionXMLID: "sale.action_orders", Sequence: 10},
		{XMLID: "sale.menu_lines", Name: "Order Lines", ParentXMLID: "sale.menu_root", ActionXMLID: "sale.action_order_lines", Sequence: 20},
		{XMLID: "sale.menu_products", Name: "Products", ParentXMLID: "sale.menu_root", ActionXMLID: "sale.action_products", Sequence: 30},
	}
}

func (a *Addon) AccessRules() []odoo.AccessRuleSpec {
	return []odoo.AccessRuleSpec{
		{XMLID: "sale.acl_product_user", Name: "product.template user", Model: "product.template", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "sale.acl_product_mgr", Name: "product.template manager", Model: "product.template", GroupXMLID: "crm.group_sales_manager", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "sale.acl_order_user", Name: "sale.order user", Model: "sale.order", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "sale.acl_order_mgr", Name: "sale.order manager", Model: "sale.order", GroupXMLID: "crm.group_sales_manager", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "sale.acl_line_user", Name: "sale.order.line user", Model: "sale.order.line", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
	}
}

func (a *Addon) RecordRules() []odoo.RecordRuleSpec {
	return []odoo.RecordRuleSpec{
		{
			XMLID:  "sale.rule_order_multi_company",
			Name:   "销售订单多公司隔离规则",
			Model:  "sale.order",
			Global: true,
			DomainForce: []any{
				"|",
				[]any{"company_id", "=", nil},
				[]any{"company_id", "in", "$company.allowed_ids"},
			},
			PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
		},
		{
			XMLID:  "sale.rule_line_multi_company",
			Name:   "订单明细多公司隔离规则",
			Model:  "sale.order.line",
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
	if ok, _ := schema.HasTable(ctx, "product_template"); ok {
		_, _ = db.Exec(ctx, `
			INSERT INTO product_template (id, default_code, name, product_type, category_name, list_price, standard_price, tax_rate, uom_name, sale_ok, description_sale, company_id, active, created_at, updated_at)
			VALUES
				(1, 'LADOO-ENT-01', 'Ladoo ERP 企业版核心许可（私有化集群）', 'service', '核心软件', 280000, 80000, 6, '套', true, '含多公司、RBAC、动态建模与 Durable Workflows 持久审批引擎。', NULL, true, NOW(), NOW()),
				(2, 'LADOO-IMP-02', 'ERP 定制实施与数据迁移服务', 'service', '实施服务', 120000, 55000, 6, '人月', true, '含原 Odoo 数据清洗迁移、定制插件开发与上线培训。', NULL, true, NOW(), NOW()),
				(3, 'LADOO-WMS-03', '跨境云仓 OMS/WMS 智能协同套件', 'service', '行业套件', 360000, 110000, 6, '套', true, '支持多仓波次拣选、面单打印与实时库存对账。', NULL, true, NOW(), NOW()),
				(4, 'HW-PDA-04', '工业级蓝牙 RFID 扫码终端 PDA', 'goods', '智能硬件', 4500, 2600, 13, '台', true, 'IP67 防护等级，原生对接 Ladoo 库存扫码 API。', NULL, true, NOW(), NOW()),
				(5, 'LADOO-SLA-05', '年度 7×24 企业级运维 SLA 支持', 'service', '运维订阅', 48000, 15000, 6, '年', true, '专属架构师响应、版本升级与高可用巡检。', NULL, true, NOW(), NOW())
			ON CONFLICT (default_code) DO NOTHING
		`)
		_, _ = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('product_template', 'id'), COALESCE((SELECT MAX(id) FROM product_template), 1))`)
	}

	if ok, _ := schema.HasTable(ctx, "sale_order"); !ok {
		return nil
	}
	count, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM sale_order`)
	if count > 0 {
		return nil
	}

	// Seed 2 realistic multi-company orders (Shanghai HQ + Shenzhen Branch) with order lines
	_, _ = db.Exec(ctx, `
		INSERT INTO sale_order (id, name, partner_id, partner_name, opportunity_id, team_id, state, date_order, validity_date, payment_term, currency, amount_untaxed, amount_tax, amount_total, note, user_id, company_id, active, created_at, updated_at)
		VALUES
			(1, 'SO2026-0001', 1, '星辰智造科技有限公司', 1, 1, 'sent', '2026-12-15', '2027-01-15', '合同签订后30天付50%，上线验收付50%', 'CNY', 448000, 26880, 474880, '关联星辰智造 ERP 集群商机，含 1 套企业版许可 + 1 人月实施 + 1 年 SLA。', 1, 1, true, NOW(), NOW()),
			(2, 'SO2026-0002', 4, '大湾区跨境云仓集团', 4, 2, 'sale', '2026-12-10', '2027-01-10', '预付40%，验收60%', 'CNY', 615000, 43200, 658200, '已签署正式合同，交付跨境云仓 OMS/WMS 套件及 30 台 RFID 扫码终端。', 2, 2, true, NOW(), NOW())
		ON CONFLICT (name) DO NOTHING
	`)
	_, _ = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('sale_order', 'id'), COALESCE((SELECT MAX(id) FROM sale_order), 1))`)

	_, _ = db.Exec(ctx, `
		INSERT INTO sale_order_line (order_id, sequence, product_id, name, product_uom_qty, uom_name, price_unit, discount, tax_rate, price_subtotal, price_tax, price_total, company_id, created_at, updated_at)
		VALUES
			(1, 10, 1, 'Ladoo ERP 企业版核心许可（私有化集群）', 1, '套', 280000, 0, 6, 280000, 16800, 296800, 1, NOW(), NOW()),
			(1, 20, 2, 'ERP 定制实施与数据迁移服务', 1, '人月', 120000, 0, 6, 120000, 7200, 127200, 1, NOW(), NOW()),
			(1, 30, 5, '年度 7×24 企业级运维 SLA 支持', 1, '年', 48000, 0, 6, 48000, 2880, 50880, 1, NOW(), NOW()),
			(2, 10, 3, '跨境云仓 OMS/WMS 智能协同套件', 1, '套', 360000, 0, 6, 360000, 21600, 381600, 2, NOW(), NOW()),
			(2, 20, 2, 'ERP 定制实施与数据迁移服务', 1, '人月', 120000, 0, 6, 120000, 7200, 127200, 2, NOW(), NOW()),
			(2, 30, 4, '工业级蓝牙 RFID 扫码终端 PDA', 30, '台', 4500, 0, 13, 135000, 17550, 152550, 2, NOW(), NOW())
	`)
	_ = RecalculateOrderTotals(ctx, 1)
	_ = RecalculateOrderTotals(ctx, 2)

	return nil
}

func actor(env *odoo.Env) (string, int64) {
	if env == nil {
		return "System", 0
	}
	return env.UserName, env.UID
}

func logMsg(ctx context.Context, model string, resID int64, author string, uid int64, body string) {
	if ok, _ := schema.HasTable(ctx, "mail_message"); !ok {
		return
	}
	_, _ = db.Exec(ctx, `
		INSERT INTO mail_message (model, res_id, author_name, author_uid, message_type, body, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'notification', ?, NOW(), NOW())
	`, model, resID, author, uid, body)
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	default:
		return 0
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
