# GoHomeBank - 智能助手指南

## 项目简介

基于 Wails v2 的桌面个人财务管理软件（类似 HomeBank）。

- **前端**：React 18 + TypeScript + Tailwind CSS
- **后端**：Wails 2 + Golang
- **数据存储**：当前使用 `.xhb` XML 格式（兼容 HomeBank）；规划以 SQLite + JSON 作为默认存储方式

## 两个入口点

- **桌面应用**：`wails_main.go` — 通过 `wails dev` 或 `wails build` 运行。将 `frontend/dist/` 作为静态资源嵌入。
- **命令行工具**：`cmd/gohomebank/main.go` — 独立 CLI，用于 `.xhb` 文件的导入/导出/报表操作。不依赖 Wails。

## 常用命令

```bash
# 开发模式（带热重载的完整应用）
wails dev

# 构建生产版本
wails build

# Go 测试（所有 internal 包）
go test ./internal/...

# 测试单个包
go test ./internal/report/...

# 仅前端
cd frontend && npm run build    # tsc + vite 构建
cd frontend && npm run lint     # eslint，强制零警告
cd frontend && npm run format   # prettier 格式化
```

## 目录结构

```
wails_main.go          ← 桌面应用入口，绑定所有服务
cmd/gohomebank/        ← CLI 工具入口（导入/导出/报表）
internal/
  app/                 ← 服务层（Wails 绑定的服务），DTO
  model/               ← 核心领域类型（Book、Account、Transaction 等）
  xhb/                 ← .xhb 文件读写器（XML 格式）
  report/              ← 报表计算逻辑
  importer/            ← CSV/QIF/OFX 导入解析器
  exporter/            ← CSV/QIF/OFX/文本导出
  assign/              ← 自动分类规则
  schedule/            ← 定期/循环交易
  upgrade/             ← .xhb 版本迁移（v02..v14_595）
  money/               ← 金额类型
frontend/
  src/components/      ← React 组件（每个功能一个目录）
  src/lib/book.tsx     ← BookProvider 上下文（主状态管理）
  src/generated/wailsjs/  ← Wails 自动生成 — 请勿手动编辑
```

## 关键：Wails 绑定

`frontend/src/generated/wailsjs/` 由 `wails dev` 或 `wails build` **自动生成**，为 `wails_main.go` 中通过 `Bind` 暴露的所有 Go 服务方法创建 TypeScript 绑定。

**请勿手动编辑这些文件。** 如果修改了 `internal/app/` 中的 Go 服务方法，需运行 `wails dev` 重新生成绑定。

前端通过这些生成的绑定调用 Go 方法（如 `BookService.LoadBook()`、`TransactionService.GetTransactions()`）。

## 数据格式

**当前实现**：`.xhb` 文件是自定义 XML 格式（兼容 HomeBank）。版本迁移逻辑在 `internal/upgrade/`。`xhb` 包负责读写和脏标记追踪。测试数据在 `testdata/` 和 `test_data/` 目录。

**未来规划**：将以 SQLite 作为默认数据存储（个人记账+报表+定时等数据），JSON 用于配置参数（如默认存数据路径、默认界面语言等）。保留 `.xhb` 格式支持以兼容 HomeBank。

## 前端技术栈

- React 18 + TypeScript（严格模式，`noUnusedLocals`、`noUnusedParameters`）
- Tailwind CSS v4（通过 `@tailwindcss/vite` 插件）
- Mantine v7（UI 组件库）
- React Router v6
- Vite 5，路径别名 `@/` → `src/`
- 图标库：`@tabler/icons-react`

## 注意事项

- `xhb` 包的测试 `TestLoadFileSummarizesBundledHomeBankExample` 需要 `data/datas/example.xhb` 文件，该文件不存在于仓库中 — 这是已知的失败测试。
- `docs/ui-architecture.md` 是早期设计文档，实际实现有差异（未使用 Zustand，改用 React Context 的 `BookProvider`）。
- 前端构建前需在 `frontend/` 目录执行 `npm install`。
- CLI 工具（`cmd/gohomebank`）直接导入多个 internal 包 — 这是一个大文件（约 6000 行），包含许多报表子命令。
