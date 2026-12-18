# Ladoo 开发者手册（AI & 人类通用规范）

<p align="left">
  <a href="./DEVELOPER_GUIDE.md">English</a> | <strong>简体中文</strong>
</p>

> **适用读者**：人类开发者、AI Coding Agents（Cursor / Claude / Antigravity / Codex 等）。  
> **文档定位**：本文档基于 Ladoo 当前内核源码（`backend/odoo/*`、`frontend/src/components/views/*`）整理，所有字段名、JSON Key、Go 签名、Domain 运算符、视图 `arch` 属性与安全规则均与真实代码 100% 对齐。开发新模块或让 AI 生成插件时，请直接将本手册作为上下文约束。

---

## 目录

1. [AI & 开发者铁律（Hard Rules）](#1-ai--开发者铁律hard-rules)
2. [模块开发模式选择与目录规范](#2-模块开发模式选择与目录规范)
3. [Manifest 模块清单与依赖规则](#3-manifest-模块清单与依赖规则)
4. [模型（Model）与字段（Field）开发规范](#4-模型model与字段field开发规范)
5. [生命周期 Hook、状态机与自定义动作（ActionFunc）](#5-生命周期-hook状态机与自定义动作actionfunc)
6. [视图（View）与 `arch` 渲染规范](#6-视图view与-arch-渲染规范)
7. [窗口动作（Action）与菜单（Menu）规范](#7-窗口动作action与菜单menu规范)
8. [权限（ACL / Record Rules）与 Domain DSL 规范](#8-权限acl--record-rules与-domain-dsl-规范)
9. [持久化审批流（Laravel for Go Durable Workflow）](#9-持久化审批流laravel-for-go-durable-workflow)
10. [核心 HTTP API 契约](#10-核心-http-api-契约)
11. [完整模板与上线验收清单](#11-完整模板与上线验收清单)

---

## 1. AI & 开发者铁律（Hard Rules）

在编写或生成任何 Ladoo 模块前，**必须遵守**以下不变量：

1. **严禁修改官方内核与官方模块目录**：开发第三方/业务扩展模块时，只能写入 `backend/extra_addons/<addon_name>/` 或 `LADOO_ADDONS_PATHS` 指定的外部目录；禁止直接修改 `backend/addons/`（如需扩展官方模型或视图，必须使用 `_inherit` 模型合并与 `inherit_id` 视图继承）。
2. **标识符命名规则**：
   - 模块名 `manifest.name`：`snake_case`（如 `cms_blog`、`helpdesk_ticket`）。
   - 模型名 `model.name`：点分小写（如 `helpdesk.ticket`），对应数据表名 `table_name` 默认为把 `.` 替换为 `_`（`helpdesk_ticket`）。
   - 所有表名与字段名必须匹配安全 SQL 正则：`^[a-zA-Z_][a-zA-Z0-9_]*$`，否则会被内核拒绝。
   - 所有 `xml_id` 必须带模块前缀命名空间：`<module_name>.<identifier>`（如 `helpdesk.view_ticket_form`、`helpdesk.action_tickets`）。
3. **默认拒绝（Fail-Closed）权限原则**：非超级管理员访问任何新模型前，必须在 `access_rules` 中显式授予至少一条 `ir.model.access`（例如给 `base.group_user`），否则所有 CRUD 请求都会返回 `access denied`。
4. **字段持久化前提**：只有 `store: true` 的字段才会被建表、查询、写入和允许出现在 `domain` 过滤中。
5. **软删除约定**：Ladoo 所有业务表均采用软删除（`deleted_at TIMESTAMPTZ`），自定义 SQL 查询必须带 `deleted_at IS NULL`。
6. **BeforeCreate 校验顺序**：`Engine.Create` 的执行顺序是：填充默认值 → 注入 `company_id`/`create_uid`/`write_uid` → **执行 `BeforeCreate`** → 校验 `required` 必填字段 → `INSERT` → 执行 `AfterCreate`。因此可以在 `BeforeCreate` 中自动生成单号或根据关联记录回填必填字段。
7. **默认英文基准与语言包规范（Odoo i18n 铁律）**：所有模块中的菜单（`MenuSpec.Name`）、动作（`ActionSpec.Name`）、字段标签（`FieldSpec.Label`）、选项（`SelectionOption.Label`）、工作流按钮（`StateAction.Label`）与视图分组标题**必须使用英文（`en_US`）作为标准源文本**；中文（`zh_CN`）、日文（`ja_JP`）等译文统一通过语言包（`backend/i18n/<lang>.json` 或插件目录 `<addon>/i18n/<lang>.json` 或 `manifest.json` 内联 `translations`）加载。
8. **禁止在代码或文档中硬编码生产密钥/内网密码**：环境变量一律写在 `.env`（已 `.gitignore`），只向仓库提交 `.env.example`。

---

## 2. 模块开发模式选择与目录规范

Ladoo 支持**配置驱动的双模式第三方模块加载**：

| 维度 | 模式 A：零编译声明式插件（推荐） | 模式 B：编译期 Go 插件 |
| --- | --- | --- |
| **适用场景** | 80% 常规业务 CRUD、看板/列表/表单、简单状态机、字段扩展（如 CMS、工单、资产、报销） | 复杂计算 Hook（如订单明细汇总）、跨模型联动跳转、调用外部 SDK、Laravel Go Durable Workflow |
| **存放位置** | `LADOO_ADDONS_PATHS` 下任意目录：`<dir>/<addon_name>/manifest.json` | `backend/extra_addons/<addon_name>/addon.go` |
| **注册方式** | 无需改 Go 代码；在应用中心点「刷新模块列表」或调用 `POST /api/v1/modules/reload` | 在 `backend/extra_addons/boot.go` 加入列表，受 `LADOO_EXTRA_ADDONS` 开关控制 |
| **建表方式** | 点击「安装」时由 `DeclarativeAddon.SeedData` 自动 `CREATE TABLE` 或 `ALTER TABLE ADD COLUMN` | 在 `SeedData()` 中使用 `go.laravel.com/schema` 或在 `database/migrations/` 建表 |
| **官方示例** | `backend/extra_addons/cms_blog/manifest.json` | `backend/extra_addons/partner_rating/addon.go` |

### 环境变量配置（`backend/.env`）

```env
# 模式 A：声明式插件扫描目录（支持逗号分隔多个路径，类似 Odoo addons_path）
LADOO_ADDONS_PATHS=./extra_addons,/opt/custom_addons

# 模式 B：编译期 Go 第三方插件白名单（* 全部启用 | none 全部禁用 | 逗号分隔模块名）
LADOO_EXTRA_ADDONS=*
```

---

## 3. Manifest 模块清单与依赖规则

无论 JSON 还是 Go，模块清单都对应 `odoo.Manifest`（源码：`backend/odoo/types.go`）：

| JSON 字段 | Go 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| `name` | `Name` | `string` | 是 | 模块唯一技术名（`snake_case`），JSON 模式下省略时自动取目录名 |
| `title` | `Title` | `string` | 是 | 应用中心展示标题 |
| `version` | `Version` | `string` | 是 | 语义化版本号（如 `"1.0.0"`） |
| `category` | `Category` | `string` | 否 | 分类（如 `"Website / CMS"`、`"Sales / ERP"`） |
| `source` | `Source` | `string` | 否 | `"official"` 或 `"community"`（第三方模块**必须**为 `"community"`，JSON 省略时默认 `"community"`） |
| `tags` | `Tags` | `[]string` | 否 | 应用中心筛选标签，如 `["cms", "web", "community"]`、`["crm", "erp"]` |
| `summary` | `Summary` | `string` | 否 | 简短中文/英文一句话简介 |
| `description` | `Description` | `string` | 否 | 详细说明 |
| `author` | `Author` | `string` | 否 | 作者 / 组织 |
| `depends` | `Depends` | `[]string` | 是 | 依赖模块列表，通常至少包含 `["base"]`；内核使用 **Kahn 拓扑排序**自动先安装依赖并检测循环依赖 |
| `auto_install` | `AutoInstall` | `bool` | 否 | 是否随系统初始化自动安装（第三方插件建议 `false`） |
| `application` | `Application` | `bool` | 否 | `true` 表示独立业务应用；`false` 表示功能扩展/补丁插件 |
| `icon` | `Icon` | `string` | 否 | 图标名称（见第 7 节图标清单） |
| `color` | `Color` | `string` | 否 | Hex 主题色（如 `"#2563EB"`、`"#017E84"`） |

---

## 4. 模型（Model）与字段（Field）开发规范

### 4.1 `ModelSpec` 结构

| JSON 字段 | Go 字段 | 类型 | 说明 |
| --- | --- | --- | --- |
| `name` | `Name` | `string` | 模型技术名（如 `"helpdesk.ticket"`）。若与已注册模型同名，自动触发 **`_inherit` 合并** |
| `table_name` | `TableName` | `string` | PostgreSQL 表名（省略时自动把 `name` 中的 `.` 转为 `_`） |
| `description` | `Description` | `string` | 模型可读名称 |
| `rec_name` | `RecName` | `string` | 记录主展示字段，默认 `"name"` |
| `order` | `Order` | `string` | 默认排序子句，默认 `"id desc"`（如 `"sequence asc, id asc"`） |
| `multi_company` | `MultiCompany` | `bool` | 为 `true` 时：自动建 `company_id` 列、创建时默认填当前公司、查询/更新/删除自动追加多公司隔离条件 |
| `audit_track` | `AuditTrack` | `bool` | 为 `true` 时：创建/修改自动维护 `create_uid` / `write_uid` |
| `state_field` | `StateField` | `string` | 状态机字段名（如 `"state"` 或 `"stage"`），与 `workflow` 和 Form Statusbar 联动 |
| `fields` | `Fields` | `[]FieldSpec` | 字段定义数组 |
| `workflow` | `Workflow` | `[]StateAction` | 声明式状态流转动作列表 |

### 4.2 内置系统列（自动建表，无需手动定义 `created_at` 等）

声明式加载器（`createDeclarativeTable`）与 Studio 动态模型会自动确保以下系统列存在：
- `id BIGSERIAL PRIMARY KEY`
- `company_id BIGINT DEFAULT 1`（当 `multi_company: true`）
- `active BOOLEAN DEFAULT TRUE`
- `create_uid BIGINT`、`write_uid BIGINT`
- `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
- `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
- `deleted_at TIMESTAMPTZ`（软删除时间戳）

> **提示**：仍建议在 `fields` 中显式声明 `id`（`readonly: true, store: true`）、`company_id`（`many2one -> res.company`）和 `active`（`boolean`），以便前端表单与列表能渲染它们。

### 4.3 支持的 13 种字段类型（`FieldType`）

| `type` 值 | Go 常量 | 声明式 PG 列类型 | 前端 List/Form 渲染行为 |
| --- | --- | --- | --- |
| `char` | `odoo.FieldChar` | `VARCHAR(255)` | 单行文本输入框 |
| `text` | `odoo.FieldText` | `TEXT` | 放在 `tabs` 中渲染为多行 `<textarea>`，放在 `groups` 中渲染为输入框 |
| `integer` | `odoo.FieldInteger` | `BIGINT` | 数字输入框（右对齐 `tabular-nums`） |
| `float` | `odoo.FieldFloat` | `DOUBLE PRECISION DEFAULT 0` | 浮点数字输入框 |
| `monetary` | `odoo.FieldMonetary` | `DOUBLE PRECISION DEFAULT 0` | 金额格式化显示（`¥ 12,000`），可用于看板 `sum_field` / `amount_field` 与表单 `totals` |
| `boolean` | `odoo.FieldBoolean` | `BOOLEAN DEFAULT FALSE` | 勾选框（列表显示 `是`/`否` 胶囊） |
| `date` | `odoo.FieldDate` | `DATE` | 日期文本（推荐格式 `YYYY-MM-DD`） |
| `datetime` | `odoo.FieldDateTime` | `TIMESTAMPTZ` | 时间戳 |
| `selection` | `odoo.FieldSelection` | `VARCHAR(255)` | 下拉框 + 彩色胶囊标签 + 看板分组列 + Statusbar 步骤条 |
| `many2one` | `odoo.FieldMany2One` | `BIGINT` | 关联外键 ID（需指定 `relation`）；`relation: "res.company"` 时自动渲染公司下拉与公司名徽章 |
| `one2many` | `odoo.FieldOne2Many` | （非存储字段，`store: false`） | 配合 Form 视图 `arch.one2many` 渲染行内明细子表 |
| `many2many` | `odoo.FieldMany2Many` | （关联表） | 预留多对多类型 |
| `json` | `odoo.FieldJSON` | `JSONB DEFAULT '{}'::jsonb` | 自动 JSON 序列化入库；放在 `tabs` 中以等宽字体编辑器展示 |

### 4.4 `FieldSpec` 属性表

| JSON 字段 | 类型 | 说明 |
| --- | --- | --- |
| `name` | `string` | 列名（匹配 `^[a-zA-Z_][a-zA-Z0-9_]*$`） |
| `label` | `string` | UI 展示标签 |
| `type` | `FieldType` | 见上表 13 种类型 |
| `store` | `bool` | **必须显式写 `true`** 才会持久化到数据库并参与查询/保存 |
| `required` | `bool` | 必填校验（在 `BeforeCreate` 之后校验） |
| `readonly` | `bool` | 只读（前端保存时自动跳过 `readonly: true` 的字段） |
| `default` | `any` | 创建记录时的默认值 |
| `relation` | `string` | 当 `type: "many2one"` 时必填，填写目标模型名（如 `"res.partner"`） |
| `selection` | `[]SelectionOption` | 当 `type: "selection"` 时必填：`{"key": "draft", "label": "草稿", "color": "slate"}` |
| `groups` | `[]string` | 字段级权限组白名单（如 `["base.group_system"]`），无权限用户的 `GetViews` 不会返回该字段 |
| `sortable` | `bool` | 是否允许在列表排序 |
| `searchable` | `bool` | 搜索框优先匹配第一个 `searchable: true` 的字段（未设置时回退到 `rec_name`） |
| `help` | `string` | 字段说明 |

**支持的 `selection[].color` 色彩枚举**：`slate`、`blue`、`indigo`、`emerald`、`amber`、`rose`。

### 4.5 计算字段（Computed Fields：`depends` / `compute` / `compute_expr`）

Ladoo 内核内置 Odoo 风格的静态依赖图（DAG）计算字段引擎（源码：`backend/odoo/compute/`），支持 **3 种模式**：

1. **零编译安全表达式（`compute_expr`，JSON 与 Go 均支持）**：
   - 支持 `+`、`-`、`*`、`/`、括号、字段名及内置函数 `round2(x)`、`round(x)`、`abs(x)`、`max(a,b)`、`min(a,b)`（除零安全返回 `0`）。
   - 多级依赖自动按 Kahn 拓扑排序执行（如 `price_subtotal` → `price_tax` → `price_total`），启动期自动检测环依赖：
   ```json
   {
     "name": "weighted_revenue",
     "label": "Weighted Revenue",
     "type": "monetary",
     "readonly": true,
     "store": false,
     "depends": ["expected_revenue", "probability"],
     "compute_expr": "round2(expected_revenue * probability / 100)"
   }
   ```
2. **批量 Go 计算回调（`compute` + `Hooks.Computes`，防 N+1 铁律）**：
   - `ComputeFunc` 签名强制为批量 `func(ctx context.Context, env *odoo.Env, records []map[string]any) error`。
   - `store: false`（虚拟计算字段）：仅在请求该字段时，在 `SearchRead`/`Read` 返回前对整页 `records` **一次性批量计算**（推荐 `WHERE fk IN (...) GROUP BY fk`）。
   - `store: true`（存储计算字段）：在 `Create` 及修改了任一 `depends` 字段的 `Write` 时自动在同一次 `UPDATE` 中落库，读取零开销。
3. **跨表反向级联计算（`depends: ["<child_model>:<inverse_fk>.<child_field>"]`）**：
   - 例：在 `sale.order` 上声明 `"depends": ["sale.order.line:order_id.price_total"]` + `"compute": "compute_order_totals"`。
   - 任何 `sale.order.line` 的 `Create` / `Write` / `Unlink` 都会由内核自动捕获受影响的父 `order_id` 并批量重算父记录，无需手写子表 `AfterWrite`/`BeforeUnlink` Hook！

### 4.6 模型继承（`_inherit`）规则

在 Ladoo 中扩展已有模型（如给官方 `res.partner` 加字段），无需特殊关键字，只需在你的插件中注册**同名 `ModelSpec`**：
- Registry 会自动合并 `Fields`（同名字段覆盖，新字段追加）、追加 `Workflow`、合并 `Hooks.Actions`。
- **数据库列扩展**：
  - **模式 A（JSON）**：如果目标表已存在，`SeedData` 会自动执行 `ALTER TABLE "<table_name>" ADD COLUMN IF NOT EXISTS ...`，无需手写迁移！
  - **模式 B（Go）**：在 `SeedData(ctx, env)` 中调用 `schema.HasColumn` + `schema.Alter` 加列（参考 `backend/extra_addons/partner_rating/addon.go`）。

---

## 5. 生命周期 Hook、状态机与自定义动作（ActionFunc）

### 5.1 声明式状态机（模式 A & 模式 B 均支持）

在 `ModelSpec` 上配置 `state_field` 与 `workflow` 数组后，**无需写一行 Go 代码**即可获得：
1. Form 顶部自动渲染 Odoo 箭头型 Statusbar。
2. 根据当前记录状态自动过滤并渲染可执行按钮（`from_states` 匹配当前值，或为空表示任意状态可执行）。
3. 点击按钮调用 `POST /api/v1/dataset/{model}/call_kw/{method}`，内核校验权限组 `groups` 与 `from_states` 后自动将 `state_field` 更新为 `to_state`。

```json
"state_field": "state",
"workflow": [
  {
    "name": "action_publish",
    "label": "立即发布",
    "from_states": ["draft", "review"],
    "to_state": "published",
    "style": "success",
    "groups": ["base.group_user"]
  }
]
```

**支持的按钮 `style` 枚举**：`primary`（紫红主按钮）、`success`（青绿确认按钮）、`danger`（红字危险按钮）、`secondary`（白底灰框，默认）。

### 5.2 Go 生命周期 Hooks（模式 B 专用）

```go
Hooks: &odoo.ModelHooks{
    BeforeCreate: func(ctx context.Context, env *odoo.Env, vals map[string]any) error { ... },
    AfterCreate:  func(ctx context.Context, env *odoo.Env, id int64, vals map[string]any) error { ... },
    BeforeWrite:  func(ctx context.Context, env *odoo.Env, ids []int64, vals map[string]any) error { ... },
    AfterWrite:   func(ctx context.Context, env *odoo.Env, ids []int64, vals map[string]any) error { ... },
    BeforeUnlink: func(ctx context.Context, env *odoo.Env, ids []int64) error { ... },
    Actions: map[string]odoo.ActionFunc{
        "action_confirm": func(ctx context.Context, env *odoo.Env, ids []int64, kwargs map[string]any) (any, error) {
            ...
        },
    },
}
```

**执行时机与注意事项**：
- `Hooks.Actions[method]` 的优先级**高于**声明式 `Workflow`（同名时执行 Go `ActionFunc`，方便在状态流转的同时写入 Chatter 或联动其他模型，例如 `sale.order.action_confirm` 同步把关联 `crm.lead` 改为 `won`）。
- **在 Hook 中使用 `db.From(ctx)` 或 `db.SelectOne`/`db.Exec`**（`go.laravel.com/db` 提供的 `?` 占位符会自动转换为 PostgreSQL `$1/$2`，直接用 `db.From(ctx)` 时需使用 `$1/$2`）。
- **跨模型跳转协议**：如果自定义 `ActionFunc` 返回以下结构的 map，前端 `DynamicActionView.vue` 会自动跳转到目标窗口动作并直接打开该记录的 Form 视图（如 CRM 的 `action_new_quotation`）：

```go
return map[string]any{
    "action":      "action_new_quotation",
    "open_action": "sale.action_orders", // 目标 Action 的 xml_id
    "open_id":     newOrderID,           // 目标记录 ID
}, nil
```

---

## 6. 视图（View）与 `arch` 渲染规范

Ladoo 使用结构化 JSON 对象 `arch` 替代 Odoo 传统 XML，直接驱动 Vue 3 动态视图组件。

### 6.1 `ViewSpec` 公共字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `xml_id` | `string` | 唯一视图 ID，如 `"cms_blog.view_post_form"` |
| `name` | `string` | 视图名称 |
| `model` | `string` | 关联模型名 |
| `type` | `string` | `"kanban"` \| `"list"` \| `"form"` \| `"search"` |
| `priority` | `int` | 优先级（数字越小优先级越高，默认 `16`；主视图推荐 `10`，继承补丁推荐 `20`） |
| `inherit_id` | `string` | 可选，要继承扩展的父视图 `xml_id`（见 6.5 节） |
| `arch` | `object` | 视图布局配置，按 `type` 区分 |

### 6.2 Kanban 视图 `arch`（`KanbanView.vue`）

```json
{
  "group_by": "state",
  "sum_field": "amount_total",
  "title_field": "name",
  "badge_field": "priority",
  "amount_field": "amount_total",
  "card_fields": ["partner_name", "date_order"],
  "draggable": true
}
```

- `group_by`：分列依据字段（通常为 `selection` 字段，前端自动按其 `selection` 选项顺序生成列并着色）。
- `sum_field`：可选，在列头自动汇总该数值字段总额。
- `title_field`：卡片主标题字段（默认 `rec_name`）。
- `card_fields`：卡片正文依次展示的辅助字段名列表。
- `amount_field`：卡片左下角高亮显示的金额字段。
- `badge_field`：卡片左下角彩色徽章（`selection` 字段）。
- `draggable`：支持拖拽卡片跨列流转（触发 `PUT /api/v1/dataset/{model}/{id}` 更新 `group_by` 字段）。

### 6.3 List 视图 `arch`（`ListView.vue` + `ControlPanel.vue`）

```json
{
  "columns": ["name", "partner_name", "amount_total", "state", "company_id"],
  "filters": [
    { "name": "active_only", "label": "进行中", "domain": [["state", "in", ["draft", "sent"]]] },
    { "name": "done", "label": "已完成", "domain": [["state", "=", "done"]] }
  ]
}
```

- `columns`：有序表格列字段名列表（不写时自动取前 7 个非 `id` 字段）。
- `filters`：顶部 ControlPanel 快捷筛选胶囊数组；每个筛选器包含 `name`、`label` 和 Odoo 格式 `domain`（多选时以 `AND` 组合）。

### 6.4 Form 视图 `arch`（`FormView.vue`）

```json
{
  "title_field": "name",
  "subtitle_field": "partner_name",
  "statusbar": "state",
  "groups": [
    { "title": "基本信息", "fields": ["partner_name", "priority", "date_deadline"] },
    { "title": "归属与状态", "fields": ["state", "company_id", "active"] }
  ],
  "one2many": {
    "title": "订单明细行 (sale.order.line)",
    "model": "sale.order.line",
    "inverse_field": "order_id",
    "product_model": "product.template",
    "columns": ["product_id", "name", "product_uom_qty", "uom_name", "price_unit", "discount", "tax_rate", "price_subtotal", "price_total"]
  },
  "totals": ["amount_untaxed", "amount_tax", "amount_total"],
  "tabs": [
    { "title": "详细描述", "fields": ["description"] }
  ],
  "chatter": true
}
```

- `title_field` / `subtitle_field`：表单顶部大标题与副标题输入框。
- `statusbar`：顶部右侧箭头进度条绑定的 `selection` 字段（省略时自动回退到模型的 `state_field`）。
- `groups`：两列响应式字段分组卡片；每组渲染该组 `fields`。
- `one2many`：可选，在已保存记录中渲染行内可编辑子表（当前内置组件 `One2ManyOrderLines.vue` 适配含 `product_id`/`name`/`product_uom_qty`/`price_unit`/`discount`/`tax_rate` 的订单类明细行，变更后自动触发父表单刷新）。
- `totals`：可选，在表单右下角渲染 Odoo 风格汇总盒（最后一项以大号主题色加粗展示）。
- `tabs`：底部页签区（Notebook），适合放置 `text` 多行文本或 `json` 编辑器字段。
- `chatter`：`true` 时在表单右侧（`xl:col-span-4`）渲染沟通备注与系统通知时间线（基于 `mail_message` 表，无需模型额外建表）。

### 6.5 视图继承（`inherit_id`）合并规则

源码见 `backend/odoo/registry/registry.go` 的 `mergeViewArch`：
- 当子视图指定 `inherit_id: "<parent_xml_id>"` 时，内核按依赖加载顺序将子视图的 `arch` 合并到父视图：
  - **数组类型 Key**（如 `columns`、`card_fields`、`filters`、`groups`、`tabs`、`totals`）：**追加（append）**到父视图数组末尾。
  - **标量或对象类型 Key**（如 `title_field`、`chatter`、`one2many`）：**覆盖**父视图同名 Key。
- **前提**：子模块的 `manifest.depends` 必须声明父视图所属模块，确保父视图先注册。

---

## 7. 窗口动作（Action）与菜单（Menu）规范

### 7.1 窗口动作 `ActionSpec`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `xml_id` | `string` | 唯一动作 ID（如 `"helpdesk.action_tickets"`），被菜单和路由 `/app/:actionXmlId` 引用 |
| `name` | `string` | 控制面板顶部标题 |
| `res_model` | `string` | 绑定的模型名 |
| `view_modes` | `[]string` | 允许切换的视图模式，**第一个为默认打开视图**（如 `["kanban", "list", "form"]`） |
| `domain` | `[]any` | 可选，动作级固定过滤条件（如只看线索 `[["lead_type", "=", "lead"]]`） |
| `context` | `object` | 可选，默认上下文 |
| `help` | `string` | 可选，帮助提示文本 |

### 7.2 菜单 `MenuSpec`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `xml_id` | `string` | 唯一菜单 ID |
| `name` | `string` | 菜单名称 |
| `parent_xml_id` | `string` | 父菜单 `xml_id`；**为空时作为一级应用入口**出现在左上角应用抽屉（App Switcher）中 |
| `action_xml_id` | `string` | 点击后打开的 `ActionSpec.xml_id` |
| `sequence` | `int` | 排序权重，越小越靠前 |
| `icon` | `string` | 一级菜单图标名（见下方枚举） |
| `web_icon_color` | `string` | 一级菜单图标背景色（Hex，如 `"#714B67"`） |
| `groups` | `[]string` | 菜单可见权限组白名单（为空表示所有登录用户可见） |

**当前前端内置支持的 `icon` 枚举**（源码：`frontend/src/components/shell/OdooNavbar.vue`）：
- `"users"` → 联系人/用户图标
- `"kanban"` → 看板/CRM 图标
- `"shopping-bag"` → 销售/购物袋图标
- `"file-text"` → 文档/CMS 图标
- `"settings"` → 设置齿轮图标
- 其他任意值或留空 → 默认渲染 `Boxes` 模块图标

---

## 8. 权限（ACL / Record Rules）与 Domain DSL 规范

### 8.1 预置安全组（`res.groups`）

- `base.group_user`：内部普通员工（所有登录用户默认拥有，如 `demo`）
- `crm.group_sales_manager`：销售主管
- `base.group_system`：系统管理员（如 `admin`，且 `admin` 拥有 `IsSuperuser: true` 跳过所有 ACL 检查）

### 8.2 模型级权限 `AccessRuleSpec`（`ir.model.access`）

同一模型的多条 ACL 取**并集（OR）**，只要用户命中任意一条满足当前操作（`perm_read`/`perm_write`/`perm_create`/`perm_unlink`）即放行：

```json
{
  "xml_id": "helpdesk.acl_ticket_user",
  "name": "helpdesk.ticket user",
  "model": "helpdesk.ticket",
  "group_xml_id": "base.group_user",
  "perm_read": true,
  "perm_write": true,
  "perm_create": true,
  "perm_unlink": false
}
```

### 8.3 记录级规则 `RecordRuleSpec`（`ir.rule`）

行级安全（Row-Level Security）在每次 `SearchRead` / `Write` / `Unlink` / `ReadGroup` 时自动编译进 PostgreSQL `WHERE` 子句：
- **多公司自动隔离**：只要模型设了 `multi_company: true`，内核自动附加 `["|", ["company_id", "=", null], ["company_id", "in", <AllowedCompanyIDs>]]`（连超级管理员也会按当前勾选的公司范围过滤）。
- **Global 规则（`global: true` 或 `group_xml_id == ""`）**：多条全局规则以 **`AND`** 叠加，对所有非超管生效。
- **Group 规则（`global: false` 且指定 `group_xml_id`）**：用户命中的多条组规则彼此以 **`OR`** 放宽，再与全局规则 **`AND`**。

### 8.4 Odoo 波兰表示法 Domain DSL（`backend/odoo/domain/parser.go`）

- **逻辑运算符（前缀波兰表示法）**：
  - `"&"`（二元与，连续多个条件省略时自动补齐 `&`）
  - `"|"`（二元或）
  - `"!"`（一元非）
- **叶子条件格式**：`[field_name, operator, value]`
- **支持的叶子运算符**：
  - 比较：`"="` / `"=="`、`"!="` / `"<>"`、`">"`、`">="`、`"<"`、`"<="`
  - 模糊匹配：`"like"`、`"not like"`、`"ilike"`（不区分大小写，自动包裹 `%val%`）、`"not ilike"`、`"=ilike"`（原样匹配）
  - 集合：`"in"`、`"not in"`
  - 空值：`["company_id", "=", null]` 编译为 `"company_id" IS NULL`；`["partner_id", "=", false]`（`_id` 结尾字段传 `false`）也自动编译为 `IS NULL`
- **动态环境变量占位符**（可在 `RecordRuleSpec.domain_force` 中使用）：
  - `"$user.id"` → 当前登录用户 `env.UID`
  - `"$company.id"` → 当前激活公司 `env.CompanyID`
  - `"$company.allowed_ids"` → 当前允许访问的公司 ID 数组 `env.AllowedCompanyIDs`

**示例**：查看“无归属公司或属于当前允许公司，且状态不为已取消”的记录：
```json
[
  "&",
  "|", ["company_id", "=", null], ["company_id", "in", "$company.allowed_ids"],
  ["state", "!=", "cancel"]
]
```

---

## 9. 国际化与语言包开发规范（Odoo 风格 `i18n`）

Ladoo 采用与 Odoo 一致的国际化机制：**源码默认英文（`en_US`），按需加载语言包（`zh_CN`、`ja_JP` 等）**。

### 9.1 第三方插件提供翻译的 2 种方式

- **方式一（推荐，同 Odoo `<module>/i18n/` 目录）**：在插件目录下新增 `i18n/<lang>.json`（参考自带示例 `backend/extra_addons/cms_blog/i18n/zh_CN.json`）：
  ```json
  {
    "code": "zh_CN",
    "name": "Chinese (Simplified)",
    "native_name": "简体中文",
    "messages": {
      "Helpdesk": "工单支持",
      "Ticket Title": "工单标题",
      "Mark Solved": "标记解决"
    }
  }
  ```
- **方式二（单文件声明式插件）**：直接在 `manifest.json` 根级添加 `"translations"` 字段：
  ```json
  "translations": {
    "zh_CN": {
      "Helpdesk": "工单支持",
      "Ticket Title": "工单标题"
    }
  }
  ```

### 9.2 语言包加载与运行时翻译

- 系统默认激活 `en_US`（存储在 `res_lang` 表，可在 **Settings → Languages** 查看）。
- 用户点击顶栏地球图标或调用 `POST /api/v1/i18n/languages/{code}/load` / `POST /api/v1/i18n/switch` 时，内核会自动合并核心 `backend/i18n/<code>.json` 与所有 `LADOO_ADDONS_PATHS/*/i18n/<code>.json`，持久化 `res_lang.active = true` 和 `res_users.lang`。
- 运行时 `GetMenuTree`、`ListActionsForEnv`、`GetViews`、`ListModulesForLang` 会根据 `env.Lang`（或请求头 `X-Lang`）动态翻译，不污染内存中的英文源元数据，支持多用户并发使用不同语言。

---

## 10. 持久化审批流（Laravel for Go Durable Workflow）

对于需要跨天等待人工审批、且要求进程重启不丢失状态的业务（参考 `backend/workflows/approve_sale_order.go`）：

1. 在 `backend/workflows/<name>.go` 定义 Workflow：
   - 定义输入结构体与审批结果结构体（JSON 可序列化）。
   - 用 `workflow.New[Input, Result]("workflow-name", func(ctx *workflow.Context, in Input) (Result, error) { ... })` 注册，并在内部通过 `workflow.WaitWithin[Decision](ctx, tokenKey, 72*time.Hour)` 挂起等待。
2. 在 `backend/workflows/workflows.go` 的 `Register(app)` 中显式注册。
3. 在 `backend/handlers/approvals/` 增加启动端点（`workflow.StartOnce(ctx, wf, key, input)`）与决策恢复端点（`workflow.Resume(ctx, tokenKey, decision)`），并在 `backend/routes/api.go` 注册路由。
4. 生产环境通过独立容器/进程运行 `go run . queue:work` 驱动工作流恢复与异步步骤。

---

## 10. 核心 HTTP API 契约

所有受保护接口均需携带请求头：
- `Authorization: Bearer <token>`（通过 `POST /api/v1/auth/login` 获取）
- `X-Company-ID: <company_id>`（可选，切换当前写入公司）
- `X-Allowed-Company-IDs: 1,2`（可选，多公司数据隔离范围）

| 方法与路径 | 用途 |
| --- | --- |
| `GET /api/v1/health` | 健康检查 |
| `POST /api/v1/auth/login` | 登录获取 Token、用户、公司、菜单、动作 |
| `GET /api/v1/menus` | 获取按当前用户权限过滤后的菜单树 |
| `GET /api/v1/modules` | 列出全部官方 + 第三方模块及安装状态 |
| `POST /api/v1/modules/reload` | 重新扫描 `LADOO_ADDONS_PATHS` 发现新 `manifest.json` |
| `POST /api/v1/modules/{name}/install` | 安装模块（自动按 DAG 安装依赖、建表、插入种子数据、重建 Registry） |
| `POST /api/v1/modules/{name}/upgrade` | 升级模块 |
| `POST /api/v1/modules/{name}/uninstall` | 卸载模块（检查反向依赖） |
| `GET /api/v1/dataset/{model}/views` | 获取模型字段定义、工作流按钮与合并后的 Kanban/List/Form 视图 |
| `POST /api/v1/dataset/{model}/search_read` | 按 Domain 查询分页记录 `{domain, fields, offset, limit, order}` |
| `POST /api/v1/dataset/{model}/read_group` | 分组统计 `{domain, group_by, sum_field}` |
| `POST /api/v1/dataset/{model}` | 创建记录（Body 为字段键值对） |
| `GET /api/v1/dataset/{model}/{id}` | 读取单条记录 |
| `PUT /api/v1/dataset/{model}/{id}` | 更新记录 |
| `DELETE /api/v1/dataset/{model}/{id}` | 软删除记录 |
| `POST /api/v1/dataset/{model}/call_kw/{method}` | 调用工作流或自定义 `ActionFunc` `{ids: [1], kwargs: {}}` |
| `GET/POST /api/v1/chatter/{model}/{id}/messages` | 读取/发表 Chatter 沟通日志 |

---

## 11. 完整模板与上线验收清单

### 11.1 最小可用零编译第三方模块模板（`extra_addons/helpdesk/manifest.json`）

只需新建一个 JSON 文件即可上线完整工单应用：

```json
{
  "manifest": {
    "name": "helpdesk",
    "title": "客户工单支持",
    "version": "1.0.0",
    "category": "Services / Helpdesk",
    "source": "community",
    "tags": ["helpdesk", "crm", "community"],
    "summary": "零编译第三方工单模块，支持看板流转与多公司隔离",
    "author": "Your Team",
    "depends": ["base"],
    "auto_install": false,
    "application": true,
    "icon": "kanban",
    "color": "#7C3AED"
  },
  "models": [
    {
      "name": "helpdesk.ticket",
      "table_name": "helpdesk_ticket",
      "description": "客户工单",
      "rec_name": "name",
      "order": "id desc",
      "multi_company": true,
      "audit_track": true,
      "state_field": "state",
      "fields": [
        { "name": "id", "label": "ID", "type": "integer", "readonly": true, "store": true },
        { "name": "name", "label": "工单标题", "type": "char", "required": true, "store": true, "searchable": true },
        { "name": "customer_name", "label": "客户名称", "type": "char", "required": true, "store": true },
        {
          "name": "priority", "label": "优先级", "type": "selection", "store": true, "default": "normal",
          "selection": [
            { "key": "low", "label": "低", "color": "slate" },
            { "key": "normal", "label": "中", "color": "blue" },
            { "key": "urgent", "label": "紧急", "color": "rose" }
          ]
        },
        {
          "name": "state", "label": "状态", "type": "selection", "store": true, "default": "new",
          "selection": [
            { "key": "new", "label": "新建", "color": "slate" },
            { "key": "in_progress", "label": "处理中", "color": "amber" },
            { "key": "solved", "label": "已解决", "color": "emerald" }
          ]
        },
        { "name": "description", "label": "问题描述", "type": "text", "store": true },
        { "name": "company_id", "label": "所属公司", "type": "many2one", "relation": "res.company", "store": true }
      ],
      "workflow": [
        { "name": "action_start", "label": "开始处理", "from_states": ["new"], "to_state": "in_progress", "style": "primary" },
        { "name": "action_solve", "label": "标记解决", "from_states": ["new", "in_progress"], "to_state": "solved", "style": "success" },
        { "name": "action_reopen", "label": "重新打开", "from_states": ["solved"], "to_state": "in_progress", "style": "secondary" }
      ]
    }
  ],
  "views": [
    {
      "xml_id": "helpdesk.view_ticket_kanban",
      "name": "helpdesk.ticket.kanban",
      "model": "helpdesk.ticket",
      "type": "kanban",
      "priority": 10,
      "arch": {
        "group_by": "state",
        "title_field": "name",
        "badge_field": "priority",
        "card_fields": ["customer_name"],
        "draggable": true
      }
    },
    {
      "xml_id": "helpdesk.view_ticket_list",
      "name": "helpdesk.ticket.list",
      "model": "helpdesk.ticket",
      "type": "list",
      "priority": 10,
      "arch": {
        "columns": ["name", "customer_name", "priority", "state", "company_id"],
        "filters": [
          { "name": "urgent", "label": "仅紧急", "domain": [["priority", "=", "urgent"]] },
          { "name": "open", "label": "未解决", "domain": [["state", "!=", "solved"]] }
        ]
      }
    },
    {
      "xml_id": "helpdesk.view_ticket_form",
      "name": "helpdesk.ticket.form",
      "model": "helpdesk.ticket",
      "type": "form",
      "priority": 10,
      "arch": {
        "title_field": "name",
        "subtitle_field": "customer_name",
        "statusbar": "state",
        "groups": [
          { "title": "工单信息", "fields": ["customer_name", "priority"] },
          { "title": "状态与公司", "fields": ["state", "company_id"] }
        ],
        "tabs": [
          { "title": "问题描述", "fields": ["description"] }
        ],
        "chatter": true
      }
    }
  ],
  "actions": [
    {
      "xml_id": "helpdesk.action_tickets",
      "name": "客户工单",
      "res_model": "helpdesk.ticket",
      "view_modes": ["kanban", "list", "form"]
    }
  ],
  "menus": [
    {
      "xml_id": "helpdesk.menu_root",
      "name": "工单支持",
      "action_xml_id": "helpdesk.action_tickets",
      "sequence": 40,
      "icon": "kanban",
      "web_icon_color": "#7C3AED"
    }
  ],
  "access_rules": [
    {
      "xml_id": "helpdesk.acl_ticket_user",
      "name": "helpdesk.ticket user",
      "model": "helpdesk.ticket",
      "group_xml_id": "base.group_user",
      "perm_read": true, "perm_write": true, "perm_create": true, "perm_unlink": false
    },
    {
      "xml_id": "helpdesk.acl_ticket_sys",
      "name": "helpdesk.ticket admin",
      "model": "helpdesk.ticket",
      "group_xml_id": "base.group_system",
      "perm_read": true, "perm_write": true, "perm_create": true, "perm_unlink": true
    }
  ],
  "record_rules": [
    {
      "xml_id": "helpdesk.rule_ticket_company",
      "name": "工单多公司隔离",
      "model": "helpdesk.ticket",
      "global": true,
      "domain_force": ["|", ["company_id", "=", null], ["company_id", "in", "$company.allowed_ids"]],
      "perm_read": true, "perm_write": true, "perm_create": true, "perm_unlink": true
    }
  ]
}
```

### 11.2 AI / 人类上线自检清单（Verification Checklist）

每次完成一个新模块后，按顺序执行以下 6 项检查：

- [ ] **JSON / Go 语法校验**：声明式插件用 `python -m json.tool manifest.json` 验证合法 JSON；Go 插件运行 `go test ./...`。
- [ ] **模块扫描发现**：调用 `POST /api/v1/modules/reload`，确认 `GET /api/v1/modules` 中出现新模块，且 `source: "community"`、`tags` 正确。
- [ ] **安装与建表验证**：调用 `POST /api/v1/modules/{name}/install` 返回 `200`，PostgreSQL 中已自动生成对应表或扩展列。
- [ ] **视图与菜单验证**：`GET /api/v1/menus` 包含新菜单，`GET /api/v1/dataset/{model}/views` 返回所有字段、工作流与视图 `arch`。
- [ ] **全链路 CRUD + 状态机验证**：以 `demo`（普通用户）和 `admin` 分别测试 `POST` 创建、`POST search_read` 查询、`PUT` 修改、`POST call_kw/{method}` 流转与多公司隔离。
- [ ] **卸载回滚验证**（可选）：调用 `POST /api/v1/modules/{name}/uninstall` 确认菜单与模型从 Registry 干净移除。
