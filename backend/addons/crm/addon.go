package crm

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/odoo"
)

type Addon struct{}

func New() *Addon { return &Addon{} }

func (a *Addon) Manifest() odoo.Manifest {
	return odoo.Manifest{
		Name:        "crm",
		Title:       "CRM 商机与销售漏斗",
		Version:     "1.0.0",
		Category:    "Sales / CRM",
		Source:      "official",
		Tags:        []string{"crm", "erp", "workflow", "kanban"},
		Summary:     "官方模块：看板拖拽、状态机按钮、Laravel Go 持久化审批工作流 (Durable Workflows) 与多公司隔离",
		Description: "Official modular CRM pipeline addon built on Laravel for Go + Ladoo Kernel.",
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
			Name:         "crm.lead",
			TableName:    "crm_lead",
			Description:  "商机 / 销售线索",
			RecName:      "name",
			Order:        "id desc",
			MultiCompany: true,
			AuditTrack:   true,
			StateField:   "stage",
			Fields: []odoo.FieldSpec{
				{Name: "id", Label: "ID", Type: odoo.FieldInteger, Readonly: true, Store: true, Sortable: true},
				{Name: "name", Label: "商机名称", Type: odoo.FieldChar, Required: true, Store: true, Sortable: true, Searchable: true},
				{Name: "partner_name", Label: "客户名称", Type: odoo.FieldChar, Store: true, Sortable: true, Searchable: true},
				{Name: "partner_id", Label: "关联联系人", Type: odoo.FieldMany2One, Relation: "res.partner", Store: true},
				{Name: "email_from", Label: "联系邮箱", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "phone", Label: "联系电话", Type: odoo.FieldChar, Store: true},
				{
					Name: "stage", Label: "阶段", Type: odoo.FieldSelection, Store: true, Default: "new", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "new", Label: "新建线索", Color: "slate"},
						{Key: "qualified", Label: "已确认需求", Color: "blue"},
						{Key: "proposition", Label: "方案报价", Color: "amber"},
						{Key: "won", Label: "赢单成交", Color: "emerald"},
						{Key: "lost", Label: "已丢单", Color: "rose"},
					},
				},
				{Name: "expected_revenue", Label: "预期金额 (¥)", Type: odoo.FieldMonetary, Store: true, Default: 0.0, Sortable: true},
				{Name: "probability", Label: "赢单概率 (%)", Type: odoo.FieldInteger, Store: true, Default: 20, Sortable: true},
				{
					Name: "priority", Label: "优先级", Type: odoo.FieldSelection, Store: true, Default: "medium", Sortable: true,
					Selection: []odoo.SelectionOption{
						{Key: "low", Label: "低", Color: "slate"},
						{Key: "medium", Label: "中", Color: "amber"},
						{Key: "high", Label: "高", Color: "rose"},
					},
				},
				{Name: "tag", Label: "标签", Type: odoo.FieldChar, Store: true, Searchable: true},
				{Name: "description", Label: "商机详情与跟进计划", Type: odoo.FieldText, Store: true},
				{Name: "user_id", Label: "负责人", Type: odoo.FieldMany2One, Relation: "res.users", Store: true},
				{Name: "company_id", Label: "所属公司", Type: odoo.FieldMany2One, Relation: "res.company", Store: true},
				{Name: "active", Label: "有效", Type: odoo.FieldBoolean, Store: true, Default: true},
			},
			Workflow: []odoo.StateAction{
				{Name: "action_qualify", Label: "确认需求", FromStates: []string{"new"}, ToState: "qualified", Style: "primary"},
				{Name: "action_propose", Label: "提交报价", FromStates: []string{"qualified"}, ToState: "proposition", Style: "primary"},
				{Name: "action_set_won", Label: "标记赢单", FromStates: []string{"new", "qualified", "proposition"}, ToState: "won", Style: "success"},
				{Name: "action_set_lost", Label: "标记丢单", FromStates: []string{"new", "qualified", "proposition"}, ToState: "lost", Style: "danger"},
				{Name: "action_reopen", Label: "重新开启", FromStates: []string{"lost"}, ToState: "new", Style: "secondary"},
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
					author := "System"
					var uid int64
					if env != nil {
						author = env.UserName
						uid = env.UID
					}
					for _, id := range ids {
						_, _ = db.Exec(ctx, `
							INSERT INTO mail_message (model, res_id, author_name, author_uid, message_type, body, created_at, updated_at)
							VALUES ('crm.lead', ?, ?, ?, 'notification', ?, NOW(), NOW())
						`, id, author, uid, fmt.Sprintf("商机阶段已变更为 [%v]", stage))
					}
					return nil
				},
			},
		},
	}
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
				"card_fields":  []string{"partner_name", "tag", "probability"},
				"draggable":    true,
			},
		},
		{
			XMLID: "crm.view_lead_list", Name: "crm.lead.list", Model: "crm.lead", Type: odoo.ViewList, Priority: 10,
			Arch: map[string]any{
				"columns": []string{"name", "partner_name", "stage", "expected_revenue", "probability", "priority", "tag", "company_id"},
				"filters": []map[string]any{
					{"name": "open", "label": "进行中商机", "domain": []any{[]any{"stage", "in", []any{"new", "qualified", "proposition"}}}},
					{"name": "won", "label": "已赢单", "domain": []any{[]any{"stage", "=", "won"}}},
					{"name": "high_priority", "label": "高优先级", "domain": []any{[]any{"priority", "=", "high"}}},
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
					{"title": "客户与预期收益", "fields": []string{"partner_name", "email_from", "phone", "expected_revenue", "probability"}},
					{"title": "跟进分类", "fields": []string{"stage", "priority", "tag", "company_id", "active"}},
				},
				"tabs": []map[string]any{
					{"title": "商机详情", "fields": []string{"description"}},
				},
				"chatter": true,
			},
		},
	}
}

func (a *Addon) Actions() []odoo.ActionSpec {
	return []odoo.ActionSpec{
		{
			XMLID:     "crm.action_pipeline",
			Name:      "销售漏斗 (Pipeline)",
			ResModel:  "crm.lead",
			ViewModes: []odoo.ViewType{odoo.ViewKanban, odoo.ViewList, odoo.ViewForm},
			Help:      "拖拽商机卡片切换阶段，或在表单中触发状态机与持久化审批流。",
		},
	}
}

func (a *Addon) Menus() []odoo.MenuSpec {
	return []odoo.MenuSpec{
		{XMLID: "crm.menu_root", Name: "CRM 商机", ActionXMLID: "crm.action_pipeline", Sequence: 20, Icon: "kanban", WebIconColor: "#B45309"},
	}
}

func (a *Addon) AccessRules() []odoo.AccessRuleSpec {
	return []odoo.AccessRuleSpec{
		{XMLID: "crm.acl_lead_user", Name: "crm.lead internal user", Model: "crm.lead", GroupXMLID: "base.group_user", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false},
		{XMLID: "crm.acl_lead_mgr", Name: "crm.lead sales manager", Model: "crm.lead", GroupXMLID: "crm.group_sales_manager", PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true},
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
	}
}

func (a *Addon) SeedData(ctx context.Context, env *odoo.Env) error {
	if ok, _ := schema.HasTable(ctx, "crm_lead"); !ok {
		return nil
	}
	count, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM crm_lead`)
	if count > 0 {
		return nil
	}
	_, _ = db.Exec(ctx, `
		INSERT INTO crm_lead (name, partner_name, email_from, phone, stage, expected_revenue, probability, priority, tag, description, user_id, company_id, active, created_at, updated_at)
		VALUES
			('星辰智造 ERP 私有化集群部署', '星辰智造科技有限公司', 'zhou.yh@xingchen.cn', '138-0021-4420', 'proposition', 480000, 75, 'high', '制造业', '客户需要多工厂库存协同 + Go 高并发持久审批流替代原有旧系统。', 1, 1, true, NOW(), NOW()),
			('昆仑精密 MES 接口与采购协同', '昆仑精密部件厂', 'supply@kunlun-parts.cn', '0512-6290-3311', 'qualified', 220000, 50, 'medium', '供应链', '已完成首轮技术架构对接，下周演示动态视图与表单配置。', 1, 1, true, NOW(), NOW()),
			('华东工业物联网数据中台', '申通智联设备', 'cto@st-iot.cn', '021-6011-7721', 'new', 160000, 20, 'medium', 'IoT', '官网线索接入，重点关注 PostgreSQL JSONB 动态字段扩展能力。', 1, 1, true, NOW(), NOW()),
			('大湾区跨境云仓 OMS/WMS 一体化', '大湾区跨境云仓集团', 'xu.jh@gba-cloud.cn', '139-2280-7715', 'won', 650000, 100, 'high', '跨境电商', '已签署正式合同，进入 Gooo 插件定制开发阶段。', 2, 2, true, NOW(), NOW()),
			('深圳跨境独立站多币种财务对接', '海帆出海贸易', 'finance@haifan.io', '0755-8832-1190', 'qualified', 195000, 45, 'high', '财务自动化', '需求明确：需要多公司报表合并与权限隔离。', 2, 2, true, NOW(), NOW())
	`)
	return nil
}
