package partnerrating

import (
	"context"

	"go.laravel.com/schema"

	"app/odoo"
)

// Addon is a third-party community plugin example showing zero-intrusion Odoo _inherit extension:
// installing it extends official res.partner with a credit_tier field and injects it into the list view.
type Addon struct{}

func New() *Addon { return &Addon{} }

func (a *Addon) Manifest() odoo.Manifest {
	return odoo.Manifest{
		Name:        "partner_rating",
		Title:       "客户信用评级扩展 (示例插件)",
		Version:     "1.0.0",
		Category:    "Community / CRM",
		Source:      "community",
		Tags:        []string{"community", "crm", "erp", "extension"},
		Summary:     "第三方插件示例：通过 _inherit 与视图继承零侵入为官方 res.partner 增加信用等级字段",
		Description: "Demonstrates how third-party modules in extra_addons/ extend official models without modifying backend/addons/.",
		Author:      "Community Example",
		Depends:     []string{"base"},
		AutoInstall: false,
		Application: false,
		Icon:        "star",
		Color:       "#017E84",
	}
}

func (a *Addon) Models() []*odoo.ModelSpec {
	// Same model name ("res.partner") triggers Odoo-style _inherit field merge in Registry.
	return []*odoo.ModelSpec{
		{
			Name:      "res.partner",
			TableName: "res_partner",
			Fields: []odoo.FieldSpec{
				{
					Name: "credit_tier", Label: "信用等级", Type: odoo.FieldSelection, Store: true, Default: "A", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "AAA", Label: "AAA 战略级", Color: "emerald"},
						{Key: "A", Label: "A 优质", Color: "blue"},
						{Key: "B", Label: "B 观察", Color: "amber"},
					},
				},
			},
		},
	}
}

func (a *Addon) Views() []odoo.ViewSpec {
	// InheritID patches the official partner list view columns cleanly.
	return []odoo.ViewSpec{
		{
			XMLID:     "partner_rating.view_partner_list_inherit",
			Name:      "res.partner.list.credit_tier",
			Model:     "res.partner",
			Type:      odoo.ViewList,
			Priority:  20,
			InheritID: "base.view_partner_list",
			Arch: map[string]any{
				"columns": []any{"credit_tier"},
			},
		},
	}
}

func (a *Addon) Actions() []odoo.ActionSpec          { return nil }
func (a *Addon) Menus() []odoo.MenuSpec              { return nil }
func (a *Addon) AccessRules() []odoo.AccessRuleSpec  { return nil }
func (a *Addon) RecordRules() []odoo.RecordRuleSpec  { return nil }

func (a *Addon) SeedData(ctx context.Context, env *odoo.Env) error {
	hasTable, err := schema.HasTable(ctx, "res_partner")
	if err != nil || !hasTable {
		return err
	}
	hasCol, err := schema.HasColumn(ctx, "res_partner", "credit_tier")
	if err != nil || hasCol {
		return err
	}
	return schema.Alter(ctx, "res_partner", func(table *schema.Blueprint) {
		table.String("credit_tier").Length(16).Default("A")
	})
}
