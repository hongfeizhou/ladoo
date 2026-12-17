package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOdooKernelTables(ctx context.Context) error {
	if err := schema.Create(ctx, "res_company", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("code").Length(64).Nullable().Unique()
		table.BigInteger("parent_id").Nullable()
		table.String("currency").Length(16).Default("CNY")
		table.String("email").Nullable()
		table.String("phone").Length(64).Nullable()
		table.String("city").Length(128).Nullable()
		table.Boolean("active").Default(true)
		table.BigInteger("create_uid").Nullable()
		table.BigInteger("write_uid").Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "res_groups", func(table *schema.Blueprint) {
		table.ID()
		table.String("xml_id").Length(128).Unique()
		table.String("name")
		table.String("category").Length(128).Default("Administration")
		table.Text("comment").Nullable()
		table.BigInteger("create_uid").Nullable()
		table.BigInteger("write_uid").Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "res_users", func(table *schema.Blueprint) {
		table.ID()
		table.String("login").Length(128).Unique()
		table.String("name")
		table.String("email").Nullable()
		table.String("password_hash")
		table.Boolean("is_superuser").Default(false)
		table.Boolean("active").Default(true)
		table.BigInteger("company_id").Default(1)
		table.JSONB("allowed_company_ids").Default("[1]")
		table.String("lang").Length(32).Default("zh_CN")
		table.String("avatar_color").Length(32).Default("#714B67")
		table.BigInteger("create_uid").Nullable()
		table.BigInteger("write_uid").Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "res_groups_users_rel", func(table *schema.Blueprint) {
		table.BigInteger("gid")
		table.BigInteger("uid")
		table.Primary("gid", "uid")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "res_partner", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Boolean("is_company").Default(false)
		table.String("partner_type").Length(32).Default("customer")
		table.String("email").Nullable()
		table.String("phone").Length(64).Nullable()
		table.String("mobile").Length(64).Nullable()
		table.String("job_title").Length(128).Nullable()
		table.String("city").Length(128).Nullable()
		table.String("country").Length(64).Default("中国")
		table.String("website").Nullable()
		table.String("vat").Length(64).Nullable()
		table.Text("comment").Nullable()
		table.Boolean("active").Default(true)
		table.BigInteger("company_id").Nullable()
		table.BigInteger("create_uid").Nullable()
		table.BigInteger("write_uid").Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
		table.Index("company_id")
		table.Index("partner_type")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ir_module_module", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(128).Unique()
		table.String("title")
		table.String("version").Length(32).Default("1.0.0")
		table.String("category").Length(128).Default("Core")
		table.String("summary").Length(500).Nullable()
		table.Text("description").Nullable()
		table.String("author").Length(128).Default("Gooo Core")
		table.JSONB("depends").Default("[]")
		table.Boolean("application").Default(false)
		table.Boolean("auto_install").Default(false)
		table.String("icon").Length(64).Default("box")
		table.String("color").Length(32).Default("#714B67")
		table.String("state").Length(32).Default("uninstalled")
		table.TimestampTZ("installed_at").Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ir_model", func(table *schema.Blueprint) {
		table.ID()
		table.String("model").Length(128).Unique()
		table.String("table_name").Length(128)
		table.String("name")
		table.String("module").Length(128).Default("base")
		table.String("rec_name").Length(64).Default("name")
		table.String("default_order").Length(64).Default("id desc")
		table.Boolean("multi_company").Default(false)
		table.String("state_field").Length(64).Nullable()
		table.JSONB("workflow").Default("[]")
		table.TimestampsTZ()
		table.SoftDeletesTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ir_model_fields", func(table *schema.Blueprint) {
		table.ID()
		table.String("model").Length(128)
		table.String("name").Length(128)
		table.String("field_description")
		table.String("ttype").Length(32)
		table.Boolean("required").Default(false)
		table.Boolean("readonly").Default(false)
		table.Boolean("store").Default(true)
		table.String("relation").Length(128).Nullable()
		table.JSONB("selection").Default("[]")
		table.JSONB("groups").Default("[]")
		table.String("widget").Length(64).Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
		table.Unique("model", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ir_ui_view", func(table *schema.Blueprint) {
		table.ID()
		table.String("xml_id").Length(160).Unique()
		table.String("name")
		table.String("model").Length(128)
		table.String("view_type").Length(32)
		table.Integer("priority").Default(16)
		table.String("inherit_id").Length(160).Nullable()
		table.String("module").Length(128).Default("base")
		table.JSONB("arch").Default("{}")
		table.TimestampsTZ()
		table.SoftDeletesTZ()
		table.Index("model", "view_type")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ir_model_access", func(table *schema.Blueprint) {
		table.ID()
		table.String("xml_id").Length(160).Unique()
		table.String("name")
		table.String("model").Length(128)
		table.String("group_xml_id").Length(128).Nullable()
		table.Boolean("perm_read").Default(true)
		table.Boolean("perm_write").Default(false)
		table.Boolean("perm_create").Default(false)
		table.Boolean("perm_unlink").Default(false)
		table.String("module").Length(128).Default("base")
		table.TimestampsTZ()
		table.SoftDeletesTZ()
		table.Index("model")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ir_rule", func(table *schema.Blueprint) {
		table.ID()
		table.String("xml_id").Length(160).Unique()
		table.String("name")
		table.String("model").Length(128)
		table.String("group_xml_id").Length(128).Nullable()
		table.Boolean("global").Default(false)
		table.JSONB("domain_force").Default("[]")
		table.Boolean("perm_read").Default(true)
		table.Boolean("perm_write").Default(true)
		table.Boolean("perm_create").Default(true)
		table.Boolean("perm_unlink").Default(true)
		table.String("module").Length(128).Default("base")
		table.TimestampsTZ()
		table.SoftDeletesTZ()
		table.Index("model")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "crm_lead", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("partner_name").Nullable()
		table.BigInteger("partner_id").Nullable()
		table.String("email_from").Nullable()
		table.String("phone").Length(64).Nullable()
		table.String("stage").Length(32).Default("new")
		table.Double("expected_revenue").Default(0)
		table.Integer("probability").Default(20)
		table.String("priority").Length(16).Default("medium")
		table.String("tag").Length(64).Nullable()
		table.Text("description").Nullable()
		table.BigInteger("user_id").Nullable()
		table.BigInteger("company_id").Default(1)
		table.Boolean("active").Default(true)
		table.BigInteger("create_uid").Nullable()
		table.BigInteger("write_uid").Nullable()
		table.TimestampsTZ()
		table.SoftDeletesTZ()
		table.Index("company_id")
		table.Index("stage")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "mail_message", func(table *schema.Blueprint) {
		table.ID()
		table.String("model").Length(128)
		table.BigInteger("res_id")
		table.String("author_name").Length(128)
		table.BigInteger("author_uid").Nullable()
		table.String("message_type").Length(32).Default("comment")
		table.Text("body")
		table.TimestampsTZ()
		table.Index("model", "res_id")
	})
}
