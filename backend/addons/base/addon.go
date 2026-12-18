package base

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/schema"

	"app/odoo"
)

type Addon struct{}

func New() *Addon { return &Addon{} }

func (a *Addon) Manifest() odoo.Manifest {
	return odoo.Manifest{
		Name:        "base",
		Title:       "Base Core Kernel",
		Version:     "1.0.0",
		Category:    "Hidden / Kernel",
		Source:      "official",
		Tags:        []string{"erp", "core", "rbac", "multi-company", "go", "laravel"},
		Summary:     "Core kernel: multi-company, users & RBAC groups, contacts master data, languages, dynamic models & views engine",
		Description: "Provides res.company, res.users, res.groups, res.partner, res.lang, ir.model, ir.ui.view, ir.model.access, and ir.rule.",
		Author:      "Ladoo Official",
		Depends:     []string{},
		AutoInstall: true,
		Application: false,
		Icon:        "layers",
		Color:       "#714B67",
	}
}

func (a *Addon) Models() []*odoo.ModelSpec {
	return []*odoo.ModelSpec{
		{
			Name:         "res.partner",
			TableName:    "res_partner",
			Description:  "Contacts",
			RecName:      "name",
			Order:        "id desc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "Name", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "is_company", Label: "Is a Company", Type: odoo.FieldBoolean, Store: true, Default: false},
				{
					Name: "partner_type", Label: "Partner Type", Type: odoo.FieldSelection, Store: true, Default: "customer", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "customer", Label: "Customer", Color: "emerald"},
						{Key: "vendor", Label: "Vendor", Color: "amber"},
						{Key: "both", Label: "Customer & Vendor", Color: "indigo"},
					},
				},
				{Name: "email", Label: "Email", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "phone", Label: "Phone", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "mobile", Label: "Mobile", Type: odoo.FieldChar, Store: true},
				{Name: "job_title", Label: "Job Position", Type: odoo.FieldChar, Store: true},
				{Name: "city", Label: "City", Type: odoo.FieldChar, Store: true, Sortable: true, Searchable: true},
				{Name: "country", Label: "Country", Type: odoo.FieldChar, Store: true, Default: "China"},
				{Name: "website", Label: "Website", Type: odoo.FieldChar, Store: true},
				{Name: "vat", Label: "Tax ID", Type: odoo.FieldChar, Store: true},
				{Name: "comment", Label: "Internal Notes", Type: odoo.FieldText, Store: true},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "company_id", Label: "Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true, Sortable: true},
				{Name: "display_name", Label: "Display Name", Type: odoo.FieldChar, Readonly: true, Store: false, Depends: []string{"name", "city"}, Compute: "compute_display_name"},
				{Name: "lead_count", Label: "Opportunities", Type: odoo.FieldInteger, Readonly: true, Store: false, Compute: "compute_lead_count"},
			},
			Hooks: &odoo.ModelHooks{
				Computes: map[string]odoo.ComputeFunc{
					"compute_display_name": computePartnerDisplayName,
					"compute_lead_count":   computePartnerLeadCount,
				},
			},
		},
		{
			Name:         "res.company",
			TableName:    "res_company",
			Description:  "Companies",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: false,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "Company Name", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "code", Label: "Company Code", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "currency", Label: "Currency", Type: odoo.FieldChar, Store: true, Default: "CNY"},
				{Name: "email", Label: "Email", Type: odoo.FieldChar, Store: true},
				{Name: "phone", Label: "Phone", Type: odoo.FieldChar, Store: true},
				{Name: "city", Label: "City", Type: odoo.FieldChar, Store: true},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "res.users",
			TableName:    "res_users",
			Description:  "Users",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "Name", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "login", Label: "Login", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "email", Label: "Email", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "is_superuser", Label: "Superuser", Type: odoo.FieldBoolean, Store: true, Default: false, Groups: []string{"base.group_system"}},
				{Name: "company_id", Label: "Default Company", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{
					Name: "lang", Label: "Language", Type: odoo.FieldSelection, Store: true, Default: "en_US",
					Selection: []odoo.SelectionOption{
						{Key: "en_US", Label: "English (US)", Color: "blue"},
						{Key: "zh_CN", Label: "Chinese (Simplified)", Color: "emerald"},
						{Key: "ja_JP", Label: "Japanese", Color: "indigo"},
					},
				},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "res.lang",
			TableName:    "res_lang",
			Description:  "Languages",
			RecName:      "name",
			Order:        "is_default desc, code asc",
			MultiCompany: false,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "code", Label: "Locale Code", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "Language Name", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "native_name", Label: "Native Name", Type: odoo.FieldChar, Store: true},
				{Name: "direction", Label: "Direction", Type: odoo.FieldChar, Store: true, Default: "ltr"},
				{Name: "active", Label: "Active", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "is_default", Label: "Default", Type: odoo.FieldBoolean, Readonly: true, Store: true, Default: false},
			},
		},
		{
			Name:         "res.groups",
			TableName:    "res_groups",
			Description:  "Access Groups",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: false,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "xml_id", Label: "XML ID", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "Group Name", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "category", Label: "Category", Type: odoo.FieldChar, Store: true, Default: "Administration"},
				{Name: "comment", Label: "Comment", Type: odoo.FieldText, Store: true},
			},
		},
		{
			Name:         "ir.model.access",
			TableName:    "ir_model_access",
			Description:  "Access Rights (ACL)",
			RecName:      "name",
			Order:        "model asc, id asc",
			MultiCompany: false,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "xml_id", Label: "XML ID", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "Rule Name", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "model", Label: "Model", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "group_xml_id", Label: "Group", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "perm_read", Label: "Read", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_write", Label: "Write", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "perm_create", Label: "Create", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "perm_unlink", Label: "Delete", Type: odoo.FieldBoolean, Store: true, Default: false},
			},
		},
		{
			Name:         "ir.rule",
			TableName:    "ir_rule",
			Description:  "Record Rules",
			RecName:      "name",
			Order:        "model asc, id asc",
			MultiCompany: false,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "xml_id", Label: "XML ID", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "Rule Name", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "model", Label: "Model", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "group_xml_id", Label: "Group", Type: odoo.FieldChar, Store: true},
				{Name: "global", Label: "Global", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "domain_force", Label: "Domain Expression", Type: odoo.FieldJSON, Store: true},
				{Name: "perm_read", Label: "Read", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_write", Label: "Write", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_create", Label: "Create", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_unlink", Label: "Delete", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
	}
}

func (a *Addon) Views() []odoo.ViewSpec {
	return []odoo.ViewSpec{
		{
			XMLID: "base.view_partner_list", Name: "res.partner.list", Model: "res.partner", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{
				"columns": []string{"name", "partner_type", "email", "phone", "city", "company_id", "active"},
				"filters": []map[string]any{
					{"name": "customers", "label": "Customers", "domain": []any{[]any{"partner_type", "in", []any{"customer", "both"}}}},
					{"name": "vendors", "label": "Vendors", "domain": []any{[]any{"partner_type", "in", []any{"vendor", "both"}}}},
					{"name": "companies", "label": "Companies", "domain": []any{[]any{"is_company", "=", true}}},
				},
			},
		},
		{
			XMLID: "base.view_partner_kanban", Name: "res.partner.kanban", Model: "res.partner", Type: odoo.ViewKanban, Priority: 10,
			Arch: map[string]any{
				"group_by":    "partner_type",
				"title_field": "name",
				"badge_field": "partner_type",
				"card_fields": []string{"email", "phone", "city"},
				"draggable":   true,
			},
		},
		{
			XMLID: "base.view_partner_form", Name: "res.partner.form", Model: "res.partner", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field":    "name",
				"subtitle_field": "job_title",
				"groups": []map[string]any{
					{"title": "Basic Information", "fields": []string{"is_company", "partner_type", "email", "phone", "mobile", "lead_count"}},
					{"title": "Address & Ownership", "fields": []string{"city", "country", "website", "vat", "company_id", "active"}},
				},
				"tabs": []map[string]any{
					{"title": "Internal Notes", "fields": []string{"comment"}},
				},
				"chatter": true,
			},
		},
		{
			XMLID: "base.view_company_list", Name: "res.company.list", Model: "res.company", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"code", "name", "currency", "city", "email", "active"}},
		},
		{
			XMLID: "base.view_company_form", Name: "res.company.form", Model: "res.company", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Company Profile", "fields": []string{"code", "currency", "city"}},
					{"title": "Contact Details", "fields": []string{"email", "phone", "active"}},
				},
			},
		},
		{
			XMLID: "base.view_users_list", Name: "res.users.list", Model: "res.users", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"name", "login", "email", "company_id", "is_superuser", "lang", "active"}},
		},
		{
			XMLID: "base.view_users_form", Name: "res.users.form", Model: "res.users", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Credentials", "fields": []string{"login", "email", "lang"}},
					{"title": "Company & Access", "fields": []string{"company_id", "is_superuser", "active"}},
				},
			},
		},
		{
			XMLID: "base.view_lang_list", Name: "res.lang.list", Model: "res.lang", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"code", "name", "native_name", "direction", "active", "is_default"}},
		},
		{
			XMLID: "base.view_lang_form", Name: "res.lang.form", Model: "res.lang", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Locale Settings", "fields": []string{"code", "native_name", "direction"}},
					{"title": "Status", "fields": []string{"active", "is_default"}},
				},
			},
		},
		{
			XMLID: "base.view_groups_list", Name: "res.groups.list", Model: "res.groups", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"xml_id", "name", "category", "comment"}},
		},
		{
			XMLID: "base.view_groups_form", Name: "res.groups.form", Model: "res.groups", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Group Definition", "fields": []string{"xml_id", "category"}},
					{"title": "Notes", "fields": []string{"comment"}},
				},
			},
		},
		{
			XMLID: "base.view_acl_list", Name: "ir.model.access.list", Model: "ir.model.access", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"model", "name", "group_xml_id", "perm_read", "perm_write", "perm_create", "perm_unlink"}},
		},
		{
			XMLID: "base.view_acl_form", Name: "ir.model.access.form", Model: "ir.model.access", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Target", "fields": []string{"xml_id", "model", "group_xml_id"}},
					{"title": "CRUD Permissions", "fields": []string{"perm_read", "perm_write", "perm_create", "perm_unlink"}},
				},
			},
		},
		{
			XMLID: "base.view_rule_list", Name: "ir.rule.list", Model: "ir.rule", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{"columns": []string{"model", "name", "group_xml_id", "global", "perm_read", "perm_write", "perm_unlink"}},
		},
		{
			XMLID: "base.view_rule_form", Name: "ir.rule.form", Model: "ir.rule", Type: odoo.ViewForm, Priority: 10,
			Arch: map[string]any{
				"title_field": "name",
				"groups": []map[string]any{
					{"title": "Scope", "fields": []string{"xml_id", "model", "group_xml_id", "global"}},
					{"title": "Operations", "fields": []string{"perm_read", "perm_write", "perm_create", "perm_unlink"}},
				},
				"tabs": []map[string]any{
					{"title": "Domain Expression", "fields": []string{"domain_force"}},
				},
			},
		},
	}
}

func (a *Addon) Actions() []odoo.ActionSpec {
	return []odoo.ActionSpec{
		{
			XMLID:     "base.action_partner",
			Name:      "Contacts",
			ResModel:  "res.partner",
			ViewModes: []odoo.ViewType{odoo.ViewKanban, odoo.ViewList, odoo.ViewForm},
			Help:      "Manage customers, vendors, and corporate contacts with automatic multi-company isolation.",
		},
		{XMLID: "base.action_company", Name: "Companies", ResModel: "res.company", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_users", Name: "Users", ResModel: "res.users", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_languages", Name: "Languages", ResModel: "res.lang", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_groups", Name: "Access Groups", ResModel: "res.groups", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_acl", Name: "Access Rights (ACL)", ResModel: "ir.model.access", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_rules", Name: "Record Rules", ResModel: "ir.rule", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
	}
}

func (a *Addon) Menus() []odoo.MenuSpec {
	return []odoo.MenuSpec{
		{XMLID: "base.menu_contacts_root", Name: "Contacts", ActionXMLID: "base.action_partner", Sequence: 10, Icon: "users", WebIconColor: "#0F766E"},
		{XMLID: "base.menu_settings_root", Name: "Settings", ActionXMLID: "base.action_company", Sequence: 90, Icon: "settings", WebIconColor: "#475569", Groups: []string{"base.group_system"}},
		{XMLID: "base.menu_companies", Name: "Companies", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_company", Sequence: 10},
		{XMLID: "base.menu_users", Name: "Users", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_users", Sequence: 20},
		{XMLID: "base.menu_languages", Name: "Languages", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_languages", Sequence: 25},
		{XMLID: "base.menu_groups", Name: "Access Groups", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_groups", Sequence: 30},
		{XMLID: "base.menu_acl", Name: "Access Rights (ACL)", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_acl", Sequence: 40},
		{XMLID: "base.menu_rules", Name: "Record Rules", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_rules", Sequence: 50},
	}
}

func (a *Addon) AccessRules() []odoo.AccessRuleSpec {
	return []odoo.AccessRuleSpec{
		{XMLID: "base.acl_partner_user", Name: "res.partner user", Model: "res.partner", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "base.acl_partner_sys", Name: "res.partner admin", Model: "res.partner", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "base.acl_company_user", Name: "res.company read", Model: "res.company", GroupXMLID: "base.group_user", PermRead: true},
		{XMLID: "base.acl_company_sys", Name: "res.company admin", Model: "res.company", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "base.acl_lang_user", Name: "res.lang read", Model: "res.lang", GroupXMLID: "base.group_user", PermRead: true},
		{XMLID: "base.acl_lang_sys", Name: "res.lang admin", Model: "res.lang", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "base.acl_users_sys", Name: "res.users admin", Model: "res.users", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "base.acl_groups_sys", Name: "res.groups admin", Model: "res.groups", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "base.acl_acl_sys", Name: "ir.model.access admin", Model: "ir.model.access", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "base.acl_rule_sys", Name: "ir.rule admin", Model: "ir.rule", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
	}
}

func (a *Addon) RecordRules() []odoo.RecordRuleSpec {
	return []odoo.RecordRuleSpec{
		{
			XMLID:  "base.rule_partner_multi_company",
			Name:   "Contacts Multi-Company Isolation",
			Model:  "res.partner",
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
	if ok, _ := schema.HasTable(ctx, "res_company"); !ok {
		return nil
	}

	_, _ = db.Exec(ctx, `
		INSERT INTO res_company (id, name, code, currency, email, phone, city, active, created_at, updated_at)
		VALUES
			(1, 'Gooo 集团总部 (上海)', 'GOOO-SH', 'CNY', 'hq@gooo.local', '021-8888-6000', '上海', true, NOW(), NOW()),
			(2, 'Gooo 华南分公司 (深圳)', 'GOOO-SZ', 'CNY', 'sz@gooo.local', '0755-6666-8000', '深圳', true, NOW(), NOW())
		ON CONFLICT (code) DO NOTHING
	`)
	_, _ = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('res_company', 'id'), COALESCE((SELECT MAX(id) FROM res_company), 1))`)

	_, _ = db.Exec(ctx, `
		INSERT INTO res_groups (id, xml_id, name, category, comment, created_at, updated_at)
		VALUES
			(1, 'base.group_system', 'Administration / Settings', 'Administration', 'Full access to Apps, Studio, ACLs, and multi-company settings', NOW(), NOW()),
			(2, 'base.group_user', 'Internal User', 'User Types', 'Standard internal access governed by ACLs and record rules', NOW(), NOW()),
			(3, 'crm.group_sales_manager', 'CRM Sales Manager', 'Sales / CRM', 'Manage all opportunities, quotations, and approval workflows', NOW(), NOW())
		ON CONFLICT (xml_id) DO NOTHING
	`)
	_, _ = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('res_groups', 'id'), COALESCE((SELECT MAX(id) FROM res_groups), 1))`)

	adminHash, err := hash.Make(ctx, "admin123")
	if err != nil {
		return err
	}
	demoHash, err := hash.Make(ctx, "demo123")
	if err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `
		INSERT INTO res_users (id, login, name, email, password_hash, is_superuser, active, company_id, allowed_company_ids, lang, avatar_color, created_at, updated_at)
		VALUES
			(1, 'admin', '陈明 (Admin)', 'admin@gooo.local', ?, true, true, 1, '[1, 2]'::jsonb, 'en_US', '#714B67', NOW(), NOW()),
			(2, 'demo', '林悦 (华南业务)', 'demo@gooo.local', ?, false, true, 2, '[2]'::jsonb, 'en_US', '#0F766E', NOW(), NOW())
		ON CONFLICT (login) DO NOTHING
	`, adminHash, demoHash)
	_, _ = db.Exec(ctx, `SELECT setval(pg_get_serial_sequence('res_users', 'id'), COALESCE((SELECT MAX(id) FROM res_users), 1))`)

	_, _ = db.Exec(ctx, `
		INSERT INTO res_groups_users_rel (gid, uid) VALUES (1, 1), (2, 1), (3, 1), (2, 2)
		ON CONFLICT (gid, uid) DO NOTHING
	`)

	count, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM res_partner`)
	if count == 0 {
		_, _ = db.Exec(ctx, `
			INSERT INTO res_partner (name, is_company, partner_type, email, phone, job_title, city, country, company_id, active, created_at, updated_at)
			VALUES
				('星辰智造科技有限公司', true, 'customer', 'biz@xingchen.cn', '021-5092-1180', '企业客户', '上海', '中国', 1, true, NOW(), NOW()),
				('周远航', false, 'customer', 'zhou.yh@xingchen.cn', '138-0021-4420', '供应链总监', '上海', '中国', 1, true, NOW(), NOW()),
				('昆仑精密部件厂', true, 'vendor', 'supply@kunlun-parts.cn', '0512-6290-3311', '核心供应商', '苏州', '中国', 1, true, NOW(), NOW()),
				('大湾区跨境云仓集团', true, 'both', 'ops@gba-cloud.cn', '0755-8201-9910', '战略伙伴', '深圳', '中国', 2, true, NOW(), NOW()),
				('许嘉豪', false, 'customer', 'xu.jh@gba-cloud.cn', '139-2280-7715', 'IT 架构师', '深圳', '中国', 2, true, NOW(), NOW())
		`)
	}

	return nil
}

func computePartnerDisplayName(_ context.Context, _ *odoo.Env, records []map[string]any) error {
	for _, rec := range records {
		name, _ := rec["name"].(string)
		city, _ := rec["city"].(string)
		if city != "" {
			rec["display_name"] = fmt.Sprintf("%s (%s)", name, city)
		} else {
			rec["display_name"] = name
		}
	}
	return nil
}

// computePartnerLeadCount computes crm.lead counts for an entire page of partners in ONE SQL query (zero N+1).
func computePartnerLeadCount(ctx context.Context, _ *odoo.Env, records []map[string]any) error {
	if len(records) == 0 {
		return nil
	}
	for _, rec := range records {
		rec["lead_count"] = int64(0)
	}
	if hasLead, _ := schema.HasTable(ctx, "crm_lead"); !hasLead {
		return nil
	}

	ids := make([]any, 0, len(records))
	placeholders := make([]string, 0, len(records))
	for _, rec := range records {
		var id int64
		switch v := rec["id"].(type) {
		case int64:
			id = v
		case int:
			id = int64(v)
		case float64:
			id = int64(v)
		}
		if id > 0 {
			ids = append(ids, id)
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(ids)))
		}
	}
	if len(ids) == 0 {
		return nil
	}

	q := fmt.Sprintf(
		`SELECT partner_id, COUNT(*) FROM crm_lead WHERE partner_id IN (%s) AND deleted_at IS NULL GROUP BY partner_id`,
		strings.Join(placeholders, ", "),
	)
	rows, err := db.From(ctx).QueryContext(ctx, q, ids...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	counts := make(map[int64]int64, len(ids))
	for rows.Next() {
		var pid, cnt int64
		if err := rows.Scan(&pid, &cnt); err == nil {
			counts[pid] = cnt
		}
	}
	for _, rec := range records {
		var id int64
		switch v := rec["id"].(type) {
		case int64:
			id = v
		case int:
			id = int64(v)
		case float64:
			id = int64(v)
		}
		if cnt, ok := counts[id]; ok {
			rec["lead_count"] = cnt
		}
	}
	return nil
}
