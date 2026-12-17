# Ladoo Third-Party / Community Addons (`extra_addons/`)

本目录专门用于存放 **第三方插件、社区模块与企业二开定制模块**，与官方核心模块目录 [`backend/addons/`](../addons/) 完全隔离，确保后续升级 Ladoo 官方内核时**零代码冲突**。

## 两种接入方式

### 1. 本地二开插件
在 `backend/extra_addons/<your_addon>/` 下实现 `odoo.Addon` 接口，并在 [`boot.go`](./boot.go) 中注册：

```go
k.Modules.Register(myaddon.New())
```

### 2. 外部 Go Module 社区插件
将插件发布为独立 Git 仓库，然后在 `backend/` 目录中安装并注册：

```bash
go get github.com/your-org/ladoo-cms@latest
```

```go
// backend/extra_addons/boot.go
k.Modules.Register(ladoocms.New())
```

## 规范要求
- `Manifest().Source` 设置为 `"community"`（官方模块为 `"official"`）。
- `Manifest().Tags` 填写领域标签，例如 `[]string{"cms", "web", "community"}` 或 `[]string{"erp", "stock"}`，前端 Apps 应用中心会自动生成筛选标签。
- `Manifest().Depends` 明确声明依赖模块（如 `[]string{"base"}`），内核会按 Kahn 拓扑排序加载，并自动合并同名模型的 `_inherit` 字段与 `InheritID` 视图。
