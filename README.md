# 织录 Notes

本地优先的桌面笔记应用，使用 Go、Wails、Gorm、SQLite、Vue 3、TypeScript、Tailwind 和 Pinia 构建。

## 当前能力

- Wails 桌面应用入口与窗口约束
- SQLite/Gorm 本地数据模型、迁移和默认数据初始化
- 笔记本、笔记、标签、归档、星标、计数和洞察持久化
- 本地搜索，支持 FTS5 检测与 fallback 检索
- 本地规则摘要、任务抽取和相关笔记评分
- Vue/Tailwind 四栏工作台界面
- Pinia 状态管理、自动保存状态和快捷键基础逻辑

## 开发命令

```powershell
# Go tests
$env:GOCACHE=(Resolve-Path .).Path + '\.cache\go-build'
$env:GOMODCACHE=(Resolve-Path .).Path + '\.cache\go-mod'
go test ./...

# Frontend
cd frontend
npm ci --cache ..\.cache\npm
npm test
npm run build

# Wails bindings
cd ..
wails generate module

# Desktop dev
wails dev

# Windows installer
.\scripts\build-installer.ps1
```

## Windows 安装包

安装包使用 Inno Setup 6 生成。第一次打包前先安装 Inno Setup，之后在项目根目录执行：

```powershell
.\scripts\build-installer.ps1
```

脚本会先执行 `wails build`，再生成 `build/installer/zhilu-notes-setup-0.1.0.exe`。安装包为当前用户安装，不需要管理员权限，包含开始菜单快捷方式、可选桌面快捷方式和卸载入口。

## 数据位置

运行时数据库位于当前用户配置目录下的 `zhilu-notes/notes.sqlite3`。数据库、构建产物、缓存和 `node_modules` 已在 `.gitignore` 中排除。

## Debug HTTP

Gin debug 服务默认禁用，普通 UI 不依赖本地 HTTP 服务。后续如需调试端点，可以通过 `DebugHTTPService` 增加显式配置开关。

## 已知事项

- 当前前端优先走 Wails service 绑定，保留了 fallback client 作为非桌面环境下的演示数据来源。
- `wails generate module` 目前可能提示 `time.Time` 类型映射警告，因为部分服务仍直接返回 domain 模型。命令通常能成功，后续可统一收敛到字符串时间 DTO。
- `npm audit` 可能报告依赖风险，其中部分修复需要破坏性升级，本轮未自动处理。

## 本地 MCP / Codex

应用可以作为本地 MCP 服务运行，供 Codex 等 AI 客户端连接。

已安装版本：

```powershell
codex mcp add zhilu-notes -- "C:\Program Files\Zhilu Notes\notes.exe" --mcp
```

开发版本：

```powershell
go build -o build\bin\notes.exe .
codex mcp add zhilu-notes -- ".\build\bin\notes.exe" --mcp
```

手动配置 Codex：

```toml
[mcp_servers.zhilu-notes]
command = "C:\\Program Files\\Zhilu Notes\\notes.exe"
args = ["--mcp"]
```

MCP 访问模式默认是 `read_only`。打开应用里的“AI 客户端接入”面板，可以在 `disabled`、`read_only`、`read_write` 之间切换。Codex 需要写入权限后，才能创建、更新、替换内容、打标签或归档笔记。永久删除、清空回收站和不受限制的批量改写不会通过 MCP 暴露。

发布包需要包含支持 `--mcp` 的主程序。单独的 `notes-mcp.exe` 包装器是可选项；当前实现使用 `notes.exe --mcp`。
