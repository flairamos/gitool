// Package dto 定义前后端共享的数据传输模型。
package dto

// ---------------------------------------------------------------- 通用

// DetectResult 文件夹检测结果（PRD 3.1）
type DetectResult struct {
	Path        string   `json:"path"`
	IsRepo      bool     `json:"isRepo"`
	RepoRoot    string   `json:"repoRoot"`    // 仓库根目录（可能位于所选路径的上级）
	InSubdir    bool     `json:"inSubdir"`    // 所选路径位于仓库子目录内
	IsBare      bool     `json:"isBare"`
	Branch      string   `json:"branch"`      // 当前分支（空表示尚无提交）
	Detached    bool     `json:"detached"`
	RemoteCount int      `json:"remoteCount"`
	Changed     int      `json:"changed"`     // 变更文件数
	Staged      int      `json:"staged"`
	Untracked   int      `json:"untracked"`
	Empty       bool     `json:"empty"`       // 目录是否为空（未初始化且无文件）
}

// RepoOverview 工作台一次性数据
type RepoOverview struct {
	Status     StatusSnapshot  `json:"status"`
	Branches   BranchList      `json:"branches"`
	Tags       []TagInfo       `json:"tags"`
	Stashes    []StashInfo     `json:"stashes"`
	Remotes    []RemoteInfo    `json:"remotes"`
	Auth       AuthStatus      `json:"auth"`
	GitVersion GitVersion      `json:"gitVersion"`
	NoCommits  bool            `json:"noCommits"`
	Shallow    bool            `json:"shallow"`
	Identity   IdentityInfo    `json:"identity"` // 当前生效身份（S5 快捷开关）
}

// IdentityInfo 当前仓库生效的提交身份
type IdentityInfo struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	NameLocal bool   `json:"nameLocal"` // 是否存在仓库级覆盖
	EmailLocal bool  `json:"emailLocal"`
}

// CommonConfigKey 常用配置键
type CommonConfigKey struct {
	Key  string `json:"key"`
	Desc string `json:"desc"`
}

// RepoInfo 打开仓库后的摘要
type RepoInfo struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Branch     string `json:"branch"`
	Detached   bool   `json:"detached"`
	RemoteURLs int    `json:"remoteUrls"`
	GitVersion string `json:"gitVersion"`
}

// FileChange 单个文件变更
type FileChange struct {
	Path     string `json:"path"`
	OrigPath string `json:"origPath,omitempty"` // 重命名前的路径
	Code     string `json:"code"`               // A M D R T U ?? UU 等
	Untracked bool  `json:"untracked"`
}

// StatusSnapshot 工作区状态快照（PRD 3.8 三区模型）
type StatusSnapshot struct {
	IsRepo    bool         `json:"isRepo"`
	Branch    string       `json:"branch"`
	Upstream  string       `json:"upstream"`
	Detached  bool         `json:"detached"`
	Ahead     int          `json:"ahead"`
	Behind    int          `json:"behind"`
	Staged    []FileChange `json:"staged"`
	Unstaged  []FileChange `json:"unstaged"`
	Untracked []FileChange `json:"untracked"`
	Conflicts []FileChange `json:"conflicts"`
	StashCount int         `json:"stashCount"`
	InMerge   bool         `json:"inMerge"`
	InRebase  bool         `json:"inRebase"`
	InCherry  bool         `json:"inCherry"`
	InBisect  bool         `json:"inBisect"`
	RebaseStep string      `json:"rebaseStep"` // 如 "2/5"
	NoCommits bool         `json:"noCommits"`  // 仓库尚无任何提交
}

// BranchInfo 本地分支
type BranchInfo struct {
	Name     string `json:"name"`
	Current  bool   `json:"current"`
	Upstream string `json:"upstream"` // 如 origin/main，空表示未跟踪
	Ahead    int    `json:"ahead"`
	Behind   int    `json:"behind"`
	Head     string `json:"head"`     // 短哈希
	Subject  string `json:"subject"`  // 最新提交主题
}

// RemoteBranchInfo 远程跟踪分支
type RemoteBranchInfo struct {
	Name    string `json:"name"`    // origin/main
	Remote  string `json:"remote"`  // origin
	Short   string `json:"short"`   // main
	Head    string `json:"head"`
	Subject string `json:"subject"`
}

// BranchList 分支列表
type BranchList struct {
	Current string             `json:"current"`
	Local   []BranchInfo       `json:"local"`
	Remote  []RemoteBranchInfo `json:"remote"`
}

// ---------------------------------------------------------------- 提交与历史

// Commit 提交记录
type Commit struct {
	Hash    string   `json:"hash"`
	Short   string   `json:"short"`
	Parents []string `json:"parents"`
	Author  string   `json:"author"`
	Email   string   `json:"email"`
	Date    int64    `json:"date"`   // unix 秒
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
	Refs    string   `json:"refs"`   // 装饰信息，如 "HEAD -> main, origin/main, v1.0"
}

// CommitFile 提交涉及的文件
type CommitFile struct {
	Path       string `json:"path"`
	OldPath    string `json:"oldPath,omitempty"`
	Status     string `json:"status"` // A M D R ...
	Additions  int    `json:"additions"`
	Deletions  int    `json:"deletions"`
	Binary     bool   `json:"binary"`
}

// CommitDetail 提交详情
type CommitDetail struct {
	Commit       Commit        `json:"commit"`
	Files        []CommitFile  `json:"files"`
	TotalAdd     int           `json:"totalAdd"`
	TotalDel     int           `json:"totalDel"`
	Pushed       bool          `json:"pushed"`       // 是否已在远程上游
	DetachedWarn bool          `json:"detachedWarn"` // 检出将进入分离头指针（检出任何提交都如此）
}

// ---------------------------------------------------------------- Diff

// DiffLine 行类型: 0=上下文 1=新增 2=删除
type DiffLine struct {
	Kind  int    `json:"kind"`
	OldNo int    `json:"oldNo"`
	NewNo int    `json:"newNo"`
	Text  string `json:"text"`
}

// DiffHunk 改动块
type DiffHunk struct {
	Header   string     `json:"header"`
	OldStart int        `json:"oldStart"`
	OldLines int        `json:"oldLines"`
	NewStart int        `json:"newStart"`
	NewLines int        `json:"newLines"`
	Lines    []DiffLine `json:"lines"`
}

// DiffFile 单文件差异
type DiffFile struct {
	Path     string      `json:"path"`
	OldPath  string      `json:"oldPath,omitempty"`
	Status   string      `json:"status"` // A M D R
	IsBinary bool        `json:"isBinary"`
	Adds     int         `json:"adds"`
	Dels     int         `json:"dels"`
	Hunks    []DiffHunk  `json:"hunks"`
	TooLarge bool        `json:"tooLarge"`
}

// DiffResult 一次 diff 调用的完整结果
type DiffResult struct {
	Files []DiffFile `json:"files"`
	Truncated bool   `json:"truncated"` // 超过渲染上限被截断
}

// ---------------------------------------------------------------- Blame

// BlameLine 逐行溯源行
type BlameLine struct {
	LineNo   int    `json:"lineNo"`
	Hash     string `json:"hash"`
	Short    string `json:"short"`
	Author   string `json:"author"`
	Date     int64  `json:"date"`
	LineText string `json:"lineText"`
	Boundary bool   `json:"boundary"`
	PrevHash string `json:"prevHash,omitempty"` // 该行上一版本所在提交
}

// ---------------------------------------------------------------- Reflog

// ReflogEntry 引用日志条目
type ReflogEntry struct {
	Index  int    `json:"index"`  // HEAD@{n} 的 n
	Hash   string `json:"hash"`
	Short  string `json:"short"`
	Action string `json:"action"` // 操作描述，如 commit: xxx / checkout: xxx
	When   int64  `json:"when"`
}

// ---------------------------------------------------------------- 远程 / 标签 / 草稿

// RemoteInfo 远程仓库
type RemoteInfo struct {
	Name      string `json:"name"`
	FetchURL  string `json:"fetchUrl"`
	PushURL   string `json:"pushUrl"`
	Protocol  string `json:"protocol"` // https | ssh | other
	Host      string `json:"host"`
	LastSync  int64  `json:"lastSync"` // 工具记录的上次同步时间
	IsDefault bool   `json:"isDefault"`
}

// PrunePreviewEntry 将被清理的远程跟踪分支
type PrunePreviewEntry struct {
	Branch string `json:"branch"`
}

// TagInfo 标签
type TagInfo struct {
	Name   string `json:"name"`
	Annotated bool `json:"annotated"`
	Hash   string `json:"hash"`   // 指向对象短哈希
	Commit string `json:"commit"` // 实际提交短哈希
	Subject string `json:"subject"`
	When   int64  `json:"when"`
}

// StashInfo 暂存草稿
type StashInfo struct {
	Index     int      `json:"index"` // stash@{n} 的 n
	Message   string   `json:"message"`
	Branch    string   `json:"branch"`
	When      int64    `json:"when"`
	Files     int      `json:"files"`
	Adds      int      `json:"adds"`
	Dels      int      `json:"dels"`
	FilePaths []string `json:"filePaths"`
}

// ---------------------------------------------------------------- 配置

// ConfigEntry 一条 Git 配置
type ConfigEntry struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Scope  string `json:"scope"`  // GLOBAL / LOCAL / SYSTEM
	Active string `json:"active"` // 当前生效值（就近原则合并后）
}

// ConfigList 配置列表
type ConfigList struct {
	Global []ConfigEntry `json:"global"`
	Local  []ConfigEntry `json:"local"` // 未打开仓库时为空
	System []ConfigEntry `json:"system"`
}

// ---------------------------------------------------------------- 认证

// CredentialInfo HTTPS 凭据（掩码展示，绝不含明文密码）
type CredentialInfo struct {
	ID        string `json:"id"`
	Host      string `json:"host"`
	Username  string `json:"username"`  // 已掩码，如 zhang***
	Label     string `json:"label"`
	Scope     string `json:"scope"`     // global | repo
	RepoPath  string `json:"repoPath,omitempty"`
	CreatedAt int64  `json:"createdAt"`
	LastUsed  int64  `json:"lastUsed"`
}

// SSHKeyInfo SSH 密钥
type SSHKeyInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`      // 展示名
	Path      string `json:"path"`      // 私钥路径
	PubKey    string `json:"pubKey"`    // 公钥内容
	Algo      string `json:"algo"`      // ed25519 / rsa
	Comment   string `json:"comment"`
	CreatedAt int64  `json:"createdAt"`
	HasPassphrase bool `json:"hasPassphrase"`
}

// AuthStatus 当前生效认证状态（工具栏徽标）
type AuthStatus struct {
	Mode        string `json:"mode"`    // https | ssh
	Source      string `json:"source"`  // repo | global | inherit | none
	CredLabel   string `json:"credLabel"`   // 如 work@company.com（掩码）
	CredID      string `json:"credId"`
	KeyName     string `json:"keyName"`
	KeyID       string `json:"keyId"`
}

// ---------------------------------------------------------------- 克隆 / 任务

// CloneOptions 克隆参数
type CloneOptions struct {
	URL       string `json:"url"`
	Dir       string `json:"dir"`       // 本地目录名
	Parent    string `json:"parent"`    // 目标父目录
	Branch    string `json:"branch"`    // 空为全部分支
	Shallow   bool   `json:"shallow"`   // 浅克隆 depth=1
	CredID    string `json:"credId"`    // 指定凭据（空则自动选择）
	SSHKeyID  string `json:"sshKeyId"`  // SSH 密钥（空则默认）
}

// CloneRecord 克隆历史
type CloneRecord struct {
	URL      string `json:"url"`
	Path     string `json:"path"`
	When     int64  `json:"when"`
	Shallow  bool   `json:"shallow"`
}

// TaskProgress 后台任务进度
type TaskProgress struct {
	TaskID string `json:"taskId"`
	Kind   string `json:"kind"` // clone / fetch / push / pull
	Phase  string `json:"phase"`
	Pct    int    `json:"pct"`    // -1 表示无百分比
	Text   string `json:"text"`
	Done   bool   `json:"done"`
	Failed bool   `json:"failed"`
	Error  string `json:"error,omitempty"`
}

// RepoRecord 最近仓库
type RepoRecord struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	LastOpened int64  `json:"lastOpened"`
	Branch     string `json:"branch"`
}

// ---------------------------------------------------------------- 设置

// AppSettings 应用设置（JSON 持久化）
type AppSettings struct {
	Language      string `json:"language"`      // system / zh-CN / en-US
	Theme         string `json:"theme"`         // dark / light / system
	CloneDir      string `json:"cloneDir"`      // 默认克隆目录
	ShallowClone  bool   `json:"shallowClone"`  // 默认浅克隆
	AutoStageAll  bool   `json:"autoStageAll"`  // 提交前自动暂存全部
	ConfirmPush   bool   `json:"confirmPush"`   // 推送前确认
	PullStrategy  string `json:"pullStrategy"`  // merge / rebase / ""（未选择）
	PullAutoFetch bool   `json:"pullAutoFetch"` // pull 前自动 fetch
	DefaultBranch string `json:"defaultBranch"` // init.defaultBranch（联动 git 配置）
	CommandLog    bool   `json:"commandLog"`    // 命令调用日志开关
	ConfirmStrategyAsked bool `json:"confirmStrategyAsked"` // 是否已弹出过 pull 策略选择
	DefaultCredID string `json:"defaultCredId"` // 全局默认凭据
	DefaultKeyID  string `json:"defaultKeyId"`  // 全局默认 SSH 密钥
}

// GitVersion git 版本信息
type GitVersion struct {
	Version string `json:"version"`
	Major   int    `json:"major"`
	Minor   int    `json:"minor"`
	OK      bool   `json:"ok"` // ≥ 2.30
}

// CommandLogEntry 命令审计日志（已脱敏）
type CommandLogEntry struct {
	When    int64  `json:"when"`
	Cmd     string `json:"cmd"`
	Dir     string `json:"dir"`
	OK      bool   `json:"ok"`
	Output  string `json:"output"` // 已脱敏、截断
}

// SystemPaths 应用目录信息
type SystemPaths struct {
	DataDir       string `json:"dataDir"`
	SSHDir        string `json:"sshDir"`
	StorageSecure bool   `json:"storageSecure"` // 密钥库是否可用
	StorageNote   string `json:"storageNote"`   // 降级说明
	SSHAvailable  bool   `json:"sshAvailable"`
}
