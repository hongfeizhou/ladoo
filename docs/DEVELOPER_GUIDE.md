# Ladoo Developer Guide (AI & Human Reference)

<p align="left">
  <strong>English</strong> | <a href="./DEVELOPER_GUIDE.zh-CN.md">简体中文</a>
</p>

> **Audience**: Human engineers and AI Coding Agents (Cursor, Claude, Antigravity, Codex, etc.).  
> **Ground Truth**: Every JSON key, Go type, SQL rule, view `arch` property, Domain operator, and HTTP endpoint in this guide is verified directly against Ladoo's kernel (`backend/odoo/*`, `frontend/src/components/views/*`). Feed this file to AI agents as the authoritative specification when building modules.

---

## Table of Contents

1. [Hard Rules & Invariants (For AI & Humans)](#1-hard-rules--invariants-for-ai--humans)
2. [Choosing an Addon Mode & Directory Layout](#2-choosing-an-addon-mode--directory-layout)
3. [Manifest Specification & Dependencies](#3-manifest-specification--dependencies)
4. [Models & Fields Specification](#4-models--fields-specification)
5. [Lifecycle Hooks, State Machines & Custom Actions (`ActionFunc`)](#5-lifecycle-hooks-state-machines--custom-actions-actionfunc)
6. [Views & `arch` Rendering Rules](#6-views--arch-rendering-rules)
7. [Window Actions & Menus](#7-window-actions--menus)
8. [Security (`ir.model.access`, `ir.rule`) & Domain DSL](#8-security-irmodelaccess-irrule--domain-dsl)
9. [Durable Approval Workflows (Laravel for Go)](#9-durable-approval-workflows-laravel-for-go)
10. [Core HTTP API Contract](#10-core-http-api-contract)
11. [Copy-Paste Template & Verification Checklist](#11-copy-paste-template--verification-checklist)

---

## 1. Hard Rules & Invariants (For AI & Humans)

Follow these non-negotiable rules whenever authoring or generating a Ladoo addon:

1. **Never modify `backend/addons/` for third-party features**: Place third-party modules under `backend/extra_addons/<addon_name>/` or any directory listed in `LADOO_ADDONS_PATHS`. To extend official models or views, use `_inherit` model merging and `inherit_id` view inheritance.
2. **Strict Identifier Rules**:
   - `manifest.name`: `snake_case` (e.g., `cms_blog`, `helpdesk`).
   - `model.name`: dot-separated lowercase (e.g., `helpdesk.ticket`); default `table_name` replaces `.` with `_` (`helpdesk_ticket`).
   - All SQL table/column identifiers must match `^[a-zA-Z_][a-zA-Z0-9_]*$`.
   - All `xml_id` values must be namespaced as `<module_name>.<identifier>` (e.g., `helpdesk.view_ticket_form`, `helpdesk.action_tickets`).
3. **Fail-Closed Security**: Non-superuser accounts are denied access to any model without an explicit `AccessRuleSpec` (`ir.model.access`). Always grant at least `base.group_user` and `base.group_system` rules for new models.
4. **Explicit Persistence**: Only fields with `"store": true` are created in PostgreSQL, queried, written, or accepted in Domain filters.
5. **Soft Deletes Everywhere**: All tables use `deleted_at TIMESTAMPTZ`. Any custom SQL query must include `deleted_at IS NULL`.
6. **Create Execution Order**: `Engine.Create` runs in this exact order: apply field `default`s → inject `company_id`/`create_uid`/`write_uid` → **run `BeforeCreate`** → validate `required` fields → `INSERT` → run `AfterCreate`. You may hydrate required fields or generate sequences inside `BeforeCreate`.
7. **English-First Canonical Metadata (Odoo i18n Rule)**: Write all default menu names, action names, field labels, selection labels, workflow button labels, and view group/tab/filter titles in **English (`en_US`)**. Provide translations via language packs (`backend/i18n/<lang>.json`, `<addon>/i18n/<lang>.json`, or `manifest.json` `"translations"`).
8. **No Secrets in Git**: Keep runtime credentials in `.env` (gitignored); commit only `.env.example`.

---

## 2. Choosing an Addon Mode & Directory Layout

Ladoo supports **two config-driven third-party addon modes**:

| Criterion | Mode A: Zero-Compile Declarative Addon (Recommended) | Mode B: Compiled Go Addon |
| --- | --- | --- |
| **Best For** | ~80% of ERP modules: CRUD, Kanban/List/Form, state machines, `_inherit` fields (CMS, Helpdesk, Assets) | Complex Go Hooks (e.g., order line rollups), cross-model navigation, external SDKs, Durable Workflows |
| **Location** | `<any LADOO_ADDONS_PATHS dir>/<addon_name>/manifest.json` | `backend/extra_addons/<addon_name>/addon.go` |
| **Registration** | No Go changes; click **Reload Modules** in Apps or call `POST /api/v1/modules/reload` | Register in `backend/extra_addons/boot.go`, toggled via `LADOO_EXTRA_ADDONS` |
| **Schema DDL** | Automatic `CREATE TABLE` or `ALTER TABLE ADD COLUMN` on install (`DeclarativeAddon.SeedData`) | `go.laravel.com/schema` inside `SeedData()` or migration in `database/migrations/` |
| **Reference Example** | `backend/extra_addons/cms_blog/manifest.json` | `backend/extra_addons/partner_rating/addon.go` |

### Environment Configuration (`backend/.env`)

```env
# Mode A: Comma-separated directories scanned for <addon>/manifest.json (like Odoo addons_path)
LADOO_ADDONS_PATHS=./extra_addons,/opt/custom_addons

# Mode B: Compiled Go extra addons allowlist: * (all) | none | comma-separated addon names
LADOO_EXTRA_ADDONS=*
```

---

## 3. Manifest Specification & Dependencies

Maps to `odoo.Manifest` (`backend/odoo/types.go`):

| JSON Key | Go Field | Type | Required | Description |
| --- | --- | --- | --- | --- |
| `name` | `Name` | `string` | Yes | Unique technical name (`snake_case`); defaults to folder name in Mode A |
| `title` | `Title` | `string` | Yes | Display title in Apps Center |
| `version` | `Version` | `string` | Yes | SemVer string (e.g. `"1.0.0"`) |
| `category` | `Category` | `string` | No | Category label (e.g. `"Website / CMS"`) |
| `source` | `Source` | `string` | No | `"official"` or `"community"` (third-party addons must use `"community"`) |
| `tags` | `Tags` | `[]string` | No | Filter pills in Apps Center (e.g. `["cms", "web", "community"]`) |
| `summary` | `Summary` | `string` | No | Short one-line description |
| `description` | `Description` | `string` | No | Extended description |
| `author` | `Author` | `string` | No | Author or organization |
| `depends` | `Depends` | `[]string` | Yes | Dependency module names (usually at least `["base"]`). Resolved via **Kahn DAG topological sort** with cycle detection |
| `auto_install` | `AutoInstall` | `bool` | No | Auto-install on bootstrap (keep `false` for third-party addons) |
| `application` | `Application` | `bool` | No | `true` for standalone apps, `false` for extensions/patches |
| `icon` | `Icon` | `string` | No | Icon token (see Section 7) |
| `color` | `Color` | `string` | No | Hex accent color (e.g. `"#2563EB"`) |

---

## 4. Models & Fields Specification

### 4.1 `ModelSpec`

| JSON Key | Go Field | Type | Description |
| --- | --- | --- | --- |
| `name` | `Name` | `string` | Model identifier (e.g. `"helpdesk.ticket"`). Reusing an existing name triggers **`_inherit` merge** |
| `table_name` | `TableName` | `string` | PostgreSQL table name (defaults to `name` with `.` → `_`) |
| `description` | `Description` | `string` | Human-readable model label |
| `rec_name` | `RecName` | `string` | Primary display field (default `"name"`) |
| `order` | `Order` | `string` | Default SQL `ORDER BY` (default `"id desc"`) |
| `multi_company` | `MultiCompany` | `bool` | Auto-adds `company_id`, defaults on create, enforces multi-company isolation |
| `audit_track` | `AuditTrack` | `bool` | Auto-populates `create_uid` / `write_uid` |
| `state_field` | `StateField` | `string` | State machine field name (e.g. `"state"`), wired to `workflow` and Form Statusbar |
| `fields` | `Fields` | `[]FieldSpec` | Field definitions |
| `workflow` | `Workflow` | `[]StateAction` | Declarative state transition actions |

### 4.2 Built-In System Columns

Declarative table creation automatically includes:
`id BIGSERIAL PRIMARY KEY`, `company_id BIGINT DEFAULT 1` (if `multi_company`), `active BOOLEAN DEFAULT TRUE`, `create_uid BIGINT`, `write_uid BIGINT`, `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`, `deleted_at TIMESTAMPTZ`.

### 4.3 Supported Field Types (`FieldType`)

| `type` | Go Constant | Auto-DDL PG Type | Frontend Rendering |
| --- | --- | --- | --- |
| `char` | `odoo.FieldChar` | `VARCHAR(255)` | Single-line text input |
| `text` | `odoo.FieldText` | `TEXT` | Multi-line `<textarea>` inside `tabs`, text input inside `groups` |
| `integer` | `odoo.FieldInteger` | `BIGINT` | Numeric input (`tabular-nums`) |
| `float` | `odoo.FieldFloat` | `DOUBLE PRECISION DEFAULT 0` | Decimal numeric input |
| `monetary` | `odoo.FieldMonetary` | `DOUBLE PRECISION DEFAULT 0` | Currency formatted (`¥ 12,000`); usable in Kanban `sum_field` / `amount_field` and Form `totals` |
| `boolean` | `odoo.FieldBoolean` | `BOOLEAN DEFAULT FALSE` | Checkbox (pill badge in List) |
| `date` | `odoo.FieldDate` | `DATE` | Date string (`YYYY-MM-DD`) |
| `datetime` | `odoo.FieldDateTime` | `TIMESTAMPTZ` | Timestamp |
| `selection` | `odoo.FieldSelection` | `VARCHAR(255)` | Select dropdown, colored badge, Kanban columns, Statusbar steps |
| `many2one` | `odoo.FieldMany2One` | `BIGINT` | Foreign key ID (`relation` required); `relation: "res.company"` renders company selector & badge |
| `one2many` | `odoo.FieldOne2Many` | Non-stored (`store: false`) | Paired with Form `arch.one2many` inline subtable |
| `many2many` | `odoo.FieldMany2Many` | Join table | Reserved M2M type |
| `json` | `odoo.FieldJSON` | `JSONB DEFAULT '{}'::jsonb` | Auto-marshaled JSONB; monospace editor in `tabs` |

**Supported `selection[].color` values**: `slate`, `blue`, `indigo`, `emerald`, `amber`, `rose`.

### 4.4 Computed Fields (`depends`, `compute`, `compute_expr`)

Ladoo includes a statically compiled DAG Computed Fields engine (`backend/odoo/compute/`) supporting:
- **Zero-compile safe expressions (`compute_expr`)**: Works in both JSON and Go addons (`+`, `-`, `*`, `/`, parentheses, field names, `round2`, `round`, `abs`, `max`, `min`; division by zero safely yields `0`). Multi-level `depends` chains (e.g. `price_subtotal` → `price_tax` → `price_total`) are topologically sorted at startup with cycle detection.
- **Batched Go callbacks (`compute` + `Hooks.Computes`)**: Signature `func(ctx, env, records []map[string]any) error` enforces batch evaluation across entire pages to eliminate N+1 SQL.
  - `store: false`: evaluated on demand during `SearchRead`/`Read` only when requested.
  - `store: true`: evaluated on `Create` and on `Write` whenever any dependency changes (merged into the same `UPDATE` for single-record writes, 0 read overhead).
- **Cross-model reverse triggers**: Declare `depends: ["<child_model>:<inverse_fk>.<child_field>"]` (e.g. `sale.order.line:order_id.price_total` on `sale.order`) and the kernel automatically recomputes parent records on child `Create`/`Write`/`Unlink`.

### 4.5 Model Inheritance (`_inherit`)

Register a `ModelSpec` with the **same `name`** as an existing model:
- `Registry.RegisterModel` merges new fields, overrides matching fields, appends `Workflow`, and merges `Hooks.Actions`.
- In Mode A (JSON), installing the addon automatically runs `ALTER TABLE "<table>" ADD COLUMN IF NOT EXISTS` for each new stored field.
- In Mode B (Go), alter the table inside `SeedData` via `schema.HasColumn` + `schema.Alter`.

---

## 5. Lifecycle Hooks, State Machines & Custom Actions (`ActionFunc`)

### 5.1 Declarative State Machine (Mode A & Mode B)

Define `state_field` + `workflow` on `ModelSpec` for zero-code state transitions:

```json
"state_field": "state",
"workflow": [
  {
    "name": "action_publish",
    "label": "Publish",
    "from_states": ["draft", "review"],
    "to_state": "published",
    "style": "success",
    "groups": ["base.group_user"]
  }
]
```

**Button `style` values**: `primary`, `success`, `danger`, `secondary` (default).

### 5.2 Go Lifecycle Hooks & Custom `ActionFunc` (Mode B)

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

- `Hooks.Actions[method]` takes precedence over declarative `Workflow` transitions of the same name.
- **Cross-Model Redirect Directive**: Return `open_action` and `open_id` to tell `DynamicActionView.vue` to navigate directly to the newly created/target record in Form view:

```go
return map[string]any{
    "action":      "action_new_quotation",
    "open_action": "sale.action_orders",
    "open_id":     newOrderID,
}, nil
```

---

## 6. Views & `arch` Rendering Rules

Views use JSON `arch` objects consumed directly by Vue 3 components (`KanbanView.vue`, `ListView.vue`, `FormView.vue`).

### 6.1 Kanban `arch`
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

### 6.2 List `arch`
```json
{
  "columns": ["name", "partner_name", "amount_total", "state", "company_id"],
  "filters": [
    { "name": "quotations", "label": "Quotations", "domain": [["state", "in", ["draft", "sent"]]] }
  ]
}
```

### 6.3 Form `arch`
```json
{
  "title_field": "name",
  "subtitle_field": "partner_name",
  "statusbar": "state",
  "groups": [
    { "title": "General", "fields": ["partner_name", "priority"] },
    { "title": "Meta", "fields": ["state", "company_id"] }
  ],
  "one2many": {
    "title": "Order Lines",
    "model": "sale.order.line",
    "inverse_field": "order_id",
    "product_model": "product.template",
    "columns": ["product_id", "name", "product_uom_qty", "uom_name", "price_unit", "discount", "tax_rate", "price_subtotal", "price_total"]
  },
  "totals": ["amount_untaxed", "amount_tax", "amount_total"],
  "tabs": [
    { "title": "Notes", "fields": ["description"] }
  ],
  "chatter": true
}
```

### 6.4 View Inheritance (`inherit_id`)

In `Registry.RegisterView` (`mergeViewArch`):
- Setting `inherit_id: "<parent_xml_id>"` patches the parent view's `arch` in place.
- **Slice keys** (`columns`, `card_fields`, `filters`, `groups`, `tabs`, `totals`): **appended** to the parent array.
- **Scalar/Object keys** (`title_field`, `chatter`, `one2many`): **overridden**.
- Ensure the parent view's module is listed in `manifest.depends`.

---

## 7. Window Actions & Menus

- **`ActionSpec`**: `{ xml_id, name, res_model, view_modes, domain, context, help }`. The first entry in `view_modes` is the default view opened on navigation.
- **`MenuSpec`**: `{ xml_id, name, parent_xml_id, action_xml_id, sequence, icon, web_icon_color, groups }`. Omit `parent_xml_id` to register a top-level app icon in the App Switcher.
- **Built-in `icon` tokens** (`OdooNavbar.vue`): `"users"`, `"kanban"`, `"shopping-bag"`, `"file-text"`, `"settings"` (any other value falls back to `Boxes`).

---

## 8. Security (`ir.model.access`, `ir.rule`) & Domain DSL

- **Built-in Groups**: `base.group_user`, `crm.group_sales_manager`, `base.group_system`.
- **ACL (`AccessRuleSpec`)**: Union (OR) across rules matching the user's groups; fail-closed if no rule grants the operation.
- **Record Rules (`RecordRuleSpec`)**:
  - `multi_company: true` automatically injects `["|", ["company_id", "=", null], ["company_id", "in", <AllowedCompanyIDs>]]`.
  - Global rules (`global: true`) combine with **AND**; group-scoped rules combine with **OR** among themselves, then **AND** with global rules.
- **Polish-Notation Domain DSL (`backend/odoo/domain/parser.go`)**:
  - Prefix logical operators: `"&"` (binary AND, auto-prepended if omitted), `"|"` (binary OR), `"!"` (unary NOT).
  - Leaf tuple: `[field, op, value]`.
  - Supported `op`: `"="` / `"=="`, `"!="` / `"<>"`, `">"`, `">="`, `"<"`, `"<="`, `"like"`, `"not like"`, `"ilike"`, `"not ilike"`, `"=ilike"`, `"in"`, `"not in"`.
  - Dynamic placeholders in `domain_force`: `"$user.id"`, `"$company.id"`, `"$company.allowed_ids"`.

---

## 9. Internationalization & Language Packs (Odoo-Style `i18n`)

Ladoo follows Odoo's exact i18n model: **English (`en_US`) is the canonical source language**, and additional languages (`zh_CN`, `ja_JP`, etc.) are loaded on demand as language packs tracked in `res_lang`.

- **Per-addon translation files (Recommended)**: Place `<addon>/i18n/<lang>.json` (see `backend/extra_addons/cms_blog/i18n/zh_CN.json`) with `{ "code": "zh_CN", "messages": { "English Source": "Translated" } }`.
- **Inline declarative translations**: Add `"translations": { "zh_CN": { ... } }` inside `manifest.json`.
- **Endpoints**:
  - `GET /api/v1/i18n/languages` — list available & active language packs
  - `POST /api/v1/i18n/languages/{code}/load` — load & activate a language pack (merges `backend/i18n/<code>.json` + all addon `i18n/<code>.json`)
  - `POST /api/v1/i18n/switch` — load (if needed), persist `res_users.lang`, and return refreshed menus, actions, and UI translations
  - Request header `X-Lang: zh_CN` overrides the active language per request without mutating the pure English Registry.

---

## 10. Durable Approval Workflows (Laravel for Go)

For crash- and restart-safe approvals (see `backend/workflows/approve_sale_order.go`):
1. Define a typed workflow in `backend/workflows/<name>.go` using `workflow.New[In, Out]` and `workflow.WaitWithin[Decision](ctx, token, 72*time.Hour)`.
2. Register it in `backend/workflows/workflows.go`.
3. Expose Start (`workflow.StartOnce`) and Decide (`workflow.Resume`) handlers in `backend/handlers/approvals/` and wire them in `backend/routes/api.go`.
4. Run `go run . queue:work` alongside the web server.

---

## 10. Core HTTP API Contract

Required headers for protected endpoints: `Authorization: Bearer <token>`, optional `X-Company-ID`, `X-Allowed-Company-IDs`.

- **Modules**: `GET /api/v1/modules`, `POST /api/v1/modules/reload`, `POST /api/v1/modules/{name}/install|upgrade|uninstall`
- **Metadata**: `GET /api/v1/menus`, `GET /api/v1/actions/{xml_id}`, `GET/POST /api/v1/models`, `GET /api/v1/companies`, `GET /api/v1/security/acls|rules`
- **Dataset Engine**:
  - `GET /api/v1/dataset/{model}/views`
  - `POST /api/v1/dataset/{model}/search_read`
  - `POST /api/v1/dataset/{model}/read_group`
  - `POST /api/v1/dataset/{model}` / `GET|PUT|DELETE /api/v1/dataset/{model}/{id}`
  - `POST /api/v1/dataset/{model}/call_kw/{method}`
- **Chatter**: `GET|POST /api/v1/chatter/{model}/{id}/messages`

---

## 11. Copy-Paste Template & Verification Checklist

See the complete copy-paste `helpdesk/manifest.json` example in [DEVELOPER_GUIDE.zh-CN.md](./DEVELOPER_GUIDE.zh-CN.md#111-最小可用零编译第三方模块模板extra_addonshelpdeskmanifestjson) or inspect the live bundled examples:
- Zero-compile declarative addon: [`backend/extra_addons/cms_blog/manifest.json`](../backend/extra_addons/cms_blog/manifest.json)
- Compiled Go `_inherit` addon: [`backend/extra_addons/partner_rating/addon.go`](../backend/extra_addons/partner_rating/addon.go)
- Full multi-model official addon with hooks & One2Many: [`backend/addons/sale/addon.go`](../backend/addons/sale/addon.go)

### Verification Checklist

- [ ] Validate `manifest.json` syntax (`python -m json.tool`) or run `go test ./...`.
- [ ] Call `POST /api/v1/modules/reload` and verify the addon appears in `GET /api/v1/modules` with `source: "community"` and expected `tags`.
- [ ] Call `POST /api/v1/modules/{name}/install` and confirm PostgreSQL table/column creation and seed rows.
- [ ] Verify `GET /api/v1/menus` and `GET /api/v1/dataset/{model}/views` return menus, fields, workflows, and views.
- [ ] Run E2E CRUD + `call_kw` workflow transitions with both `admin` and `demo` (testing ACLs and multi-company isolation).
- [ ] Optionally test `POST /api/v1/modules/{name}/uninstall` to verify clean Registry removal.
