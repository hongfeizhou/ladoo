<p align="center">
  <img src="./docs/ladoo-icon.svg" width="128" height="128" alt="Ladoo Logo" />
</p>

<h1 align="center">Ladoo</h1>

<p align="center">
  <strong>Laravel for Go × Odoo</strong> — 模块化 Go 版 Odoo ERP 内核与 Web Client
</p>

<p align="center">
  <a href="./README.md">English</a> | <strong>简体中文</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27+" />
  <img src="https://img.shields.io/badge/Laravel_for_Go-v0.4.0-FF2D20?style=flat-square&logo=laravel&logoColor=white" alt="Laravel for Go" />
  <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="PostgreSQL 16" />
  <img src="https://img.shields.io/badge/Vue-3_+_TypeScript-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/License-MIT-F59E0B?style=flat-square" alt="MIT License" />
</p>

---

**Ladoo**（取自 **La**ravel + O**doo**，也恰好是金黄圆润的印度经典甜点糖球 *Ladoo*）是基于官方 **[Laravel for Go](https://github.com/laravel/go)**（`go.laravel.com`）、**PostgreSQL** 与 **Vue 3 / TypeScript** 构建的 Odoo 风格模块化企业应用内核。

## 核心特性

- **模块化插件与 DAG 依赖引擎 (`backend/odoo/module`)**
  - 每个模块实现统一 `Addon` 契约（Models、Views、Menus、Actions、ACL、Record Rules、SeedData），内置 Kahn 拓扑排序与环检测，支持在线安装 / 升级 / 卸载与菜单热更新。
  - 清晰区分 **官方标准模块**（`backend/addons/`）与 **第三方 / 社区扩展模块**（`backend/extra_addons/`），支持标签筛选（`crm`、`erp`、`cms`、`web` 等）。
  - 支持配置驱动的 **`LADOO_ADDONS_PATHS` 零编译插件加载**：在目录中放入 `<addon>/manifest.json`（内置 `cms_blog` 示例），在应用中心点击「刷新模块列表」即可识别并在安装时自动于 PostgreSQL 建表或 `_inherit` 扩展列。
- **动态模型与视图引擎 (`backend/odoo/registry` & `engine`)**
  - 直接运行在 Laravel for Go 原生 `database/sql`（`db.From(ctx)`）之上，支持 `_inherit` 模型/视图扩展、完整生命周期 Hook（`BeforeCreate`/`AfterCreate`/`BeforeWrite`/`AfterWrite`/`BeforeUnlink`）及运行时 `x_*` 动态表（Studio）。
  - 自动将元数据渲染为 **Kanban 看板（支持拖拽流转）/ List 列表 / Form 表单（Statusbar、工作流按钮、One2Many 行内订单明细、Totals 合计区与 Chatter 沟通时间线）**。
- **完整 CRM 与 Sales（含 `sale_crm` 联动）业务闭环 (`backend/addons/crm` & `sale`)**
  - **CRM**：包含 `crm.stage`、`crm.team`、`crm.lead`，支持线索转商机、赢单/丢单流转，以及 `action_new_quotation` 一键生成关联报价单并跳转。
  - **Sales**：包含 `product.template`、`sale.order`（自动编号 `SO2026-xxxx`）、`sale.order.line`，支持选品自动回填单价/税率、自动重算订单未税/税额/总计，以及 `action_confirm` 确认订单后自动将关联商机推进至 `won`（赢率 `100%`）。
- **双层 RBAC 与多公司隔离 (`backend/odoo/security` & `domain`)**
  - 实现 `ir.model.access`（模型 CRUD 权限矩阵）与 `ir.rule`（行级安全 + 多公司自动隔离）。
  - 内置波兰表示法 Domain 解析器，编译为白名单校验的参数化 PostgreSQL `$1/$2` SQL。
- **Odoo 风格国际化与按需语言包 (`backend/odoo/i18n` & `backend/i18n/`)**
  - 默认全部菜单、动作、字段、视图与界面文案采用 **英文（`en_US`）** 作为标准源文本。
  - 支持按需加载语言包（内置 `zh_CN` 简体中文、`ja_JP` 日文，记录于 `res.lang`），自动合并第三方插件 `<addon>/i18n/<lang>.json` 译文，顶栏一键无刷新切换。
- **原生持久化审批工作流 (`backend/workflows`)**
  - 基于 `go.laravel.com/workflow` 实现跨天/重启不丢状态的 Durable Workflow（`StartOnce` + `WaitWithin(72h)` + 类型安全 `workflow.Token` 恢复），已接入商机与销售订单审批。

---

## 目录结构

```text
ladoo/
├── backend/                          # 官方 Laravel for Go (go.laravel.com v0.4.0)
│   ├── bootstrap/app.go              # 显式装配路由、CORS、PG 驱动、迁移、命令、Workflows、Services
│   ├── services/services.go          # Services{Odoo *kernel.Kernel} 显式注入
│   ├── odoo/                         # ★ Odoo 核心内核 (domain / registry / security / module / engine / i18n / kernel)
│   ├── addons/                       # ★ 官方标准模块 (base 核心与 res.lang / crm 线索商机团队阶段 / sale 产品报价订单明细)
│   ├── extra_addons/                 # ★ 第三方 / 社区扩展目录 (LADOO_ADDONS_PATHS 零编译扫描 manifest.json + i18n/，内置 cms_blog & partner_rating)
│   ├── i18n/                         # ★ 核心语言包目录 (en_US.json 默认基准 / zh_CN.json / ja_JP.json)
│   ├── workflows/                    # ★ Laravel Go Durable Workflows (72h 商机与销售订单持久审批流)
│   ├── handlers/                     # 资源处理器 (auth / datasets / chatter / modules / metadata / approvals / i18n)
│   ├── commands/                     # CLI 命令 (odoo:init / odoo:modules)
│   ├── database/migrations/          # 前向迁移 (workflow.CreateTables + PostgreSQL ir_*/res_*/crm_*/sale_* 表)
│   └── routes/api.go                 # /api/v1/* REST、Odoo Dataset 与 i18n 接口
├── frontend/                         # Vue 3 + Vite + TypeScript + Pinia + Tailwind CSS v4 仿 Odoo Web Client
│   ├── public/ladoo-icon.svg         # Ladoo 糖球矢量图标
│   └── src/                          # api / stores / router / i18n / components (shell, control-panel, views) / views
├── deploy/nginx.conf                 # Nginx 生产反代配置
├── docs/                             # 项目 Logo 与中英双语开发手册 (DEVELOPER_GUIDE.md / .zh-CN.md)
├── docker-compose.yml                # 本地开发编排
├── docker-compose.prod.yml           # 生产容器编排 (PostgreSQL 16 + Backend + Queue Worker + Nginx)
├── README.md                         # 英文主文档（默认）
└── README.zh-CN.md                   # 简体中文文档
```

---

## 快速启动

### 方式一：Docker Compose 一键部署（推荐）

```bash
# 1. 构建前端静态资源
cd frontend && npm install && npm run build && cd ..

# 2. 启动 PostgreSQL 16 + Laravel Go 后端 + Durable Workflow Worker + Nginx
docker compose -f docker-compose.prod.yml up -d --build
```

访问 `http://localhost:8090`，默认账号：
- 超级管理员（上海总部 + 深圳分公司）：`admin` / `admin123`
- 普通业务员（仅华南分公司）：`demo` / `demo123`

### 方式二：本地源码运行

```bash
# 后端（需要 Go 1.27+ 与 PostgreSQL 16）
cd backend
cp .env.example .env
go mod tidy
go run . migrate
go run . odoo:init
go run .
# 另开终端启动持久工作流 Worker：
go run . queue:work

# 前端
cd frontend
npm install
npm run dev
```

---

## 第三方扩展模块配置

在 `backend/.env` 中通过环境变量配置第三方 / 社区插件加载（详见 [backend/extra_addons/README.md](./backend/extra_addons/README.md)）：

```env
# 零编译声明式插件扫描目录（逗号分隔，自动扫描 <addon>/manifest.json）
LADOO_ADDONS_PATHS=./extra_addons

# 编译期 Go 第三方插件白名单：*（全部启用）| none（全部禁用）| 逗号分隔模块名
LADOO_EXTRA_ADDONS=*

# 核心语言包目录（默认 en_US，按需加载 zh_CN / ja_JP 等语言包）
LADOO_I18N_PATH=./i18n
```

---

## 开发文档

- **[开发者手册（简体中文）](./docs/DEVELOPER_GUIDE.zh-CN.md)** — 完整的第三方模块（零编译 `manifest.json` / 编译期 Go）、模型与 `_inherit`、视图 `arch`、动作与菜单、Domain DSL、RBAC 权限及持久化工作流规范（适合 AI Agent 与人工阅读）。
- **[Developer Guide (English)](./docs/DEVELOPER_GUIDE.md)** — English reference specification for human engineers and AI coding agents.

---

## License

MIT
