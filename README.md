# GoHomeBank

基于 Wails v2 的桌面个人财务管理软件，类似 HomeBank。支持 macOS、Windows 和 Linux 平台。

## 功能特性

- 账户管理：支持多种账户类型（现金、银行、信用卡等）
- 交易记录：收入/支出记录，支持转账和分期付款
- 分类管理：自定义交易分类和子分类
- 标签系统：为交易添加标签进行灵活分组
- 定期交易：设置定期发生的收入和支出
- 自动分类：基于规则自动分配交易分类
- 报表分析：收支报表、资产负债表、趋势分析等
- 数据导入：支持 CSV、QIF、OFX 格式导入
- 数据导出：支持 CSV、QIF、OFX、文本格式导出
- 多语言支持：界面语言可配置
- 数据存储：使用自定义 `.xhb` XML 格式（兼容 HomeBank）

## 技术栈

**前端**
- React 18 + TypeScript + Tailwind CSS

**后端**
- Wails 2 + Golang

**数据存储**
- 当前：`.xhb` XML 格式（兼容 HomeBank）
- 规划：SQLite（个人记账+报表+定时等数据）+ JSON（配置参数：如默认存数据路径、默认界面语言等）

## 安装与运行

### 前置要求

- Go 1.22+
- Node.js 18+
- npm
- Wails CLI（`go install github.com/wailsapp/wails/v2/cmd/wails@latest`）

### 开发模式

```bash
# 克隆仓库
git clone https://github.com/robinxaix/gohomebank.git
cd gohomebank

# 安装前端依赖
cd frontend && npm install && cd ..

# 启动开发服务器（带热重载）
wails dev
```

### 构建生产版本

```bash
wails build
```

构建产物将输出到 `build/bin/` 目录。

## 项目结构

```
wails_main.go              # 桌面应用入口
cmd/gohomebank/            # 命令行工具
internal/
  app/                     # 服务层（Wails 绑定）
  model/                   # 核心领域模型
  xhb/                     # .xhb 文件读写
  report/                  # 报表计算
  importer/                # 数据导入（CSV/QIF/OFX）
  exporter/                # 数据导出
  assign/                  # 自动分类规则
  schedule/                # 定期交易
  upgrade/                 # 数据格式升级
  money/                   # 金额类型
frontend/
  src/
    components/            # React 组件
    lib/book.tsx           # BookProvider 上下文
    generated/wailsjs/     # Wails 自动生成的绑定（请勿手动编辑）
```

## 命令行工具

GoHomeBank 提供独立的命令行工具，用于批量处理 `.xhb` 文件：

```bash
# 查看帮助
go run cmd/gohomebank/main.go --help

# 导入数据
go run cmd/gohomebank/main.go import -i data.csv -o data.xhb

# 导出数据
go run cmd/gohomebank/main.go export -i data.xhb -o output.csv

# 生成报表
go run cmd/gohomebank/main.go report -i data.xhb
```

## 开发指南

### 运行测试

```bash
# 运行所有 Go 测试
go test ./internal/...

# 运行单个包的测试
go test ./internal/report/...

# 运行前端检查
cd frontend && npm run lint
cd frontend && npm run build
```

### 代码规范

- Go 代码遵循标准 Go 规范
- TypeScript 使用严格模式（`noUnusedLocals`、`noUnusedParameters`）
- 前端 lint 强制零警告（`--max-warnings 0`）
- 使用 Prettier 格式化代码

### 重要注意事项

- `frontend/src/generated/wailsjs/` 由 Wails 自动生成，**请勿手动编辑**
- 修改 Go 服务方法后，需运行 `wails dev` 重新生成绑定
- `docs/ui-architecture.md` 是早期设计文档，实际实现有差异

## 数据存储

**当前实现**：使用自定义 `.xhb` XML 格式存储数据，兼容 HomeBank 应用。数据格式版本迁移逻辑在 `internal/upgrade/` 目录中。

**未来规划**：将以 SQLite 作为默认数据存储方式，用于个人记账、报表、定时交易等核心数据；JSON 用于配置参数（如默认数据路径、界面语言等）。同时保留 `.xhb` 格式的支持以兼容 HomeBank。

## 许可证

本项目采用 Apache License 2.0 许可证。详见 [LICENSE](LICENSE) 文件。

## 贡献

欢迎提交 Issue 和 Pull Request。请确保：

1. 代码通过所有测试
2. 前端代码通过 lint 检查
3. 遵循项目代码规范
4. 更新相关文档（如需要）

## 相关链接

- [Wails 官方文档](https://wails.io/docs)
- [HomeBank 官方网站](https://www.homebank-ap.org/)
