package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCRMAndSaleTables(ctx context.Context) error {
	// 1. crm_stage (Odoo configurable pipeline stages)
	if has, err := schema.HasTable(ctx, "crm_stage"); err != nil {
		return err
	} else if !has {
		if err := schema.Create(ctx, "crm_stage", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("code").Length(64).Unique()
			table.Integer("sequence").Default(10)
			table.Boolean("is_won").Default(false)
			table.Integer("probability").Default(20)
			table.Boolean("fold").Default(false)
			table.Boolean("active").Default(true)
			table.BigInteger("create_uid").Nullable()
			table.BigInteger("write_uid").Nullable()
			table.TimestampsTZ()
			table.SoftDeletesTZ()
		}); err != nil {
			return err
		}
	}

	// 2. crm_team (Odoo sales teams)
	if has, err := schema.HasTable(ctx, "crm_team"); err != nil {
		return err
	} else if !has {
		if err := schema.Create(ctx, "crm_team", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("code").Length(64).Unique()
			table.String("leader_name").Length(128).Nullable()
			table.Double("invoiced_target").Default(0)
			table.BigInteger("company_id").Default(1)
			table.Boolean("active").Default(true)
			table.BigInteger("create_uid").Nullable()
			table.BigInteger("write_uid").Nullable()
			table.TimestampsTZ()
			table.SoftDeletesTZ()
			table.Index("company_id")
		}); err != nil {
			return err
		}
	}

	// 3. Extend crm_lead with full Odoo CRM fields (lead vs opportunity, team, deadline, lost_reason, quotation_count)
	if hasLead, err := schema.HasTable(ctx, "crm_lead"); err != nil {
		return err
	} else if hasLead {
		addCols := []struct {
			name string
			fn   func(t *schema.Blueprint)
		}{
			{"lead_type", func(t *schema.Blueprint) { t.String("lead_type").Length(32).Default("opportunity") }},
			{"team_id", func(t *schema.Blueprint) { t.BigInteger("team_id").Nullable() }},
			{"lost_reason", func(t *schema.Blueprint) { t.String("lost_reason").Nullable() }},
			{"date_deadline", func(t *schema.Blueprint) { t.String("date_deadline").Length(32).Nullable() }},
			{"quotation_count", func(t *schema.Blueprint) { t.Integer("quotation_count").Default(0) }},
		}
		for _, col := range addCols {
			hasCol, err := schema.HasColumn(ctx, "crm_lead", col.name)
			if err != nil {
				return err
			}
			if !hasCol {
				if err := schema.Alter(ctx, "crm_lead", col.fn); err != nil {
					return err
				}
			}
		}
	}

	// 4. product_template (Odoo product catalog)
	if has, err := schema.HasTable(ctx, "product_template"); err != nil {
		return err
	} else if !has {
		if err := schema.Create(ctx, "product_template", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("default_code").Length(64).Nullable().Unique()
			table.String("product_type").Length(32).Default("consu") // consu | service | goods
			table.String("category_name").Length(128).Default("通用产品")
			table.Double("list_price").Default(0)
			table.Double("standard_price").Default(0)
			table.Double("tax_rate").Default(13)
			table.String("uom_name").Length(32).Default("件")
			table.Boolean("sale_ok").Default(true)
			table.Text("description_sale").Nullable()
			table.BigInteger("company_id").Nullable()
			table.Boolean("active").Default(true)
			table.BigInteger("create_uid").Nullable()
			table.BigInteger("write_uid").Nullable()
			table.TimestampsTZ()
			table.SoftDeletesTZ()
			table.Index("company_id")
		}); err != nil {
			return err
		}
	}

	// 5. sale_order (Odoo Quotations & Sales Orders)
	if has, err := schema.HasTable(ctx, "sale_order"); err != nil {
		return err
	} else if !has {
		if err := schema.Create(ctx, "sale_order", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Length(64).Unique()
			table.BigInteger("partner_id").Nullable()
			table.String("partner_name").Nullable()
			table.BigInteger("opportunity_id").Nullable()
			table.BigInteger("team_id").Nullable()
			table.String("state").Length(32).Default("draft") // draft | sent | sale | done | cancel
			table.String("date_order").Length(32).Nullable()
			table.String("validity_date").Length(32).Nullable()
			table.String("payment_term").Length(64).Default("30天账期")
			table.String("currency").Length(16).Default("CNY")
			table.Double("amount_untaxed").Default(0)
			table.Double("amount_tax").Default(0)
			table.Double("amount_total").Default(0)
			table.Text("note").Nullable()
			table.BigInteger("user_id").Nullable()
			table.BigInteger("company_id").Default(1)
			table.Boolean("active").Default(true)
			table.BigInteger("create_uid").Nullable()
			table.BigInteger("write_uid").Nullable()
			table.TimestampsTZ()
			table.SoftDeletesTZ()
			table.Index("company_id")
			table.Index("state")
			table.Index("opportunity_id")
		}); err != nil {
			return err
		}
	}

	// 6. sale_order_line (Odoo Sales Order Lines)
	if has, err := schema.HasTable(ctx, "sale_order_line"); err != nil {
		return err
	} else if !has {
		if err := schema.Create(ctx, "sale_order_line", func(table *schema.Blueprint) {
			table.ID()
			table.BigInteger("order_id")
			table.Integer("sequence").Default(10)
			table.BigInteger("product_id").Nullable()
			table.String("name")
			table.Double("product_uom_qty").Default(1)
			table.String("uom_name").Length(32).Default("件")
			table.Double("price_unit").Default(0)
			table.Double("discount").Default(0)
			table.Double("tax_rate").Default(13)
			table.Double("price_subtotal").Default(0)
			table.Double("price_tax").Default(0)
			table.Double("price_total").Default(0)
			table.BigInteger("company_id").Default(1)
			table.BigInteger("create_uid").Nullable()
			table.BigInteger("write_uid").Nullable()
			table.TimestampsTZ()
			table.SoftDeletesTZ()
			table.Index("order_id")
			table.Index("company_id")
		}); err != nil {
			return err
		}
	}

	return nil
}
