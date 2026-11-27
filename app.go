package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"gitool/internal/appdata"
	"gitool/internal/auth"
	"gitool/internal/dto"
	"gitool/internal/gitx"
	"gitool/internal/sshkeys"
	"gitool/internal/sysutil"
	"gitool/internal/vault"
	"gitool/internal/watcher"
)

// App 应用门面：所有绑定给前端的方法都在这里。
type App struct {
	ctx      context.Context
	Store    *appdata.Store
	Vault    *vault.Vault
	Auth     *auth.Resolver
	Keys     *sshkeys.Manager
	curRepo  string
	curMu    sync.Mutex
	watch    *watcher.Watcher
	settings dto.AppSettings

	onceCredID string // 仅本次操作临时凭据（用后即清）
	onceKeyID  string // 仅本次操作临时 SSH 密钥
	onceMu     sync.Mutex

	taskMu  sync.Mutex
	taskSeq int
	tasks   map[string]*runningTask
}

type runningTask struct {
	Kind   string
	Cancel context.CancelFunc
	Cmd    *exec.Cmd
}

// NewApp 创建应用
func NewApp() *App {
	dataDir := dataDirPath()
	store := appdata.New(dataDir)
	v := vault.New(dataDir)
	a := &App{
		Store:    store,
		Vault:    v,
		settings: appdata.DefaultSettings(),
		tasks:    map[string]*runningTask{},
	}
	exe, _ := os.Executable()
	a.Auth = &auth.Resolver{Vault: v, Store: store, Exe: exe}
	a.Keys = sshkeys.NewManager(store, v)
	return a
}

func dataDirPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "gitool")
}

// startup Wails 生命周期
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if st, err := a.Store.LoadSettings(); err == nil {
		a.settings = st
	}
}

// shutdown 生命周期
func (a *App) shutdown(ctx context.Context) {
	a.stopWatch()
}

// stopWatch 停止文件监听
func (a *App) stopWatch() {
	if a.watch != nil {
		a.watch.Stop()
		a.watch = nil
	}
}

// focusWindow 聚焦主窗口（单实例第二次启动时调用）
func (a *App) focusWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowUnminimise(a.ctx)
}

// ---------------------------------------------------------------- 系统信息

// GetGitVersion git 版本检测（PRD 5.3：≥2.30）
func (a *App) GetGitVersion() dto.GitVersion {
	out, err := gitx.RunOut(a.ctx, "", "--version")
	if err != nil {
		return dto.GitVersion{OK: false}
	}
	v := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(out), "git version"))
	major, minor := 0, 0
	dot1 := strings.Index(v, ".")
	if dot1 > 0 {
		major = atoi(v[:dot1])
		rest := v[dot1+1:]
		dot2 := strings.IndexAny(rest, ".")
		if dot2 > 0 {
			minor = atoi(rest[:dot2])
		}
	}
	return dto.GitVersion{Version: v, Major: major, Minor: minor, OK: major > 2 || (major == 2 && minor >= 30)}
}

// GetSystemPaths 系统路径与安全状态
func (a *App) GetSystemPaths() dto.SystemPaths {
	home, _ := os.UserHomeDir()
	sshAvail := false
	if p, err := exec.LookPath("ssh-keygen"); err == nil && p != "" {
		sshAvail = true
	}
	return dto.SystemPaths{
		DataDir:       dataDirPath(),
		SSHDir:        filepath.Join(home, ".ssh"),
		StorageSecure: a.Vault.Secure(),
		StorageNote:   a.Vault.Note(),
		SSHAvailable:  sshAvail,
	}
}

// GetSettings 读取设置
func (a *App) GetSettings() dto.AppSettings {
	a.settings, _ = a.Store.LoadSettings()
	return a.settings
}

// SaveSettings 保存设置（联动项写入 git 配置）
func (a *App) SaveSettings(st dto.AppSettings) error {
	if err := a.Store.SaveSettings(st); err != nil {
		return err
	}
	a.settings = st
	// 联动：默认分支名写入 init.defaultBranch
	if st.DefaultBranch != "" {
		_ = gitx.ConfigSet(a.ctx, "", "global", "init.defaultBranch", st.DefaultBranch)
	}
	return nil
}

// GetCommandLog 命令审计日志（已脱敏）
func (a *App) GetCommandLog() []dto.CommandLogEntry {
	recs := gitx.AuditSnapshot()
	out := make([]dto.CommandLogEntry, len(recs))
	for i, r := range recs {
		out[i] = dto.CommandLogEntry{When: r.When, Cmd: r.Cmd, Dir: r.Dir, OK: r.OK, Output: r.Output}
	}
	return out
}

// OpenInExplorer 在资源管理器中显示
func (a *App) OpenInExplorer(path string) {
	path = filepath.Clean(path)
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		exec.Command("explorer", path).Start()
		return
	}
	exec.Command("explorer", "/select,", path).Start()
}

// OpenURL 打开外部链接（rundll32 为 GUI 子系统，避免 cmd /c start 的控制台闪窗）
func (a *App) OpenURL(url string) {
	u := strings.TrimSpace(url)
	if u == "" || !strings.HasPrefix(u, "http") {
		return
	}
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	sysutil.HideConsole(cmd)
	_ = cmd.Start()
}

// SelectDirectory 目录选择对话框
func (a *App) SelectDirectory(title string) string {
	p, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
	if err != nil {
		return ""
	}
	return p
}

// SelectFile 文件选择对话框
func (a *App) SelectFile(title string) string {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
	if err != nil {
		return ""
	}
	return p
}

// ---------------------------------------------------------------- 仓库识别与打开

// DetectFolder 检测文件夹（PRD 3.1）
func (a *App) DetectFolder(path string) dto.DetectResult {
	return gitx.DetectFolder(a.ctx, path)
}

// OpenRepo 打开仓库
func (a *App) OpenRepo(path string) (dto.RepoInfo, error) {
	root, ok := gitx.FindRepoRoot(path)
	if !ok {
		return dto.RepoInfo{}, fmt.Errorf("所选目录不是 Git 仓库")
	}
	a.curMu.Lock()
	a.curRepo = root
	a.curMu.Unlock()
	a.stopWatch()
	// 文件监听（外部修改自动刷新）
	if w, err := watcher.Start(root, func() {
		runtime.EventsEmit(a.ctx, "repo:changed", map[string]any{"path": root})
	}); err == nil {
		a.watch = w
	}
	a.Store.TouchRecent(root, "")
	remotes, _ := gitx.RemoteList(a.ctx, root, func(string) int64 { return 0 })
	snap, _ := a.RefreshStatus()
	return dto.RepoInfo{
		Path:       root,
		Name:       filepath.Base(root),
		Branch:     snap.Branch,
		Detached:   snap.Detached,
		RemoteURLs: len(remotes),
		GitVersion: a.GetGitVersion().Version,
	}, nil
}

// CloseRepo 关闭仓库回到首页
func (a *App) CloseRepo() {
	a.curMu.Lock()
	a.curRepo = ""
	a.curMu.Unlock()
	a.stopWatch()
}

// CurrentRepoPath 当前仓库路径
func (a *App) CurrentRepoPath() string {
	a.curMu.Lock()
	defer a.curMu.Unlock()
	return a.curRepo
}

func (a *App) repo() (string, error) {
	p := a.CurrentRepoPath()
	if p == "" {
		return "", fmt.Errorf("未打开仓库")
	}
	return p, nil
}

// InitRepo 一键初始化（可选 .gitignore 模板）
func (a *App) InitRepo(path, branch, gitignoreTemplate string) error {
	if branch == "" {
		branch = a.settings.DefaultBranch
	}
	if branch == "" {
		branch = gitx.GetEffectiveValue(a.ctx, "", "init.defaultBranch")
	}
	if branch == "" {
		branch = "main"
	}
	if err := gitx.InitRepo(a.ctx, path, branch); err != nil {
		return err
	}
	if tpl := gitx.GitignoreTemplates[gitignoreTemplate]; len(tpl) > 0 {
		content := "# .gitignore (" + gitignoreTemplate + ")\n" + strings.Join(tpl, "\n") + "\n"
		_ = os.WriteFile(filepath.Join(path, ".gitignore"), []byte(content), 0o644)
	} else if gitignoreTemplate == "-" {
		// 仅创建空文件
		_ = os.WriteFile(filepath.Join(path, ".gitignore"), []byte(""), 0o644)
	}
	return nil
}

// ---------------------------------------------------------------- 状态

// RefreshStatus 状态快照
func (a *App) RefreshStatus() (dto.StatusSnapshot, error) {
	root, err := a.repo()
	if err != nil {
		return dto.StatusSnapshot{}, err
	}
	return gitx.StatusSnapshot(a.ctx, root)
}

// GetRepoOverview 一次性取全工作台所需数据
func (a *App) GetRepoOverview() dto.RepoOverview {
	root, _ := a.repo()
	if root == "" {
		return dto.RepoOverview{}
	}
	ov := dto.RepoOverview{}
	ov.Status, _ = a.RefreshStatus()
	ov.Branches, _ = gitx.BranchList(a.ctx, root)
	ov.Tags, _ = gitx.TagList(a.ctx, root)
	ov.Stashes, _ = gitx.StashList(a.ctx, root)
	ov.Remotes, _ = a.GetRemotes()
	ov.Auth = a.GetAuthStatus()
	ov.GitVersion = a.GetGitVersion()
	ov.NoCommits = ov.Status.NoCommits
	// 浅克隆检测（PRD 3.5：补全历史引导）
	_, shallowErr := os.Stat(filepath.Join(root, ".git", "shallow"))
	ov.Shallow = shallowErr == nil
	ov.Identity = a.GetIdentity()
	return ov
}

// GetIdentity 当前仓库生效的提交身份（S5 快捷开关数据源）
func (a *App) GetIdentity() dto.IdentityInfo {
	id := dto.IdentityInfo{}
	root, err := a.repo()
	if err != nil {
		return id
	}
	_, global, _ := gitx.GetConfigMaps(a.ctx, root)
	if v, ok := gitxGetLocal(root, "user.name"); ok {
		id.Name = v
		id.NameLocal = true
	}
	if v, ok := gitxGetLocal(root, "user.email"); ok {
		id.Email = v
		id.EmailLocal = true
	}
	if id.Name == "" {
		id.Name = global["user.name"]
	}
	if id.Email == "" {
		id.Email = global["user.email"]
	}
	return id
}

func gitxGetLocal(root, key string) (string, bool) {
	out, err := gitx.RunOut(context.Background(), root, "config", "--local", "--get", key)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(out), true
}

// SetLocalIdentity 设置/清除仓库级独立身份（S5：工作与个人身份隔离）
func (a *App) SetLocalIdentity(name, email string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if name == "" {
		_ = gitx.ConfigUnset(a.ctx, root, "local", "user.name")
	} else {
		if err := gitx.ConfigSet(a.ctx, root, "local", "user.name", name); err != nil {
			return err
		}
	}
	if email == "" {
		_ = gitx.ConfigUnset(a.ctx, root, "local", "user.email")
	} else {
		if err := gitx.ConfigSet(a.ctx, root, "local", "user.email", email); err != nil {
			return err
		}
	}
	return nil
}

// SetOnceCredential 指定仅本次操作临时使用的凭据（用后即清）
func (a *App) SetOnceCredential(credID string) {
	a.onceMu.Lock()
	defer a.onceMu.Unlock()
	a.onceCredID = credID
}

// SetOnceSSHKey 指定仅本次操作临时使用的 SSH 密钥（用后即清）
func (a *App) SetOnceSSHKey(keyID string) {
	a.onceMu.Lock()
	defer a.onceMu.Unlock()
	a.onceKeyID = keyID
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return n
		}
		n = n*10 + int(c-'0')
	}
	return n
}
