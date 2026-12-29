# AgentDeck v0.23.0

发布日期：2026-12-30

## Added

- 「继续会话时跳过权限提示」（“设置”>“终端”）同步支持本机 **Antigravity CLI（`agy`）**：启用后，继续本机 `claude` 或 `agy` 会话时均添加 `--dangerously-skip-permissions` 参数，复制恢复命令与打开终端保持一致；不影响新建会话、其他智能体和 WSL 会话。设置搜索新增 `agy` 与 `Antigravity` 关键词。
- `agy` 正文解析新增图片与媒体附件（`media`）占位：保留 `USER_INPUT`（输出 `image` 段落）与 `GENERIC` 工具结果中的 `mime_type` 占位，纯图片消息或仅返回截图的工具结果不再丢失。
- `agy` 工具结果在 `exit_code` 非零且正文/错误尚未包含退出码说明时自动补标 `[exit code: N]`。

## Fixed

- 修复同一条 `USER_INPUT` 包含多个 `<USER_REQUEST>...</USER_REQUEST>` 块（例如排队发送的多段提问）时仅保留第一段的问题，现循环提取全部请求并按顺序拼接。

## Improved

- 优化 `parseAgy`：改用 `gjson` 提取步骤头部字段与精简摘要结构，对占主要体积的 `GENERIC`、`SYSTEM_MESSAGE`、`CHECKPOINT` 步骤不再反序列化正文，并按 `step_index` 去重，大幅降低大 `agy` 会话刷新时的 CPU 与内存开销。
- 优化 `agyTranscript`：改为两阶段字节偏移去重与复用缓冲区流式读取，先执行过滤再反序列化，并在达到预览上限时立即停止，消除大文件全量驻留内存。

## 升级与回退

- 无数据库结构或配置格式变更，`cacheVersion` 保持为 `23`，对 `~/.gemini/antigravity-cli/` 全程只读。
- 升级：在应用内“检查更新”，或退出运行中的旧版本后手动替换为新 EXE（从 `v0.21.0` 升级将一并获得 `v0.22.0` 与本版的全部改动）。
- 回退：换回上一版 EXE 即可，无需数据回滚。

## Known Issues

- 仅支持 Antigravity CLI（`~/.gemini/antigravity-cli/`）；传统 Gemini CLI（`~/.gemini/tmp/*/chats/`）会话读取尚未纳入。
- 重建的 Claude Code 会话开头和交接文档仍写着“原会话文件已被 Claude Code 清理”；原文件因其他原因丢失时，该说法不准确。
- “标签”一词同时指会话标签和终端标签页，存在歧义，未改。
- 仅支持 Windows；未在 macOS / Linux 上构建运行。

## Verification

- `gofmt -l cmd internal`：无输出；`go vet ./...`：通过。
- `go test ./... -count=1`：31 个包全部通过（含新增 `TestAgyMultiRequestMediaAndExitCode` 以及更新的 `TestResumeSkipPermissions`）。
- 前端：`npm test` 112 项全部通过（含新增的 `agy` / `Antigravity` 跳过权限搜索词测试）；`tsc --noEmit`、`npm run build`（`vite v6.4.6`）与 `sync-assets.ps1` 通过。
- 安全扫描：`govulncheck@v1.1.4 ./...` 0 项漏洞；`npm audit` 与 `npm audit --omit=dev` 均为 0 项。
- 干净检出构建：Windows x64 生产构建（`-trimpath -tags production -ldflags "-H windowsgui -s -w"`，工具链 `go1.27.5`），`vcs.revision=3760bd50136413b7133d4ba4543463ee7ad1ebc9`，`vcs.modified=false`。
- 最终 EXE 核对：固定与字符串版本资源均为 `0.23.0`（文件版本 `0.23.0.0`），清单 `assemblyIdentity` 为 `0.23.0.0`，前端包内嵌 `product_version:"0.23.0"`，包含更新后的 `agy` 跳过权限提示文案。
- 本机命令行实测（非最终 EXE）：`agentdeck -agent agy -all` 读出本机全部 `agy` 会话（含 48 MB 长会话），含编译启动总耗时约 3 秒。

## 未执行

- 未启动最终发布的 EXE 本身做界面走查。
- 未在真实终端中点击「继续会话」端到端验证 `agy --resume <id> --dangerously-skip-permissions`。
- 未从 `v0.21.0` / `v0.22.0` 走完整应用内更新流程。
- 未在 macOS / Linux 上构建运行。

## Git

- 构建与 `source/` 来源提交：`3760bd50136413b7133d4ba4543463ee7ad1ebc9`。
- Tag：`v0.23.0`，指向单独的发布快照提交。
