import type {
  AccessRuleSpec,
  ActionSpec,
  Company,
  MailMessage,
  MenuNode,
  ModelSpec,
  ModuleInfo,
  RecordRuleSpec,
  SearchReadResult,
  SessionInfo,
  ViewBundle,
  ViewSpec,
} from '@/types/odoo'

/**
 * Local in-browser mirror of the Goravel Odoo Kernel so the UI works immediately
 * even before Go + PostgreSQL are started. When Goravel (:8069) is reachable,
 * api/client.ts routes every call directly to the live Go backend.
 */
class DemoKernel {
  private companies: Company[] = [
    { id: 1, name: 'Gooo 集团总部 (上海)', code: 'GOOO-SH', currency: 'CNY', email: 'hq@gooo.local', phone: '021-8888-6000', city: '上海', active: true },
    { id: 2, name: 'Gooo 华南分公司 (深圳)', code: 'GOOO-SZ', currency: 'CNY', email: 'sz@gooo.local', phone: '0755-6666-8000', city: '深圳', active: true },
  ]

  private users = [
    { id: 1, login: 'admin', name: '陈明 (Admin)', email: 'admin@gooo.local', is_superuser: true, active: true, company_id: 1, allowed_company_ids: [1, 2], lang: 'zh_CN', groups: ['base.group_system', 'base.group_user', 'crm.group_sales_manager'] },
    { id: 2, login: 'demo', name: '林悦 (华南业务)', email: 'demo@gooo.local', is_superuser: false, active: true, company_id: 2, allowed_company_ids: [2], lang: 'zh_CN', groups: ['base.group_user'] },
  ]

  private modules: ModuleInfo[] = [
    {
      name: 'base',
      title: 'Base Core Kernel',
      version: '1.0.0',
      category: 'Hidden / Kernel',
      source: 'official',
      tags: ['erp', 'core', 'rbac', 'multi-company', 'go', 'laravel'],
      summary: 'Ladoo 核心内核：多公司、用户与 RBAC 权限组、联系人主数据、动态模型与视图元数据引擎',
      description: 'Provides res.company, res.users, res.groups, res.partner, ir.model, ir.ui.view, ir.model.access, and ir.rule.',
      author: 'Ladoo Official',
      depends: [],
      auto_install: true,
      application: false,
      icon: 'layers',
      color: '#714B67',
      state: 'installed',
      model_count: 6,
      view_count: 13,
      menu_count: 7,
    },
    {
      name: 'crm',
      title: 'CRM 商机与销售漏斗',
      version: '1.0.0',
      category: 'Sales / CRM',
      source: 'official',
      tags: ['crm', 'erp', 'workflow', 'kanban'],
      summary: '官方模块：看板拖拽、状态机按钮、Laravel Go 持久化审批工作流 (Durable Workflows) 与多公司隔离',
      description: 'Official modular CRM pipeline addon built on Laravel for Go + Ladoo Kernel.',
      author: 'Ladoo Official',
      depends: ['base'],
      auto_install: true,
      application: true,
      icon: 'kanban',
      color: '#B45309',
      state: 'installed',
      model_count: 1,
      view_count: 3,
      menu_count: 1,
    },
    {
      name: 'partner_rating',
      title: '客户信用评级扩展 (示例插件)',
      version: '1.0.0',
      category: 'Community / CRM',
      source: 'community',
      tags: ['community', 'crm', 'erp', 'extension'],
      summary: '第三方插件示例：通过 _inherit 与视图继承零侵入为官方 res.partner 增加信用等级字段',
      description: 'Demonstrates how third-party modules in extra_addons/ extend official models without modifying backend/addons/.',
      author: 'Community Example',
      depends: ['base'],
      auto_install: false,
      application: false,
      icon: 'star',
      color: '#017E84',
      state: 'uninstalled',
      model_count: 1,
      view_count: 1,
      menu_count: 0,
    },
    {
      name: 'cms_blog',
      title: 'CMS 内容与文章发布',
      version: '1.0.0',
      category: 'Website / CMS',
      source: 'community',
      tags: ['cms', 'web', 'blog', 'community'],
      summary: '零 Go 代码声明式第三方插件：仅通过 LADOO_ADDONS_PATHS 扫描 manifest.json 自动建表并生成看板/列表/表单与发布状态机',
      description: 'Zero-compile declarative CMS Blog addon loaded dynamically from LADOO_ADDONS_PATHS without rebuilding the Go binary.',
      author: 'Ladoo Community',
      depends: ['base'],
      auto_install: false,
      application: true,
      icon: 'file-text',
      color: '#2563EB',
      state: 'uninstalled',
      model_count: 1,
      view_count: 3,
      menu_count: 1,
    },
  ]

  private models: Record<string, ModelSpec> = {
    'res.partner': {
      name: 'res.partner',
      table_name: 'res_partner',
      description: '联系人 / 客户 / 供应商',
      module: 'base',
      rec_name: 'name',
      order: 'id desc',
      multi_company: true,
      audit_track: true,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true, sortable: true },
        { name: 'name', label: '名称', type: 'char', required: true, store: true, sortable: true, searchable: true },
        { name: 'is_company', label: '是否公司', type: 'boolean', store: true, default: false },
        {
          name: 'partner_type', label: '业务类型', type: 'selection', store: true, default: 'customer', sortable: true,
          selection: [
            { key: 'customer', label: '客户', color: 'emerald' },
            { key: 'vendor', label: '供应商', color: 'amber' },
            { key: 'both', label: '客户 & 供应商', color: 'indigo' },
          ],
        },
        { name: 'email', label: '邮箱', type: 'char', store: true, searchable: true },
        { name: 'phone', label: '电话', type: 'char', store: true, searchable: true },
        { name: 'mobile', label: '手机', type: 'char', store: true },
        { name: 'job_title', label: '职位', type: 'char', store: true },
        { name: 'city', label: '城市', type: 'char', store: true, sortable: true, searchable: true },
        { name: 'country', label: '国家/地区', type: 'char', store: true, default: '中国' },
        { name: 'website', label: '网站', type: 'char', store: true },
        { name: 'vat', label: '税号', type: 'char', store: true },
        { name: 'comment', label: '内部备注', type: 'text', store: true },
        { name: 'active', label: '启用', type: 'boolean', store: true, default: true },
        { name: 'company_id', label: '所属公司', type: 'many2one', relation: 'res.company', store: true, sortable: true },
      ],
    },
    'res.company': {
      name: 'res.company',
      table_name: 'res_company',
      description: '公司实体',
      module: 'base',
      rec_name: 'name',
      order: 'id asc',
      multi_company: false,
      audit_track: true,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true },
        { name: 'name', label: '公司名称', type: 'char', required: true, store: true, searchable: true },
        { name: 'code', label: '公司代码', type: 'char', required: true, store: true, searchable: true },
        { name: 'currency', label: '本位币', type: 'char', store: true, default: 'CNY' },
        { name: 'email', label: '企业邮箱', type: 'char', store: true },
        { name: 'phone', label: '联系电话', type: 'char', store: true },
        { name: 'city', label: '所在城市', type: 'char', store: true },
        { name: 'active', label: '启用', type: 'boolean', store: true, default: true },
      ],
    },
    'res.users': {
      name: 'res.users',
      table_name: 'res_users',
      description: '系统用户',
      module: 'base',
      rec_name: 'name',
      order: 'id asc',
      multi_company: false,
      audit_track: true,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true },
        { name: 'name', label: '姓名', type: 'char', required: true, store: true, searchable: true },
        { name: 'login', label: '登录账号', type: 'char', required: true, store: true, searchable: true },
        { name: 'email', label: '邮箱', type: 'char', store: true, searchable: true },
        { name: 'company_id', label: '默认公司', type: 'many2one', relation: 'res.company', store: true },
        { name: 'is_superuser', label: '超级管理员', type: 'boolean', store: true, default: false },
        { name: 'lang', label: '语言', type: 'char', store: true, default: 'zh_CN' },
        { name: 'active', label: '启用', type: 'boolean', store: true, default: true },
      ],
    },
    'res.groups': {
      name: 'res.groups',
      table_name: 'res_groups',
      description: 'RBAC 权限组',
      module: 'base',
      rec_name: 'name',
      order: 'id asc',
      multi_company: false,
      audit_track: true,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true },
        { name: 'xml_id', label: 'XML ID', type: 'char', required: true, store: true, searchable: true },
        { name: 'name', label: '权限组名称', type: 'char', required: true, store: true, searchable: true },
        { name: 'category', label: '分类', type: 'char', store: true, default: 'Administration' },
        { name: 'comment', label: '说明', type: 'text', store: true },
      ],
    },
    'ir.model.access': {
      name: 'ir.model.access',
      table_name: 'ir_model_access',
      description: '模型访问权限矩阵 (ACL)',
      module: 'base',
      rec_name: 'name',
      order: 'model asc',
      multi_company: false,
      audit_track: false,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true },
        { name: 'xml_id', label: 'XML ID', type: 'char', required: true, store: true, searchable: true },
        { name: 'name', label: '规则名称', type: 'char', required: true, store: true, searchable: true },
        { name: 'model', label: '目标模型', type: 'char', required: true, store: true, searchable: true },
        { name: 'group_xml_id', label: '权限组', type: 'char', store: true },
        { name: 'perm_read', label: '读取', type: 'boolean', store: true, default: true },
        { name: 'perm_write', label: '写入', type: 'boolean', store: true, default: false },
        { name: 'perm_create', label: '创建', type: 'boolean', store: true, default: false },
        { name: 'perm_unlink', label: '删除', type: 'boolean', store: true, default: false },
      ],
    },
    'ir.rule': {
      name: 'ir.rule',
      table_name: 'ir_rule',
      description: '行级记录规则 (Record Rules)',
      module: 'base',
      rec_name: 'name',
      order: 'model asc',
      multi_company: false,
      audit_track: false,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true },
        { name: 'xml_id', label: 'XML ID', type: 'char', required: true, store: true, searchable: true },
        { name: 'name', label: '规则名称', type: 'char', required: true, store: true, searchable: true },
        { name: 'model', label: '目标模型', type: 'char', required: true, store: true, searchable: true },
        { name: 'group_xml_id', label: '权限组', type: 'char', store: true },
        { name: 'global', label: '全局规则', type: 'boolean', store: true, default: true },
        { name: 'domain_force', label: 'Domain 表达式', type: 'json', store: true },
        { name: 'perm_read', label: '读', type: 'boolean', store: true, default: true },
        { name: 'perm_write', label: '写', type: 'boolean', store: true, default: true },
        { name: 'perm_unlink', label: '删', type: 'boolean', store: true, default: true },
      ],
    },
    'crm.lead': {
      name: 'crm.lead',
      table_name: 'crm_lead',
      description: '商机 / 销售线索',
      module: 'crm',
      rec_name: 'name',
      order: 'id desc',
      multi_company: true,
      audit_track: true,
      state_field: 'stage',
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true, sortable: true },
        { name: 'name', label: '商机名称', type: 'char', required: true, store: true, sortable: true, searchable: true },
        { name: 'partner_name', label: '客户名称', type: 'char', store: true, sortable: true, searchable: true },
        { name: 'email_from', label: '联系邮箱', type: 'char', store: true, searchable: true },
        { name: 'phone', label: '联系电话', type: 'char', store: true },
        {
          name: 'stage', label: '阶段', type: 'selection', store: true, default: 'new', sortable: true,
          selection: [
            { key: 'new', label: '新建线索', color: 'slate' },
            { key: 'qualified', label: '已确认需求', color: 'blue' },
            { key: 'proposition', label: '方案报价', color: 'amber' },
            { key: 'won', label: '赢单成交', color: 'emerald' },
            { key: 'lost', label: '已丢单', color: 'rose' },
          ],
        },
        { name: 'expected_revenue', label: '预期金额 (¥)', type: 'monetary', store: true, default: 0, sortable: true },
        { name: 'probability', label: '赢单概率 (%)', type: 'integer', store: true, default: 20, sortable: true },
        {
          name: 'priority', label: '优先级', type: 'selection', store: true, default: 'medium', sortable: true,
          selection: [
            { key: 'low', label: '低', color: 'slate' },
            { key: 'medium', label: '中', color: 'amber' },
            { key: 'high', label: '高', color: 'rose' },
          ],
        },
        { name: 'tag', label: '标签', type: 'char', store: true, searchable: true },
        { name: 'description', label: '商机详情与跟进计划', type: 'text', store: true },
        { name: 'company_id', label: '所属公司', type: 'many2one', relation: 'res.company', store: true },
        { name: 'active', label: '有效', type: 'boolean', store: true, default: true },
      ],
      workflow: [
        { name: 'action_qualify', label: '确认需求', from_states: ['new'], to_state: 'qualified', style: 'primary' },
        { name: 'action_propose', label: '提交报价', from_states: ['qualified'], to_state: 'proposition', style: 'primary' },
        { name: 'action_set_won', label: '标记赢单', from_states: ['new', 'qualified', 'proposition'], to_state: 'won', style: 'success' },
        { name: 'action_set_lost', label: '标记丢单', from_states: ['new', 'qualified', 'proposition'], to_state: 'lost', style: 'danger' },
        { name: 'action_reopen', label: '重新开启', from_states: ['lost'], to_state: 'new', style: 'secondary' },
      ],
    },
  }

  private views: Record<string, Partial<Record<'list' | 'form' | 'kanban', ViewSpec>>> = {
    'res.partner': {
      list: {
        xml_id: 'base.view_partner_list', name: 'res.partner.list', model: 'res.partner', type: 'list', priority: 10,
        arch: {
          columns: ['name', 'partner_type', 'email', 'phone', 'city', 'company_id', 'active'],
          filters: [
            { name: 'customers', label: '仅客户', domain: [['partner_type', 'in', ['customer', 'both']]] },
            { name: 'vendors', label: '仅供应商', domain: [['partner_type', 'in', ['vendor', 'both']]] },
            { name: 'companies', label: '企业客户', domain: [['is_company', '=', true]] },
          ],
        },
      },
      kanban: {
        xml_id: 'base.view_partner_kanban', name: 'res.partner.kanban', model: 'res.partner', type: 'kanban', priority: 10,
        arch: { group_by: 'partner_type', title_field: 'name', badge_field: 'partner_type', card_fields: ['email', 'phone', 'city'], draggable: true },
      },
      form: {
        xml_id: 'base.view_partner_form', name: 'res.partner.form', model: 'res.partner', type: 'form', priority: 10,
        arch: {
          title_field: 'name', subtitle_field: 'job_title',
          groups: [
            { title: '基本信息', fields: ['is_company', 'partner_type', 'email', 'phone', 'mobile'] },
            { title: '地址与归属', fields: ['city', 'country', 'website', 'vat', 'company_id', 'active'] },
          ],
          tabs: [{ title: '内部备注', fields: ['comment'] }],
          chatter: true,
        },
      },
    },
    'res.company': {
      list: { xml_id: 'base.view_company_list', name: 'res.company.list', model: 'res.company', type: 'list', priority: 10, arch: { columns: ['code', 'name', 'currency', 'city', 'email', 'active'] } },
      form: {
        xml_id: 'base.view_company_form', name: 'res.company.form', model: 'res.company', type: 'form', priority: 10,
        arch: { title_field: 'name', groups: [{ title: '公司档案', fields: ['code', 'currency', 'city'] }, { title: '联系方式', fields: ['email', 'phone', 'active'] }] },
      },
    },
    'res.users': {
      list: { xml_id: 'base.view_users_list', name: 'res.users.list', model: 'res.users', type: 'list', priority: 10, arch: { columns: ['name', 'login', 'email', 'company_id', 'is_superuser', 'lang', 'active'] } },
      form: {
        xml_id: 'base.view_users_form', name: 'res.users.form', model: 'res.users', type: 'form', priority: 10,
        arch: { title_field: 'name', groups: [{ title: '账号凭证', fields: ['login', 'email', 'lang'] }, { title: '公司与权限', fields: ['company_id', 'is_superuser', 'active'] }] },
      },
    },
    'res.groups': {
      list: { xml_id: 'base.view_groups_list', name: 'res.groups.list', model: 'res.groups', type: 'list', priority: 10, arch: { columns: ['xml_id', 'name', 'category', 'comment'] } },
      form: {
        xml_id: 'base.view_groups_form', name: 'res.groups.form', model: 'res.groups', type: 'form', priority: 10,
        arch: { title_field: 'name', groups: [{ title: '组定义', fields: ['xml_id', 'category'] }, { title: '说明', fields: ['comment'] }] },
      },
    },
    'ir.model.access': {
      list: { xml_id: 'base.view_acl_list', name: 'ir.model.access.list', model: 'ir.model.access', type: 'list', priority: 10, arch: { columns: ['model', 'name', 'group_xml_id', 'perm_read', 'perm_write', 'perm_create', 'perm_unlink'] } },
      form: {
        xml_id: 'base.view_acl_form', name: 'ir.model.access.form', model: 'ir.model.access', type: 'form', priority: 10,
        arch: { title_field: 'name', groups: [{ title: '绑定对象', fields: ['xml_id', 'model', 'group_xml_id'] }, { title: 'CRUD 权限', fields: ['perm_read', 'perm_write', 'perm_create', 'perm_unlink'] }] },
      },
    },
    'ir.rule': {
      list: { xml_id: 'base.view_rule_list', name: 'ir.rule.list', model: 'ir.rule', type: 'list', priority: 10, arch: { columns: ['model', 'name', 'group_xml_id', 'global', 'perm_read', 'perm_write', 'perm_unlink'] } },
      form: {
        xml_id: 'base.view_rule_form', name: 'ir.rule.form', model: 'ir.rule', type: 'form', priority: 10,
        arch: { title_field: 'name', groups: [{ title: '规则范围', fields: ['xml_id', 'model', 'group_xml_id', 'global'] }, { title: '生效操作', fields: ['perm_read', 'perm_write', 'perm_unlink'] }], tabs: [{ title: 'Domain 表达式', fields: ['domain_force'] }] },
      },
    },
    'crm.lead': {
      kanban: {
        xml_id: 'crm.view_lead_kanban', name: 'crm.lead.kanban', model: 'crm.lead', type: 'kanban', priority: 10,
        arch: { group_by: 'stage', sum_field: 'expected_revenue', title_field: 'name', badge_field: 'priority', amount_field: 'expected_revenue', card_fields: ['partner_name', 'tag', 'probability'], draggable: true },
      },
      list: {
        xml_id: 'crm.view_lead_list', name: 'crm.lead.list', model: 'crm.lead', type: 'list', priority: 10,
        arch: {
          columns: ['name', 'partner_name', 'stage', 'expected_revenue', 'probability', 'priority', 'tag', 'company_id'],
          filters: [
            { name: 'open', label: '进行中商机', domain: [['stage', 'in', ['new', 'qualified', 'proposition']]] },
            { name: 'won', label: '已赢单', domain: [['stage', '=', 'won']] },
            { name: 'high_priority', label: '高优先级', domain: [['priority', '=', 'high']] },
          ],
        },
      },
      form: {
        xml_id: 'crm.view_lead_form', name: 'crm.lead.form', model: 'crm.lead', type: 'form', priority: 10,
        arch: {
          title_field: 'name', subtitle_field: 'partner_name', statusbar: 'stage',
          groups: [
            { title: '客户与预期收益', fields: ['partner_name', 'email_from', 'phone', 'expected_revenue', 'probability'] },
            { title: '跟进分类', fields: ['stage', 'priority', 'tag', 'company_id', 'active'] },
          ],
          tabs: [{ title: '商机详情', fields: ['description'] }],
          chatter: true,
        },
      },
    },
  }

  private records: Record<string, Record<string, any>[]> = {
    'res.company': [
      { id: 1, name: 'Gooo 集团总部 (上海)', code: 'GOOO-SH', currency: 'CNY', email: 'hq@gooo.local', phone: '021-8888-6000', city: '上海', active: true },
      { id: 2, name: 'Gooo 华南分公司 (深圳)', code: 'GOOO-SZ', currency: 'CNY', email: 'sz@gooo.local', phone: '0755-6666-8000', city: '深圳', active: true },
    ],
    'res.users': [
      { id: 1, login: 'admin', name: '陈明 (Admin)', email: 'admin@gooo.local', is_superuser: true, company_id: 1, lang: 'zh_CN', active: true },
      { id: 2, login: 'demo', name: '林悦 (华南业务)', email: 'demo@gooo.local', is_superuser: false, company_id: 2, lang: 'zh_CN', active: true },
    ],
    'res.groups': [
      { id: 1, xml_id: 'base.group_system', name: '系统管理员 (Settings)', category: 'Administration', comment: '拥有模块管理、动态模型、ACL 与全公司配置权限' },
      { id: 2, xml_id: 'base.group_user', name: '内部员工 (Internal User)', category: 'User Types', comment: '基础业务访问权限，受行级记录规则约束' },
      { id: 3, xml_id: 'crm.group_sales_manager', name: 'CRM 销售经理', category: 'Sales / CRM', comment: '可查看并管理所在公司全部商机' },
    ],
    'res.partner': [
      { id: 1, name: '星辰智造科技有限公司', is_company: true, partner_type: 'customer', email: 'biz@xingchen.cn', phone: '021-5092-1180', job_title: '企业客户', city: '上海', country: '中国', company_id: 1, active: true, comment: '重点制造业客户，使用私有化 Gooo ERP 集群。' },
      { id: 2, name: '周远航', is_company: false, partner_type: 'customer', email: 'zhou.yh@xingchen.cn', phone: '138-0021-4420', job_title: '供应链总监', city: '上海', country: '中国', company_id: 1, active: true, comment: '主要项目决策人。' },
      { id: 3, name: '昆仑精密部件厂', is_company: true, partner_type: 'vendor', email: 'supply@kunlun-parts.cn', phone: '0512-6290-3311', job_title: '核心供应商', city: '苏州', country: '中国', company_id: 1, active: true, comment: '长三角核心精密件供应商。' },
      { id: 4, name: '大湾区跨境云仓集团', is_company: true, partner_type: 'both', email: 'ops@gba-cloud.cn', phone: '0755-8201-9910', job_title: '战略伙伴', city: '深圳', country: '中国', company_id: 2, active: true, comment: '华南分公司核心客户兼海外仓服务商。' },
      { id: 5, name: '许嘉豪', is_company: false, partner_type: 'customer', email: 'xu.jh@gba-cloud.cn', phone: '139-2280-7715', job_title: 'IT 架构师', city: '深圳', country: '中国', company_id: 2, active: true, comment: '技术评估负责人。' },
    ],
    'crm.lead': [
      { id: 1, name: '星辰智造 ERP 私有化集群部署', partner_name: '星辰智造科技有限公司', email_from: 'zhou.yh@xingchen.cn', phone: '138-0021-4420', stage: 'proposition', expected_revenue: 480000, probability: 75, priority: 'high', tag: '制造业', description: '客户需要多工厂库存协同 + Go 高并发审批流替代原有旧系统。', company_id: 1, active: true },
      { id: 2, name: '昆仑精密 MES 接口与采购协同', partner_name: '昆仑精密部件厂', email_from: 'supply@kunlun-parts.cn', phone: '0512-6290-3311', stage: 'qualified', expected_revenue: 220000, probability: 50, priority: 'medium', tag: '供应链', description: '已完成首轮技术架构对接，下周演示动态视图与表单配置。', company_id: 1, active: true },
      { id: 3, name: '华东工业物联网数据中台', partner_name: '申通智联设备', email_from: 'cto@st-iot.cn', phone: '021-6011-7721', stage: 'new', expected_revenue: 160000, probability: 20, priority: 'medium', tag: 'IoT', description: '官网线索接入，重点关注 PostgreSQL JSONB 动态字段扩展能力。', company_id: 1, active: true },
      { id: 4, name: '大湾区跨境云仓 OMS/WMS 一体化', partner_name: '大湾区跨境云仓集团', email_from: 'xu.jh@gba-cloud.cn', phone: '139-2280-7715', stage: 'won', expected_revenue: 650000, probability: 100, priority: 'high', tag: '跨境电商', description: '已签署正式合同，进入 Gooo 插件定制开发阶段。', company_id: 2, active: true },
      { id: 5, name: '深圳跨境独立站多币种财务对接', partner_name: '海帆出海贸易', email_from: 'finance@haifan.io', phone: '0755-8832-1190', stage: 'qualified', expected_revenue: 195000, probability: 45, priority: 'high', tag: '财务自动化', description: '需求明确：需要多公司报表合并与权限隔离。', company_id: 2, active: true },
    ],
    'ir.model.access': [
      { id: 1, xml_id: 'base.acl_partner_user', name: 'res.partner user', model: 'res.partner', group_xml_id: 'base.group_user', perm_read: true, perm_write: true, perm_create: true, perm_unlink: false },
      { id: 2, xml_id: 'base.acl_partner_sys', name: 'res.partner admin', model: 'res.partner', group_xml_id: 'base.group_system', perm_read: true, perm_write: true, perm_create: true, perm_unlink: true },
      { id: 3, xml_id: 'crm.acl_lead_user', name: 'crm.lead internal user', model: 'crm.lead', group_xml_id: 'base.group_user', perm_read: true, perm_write: true, perm_create: true, perm_unlink: false },
      { id: 4, xml_id: 'crm.acl_lead_mgr', name: 'crm.lead sales manager', model: 'crm.lead', group_xml_id: 'crm.group_sales_manager', perm_read: true, perm_write: true, perm_create: true, perm_unlink: true },
    ],
    'ir.rule': [
      { id: 1, xml_id: 'base.rule_partner_multi_company', name: '联系人多公司隔离规则', model: 'res.partner', group_xml_id: '', global: true, domain_force: ['|', ['company_id', '=', null], ['company_id', 'in', '$company.allowed_ids']], perm_read: true, perm_write: true, perm_unlink: true },
      { id: 2, xml_id: 'crm.rule_lead_multi_company', name: 'CRM 商机多公司隔离规则', model: 'crm.lead', group_xml_id: '', global: true, domain_force: ['|', ['company_id', '=', null], ['company_id', 'in', '$company.allowed_ids']], perm_read: true, perm_write: true, perm_unlink: true },
    ],
  }

  private messages: MailMessage[] = [
    { id: 1, model: 'crm.lead', res_id: 1, author_name: '陈明 (Admin)', author_uid: 1, message_type: 'notification', body: '商机阶段已变更为 [proposition]', created_at: new Date(Date.now() - 86400_000).toISOString() },
    { id: 2, model: 'crm.lead', res_id: 1, author_name: '陈明 (Admin)', author_uid: 1, message_type: 'comment', body: '已向星辰智造发送 Goravel + PostgreSQL 私有化部署架构方案，客户对多公司记录规则隔离非常满意。', created_at: new Date(Date.now() - 3600_000 * 4).toISOString() },
    { id: 3, model: 'crm.lead', res_id: 4, author_name: '林悦 (华南业务)', author_uid: 2, message_type: 'notification', body: '商机阶段已变更为 [won]', created_at: new Date(Date.now() - 3600_000 * 12).toISOString() },
  ]

  private currentUserLogin = 'admin'

  login(login: string, password: string) {
    const u = this.users.find((x) => x.login === login)
    if (!u || (login === 'admin' && password !== 'admin123') || (login === 'demo' && password !== 'demo123')) {
      throw new Error('用户名或密码错误（默认 admin/admin123 或 demo/demo123）')
    }
    this.currentUserLogin = u.login
    return { token: `demo-jwt-${u.login}`, user: u }
  }

  private getCurrentUser() {
    return this.users.find((u) => u.login === this.currentUserLogin) ?? this.users[0]
  }

  getSession(activeCompanyId?: number, allowedCompanyIds?: number[]): SessionInfo {
    const u = this.getCurrentUser()
    const visibleCompanies = u.is_superuser
      ? this.companies
      : this.companies.filter((c) => u.allowed_company_ids.includes(c.id))
    const allowed = allowedCompanyIds?.length
      ? allowedCompanyIds.filter((id) => visibleCompanies.some((c) => c.id === id))
      : visibleCompanies.map((c) => c.id)
    const cid = activeCompanyId && allowed.includes(activeCompanyId) ? activeCompanyId : allowed[0] ?? u.company_id
    return {
      uid: u.id,
      login: u.login,
      name: u.name,
      is_superuser: u.is_superuser,
      company_id: cid,
      allowed_company_ids: allowed,
      groups: u.groups,
      lang: u.lang,
      companies: visibleCompanies,
      menus: this.getMenus(u.is_superuser),
      actions: this.getActions(),
    }
  }

  getMenus(isSuperuser: boolean): MenuNode[] {
    const crmInstalled = this.modules.find((m) => m.name === 'crm')?.state === 'installed'
    const menus: MenuNode[] = [
      { xml_id: 'base.menu_contacts_root', name: '联系人', action_xml_id: 'base.action_partner', sequence: 10, icon: 'users', web_icon_color: '#0F766E' },
    ]
    if (crmInstalled) {
      menus.push({ xml_id: 'crm.menu_root', name: 'CRM 商机', action_xml_id: 'crm.action_pipeline', sequence: 20, icon: 'kanban', web_icon_color: '#B45309' })
    }
    if (isSuperuser) {
      menus.push({
        xml_id: 'base.menu_settings_root',
        name: '系统设置',
        action_xml_id: 'base.action_company',
        sequence: 90,
        icon: 'settings',
        web_icon_color: '#475569',
        children: [
          { xml_id: 'base.menu_companies', name: '多公司管理', action_xml_id: 'base.action_company', sequence: 10 },
          { xml_id: 'base.menu_users', name: '用户列表', action_xml_id: 'base.action_users', sequence: 20 },
          { xml_id: 'base.menu_groups', name: 'RBAC 权限组', action_xml_id: 'base.action_groups', sequence: 30 },
          { xml_id: 'base.menu_acl', name: '访问控制矩阵 (ACL)', action_xml_id: 'base.action_acl', sequence: 40 },
          { xml_id: 'base.menu_rules', name: '记录规则 (ir.rule)', action_xml_id: 'base.action_rules', sequence: 50 },
        ],
      })
    }
    return menus
  }

  getActions(): ActionSpec[] {
    const baseActions: ActionSpec[] = [
      { xml_id: 'base.action_partner', name: '联系人', res_model: 'res.partner', view_modes: ['kanban', 'list', 'form'], help: '统一管理客户、供应商与企业联系人，自动遵循多公司隔离规则。' },
      { xml_id: 'base.action_company', name: '公司管理', res_model: 'res.company', view_modes: ['list', 'form'] },
      { xml_id: 'base.action_users', name: '用户管理', res_model: 'res.users', view_modes: ['list', 'form'] },
      { xml_id: 'base.action_groups', name: 'RBAC 权限组', res_model: 'res.groups', view_modes: ['list', 'form'] },
      { xml_id: 'base.action_acl', name: '模型访问权限 (ir.model.access)', res_model: 'ir.model.access', view_modes: ['list', 'form'] },
      { xml_id: 'base.action_rules', name: '行级记录规则 (ir.rule)', res_model: 'ir.rule', view_modes: ['list', 'form'] },
    ]
    if (this.modules.find((m) => m.name === 'crm')?.state === 'installed') {
      baseActions.push({
        xml_id: 'crm.action_pipeline',
        name: '销售漏斗 (Pipeline)',
        res_model: 'crm.lead',
        view_modes: ['kanban', 'list', 'form'],
        help: '拖拽商机卡片切换阶段，或在表单中触发状态机流转按钮。',
      })
    }
    // Add dynamic studio models as actions automatically
    for (const m of Object.values(this.models)) {
      if (m.name.startsWith('x_')) {
        baseActions.push({
          xml_id: `studio.action_${m.name}`,
          name: m.description || m.name,
          res_model: m.name,
          view_modes: ['list', 'form'],
        })
      }
    }
    return baseActions
  }

  getViews(model: string): ViewBundle {
    const spec = this.models[model]
    if (!spec) throw new Error(`模型 ${model} 未注册或所属模块未安装`)
    const fieldMap: Record<string, any> = {}
    for (const f of spec.fields) fieldMap[f.name] = f
    const v = this.views[model] ?? this.autoViewsForDynamicModel(spec)
    return {
      model: spec.name,
      description: spec.description,
      rec_name: spec.rec_name,
      order: spec.order,
      multi_company: spec.multi_company,
      state_field: spec.state_field,
      workflow: spec.workflow,
      fields: fieldMap,
      field_list: spec.fields,
      views: v,
    }
  }

  private autoViewsForDynamicModel(spec: ModelSpec) {
    const cols = spec.fields.filter((f) => f.name !== 'id').map((f) => f.name)
    return {
      list: { xml_id: `auto.${spec.name}.list`, name: `${spec.name}.list`, model: spec.name, type: 'list' as const, priority: 16, arch: { columns: cols } },
      form: { xml_id: `auto.${spec.name}.form`, name: `${spec.name}.form`, model: spec.name, type: 'form' as const, priority: 16, arch: { title_field: cols[0] ?? 'name', groups: [{ title: '字段信息', fields: cols }] } },
    }
  }

  searchRead(model: string, domain: any[] = [], allowedCompanyIds: number[] = []): SearchReadResult {
    const spec = this.models[model]
    if (!spec) throw new Error(`Model ${model} not found`)
    let rows = [...(this.records[model] ?? [])]
    if (spec.multi_company && allowedCompanyIds.length > 0) {
      rows = rows.filter((r) => !r.company_id || allowedCompanyIds.includes(Number(r.company_id)))
    }
    if (domain.length > 0) {
      rows = rows.filter((r) => evalDomain(r, domain))
    }
    return { records: rows, total: rows.length, offset: 0, limit: 80 }
  }

  create(model: string, vals: Record<string, any>, activeCompanyId: number) {
    const spec = this.models[model]
    if (!spec) throw new Error(`Model ${model} not found`)
    const list = (this.records[model] ??= [])
    const nextId = list.reduce((max, r) => Math.max(max, Number(r.id) || 0), 0) + 1
    const rec: Record<string, any> = { id: nextId }
    for (const f of spec.fields) {
      if (f.default !== undefined) rec[f.name] = f.default
    }
    Object.assign(rec, vals, { id: nextId })
    if (spec.multi_company && !rec.company_id) rec.company_id = activeCompanyId
    list.unshift(rec)
    return rec
  }

  write(model: string, id: number, vals: Record<string, any>) {
    const list = this.records[model] ?? []
    const idx = list.findIndex((r) => Number(r.id) === Number(id))
    if (idx === -1) throw new Error('记录不存在或无权访问')
    const prevStage = list[idx].stage
    list[idx] = { ...list[idx], ...vals }
    if (model === 'crm.lead' && vals.stage && vals.stage !== prevStage) {
      this.postMessage(model, id, `商机阶段已变更为 [${vals.stage}]`, 'notification')
    }
    return list[idx]
  }

  unlink(model: string, id: number) {
    const list = this.records[model] ?? []
    this.records[model] = list.filter((r) => Number(r.id) !== Number(id))
    return { affected: 1 }
  }

  callKW(model: string, method: string, ids: number[]) {
    const spec = this.models[model]
    const wf = spec?.workflow?.find((w) => w.name === method)
    if (!wf || !spec?.state_field) throw new Error(`方法 ${method} 不存在`)
    for (const id of ids) {
      this.write(model, id, { [spec.state_field]: wf.to_state })
    }
    return { action: method, to_state: wf.to_state, affected: ids.length }
  }

  listMessages(model: string, resId: number) {
    return this.messages.filter((m) => m.model === model && Number(m.res_id) === Number(resId)).sort((a, b) => b.id - a.id)
  }

  postMessage(model: string, resId: number, body: string, messageType: 'comment' | 'notification' | 'log_note' = 'comment') {
    const u = this.getCurrentUser()
    const msg: MailMessage = {
      id: this.messages.length + 1,
      model,
      res_id: resId,
      author_name: u.name,
      author_uid: u.id,
      message_type: messageType,
      body,
      created_at: new Date().toISOString(),
    }
    this.messages.unshift(msg)
    return msg
  }

  listModules() {
    return this.modules.map((m) => ({ ...m }))
  }

  setModuleState(name: string, state: 'installed' | 'uninstalled') {
    if (name === 'base' && state === 'uninstalled') throw new Error('核心内核模块 base 不允许卸载')
    const mod = this.modules.find((m) => m.name === name)
    if (!mod) throw new Error(`模块 ${name} 不存在`)
    mod.state = state
    return this.listModules()
  }

  listModels() {
    const crmInstalled = this.modules.find((m) => m.name === 'crm')?.state === 'installed'
    return Object.values(this.models).filter((m) => m.module !== 'crm' || crmInstalled)
  }

  createDynamicModel(spec: Partial<ModelSpec>): ModelSpec {
    const rawName = (spec.name || 'x_custom').trim()
    const name = rawName.startsWith('x_') ? rawName : `x_${rawName}`
    const full: ModelSpec = {
      name,
      table_name: name.replace(/\./g, '_'),
      description: spec.description || name,
      module: 'studio',
      rec_name: 'name',
      order: 'id desc',
      multi_company: Boolean(spec.multi_company),
      audit_track: true,
      fields: [
        { name: 'id', label: 'ID', type: 'integer', readonly: true, store: true },
        ...(spec.fields?.length ? spec.fields : [{ name: 'name', label: '名称', type: 'char' as const, required: true, store: true, searchable: true }]),
      ],
    }
    this.models[name] = full
    this.records[name] = []
    return full
  }

  private pendingApprovals = new Set<number>()

  startLeadApproval(leadId: number) {
    const existed = this.pendingApprovals.has(leadId)
    this.pendingApprovals.add(leadId)
    if (!existed) {
      this.postMessage('crm.lead', leadId, `已发起持久化审批流程（Laravel Go Durable Workflow），等待销售经理审批（72小时内有效）。`, 'notification')
    }
    return { run_id: `wf-lead-${leadId}`, outcome: existed ? 'existing' : 'new', lead_id: leadId }
  }

  decideLeadApproval(leadId: number, approved: boolean, comment = '') {
    const u = this.getCurrentUser()
    if (!u.is_superuser && !u.groups.includes('crm.group_sales_manager')) {
      throw new Error('仅销售经理或管理员可进行审批决策')
    }
    this.pendingApprovals.delete(leadId)
    if (approved) {
      this.write('crm.lead', leadId, { stage: 'won', probability: 100 })
      this.postMessage('crm.lead', leadId, `审批已通过（审批人：${u.name}），商机已自动流转至 [won]。${comment ? ' 意见：' + comment : ''}`, 'notification')
    } else {
      this.postMessage('crm.lead', leadId, `审批被驳回（审批人：${u.name}）。${comment ? ' 原因：' + comment : ''}`, 'notification')
    }
    return { resumed: 'delivered', approved, lead_id: leadId }
  }

  listACLs(): AccessRuleSpec[] {
    return this.records['ir.model.access'] as unknown as AccessRuleSpec[]
  }

  listRules(): RecordRuleSpec[] {
    return this.records['ir.rule'] as unknown as RecordRuleSpec[]
  }
}

function evalDomain(row: Record<string, any>, tokens: any[]): boolean {
  const norm = normalizeTokens(tokens)
  let pos = 0
  function evalExpr(): boolean {
    if (pos >= norm.length) return true
    const tok = norm[pos++]
    if (tok === '&') {
      const a = evalExpr()
      const b = evalExpr()
      return a && b
    }
    if (tok === '|') {
      const a = evalExpr()
      const b = evalExpr()
      return a || b
    }
    if (tok === '!') {
      return !evalExpr()
    }
    if (Array.isArray(tok) && tok.length === 3) {
      const [field, op, val] = tok
      const v = row[field]
      switch (String(op).toLowerCase()) {
        case '=':
          return v === val
        case '!=':
          return v !== val
        case 'ilike':
        case 'like':
          return String(v ?? '').toLowerCase().includes(String(val ?? '').toLowerCase())
        case 'in':
          return Array.isArray(val) && val.includes(v)
        case 'not in':
          return Array.isArray(val) && !val.includes(v)
        case '>':
          return Number(v) > Number(val)
        case '>=':
          return Number(v) >= Number(val)
        case '<':
          return Number(v) < Number(val)
        case '<=':
          return Number(v) <= Number(val)
        default:
          return true
      }
    }
    return true
  }
  return evalExpr()
}

function normalizeTokens(tokens: any[]): any[] {
  let expected = 1
  for (const t of tokens) {
    if (t === '&' || t === '|') expected++
    else if (t !== '!') expected--
  }
  if (expected < 0) {
    return [...Array(-expected).fill('&'), ...tokens]
  }
  return tokens
}

export const demoKernel = new DemoKernel()
