package app

// 全部前端可见的 DTO。刻意与 sessions.Session 分开：Session 内嵌
// Tokens、ModelEffort 切片与 time.Time，对 bindings 生成器是坑；这里
// 全部显式扁平字段，Last 一类时间用 RFC3339 字符串，前端本地化渲染。

// SessionView 是列表与会话卡片的一行。Resume 非空 = 可原生命令恢复；
// 空 = 仅可查看历史。Source 区分本机/WSL/网关来源。
type SessionView struct {
	Role          string  `json:"role"`       // confirmed main | subagent | unknown
	ParentKey     string  `json:"parent_key"` // original parent, when known
	GroupKey      string  `json:"group_key"`  // present main in the current list
	Account       string  `json:"account"`    // imported cloud-chat account label
	Key           string  `json:"key"`        // agent:id
	Agent         string  `json:"agent"`
	ID            string  `json:"id"`
	Cwd           string  `json:"cwd"`
	Project       string  `json:"project"` // 归一化后的项目展示名
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	Last          string  `json:"last"`        // RFC3339
	Created       string  `json:"created"`     // RFC3339;零值空串
	SourcePath    string  `json:"source_path"` // 会话源文件路径(详情「源路径」,只读展示)
	Messages      int     `json:"messages"`
	Resume        string  `json:"resume"`
	Transcript    bool    `json:"transcript"`
	Tokens        int     `json:"tokens"`
	Cost          float64 `json:"cost"`
	Source        string  `json:"source"` // local | wsl | gateway | import | cache | retained
	ReadOnly      bool    `json:"read_only"`
	// UpstreamDeleted：原 Agent 已删除该会话，但本机文件仍在，照常可读。
	UpstreamDeleted bool     `json:"upstream_deleted"`
	Favorite        bool     `json:"favorite"`
	Archived        bool     `json:"archived"`
	Tags            []string `json:"tags"`
	HasNote         bool     `json:"has_note"`
	Note            string   `json:"note"`
}

type ClaudeImportReport struct {
	Conversations   int    `json:"conversations"`
	Account         string `json:"account"`
	AlreadyImported bool   `json:"already_imported"`
	SkippedBlocks   int    `json:"skipped_blocks"`
}

// ChatGPTProject 是 ChatGPT 导出里发现的一个项目（Projects）。导出不含项目名，
// 只有 g-p- 开头的 id，所以由用户起名；Samples 是该项目最近几个会话的标题，
// 帮用户认出它是哪一个。
type ChatGPTProject struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Default   string   `json:"default"`
	Suggested string   `json:"suggested"` // 本机 ChatGPT 桌面应用里该项目的名字，没有则为空
	Files     []string `json:"files"`     // 项目里上传的文件名（取自导出的 library_files.json），帮助认出项目
	// 推荐名：由会话标题与上传的文件名推测，依据见 RecommendedBasis（titles / file / latest）；只是建议，需用户确认
	Recommended      string   `json:"recommended"`
	RecommendedBasis string   `json:"recommended_basis"`
	Conversations    int      `json:"conversations"`
	Samples          []string `json:"samples"`
}

// ChatGPTDeleted 是这份导出里、你之前从 AgentDeck 删除过的会话。
type ChatGPTDeleted struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Updated string `json:"updated"`
}

// ChatGPTAccountMatch 是已导入的、与这份导出共有会话的账号。同一个 ChatGPT 账号用两个
// 账号名导入会把每个会话存两份（收藏与标签也不互通），所以导入页要提示。
type ChatGPTAccountMatch struct {
	Name    string `json:"name"`
	Overlap int    `json:"overlap"` // 这份导出里已在该账号下导入过的会话数
	Missing int    `json:"missing"` // 该账号下已导入、但这份导出里已没有的会话数（可能已在 ChatGPT 里删除）
}

type ChatGPTPreview struct {
	// Deleted 是这份导出里你删除过的会话：导入时默认不再写入，可以勾选其中误删的恢复
	Deleted       []ChatGPTDeleted      `json:"deleted"`
	Accounts      []ChatGPTAccountMatch `json:"accounts"`
	Conversations int                   `json:"conversations"`
	Projects      []ChatGPTProject      `json:"projects"`
	Images        int                   `json:"images"`      // 会话里用到、导出里带了的图片数
	ImageBytes    int64                 `json:"image_bytes"` // 全部拷进来要占多少字节
}

type ChatGPTImportReport struct {
	Conversations   int    `json:"conversations"`
	Projects        int    `json:"projects"`
	Account         string `json:"account"`
	AlreadyImported bool   `json:"already_imported"`
	SkippedBlocks   int    `json:"skipped_blocks"`
	Images          int    `json:"images"`
	// Reclaimed 是这次导入后被清理掉的旧批次数（其中每个会话都有更新或更全的副本），
	// ReclaimedBytes 是释放的字节数。
	Reclaimed      int   `json:"reclaimed"`
	ReclaimedBytes int64 `json:"reclaimed_bytes"`
	// SkippedDeleted 是因为你删除过而没有写入的会话数；Restored 是按你的选择恢复的会话数
	SkippedDeleted int `json:"skipped_deleted"`
	Restored       int `json:"restored"`
}

// TranscriptView 是会话详情：全文按序。Cut 说明会话层按上限截断了。
type TranscriptView struct {
	Start          int              `json:"start"`
	Total          int              `json:"total"`
	HasBefore      bool             `json:"has_before"`
	HasAfter       bool             `json:"has_after"`
	Retained       bool             `json:"retained"`
	StorageWarning string           `json:"storage_warning"`
	Key            string           `json:"key"`
	Parts          []TranscriptPart `json:"parts"`
	Cut            bool             `json:"cut"`
	// Prompts 是整个会话里用户的每一次提问（不只当前窗口），供阅读区的提问导航条
	// 定位与跳转；同一次读取里算出，不额外读文件。
	Prompts []PromptMark `json:"prompts"`
}

// PromptMark 是一次提问：Index 是它在全文中的段序号，Text 是首行摘要。
type PromptMark struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

// TranscriptPart 是一句：Role user/assistant/tool，Kind text/thinking/
// tool_use/tool_result/context/image。
type TranscriptPart struct {
	OmittedBefore int    `json:"omitted_before"`
	Role          string `json:"role"`
	Kind          string `json:"kind"`
	Name          string `json:"name,omitempty"`
	Text          string `json:"text"`
	Cut           int    `json:"cut,omitempty"`
	Model         string `json:"model,omitempty"`
}

// SearchReply 是一次全文检索：Mode 说明命中来自全文索引（index）还是
// 逐会话降级扫描（scan，索引构建中）。Total 是真实命中数，Hits 是按
// limit 截断后的展示列表。
type SearchReply struct {
	Mode  string          `json:"mode"`
	Total int             `json:"total"`
	Hits  []SearchHitView `json:"hits"`
}

// SearchHitView 是一条命中：Snippet 从原文切取（Excerpt），Match 是
// 高亮词（Anchor，与 Snippet 的锚同一规则）。
type SearchHitView struct {
	Start        int    `json:"start"` // 原文 rune 偏移
	End          int    `json:"end"`
	SnippetStart int    `json:"snippet_start"` // 摘要 UTF-16 偏移
	SnippetEnd   int    `json:"snippet_end"`
	Key          string `json:"key"`  // 会话 key（agent:id），跳转用
	Part         string `json:"part"` // 完整 doc key（agent:id#n）
	Agent        string `json:"agent"`
	Title        string `json:"title"`
	Last         string `json:"last"` // RFC3339
	Match        string `json:"match"`
	Snippet      string `json:"snippet"`
}

// ProjectView 是聚合出的项目一行。
type ProjectView struct {
	Agent     string `json:"agent"` // 保存的默认 CLI；空表示按本机会话回退
	Path      string `json:"path"`  // 归一化代表路径
	Name      string `json:"name"`
	Drive     string `json:"drive"`
	Count     int    `json:"count"`
	Favorites int    `json:"favorites"`
	Archived  int    `json:"archived"` // 已归档的会话；不计入 Count，供悬停提示说明
	Last      string `json:"last"`     // RFC3339
	Declared  bool   `json:"declared"`
}

// IndexStatus 是全文索引的状态条数据。State: idle | building | ready |
// failed。Sessions 是已索引会话数，Docs 是收录的正文块数。
// Total 是这批会话里待索引的总数（building 时给进度一个分母），
// 未开始或无法统计时为 0，此时前端只显示已索引数。
type IndexStatus struct {
	State    string `json:"state"`
	Sessions int    `json:"sessions"`
	Docs     int    `json:"docs"`
	Total    int    `json:"total"`
	Error    string `json:"error,omitempty"`
}

// AgentView 是侧栏的 agent 清单一行。
type AgentView struct {
	Agent string `json:"agent"`
	Count int    `json:"count"`
}

// ScanProgress 是会话文件扫描（sessions 层）的进度，首次列表装配期间
// 前端轮询它画进度条。
type ScanProgress struct {
	Indexing bool  `json:"indexing"`
	Files    int64 `json:"files"`
	Done     int64 `json:"done"`
}

// TerminalShellOption 是「终端 PowerShell」设置页的一个预置选项。
type TerminalShellOption struct {
	Value   string `json:"value"`   // powershell | auto | pwsh
	Exe     string `json:"exe"`     // 解析出的可执行文件；空 = 未找到
	Version string `json:"version"` // 自报版本；空 = 未探测到
	Error   string `json:"error"`   // 不可用原因；空 = 可用
}

// BrowserOption 是一个可选的浏览器。
type BrowserOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Default 为系统默认浏览器；Running 为有窗口在运行；ChatGPT 为某个窗口的标题里
	// 有 ChatGPT（提示它可能登录了 ChatGPT；只能看到每个窗口当前的标签页，所以
	// 为假不说明什么）。
	Default bool `json:"default"`
	Running bool `json:"running"`
	ChatGPT bool `json:"chatgpt"`
}

// BrowserSettingsView 是「打开网页链接的浏览器」设置的当前状态。
type BrowserSettingsView struct {
	Setting string          `json:"setting"` // 已保存的浏览器 ID；空为系统默认
	Options []BrowserOption `json:"options"` // 本机检测到的浏览器
	// Name 是链接实际会用的浏览器的名字：已保存且仍然存在的那个，否则是系统默认浏览器。
	Name string `json:"name"`
	// Error 非空：已保存的浏览器在本机找不到了，链接改用系统默认浏览器。
	Error string `json:"error"`
}

// TerminalShellView 是终端 shell 设置的当前状态：当前取值、它解析出的
// 可执行文件与版本，以及三个预置选项的可用性。
type TerminalShellView struct {
	Setting string                `json:"setting"` // 当前取值；自定义时为绝对路径
	Exe     string                `json:"exe"`
	Version string                `json:"version"`
	Error   string                `json:"error"`
	Options []TerminalShellOption `json:"options"`
	// ResumeMaximized 是「继续会话时最大化打开终端」的当前取值，默认关闭。
	ResumeMaximized bool `json:"resume_maximized"`
	// ResumeOpenMode 是继续会话时终端的打开方式：window（默认）或 tab。
	ResumeOpenMode string `json:"resume_open_mode"`
	// TabSupported 表示当前环境能否真的开标签：需要 Windows Terminal。
	// 为假时界面把「新标签」选项置灰并说明原因，而不是让用户选了却不生效。
	TabSupported bool `json:"tab_supported"`
	// ResumeSkipPermissions 是「继续会话时跳过权限提示」的当前取值，默认关闭。
	ResumeSkipPermissions bool `json:"resume_skip_permissions"`
}

// StorageItem 是数据存储位置的一项占用。
type StorageItem struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Bytes   int64  `json:"bytes"`
	Files   int    `json:"files"`
	Present bool   `json:"present"`
	// Rebuild 为真表示可重建、迁移时不复制（全文索引）。
	Rebuild bool `json:"rebuild"`
	// Note 说明该项的用途或处理方式。
	Note string `json:"note"`
}

// StorageView 是「数据与诊断 → 数据存储位置」的完整状态。
type StorageView struct {
	// Root 是配置的数据根；空表示使用默认位置。
	Root         string `json:"root"`
	UsingDefault bool   `json:"using_default"`
	ConfigDir    string `json:"config_dir"`
	LocalDir     string `json:"local_dir"`
	// Leaf 是数据根的固定相对路径：迁移时取所选目录下的这个子目录。
	Leaf string `json:"leaf"`
	// DefaultConfigDir 与 DefaultLocalDir 是默认位置，仅在已迁移时有别于当前值。
	DefaultConfigDir string `json:"default_config_dir"`
	DefaultLocalDir  string `json:"default_local_dir"`
	// DefaultHasData 说默认位置当前是否已有 AgentDeck 数据（改回默认位置
	// 前要据此提示，不能静默造一个空库）。
	DefaultHasData bool          `json:"default_has_data"`
	Items          []StorageItem `json:"items"`
	TotalBytes     int64         `json:"total_bytes"`
	// FreeBytes 是当前数据根所在盘的剩余空间；无法获取时为 0。
	FreeBytes int64 `json:"free_bytes"`
	// PrevDirs 是上一次迁移前的数据目录；非空表示可以清理旧位置。
	PrevDirs []string `json:"prev_dirs"`
	// PrevInUse 为真表示旧位置仍是本次运行正在使用的目录（迁移后尚未重启），
	// 此时不能清理。
	PrevInUse bool          `json:"prev_in_use"`
	PrevItems []StorageItem `json:"prev_items"`
	PrevBytes int64         `json:"prev_bytes"`
	// Note 是启动时的降级说明（配置损坏或配置根不可用）。
	Note string `json:"note"`
	// Busy 表示正在迁移。
	Busy bool `json:"busy"`
	// Restartable 表示可以「立即重启」（装配处注入了重启回调）。
	Restartable bool `json:"restartable"`
}

// StorageProgress 是迁移进度，经 storage:progress 推送。
//
// Stage: copy | verify | switch | done | failed。
//
// 三个库用 VACUUM INTO 生成一致副本，那是一条 SQL 语句，2 GB 级的会话库要跑
// 几分钟，期间没有任何回调可挂；整库 integrity_check 同理。所以 Done 不是
// 「复制完一个文件才加一次」，而是按目标文件现有大小估算出来的真实字节数，
// 由推送方每秒刷新一次；Elapsed 是已用秒数，让界面在长步骤里能说明「还在
// 推进」，而不是停在一个不动的百分比上。
type StorageProgress struct {
	Stage     string `json:"stage"`
	Done      int64  `json:"done"`
	Total     int64  `json:"total"`
	Files     int    `json:"files"`
	DoneFiles int    `json:"done_files"`
	Message   string `json:"message"`
	Elapsed   int64  `json:"elapsed"`
}

// MigrateReport 是一次数据位置迁移的结果。
type MigrateReport struct {
	Dest    string   `json:"dest"`
	Files   int      `json:"files"`
	Bytes   int64    `json:"bytes"`
	Skipped []string `json:"skipped"`
	Message string   `json:"message"`
}

// DestinationView 是补全后的迁移目标与它当前的状态：界面在用户确认之前就能
// 显示数据究竟会落在哪个目录、那里是不是已经有目录，而不是点下「开始迁移」
// 之后才被拒绝。
type DestinationView struct {
	// Picked 是用户选定的目录。
	Picked string `json:"picked"`
	// Dest 是补全后的数据根：固定取所选目录下的 AgentDeck\Data；所选目录
	// 本身就叫 AgentDeck 时只追加 Data。
	Dest string `json:"dest"`
	// Leaf 是固定的相对路径，Rule 是补全规则的一句话说明（含不重复追加的
	// 例外）。两者都由 Go 侧给出，界面不自己拼。
	Leaf string `json:"leaf"`
	Rule string `json:"rule"`
	// Exists 表示 Dest 目录已存在。
	Exists bool `json:"exists"`
	// Empty 表示 Dest 不存在或存在但为空（没有会被覆盖的内容）。
	Empty bool `json:"empty"`
	// Files 与 Bytes 是 Dest 已存在时里面的文件数与占用字节数。
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
	// Ready 表示可以直接迁移：校验通过，且目录不存在或为空。
	Ready bool `json:"ready"`
	// Reason 说明不可用的原因（Ready 为假时非空）。
	Reason string `json:"reason"`
}

// CleanupPlan 是「清理旧位置数据」的预览：将被逐个删除的文件清单。
// Token 绑定清单内容，执行前重新校验，清单变了就整批拒绝。
type CleanupPlan struct {
	Token string   `json:"token"`
	Dirs  []string `json:"dirs"`
	Files int      `json:"files"`
	Bytes int64    `json:"bytes"`
	// Other 是旧位置里不属于 AgentDeck 的条目，不会被删除，也不会阻止清理。
	Other []string `json:"other"`
}

// CleanupReport 是清理结果。
type CleanupReport struct {
	Files   int    `json:"files"`
	Bytes   int64  `json:"bytes"`
	Dirs    int    `json:"dirs"`
	Message string `json:"message"`
}

// UpdateView 是在线更新的当前状态，供「设置 → 更新」展示。
//
// 只描述状态，不含可执行动作：下载完成后由用户自己关闭程序、替换 exe。
type UpdateView struct {
	// Current 是当前版本；开发构建（读不到 VERSIONINFO）为 "dev"。
	Current string `json:"current"`
	// Dev 表示当前是开发构建，没有可比较的版本号。
	Dev bool `json:"dev"`
	// Checked 表示已有检查结论（可能是本次运行查到的，也可能是启动时
	// 沿用的缓存）。
	Checked bool `json:"checked"`
	// Latest 是远端最新正式版。
	Latest string `json:"latest"`
	// Available 表示 Latest 比 Current 新，并且有可下载、可校验的安装文件。
	Available bool `json:"available"`
	// AssetMissing 表示 Latest 比 Current 新，但发布里暂时没有可下载并校验的安装文件
	// （没传完或缺摘要）；界面据此提示到发布页查看，而不是显示「已是最新版本」。
	AssetMissing bool `json:"asset_missing"`
	// Notes 是发布说明正文（Markdown）。
	Notes string `json:"notes"`
	// PageURL 是该版本的 Release 页面。
	PageURL string `json:"page_url"`
	// CheckedAt / PublishedAt 是 RFC3339 时间；未知为空串。
	CheckedAt   string `json:"checked_at"`
	PublishedAt string `json:"published_at"`
	// Checking / Downloading 表示对应操作正在进行。
	Checking    bool `json:"checking"`
	Downloading bool `json:"downloading"`
	// Progress 是下载进度，0..1；未知时为 0。
	Progress float64 `json:"progress"`
	// DownloadedDir 是上一次下载解压到的目录；未下载过为空。
	DownloadedDir string `json:"downloaded_dir"`
	// ReadyToRestart 表示更新包已校验并登记，退出或重启后生效。
	ReadyToRestart bool `json:"ready_to_restart"`
	// TargetPath 是新版本落地后的程序路径；未登记时为空。
	TargetPath string `json:"target_path"`
	// CanInstall 表示当前运行方式支持应用内更新（就地落地并重启）。
	CanInstall bool `json:"can_install"`
	// Downloadable 表示现在可以点「下载」。
	Downloadable bool `json:"downloadable"`
	// AutoCheck 是「启动后自动检查」开关的当前取值。
	AutoCheck bool `json:"auto_check"`
	// Error 是上一次操作的错误说明；空表示没有错误。
	Error string `json:"error"`
	// ReleasePageURL 是全部发布的页面，供「打不开接口时手动查看」。
	ReleasePageURL string `json:"release_page_url"`
}
