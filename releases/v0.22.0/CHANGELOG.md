# AgentDeck v0.22.0

发布日期：2026-12-22

## Added

- 新增 **Antigravity CLI（`agy`）** 会话读取、正文查看、全文检索、继续会话与新建会话支持。
  - 会话发现：扫描 `~/.gemini/antigravity-cli/brain/<id>/.system_generated/logs/transcript_full.jsonl`（兼容符号链接与联接目录）。
  - 元数据读取：全程只读访问 `conversation_summaries.db` 获取标题与工作区 URI；缺失时依次回退到 `annotations/<id>.pbtxt`、`history.jsonl` 以及剥离 `<USER_REQUEST>`/`<ADDITIONAL_METADATA>`/`<USER_SETTINGS_CHANGE>` 标签后的首条提问。
  - 正文与检索：支持用户提问、思考过程、助手回复、工具调用、工具结果与检查点；按 `step_index` 去重，跳过噪声系统消息与重试错误消息；接入 FTS5 全文检索。
  - 模型与统计：有 `model` 字段时记录真实模型名，旧版无该字段时回退为 `agy`；原有 `calls_agy.go` 与 `cacheVersion` 保持不变。
  - 继续与新建：接入 `agy --resume <id>` 恢复命令与项目「新建会话」选项；前端登记 `Antigravity CLI` 并复用已有 Lobe Icons `gemini-color.svg`。

## Fixed

- 修复已折叠过程记录在刷新或切回会话时被误展开的问题：滚动锚点（`onScroll`）现跳过已折叠 `<details>` 内部及折叠的过程记录子项，并在刷新和卸载保存阅读位置时清除指向已折叠段落的锚点；搜索命中跳转与手动展开阅读时的恢复行为保持不变。

## Changed

- 升级前端开发/构建依赖：`vite` 6.4.5 → 6.4.6、`semver` 6.3.1 → 6.3.2，消除 `npm audit` 报告的两项安全告警。

## 升级与回退

- 无数据库结构或配置格式变更，`cacheVersion` 保持为 `23`，对 `~/.gemini/antigravity-cli/` 全程只读。
- 升级：在应用内“检查更新”，或退出运行中的旧版本后手动替换为新 EXE。
- 回退：换回上一版 EXE 即可，无需数据回滚。

## Known Issues

- 仅支持 Antigravity CLI（`~/.gemini/antigravity-cli/`）；传统 Gemini CLI（`~/.gemini/tmp/*/chats/`）会话读取尚未纳入。
- 重建的 Claude Code 会话开头和交接文档仍写着“原会话文件已被 Claude Code 清理”；原文件因其他原因丢失时，该说法不准确。
- “标签”一词同时指会话标签和终端标签页，存在歧义，未改。
- 仅支持 Windows；未在 macOS / Linux 上构建运行。

## Verification

- `gofmt -l cmd internal`：无输出；`go vet ./...`：通过。
- `go test ./... -count=1`：31 个包全部通过（含新增 `TestAgySessions` 以及原有的 `TestAgyCalls`、`TestAgyConversationBehindALink`、`TestDirs`）。
- 前端：`npm test` 111 项全部通过（含新增的折叠过程记录阅读锚点测试）；`tsc --noEmit` 与 `npm run build`、`sync-assets.ps1` 通过。
- 安全扫描：`govulncheck@v1.1.4 ./...` 0 项漏洞；`npm audit` 与 `npm audit --omit=dev` 均为 0 项。
- 干净检出构建：Windows x64 生产构建（`-trimpath -tags production -ldflags "-H windowsgui -s -w"`，工具链 `go1.27.5`），`vcs.revision=48b42bfeef32ff4f2e6303c44086c2be44fb1e2d`，`vcs.modified=false`。
- 最终 EXE 核对：固定与字符串版本资源均为 `0.22.0`（文件版本 `0.22.0.0`），清单 `assemblyIdentity` 为 `0.22.0.0`，前端包内嵌 `product_version:"0.22.0"`，包含 `Antigravity CLI` 与折叠锚点修复标识。
- 本机命令行实测（非最终 EXE）：`agentdeck -agent agy -all` 正确读出本机全部 `agy` 会话，`-search` 正常建立正文索引并命中。

## 未执行

- 未启动最终发布的 EXE 本身做界面走查（前序 RC 版已在桌面验证 `agy` 列表与会话显示，修复已通过单元测试与内嵌产物核对）。
- 未在真实终端中点击「继续会话」端到端验证 `agy --resume <id>`。
- 未从 `v0.21.0` 走完整应用内更新流程。
- 未在 macOS / Linux 上构建运行。

## Git

- 构建与 `source/` 来源提交：`48b42bfeef32ff4f2e6303c44086c2be44fb1e2d`。
- Tag：`v0.22.0`，指向单独的发布快照提交。
