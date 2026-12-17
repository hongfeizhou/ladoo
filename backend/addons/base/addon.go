package base

import (
	"context"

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
		Summary:     "Ladoo 核心内核：多公司、用户与 RBAC 权限组、联系人主数据、动态模型与视图元数据引擎",
		Description: "Provides res.company, res.users, res.groups, res.partner, ir.model, ir.ui.view, ir.model.access, and ir.rule.",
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
			Description:  "联系人 / 客户 / 供应商",
			RecName:      "name",
			Order:        "id desc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "名称", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "is_company", Label: "是否公司", Type: odoo.FieldBoolean, Store: true, Default: false},
				{
					Name: "partner_type", Label: "业务类型", Type: odoo.FieldSelection, Store: true, Default: "customer", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "customer", Label: "客户", Color: "emerald"},
						{Key: "vendor", Label: "供应商", Color: "amber"},
						{Key: "both", Label: "客户 & 供应商", Color: "indigo"},
					},
				},
				{Name: "email", Label: "邮箱", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "phone", Label: "电话", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "mobile", Label: "手机", Type: odoo.FieldChar, Store: true},
				{Name: "job_title", Label: "职位", Type: odoo.FieldChar, Store: true},
				{Name: "city", Label: "城市", Type: odoo.FieldChar, Store: true, Sortable: true, Searchable: true},
				{Name: "country", Label: "国家/地区", Type: odoo.FieldChar, Store: true, Default: "中国"},
				{Name: "website", Label: "网站", Type: odoo.FieldChar, Store: true},
				{Name: "vat", Label: "税号", Type: odoo.FieldChar, Store: true},
				{Name: "comment", Label: "内部备注", Type: odoo.FieldText, Store: true},
				{Name: "active", Label: "启用", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "company_id", Label: "所属公司", Type: odoo.FieldMany2One, Relation: "res.company", Store: true, Sortable: true},
			},
		},
		{
			Name:         "res.company",
			TableName:    "res_company",
			Description:  "公司实体",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: false,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "公司名称", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "code", Label: "公司代码", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "currency", Label: "本位币", Type: odoo.FieldChar, Store: true, Default: "CNY"},
				{Name: "email", Label: "企业邮箱", Type: odoo.FieldChar, Store: true},
				{Name: "phone", Label: "联系电话", Type: odoo.FieldChar, Store: true},
				{Name: "city", Label: "所在城市", Type: odoo.FieldChar, Store: true},
				{Name: "active", Label: "启用", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "res.users",
			TableName:    "res_users",
			Description:  "系统用户",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: true,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "姓名", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "login", Label: "登录账号", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "email", Label: "邮箱", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "is_superuser", Label: "超级管理员", Type: odoo.FieldBoolean, Store: true, Default: false, Groups: []string{"base.group_system"}},
				{Name: "company_id", Label: "默认公司", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{Name: "lang", Label: "语言", Type: odoo.FieldChar, Store: true, Default: "zh_CN"},
				{Name: "active", Label: "启用", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
		},
		{
			Name:         "res.groups",
			TableName:    "res_groups",
			Description:  "RBAC 权限组",
			RecName:      "name",
			Order:        "id asc",
			MultiCompany: false,
			AuditTrack:   true,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "xml_id", Label: "XML ID", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "权限组名称", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "category", Label: "分类", Type: odoo.FieldChar, Store: true, Default: "Administration"},
				{Name: "comment", Label: "说明", Type: odoo.FieldText, Store: true},
			},
		},
		{
			Name:         "ir.model.access",
			TableName:    "ir_model_access",
			Description:  "模型访问权限矩阵 (ACL)",
			RecName:      "name",
			Order:        "model asc, id asc",
			MultiCompany: false,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "xml_id", Label: "XML ID", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "规则名称", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "model", Label: "目标模型", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "group_xml_id", Label: "权限组", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "perm_read", Label: "读取", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_write", Label: "写入", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "perm_create", Label: "创建", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "perm_unlink", Label: "删除", Type: odoo.FieldBoolean, Store: true, Default: false},
			},
		},
		{
			Name:         "ir.rule",
			TableName:    "ir_rule",
			Description:  "行级记录规则 (Record Rules)",
			RecName:      "name",
			Order:        "model asc, id asc",
			MultiCompany: false,
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true},
				{Name: "xml_id", Label: "XML ID", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "name", Label: "规则名称", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "model", Label: "目标模型", Type: odoo.FieldChar, Required: true, Store: true, Searchable: true},
				{Name: "group_xml_id", Label: "权限组", Type: odoo.FieldChar, Store: true},
				{Name: "global", Label: "全局规则", Type: odoo.FieldBoolean, Store: true, Default: false},
				{Name: "domain_force", Label: "Domain 过滤表达式", Type: odoo.FieldJSON, Store: true},
				{Name: "perm_read", Label: "读", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_write", Label: "写", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_create", Label: "增", Type: odoo.FieldBoolean, Store: true, Default: true},
				{Name: "perm_unlink", Label: "删", Type: odoo.FieldBoolean, Store: true, Default: true},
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
					{"name": "customers", "label": "仅客户", "domain": []any{[]any{"partner_type", "in", []any{"customer", "both"}}}},
					{"name": "vendors", "label": "仅供应商", "domain": []any{[]any{"partner_type", "in", []any{"vendor", "both"}}}},
					{"name": "companies", "label": "企业客户", "domain": []any{[]any{"is_company", "=", true}}},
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
					{"title": "基本信息", "fields": []string{"is_company", "partner_type", "email", "phone", "mobile"}},
					{"title": "地址与归属", "fields": []string{"city", "country", "website", "vat", "company_id", "active"}},
				},
				"tabs": []map[string]any{
					{"title": "内部备注", "fields": []string{"comment"}},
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
					{"title": "公司档案", "fields": []string{"code", "currency", "city"}},
					{"title": "联系方式", "fields": []string{"email", "phone", "active"}},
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
					{"title": "账号凭证", "fields": []string{"login", "email", "lang"}},
					{"title": "公司与权限", "fields": []string{"company_id", "is_superuser", "active"}},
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
					{"title": "组定义", "fields": []string{"xml_id", "category"}},
					{"title": "说明", "fields": []string{"comment"}},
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
					{"title": "绑定对象", "fields": []string{"xml_id", "model", "group_xml_id"}},
					{"title": "CRUD 权限", "fields": []string{"perm_read", "perm_write", "perm_create", "perm_unlink"}},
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
					{"title": "规则范围", "fields": []string{"xml_id", "model", "group_xml_id", "global"}},
					{"title": "生效操作", "fields": []string{"perm_read", "perm_write", "perm_create", "perm_unlink"}},
				},
				"tabs": []map[string]any{
					{"title": "Domain 表达式", "fields": []string{"domain_force"}},
				},
			},
		},
	}
}

func (a *Addon) Actions() []odoo.ActionSpec {
	return []odoo.ActionSpec{
		{
			XMLID:     "base.action_partner",
			Name:      "联系人",
			ResModel:  "res.partner",
			ViewModes: []odoo.ViewType{odoo.ViewKanban, odoo.ViewList, odoo.ViewForm},
			Help:      "统一管理客户、供应商与企业联系人，自动遵循多公司隔离规则。",
		},
		{XMLID: "base.action_company", Name: "公司管理", ResModel: "res.company", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_users", Name: "用户管理", ResModel: "res.users", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_groups", Name: "RBAC 权限组", ResModel: "res.groups", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_acl", Name: "模型访问权限 (ir.model.access)", ResModel: "ir.model.access", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
		{XMLID: "base.action_rules", Name: "行级记录规则 (ir.rule)", ResModel: "ir.rule", ViewModes: []odoo.ViewType{odoo.ViewList, odoo.ViewForm}},
	}
}

func (a *Addon) Menus() []odoo.MenuSpec {
	return []odoo.MenuSpec{
		{XMLID: "base.menu_contacts_root", Name: "联系人", ActionXMLID: "base.action_partner", Sequence: 10, Icon: "users", WebIconColor: "#0F766E"},
		{XMLID: "base.menu_settings_root", Name: "系统设置", ActionXMLID: "base.action_company", Sequence: 90, Icon: "settings", WebIconColor: "#475569", Groups: []string{"base.group_system"}},
		{XMLID: "base.menu_companies", Name: "多公司管理", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_company", Sequence: 10},
		{XMLID: "base.menu_users", Name: "用户列表", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_users", Sequence: 20},
		{XMLID: "base.menu_groups", Name: "RBAC 权限组", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_groups", Sequence: 30},
		{XMLID: "base.menu_acl", Name: "访问控制矩阵 (ACL)", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_acl", Sequence: 40},
		{XMLID: "base.menu_rules", Name: "记录规则 (ir.rule)", ParentXMLID: "base.menu_settings_root", ActionXMLID: "base.action_rules", Sequence: 50},
	}
}

func (a *Addon) AccessRules() []odoo.AccessRuleSpec {
	return []odoo.AccessRuleSpec{
		{XMLID: "base.acl_partner_user", Name: "res.partner user", Model: "res.partner", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "base.acl_partner_sys", Name: "res.partner admin", Model: "res.partner", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
		{XMLID: "base.acl_company_user", Name: "res.company read", Model: "res.company", GroupXMLID: "base.group_user", PermRead: true},
		{XMLID: "base.acl_company_sys", Name: "res.company admin", Model: "res.company", GroupXMLID: "base.group_system", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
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
			Name:   "联系人多公司隔离规则",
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
			(1, 'base.group_system', '系统管理员 (Settings)', 'Administration', '拥有模块管理、动态模型、ACL 与全公司配置权限', NOW(), NOW()),
			(2, 'base.group_user', '内部员工 (Internal User)', 'User Types', '基础业务访问权限，受行级记录规则约束', NOW(), NOW()),
			(3, 'crm.group_sales_manager', 'CRM 销售经理', 'Sales / CRM', '可查看并管理所在公司全部商机与持久审批流', NOW(), NOW())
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
			(1, 'admin', '陈明 (Admin)', 'admin@gooo.local', ?, true, true, 1, '[1, 2]'::jsonb, 'zh_CN', '#714B67', NOW(), NOW()),
			(2, 'demo', '林悦 (华南业务)', 'demo@gooo.local', ?, false, true, 2, '[2]'::jsonb, 'zh_CN', '#0F766E', NOW(), NOW())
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
