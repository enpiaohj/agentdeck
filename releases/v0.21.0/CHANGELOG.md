# AgentDeck v0.21.0

发布日期：2026-11-29

## Added

- 新增设置“继续会话时跳过权限提示”（“设置”>“终端”），默认关闭。启用后，继续本地 Claude 会话时在恢复命令中添加 `--dangerously-skip-permissions`：“继续会话”“在其他目录继续”、重建后立即继续和“复制恢复命令”使用同一条命令。设置搜索支持“权限”“bypass”“auto”等关键词。
  - 背景：Claude Code 继续会话时会恢复该会话结束时的权限模式（例如 `auto`），即使 `settings.json` 里设置了 `permissions.defaultMode`；启动参数可以覆盖恢复出来的模式（依据 Claude Code 官方文档的会话恢复说明）。
  - 启用后，Claude 在运行命令和修改文件前将不再提示你确认。
  - 此设置不影响新建会话、“新建会话并附带历史记录”、其他智能体和 WSL 会话。

## 升级与回退

- 应用配置新增字段 `resume_skip_permissions`，旧配置没有该字段时按关闭处理，无需迁移；数据库结构不变。
- 升级：在应用内“检查更新”，或用新 exe 手动替换。
- 回退：换回上一版 exe 即可。旧版本会原样保留它不认识的配置字段，并且不会添加该参数。

## Known Issues

- 重建的会话开头和交接文档仍写着“原会话文件已被 Claude Code 清理”；原文件因其他原因（例如重装系统）丢失时，这个说法不准确。
- “标签”一词同时指会话标签和终端标签页，存在歧义，未改。
- 重建的会话不是原文件：工具调用的 id 配对、思考内容、消息 id 无法还原；只支持 Claude Code。
- 仅支持 Windows；未在 macOS / Linux 上构建运行。

## Verification

- `gofmt -l cmd internal`：无输出；`go vet ./...`、`go build ./...`：通过。
- `go test ./... -count=1`：31 个包全部通过，含本版新增的 `TestResumeSkipPermissions`（默认关闭、复制与启动终端使用同一命令、其他智能体与 WSL 会话不加参数、新建会话不受影响、关闭后还原）。
- 前端：`tsc --noEmit` 通过；`npm test` 110 项通过；`npm run build` 与 `sync-assets.ps1`：通过。
- `govulncheck@v1.1.4`：No vulnerabilities found。
- `npm audit` 与 `npm audit --omit=dev`：0 项。v0.20.1 至 v0.20.5 记录的 `picomatch` 例外在本次检查中不再报告。
- 界面实测（单独构建的验证版本：独立单实例锁名称、开启 WebView2 调试端口、隔离用户目录；不是发布产物本身）：开关显示在“设置”>“终端”，默认关闭；单击后配置文件写入 `true`，再次单击写回 `false`；说明文字显示完整。
- Windows x64 生产构建使用 `-trimpath`，工具链 go1.27.4（本机重装系统后使用官方便携版，SHA-256 与官方一致）；在不含 `releases/` 的干净检出中构建，`vcs.revision` 等于下述构建提交，`vcs.modified=false`。
- 最终 EXE 的固定与字符串版本资源、应用清单、前端内嵌版本均为 0.21.0。

## 未执行

- 用真实 Claude CLI 验证：对一个停在 `auto` 模式的会话启用本设置后继续，确认进入 bypass 模式。目前依据是官方文档和命令内容的测试。
- 发布产物 exe 本身的启动验证：本机正在运行旧版本，两者共用单实例锁。
- 从 v0.20.5 走一遍完整的应用内更新流程。
- macOS / Linux 构建与运行；不同 DPI 的完整界面走查。

## Git

- 构建与 source/ 来源提交：15c448c50cd3ed2bae66551a17af2a800ab53d40。
- Tag：v0.21.0，指向单独的发布快照提交。
