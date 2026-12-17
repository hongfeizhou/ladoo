# Ladoo Third-Party / Community Addons (`extra_addons/`)

Ladoo 支持 **配置驱动的双模式第三方模块加载**，与官方模块目录 [`backend/addons/`](../addons/) 完全隔离。

## 配置项（`.env` / 环境变量）

```env
# 1. 声明式零编译插件扫描路径（类似 Odoo 的 addons_path，支持逗号分隔多个目录）
LADOO_ADDONS_PATHS=./extra_addons,/opt/my_custom_addons

# 2. 编译期 Go 第三方插件白名单（* 全部启用 | none 全部禁用 | 逗号分隔模块名）
LADOO_EXTRA_ADDONS=*
```

---

## 模式一：零 Go 代码声明式插件（推荐，80% 业务场景）

无需重新编译 Go 二进制！只需在 `LADOO_ADDONS_PATHS` 任一目录下放置 `<addon_name>/manifest.json`（参考自带示例 [`cms_blog/manifest.json`](./cms_blog/manifest.json)）：
- 声明 `manifest`（`name`、`source: "community"`、`tags`、`depends`）
- 声明 `models`、`views`（kanban / list / form）、`actions`、`menus`、`access_rules`、`record_rules` 与可选 `seed_records`
- 在前端 **应用中心 (Apps)** 点击 **「刷新模块列表」**（调用 `POST /api/v1/modules/reload`）即可扫描识别，点击「立即安装」会自动在 PostgreSQL 建表或 `_inherit` 加列！

## 模式二：带自定义 Go 逻辑的编译期插件

当插件需要自定义 Go Hooks、外部 SDK 或 `go.laravel.com/workflow` 持久工作流时：
1. 在 `backend/extra_addons/<your_addon>/` 实现 `odoo.Addon`（或 `go get github.com/org/ladoo-plugin`）。
2. 在 [`boot.go`](./boot.go) 注册，再通过 `LADOO_EXTRA_ADDONS` 按环境/租户按需启停。
参考自带示例：[`partner_rating/addon.go`](./partner_rating/addon.go)。
