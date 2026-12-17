<p align="center">
  <img src="./docs/ladoo-icon.svg" width="128" height="128" alt="Ladoo Logo" />
</p>

<h1 align="center">Ladoo</h1>

<p align="center">
  <strong>Laravel for Go × Odoo</strong> — Modular Go-Powered Odoo ERP Kernel &amp; Web Client
</p>

<p align="center">
  <strong>English</strong> | <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27+" />
  <img src="https://img.shields.io/badge/Laravel_for_Go-v0.4.0-FF2D20?style=flat-square&logo=laravel&logoColor=white" alt="Laravel for Go" />
  <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="PostgreSQL 16" />
  <img src="https://img.shields.io/badge/Vue-3_+_TypeScript-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/License-MIT-F59E0B?style=flat-square" alt="MIT License" />
</p>

---

**Ladoo** (*La*ravel + O*doo*, also named after the golden round sweet *Laddu*) is an Odoo-inspired modular ERP kernel and Web Client built with the official **[Laravel for Go](https://github.com/laravel/go)** (`go.laravel.com`), **PostgreSQL**, and **Vue 3 / TypeScript**.

## Highlights

- **Modular Addon Architecture & DAG Dependency Engine (`backend/odoo/module`)**
  - Unified `Addon` contract (Models, Views, Menus, Actions, ACLs, Record Rules, Seed Data) with Kahn topological dependency resolution and cycle detection.
  - Strict separation between **Official Addons** (`backend/addons/`) and **Third-Party / Community Addons** (`backend/extra_addons/`) with tag filtering (`crm`, `erp`, `cms`, `web`, etc.) and live install / upgrade / uninstall.
  - Config-driven **`LADOO_ADDONS_PATHS`** zero-compile plugin scanner: drop a `<addon>/manifest.json` (like the bundled `cms_blog`) and click **Reload Modules** in Apps to auto-create PostgreSQL tables or `_inherit` columns with zero Go recompilation.
- **Dynamic Metadata & View Engine (`backend/odoo/registry` & `engine`)**
  - Runs directly on Laravel for Go's native `database/sql` (`db.From(ctx)`), supporting `_inherit` model/view extension, lifecycle hooks (`BeforeCreate`, `AfterCreate`, `BeforeWrite`, `AfterWrite`, `BeforeUnlink`), and runtime `x_*` Studio models.
  - Automatically renders metadata into **Kanban (drag-and-drop stage transitions) / List / Form (Statusbar, Workflow Actions, One2Many inline order lines, Totals summary, and Chatter timeline)**.
- **Full CRM & Sales (`sale_crm`) Business Flow (`backend/addons/crm` & `sale`)**
  - **CRM**: `crm.stage`, `crm.team`, `crm.lead` with lead-to-opportunity conversion, won/lost transitions, and one-click `action_new_quotation` bridging into Sales.
  - **Sales**: `product.template`, `sale.order` (auto-numbered `SO2026-xxxx`), `sale.order.line` with product auto-hydration, automatic subtotal/tax/total recalculation, and `action_confirm` syncing the linked CRM opportunity to `won` (`100%`).
- **Dual-Layer RBAC & Multi-Company Isolation (`backend/odoo/security` & `domain`)**
  - Enforces `ir.model.access` (model-level CRUD matrix) and `ir.rule` (row-level security + multi-company scoping).
  - Polish-notation Odoo Domain parser compiled into allowlist-validated, parameterized PostgreSQL (`$1/$2`) SQL.
- **Odoo-Style i18n & Loadable Language Packs (`backend/odoo/i18n` & `backend/i18n/`)**
  - Canonical **English (`en_US`)** defaults across all menus, actions, fields, views, and UI chrome.
  - On-demand language packs (`zh_CN`, `ja_JP`, tracked in `res.lang`) with automatic merging of per-addon `<addon>/i18n/<lang>.json` packs and live navbar switching without page reload.
- **Native Durable Approval Workflows (`backend/workflows`)**
  - Powered by `go.laravel.com/workflow` (`StartOnce` + `WaitWithin(72h)` + typed `workflow.Token`) for crash- and restart-safe approvals on both `crm.lead` and `sale.order`.

---

## Project Structure

```text
ladoo/
├── backend/                          # Official Laravel for Go (go.laravel.com v0.4.0)
│   ├── bootstrap/app.go              # Explicit wiring: routes, CORS, PG driver, migrations, commands, workflows, services
│   ├── services/services.go          # Explicit DI container: Services{Odoo *kernel.Kernel}
│   ├── odoo/                         # Core Odoo kernel (domain / registry / security / module / engine / i18n / kernel)
│   ├── addons/                       # Official standard addons (base / crm / sale)
│   ├── extra_addons/                 # Third-party & community addons (cms_blog manifest.json + i18n/, partner_rating Go _inherit)
│   ├── i18n/                         # Core language packs (en_US.json default / zh_CN.json / ja_JP.json)
│   ├── workflows/                    # Laravel for Go Durable Workflows (72h approval flows for CRM leads & Sales orders)
│   ├── handlers/                     # HTTP handlers (auth / datasets / chatter / modules / metadata / approvals / i18n)
│   ├── commands/                     # CLI commands (odoo:init / odoo:modules)
│   ├── database/migrations/          # Forward migrations (workflow tables + PostgreSQL ir_*/res_*/crm_*/sale_* tables)
│   └── routes/api.go                 # /api/v1/* REST, Odoo Dataset & i18n API
├── frontend/                         # Vue 3 + Vite + TypeScript + Pinia + Tailwind CSS v4 Odoo-style Web Client
│   ├── public/ladoo-icon.svg         # Ladoo vector icon
│   └── src/                          # api / stores / router / i18n / components (shell, control-panel, views) / views
├── deploy/nginx.conf                 # Production Nginx reverse-proxy configuration
├── docs/                             # Project Logo & Bilingual Developer Guides (DEVELOPER_GUIDE.md / .zh-CN.md)
├── docker-compose.yml                # Local development stack
├── docker-compose.prod.yml           # Production stack (PostgreSQL 16 + Backend + Queue Worker + Nginx)
├── README.md                         # English documentation (default)
└── README.zh-CN.md                   # Simplified Chinese documentation
```

---

## Quick Start

### Option 1: Docker Compose (Recommended)

```bash
# 1. Build frontend static assets
cd frontend && npm install && npm run build && cd ..

# 2. Start PostgreSQL 16 + Laravel for Go Backend + Durable Workflow Worker + Nginx
docker compose -f docker-compose.prod.yml up -d --build
```

Open `http://localhost:8090` and sign in with the seeded accounts:
- **Administrator** (Shanghai HQ + Shenzhen Branch): `admin` / `admin123`
- **Sales Rep** (Shenzhen Branch only): `demo` / `demo123`

### Option 2: Run Locally from Source

```bash
# Backend (requires Go 1.27+ and PostgreSQL 16)
cd backend
cp .env.example .env
go mod tidy
go run . migrate
go run . odoo:init
go run .
# In another terminal, start the Durable Workflow worker:
go run . queue:work

# Frontend
cd frontend
npm install
npm run dev
```

---

## Third-Party Addon Configuration

Configure external or community modules via environment variables in `backend/.env` (see [backend/extra_addons/README.md](./backend/extra_addons/README.md)):

```env
# Comma-separated directories scanned for zero-compile <addon>/manifest.json modules
LADOO_ADDONS_PATHS=./extra_addons

# Compiled Go third-party addons allowlist: * (all) | none | comma-separated module names
LADOO_EXTRA_ADDONS=*

# Core i18n language packs directory (en_US canonical default + loadable zh_CN/ja_JP packs)
LADOO_I18N_PATH=./i18n
```

---

## Documentation

- **[Developer Guide (English)](./docs/DEVELOPER_GUIDE.md)** — Complete specification for third-party modules, models, fields, views (`arch`), actions, menus, Domain DSL, RBAC, and Durable Workflows (structured for both human engineers and AI coding agents).
- **[开发者手册 (简体中文)](./docs/DEVELOPER_GUIDE.zh-CN.md)** — 完整的第三方模块、模型、视图、动作与权限开发规范（AI 与人类通用）。

---

## License

MIT
