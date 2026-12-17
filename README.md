<p align="center">
  <img src="./docs/ladoo-icon.svg" width="128" height="128" alt="Ladoo Logo" />
</p>

<h1 align="center">Ladoo</h1>

<p align="center">
  <strong>Laravel for Go × Odoo</strong> — 模块化 Go 版 Odoo ERP 内核与 Web Client
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27+" />
  <img src="https://img.shields.io/badge/Laravel_for_Go-v0.4.0-FF2D20?style=flat-square&logo=laravel&logoColor=white" alt="Laravel for Go" />
  <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="PostgreSQL 16" />
  <img src="https://img.shields.io/badge/Vue-3_+_TypeScript-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
</p>

---

**Ladoo**（取自 **La**ravel + O**doo**，也恰好是金黄圆润的印度经典甜点糖球 *Ladoo*）是基于官方 **[Laravel for Go](https://github.com/laravel/go)**（`go.laravel.com`）、**PostgreSQL** 与 **Vue 3 / TypeScript** 构建的 Odoo 风格模块化企业应用内核。

## 核心特性

- **模块化插件与 DAG 依赖引擎 (`backend/odoo/module`)**：每个模块实现统一 `Addon` 契约（Models、Views、Menus、Actions、ACL、Record Rules、SeedData），内置 Kahn 拓扑排序与环检测，支持在线安装 / 升级 / 卸载与菜单热更新。
- **动态模型与视图引擎 (`backend/odoo/registry` & `engine`)**：直接运行在 Laravel for Go 原生 `database/sql`（`db.From(ctx)`）之上，自动将元数据渲染为 **Kanban 看板（支持拖拽流转）/ List 列表 / Form 表单（Statusbar + 工作流动作 + Chatter 沟通时间线）**，并支持运行时创建 `x_*` 动态表（Studio）。
- **双层 RBAC 与多公司隔离 (`backend/odoo/security` & `domain`)**：实现 `ir.model.access`（模型 CRUD 矩阵）与 `ir.rule`（行级安全 + 多公司自动隔离），内置波兰表示法 Domain 解析器（编译为白名单校验的参数化 PostgreSQL `$1/$2` SQL）。
- **原生持久化审批工作流 (`backend/workflows`)**：基于 `go.laravel.com/workflow` 实现跨天/重启不丢状态的 Durable Workflow（`StartOnce` + `WaitWithin(72h)` + 类型安全 `workflow.Token` 恢复）。

---

## 目录结构

```
ladoo/
├── backend/                          # 官方 Laravel for Go (go.laravel.com v0.4.0)
│   ├── bootstrap/app.go              # 显式装配路由、CORS、PG 驱动、迁移、命令、Workflows、Services
│   ├── services/services.go          # Services{Odoo *kernel.Kernel} 显式注入
│   ├── odoo/                         # ★ Odoo 核心内核 (domain / registry / security / module / engine / kernel)
│   ├── addons/                       # ★ 官方标准模块 (base 核心 / crm 线索商机团队阶段 / sale 产品报价订单明细)
│   ├── extra_addons/                 # ★ 第三方 / 社区扩展目录 (支持 LADOO_ADDONS_PATHS 零编译扫描 manifest.json，内置 cms_blog & partner_rating)
│   ├── workflows/                    # ★ Laravel Go Durable Workflows (72h 商机与销售订单持久审批流)
│   ├── handlers/                     # 资源处理器 (auth / datasets / chatter / modules / metadata / approvals)
│   ├── commands/                     # CLI 命令 (odoo:init / odoo:modules)
│   ├── database/migrations/          # 前向迁移 (workflow.CreateTables + 13 张 PostgreSQL ir_*/res_* 表)
│   └── routes/api.go                 # /api/v1/* REST & Odoo Dataset 接口
├── frontend/                         # Vue 3 + Vite + TypeScript + Pinia + Tailwind CSS v4 仿 Odoo Web Client
│   ├── public/ladoo-icon.svg         # Ladoo 糖球矢量图标
│   └── src/                          # api / stores / router / components (shell, control-panel, views) / views
├── deploy/nginx.conf                 # Nginx 生产反代配置
├── docs/ladoo-icon.svg               # 项目 Logo
├── docker-compose.yml                # 本地开发编排
└── docker-compose.prod.yml           # 生产容器编排 (PostgreSQL 16 + Backend + Queue Worker + Nginx)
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

# 前端（自带离线演示内核，无后端也能直接预览）
cd frontend
npm install
npm run dev
```

---

## License

MIT
