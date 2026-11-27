package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"gitool/internal/auth"
	"gitool/internal/dto"
	"gitool/internal/gitx"
	"gitool/internal/sysutil"
)

// ---------------------------------------------------------------- 网络任务基础设施

// registerTask 注册可取消任务
func (a *App) registerTask(kind string) (string, context.Context) {
	a.taskMu.Lock()
	defer a.taskMu.Unlock()
	a.taskSeq++
	id := fmt.Sprintf("%s-%d", kind, a.taskSeq)
	ctx, cancel := context.WithCancel(context.Background())
	a.tasks[id] = &runningTask{Kind: kind, Cancel: cancel}
	return id, ctx
}

// CancelTask 取消任务并终止进程树
func (a *App) CancelTask(taskID string) {
	a.taskMu.Lock()
	t := a.tasks[taskID]
	delete(a.tasks, taskID)
	a.taskMu.Unlock()
	if t == nil {
		return
	}
	if t.Cmd != nil && t.Cmd.Process != nil {
		killTree(t.Cmd.Process.Pid)
	}
	t.Cancel()
	emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: t.Kind, Done: true, Text: "已取消"})
}

// finishTask 移除任务
func (a *App) finishTask(taskID string) {
	a.taskMu.Lock()
	delete(a.tasks, taskID)
	a.taskMu.Unlock()
}

func emitTask(ctx context.Context, p dto.TaskProgress) {
	if ctx != nil {
		runtime.EventsEmit(ctx, "task:progress", p)
	}
}

// killTree 杀进程树（Windows taskkill /T /F，隐藏其控制台窗口）
func killTree(pid int) {
	if pid <= 0 {
		return
	}
	cmd := exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(pid))
	sysutil.HideConsole(cmd)
	_ = cmd.Run()
}

// networkEnv 为网络操作生成认证环境
// 返回 (env, secrets, authMode, error)
func (a *App) networkEnv(remote string) ([]string, []string, string, error) {
	root, err := a.repo()
	if err != nil {
		return nil, nil, "", err
	}
	url := a.remoteURL(root, remote)
	if url == "" {
		return nil, nil, "", fmt.Errorf("远程 %s 不存在", remote)
	}
	ov := a.repoAuthOverride(root)
	// 仅本次临时认证（PRD 3.2 第三选项，用后即清）
	a.onceMu.Lock()
	onceCred, onceKey := a.onceCredID, a.onceKeyID
	a.onceCredID, a.onceKeyID = "", ""
	a.onceMu.Unlock()
	if onceCred != "" {
		ov.CredID = onceCred
	}
	if onceKey != "" {
		ov.KeyID = onceKey
	}
	res, err := a.Auth.Resolve(root, url, ov)
	if err != nil {
		return nil, nil, "", err
	}
	return res.Env, res.Secrets, res.Mode, nil
}

// remoteURL 读取远程 URL
func (a *App) remoteURL(root, remote string) string {
	if remote == "" {
		remote = a.defaultRemoteName()
	}
	out, err := gitx.RunOut(a.ctx, root, "remote", "get-url", remote)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func (a *App) defaultRemoteName() string {
	root, err := a.repo()
	if err != nil {
		return "origin"
	}
	out, err := gitx.RunOut(a.ctx, root, "remote")
	if err != nil || strings.TrimSpace(out) == "" {
		return "origin"
	}
	names := strings.Fields(out)
	for _, n := range names {
		if n == "origin" {
			return "origin"
		}
	}
	return names[0]
}

// repoAuthOverride 读取仓库级认证覆盖（git config gitool.*）
func (a *App) repoAuthOverride(root string) auth.RepoAuthOverride {
	return auth.RepoAuthOverride{
		CredID: gitx.GetEffectiveValue(a.ctx, root, "gitool.credential"),
		KeyID:  gitx.GetEffectiveValue(a.ctx, root, "gitool.sshkey"),
	}
}

// runNetworkTask 执行带进度的网络任务
func (a *App) runNetworkTask(kind, dir string, env, secrets []string, args []string) (string, error) {
	taskID, ctx := a.registerTask(kind)
	defer a.finishTask(taskID)

	var lastPhase string
	var lastEmit time.Time
	out, err := gitx.RunProgress(ctx, dir, env, secrets,
		func(line string) {
			phase, pct, text := gitx.ParseProgressLine(line)
			now := time.Now()
			if now.Sub(lastEmit) < 150*time.Millisecond {
				return
			}
			lastEmit = now
			if phase != "" && phase != "info" {
				lastPhase = phase
				emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: kind, Phase: phase, Pct: pct, Text: text})
			} else if text != "" {
				emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: kind, Phase: lastPhase, Pct: -1, Text: text})
			}
		},
		func(cmd *exec.Cmd) {
			a.taskMu.Lock()
			if t := a.tasks[taskID]; t != nil {
				t.Cmd = cmd
			}
			a.taskMu.Unlock()
		},
		args...)
	if ctx.Err() != nil {
		return out, fmt.Errorf("任务已取消")
	}
	if err != nil {
		emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: kind, Done: true, Failed: true, Error: err.Error()})
		return out, err
	}
	emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: kind, Done: true, Pct: 100})
	return out, nil
}

// ---------------------------------------------------------------- 同步（PRD 3.15）

// Fetch 获取（可选远程，空为 origin）
func (a *App) Fetch(remote string, prune bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if remote == "" {
		remote = a.defaultRemoteName()
	}
	env, secrets, _, e := a.networkEnv(remote)
	if e != nil {
		return e
	}
	args := []string{"fetch", "--progress", remote}
	if prune {
		args = append(args, "-p")
	}
	_, err = a.runNetworkTask("fetch", root, env, secrets, args)
	if err == nil {
		a.Store.SetLastSync(root, remote, time.Now().Unix())
	}
	return err
}

// FetchAll 获取全部远程
func (a *App) FetchAll(prune bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	args := []string{"fetch", "--progress", "--all"}
	if prune {
		args = append(args, "-p")
	}
	_, err = a.runNetworkTask("fetch", root, nil, nil, args)
	if err == nil {
		a.Store.SetLastSync(root, a.defaultRemoteName(), time.Now().Unix())
	}
	return err
}

// Pull 拉取合并（strategy: merge | rebase）
func (a *App) Pull(remote, branch, strategy string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if remote == "" {
		remote = a.defaultRemoteName()
	}
	env, secrets, _, e := a.networkEnv(remote)
	if e != nil {
		return e
	}
	args := []string{"pull", "--progress"}
	if strategy == "rebase" {
		args = append(args, "--rebase")
	}
	if branch != "" {
		args = append(args, remote, branch)
	}
	_, err = a.runNetworkTask("pull", root, env, secrets, args)
	if err == nil {
		a.Store.SetLastSync(root, remote, time.Now().Unix())
	}
	return err
}

// PushBranch 推送分支（首次推送建立上游）
func (a *App) PushBranch(remote, branch string, setUpstream bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if remote == "" {
		remote = a.defaultRemoteName()
	}
	env, secrets, mode, e := a.networkEnv(remote)
	if e != nil {
		return e
	}
	if mode == "none" {
		// 本地远程等无需认证
		env, secrets = nil, nil
	}
	args := []string{"push", "--progress"}
	if setUpstream {
		args = append(args, "-u")
	}
	args = append(args, remote, branch)
	_, err = a.runNetworkTask("push", root, env, secrets, args)
	if err == nil {
		a.Store.SetLastSync(root, remote, time.Now().Unix())
	}
	return err
}

// Unshallow 补全浅克隆历史（PRD 3.5）
func (a *App) Unshallow() error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	remote := a.defaultRemoteName()
	env, secrets, _, e := a.networkEnv(remote)
	if e != nil {
		return e
	}
	_, err = a.runNetworkTask("fetch", root, env, secrets, []string{"fetch", "--unshallow", "--progress", remote})
	return err
}

// GetSyncState 当前分支同步状态
func (a *App) GetSyncState() dto.StatusSnapshot {
	snap, _ := a.RefreshStatus()
	return snap
}

// ---------------------------------------------------------------- 远程管理（PRD 3.6）

// GetRemotes 远程列表
func (a *App) GetRemotes() ([]dto.RemoteInfo, error) {
	root, err := a.repo()
	if err != nil {
		return []dto.RemoteInfo{}, err
	}
	return gitx.RemoteList(a.ctx, root, func(name string) int64 {
		return a.Store.LastSync(root, name)
	})
}

// AddRemote 添加远程
func (a *App) AddRemote(name, url string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if strings.HasPrefix(strings.TrimSpace(strings.ToLower(url)), "http://") {
		return fmt.Errorf("为保证传输安全已禁用未加密的 http:// 远程，请改用 https:// 或 SSH")
	}
	return gitx.RemoteAdd(a.ctx, root, name, url)
}

// SetRemoteURL 修改远程 URL
func (a *App) SetRemoteURL(name, url string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if strings.HasPrefix(strings.TrimSpace(strings.ToLower(url)), "http://") {
		return fmt.Errorf("为保证传输安全已禁用未加密的 http:// 远程，请改用 https:// 或 SSH")
	}
	return gitx.RemoteSetURL(a.ctx, root, name, url)
}

// RenameRemote 重命名远程
func (a *App) RenameRemote(oldName, newName string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.RemoteRename(a.ctx, root, oldName, newName)
}

// RemoveRemote 删除远程
func (a *App) RemoveRemote(name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.RemoteRemove(a.ctx, root, name)
}

// PrunePreview 预览失效远程跟踪分支
func (a *App) PrunePreview(name string) ([]dto.PrunePreviewEntry, error) {
	root, err := a.repo()
	if err != nil {
		return nil, err
	}
	return gitx.RemotePrunePreview(a.ctx, root, name)
}

// PruneRemote 执行清理
func (a *App) PruneRemote(name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.RemotePrune(a.ctx, root, name)
}

// ---------------------------------------------------------------- 标签（PRD 3.12）

// GetTags 标签列表
func (a *App) GetTags() ([]dto.TagInfo, error) {
	root, err := a.repo()
	if err != nil {
		return []dto.TagInfo{}, err
	}
	return gitx.TagList(a.ctx, root)
}

// CreateTag 创建标签
func (a *App) CreateTag(name, ref, message string, annotated bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if annotated && strings.TrimSpace(message) == "" {
		return fmt.Errorf("附注标签必须填写附注信息")
	}
	return gitx.TagCreate(a.ctx, root, name, ref, message, annotated)
}

// PushTag 推送标签
func (a *App) PushTag(remote, name string, all bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if remote == "" {
		remote = a.defaultRemoteName()
	}
	env, secrets, mode, e := a.networkEnv(remote)
	if e != nil {
		return e
	}
	if mode == "none" {
		env, secrets = nil, nil
	}
	if all {
		_, err = gitx.RunOutEnv(a.ctx, root, env, secrets, "push", remote, "--tags")
	} else {
		_, err = gitx.RunOutEnv(a.ctx, root, env, secrets, "push", remote, name)
	}
	return err
}

// DeleteTag 删除本地标签
func (a *App) DeleteTag(name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.TagDelete(a.ctx, root, name)
}

// DeleteRemoteTag 删除远程标签（高危）
func (a *App) DeleteRemoteTag(remote, name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if remote == "" {
		remote = a.defaultRemoteName()
	}
	env, secrets, mode, e := a.networkEnv(remote)
	if e != nil {
		return e
	}
	if mode == "none" {
		env, secrets = nil, nil
	}
	_, err = gitx.RunOutEnv(a.ctx, root, env, secrets, "push", remote, "--delete", name)
	return err
}

// CheckoutTag 检出标签
func (a *App) CheckoutTag(name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.TagCheckout(a.ctx, root, name)
}

// ---------------------------------------------------------------- 暂存草稿（PRD 3.13）

// GetStashes 草稿列表
func (a *App) GetStashes() ([]dto.StashInfo, error) {
	root, err := a.repo()
	if err != nil {
		return []dto.StashInfo{}, err
	}
	return gitx.StashList(a.ctx, root)
}

// StashCreate 创建草稿
func (a *App) StashCreate(message string, includeUntracked bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.StashPush(a.ctx, root, message, includeUntracked)
}

// StashApply 应用草稿
func (a *App) StashApply(index int, pop bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.StashApply(a.ctx, root, index, pop)
}

// StashDrop 删除草稿
func (a *App) StashDrop(index int) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.StashDrop(a.ctx, root, index)
}

// StashClear 清空全部草稿（高危）
func (a *App) StashClear() error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.StashClear(a.ctx, root)
}

// ---------------------------------------------------------------- 克隆（PRD 3.5）

// Clone 克隆仓库（异步任务，进度经事件上报）
func (a *App) Clone(opts dto.CloneOptions) (string, error) {
	if strings.TrimSpace(opts.URL) == "" {
		return "", fmt.Errorf("请输入仓库地址")
	}
	url := strings.TrimSpace(opts.URL)
	proto, host := gitx.ParseURLProto(url)
	if proto == "http" {
		return "", fmt.Errorf("未加密的 http:// 地址已被禁用，请使用 https:// 或 SSH 地址")
	}
	if opts.Dir == "" {
		opts.Dir = repoNameFromURL(url)
	}
	parent := opts.Parent
	if parent == "" {
		parent = a.settings.CloneDir
	}
	if parent == "" {
		home, _ := os.UserHomeDir()
		parent = filepath.Join(home, "Documents")
	}

	// 认证环境
	env, secrets := []string{}, []string{}
	if proto == "https" || proto == "git" {
		credID := opts.CredID
		if credID == "" {
			credID, _ = a.Vault.PickCredential("", host)
		}
		if credID == "" && a.settings.DefaultCredID != "" {
			credID = a.settings.DefaultCredID
		}
		if credID != "" {
			if cred, err := a.Vault.GetCredential(credID); err == nil {
				exe, _ := os.Executable()
				env = append(env,
					"GIT_ASKPASS="+exe,
					"GITOOL_ASKPASS_CHILD=1",
					"GITOOL_CRED_ID="+credID,
				)
				secrets = append(secrets, cred.Secret)
			}
		}
	} else if proto == "ssh" {
		res, _ := a.Auth.Resolve("", url, auth.RepoAuthOverride{KeyID: opts.SSHKeyID})
		env = append(env, res.Env...)
		secrets = append(secrets, res.Secrets...)
	}

	taskID, ctx := a.registerTask("clone")
	target := filepath.Join(parent, opts.Dir)
	if _, err := os.Stat(target); err == nil {
		a.finishTask(taskID)
		return "", fmt.Errorf("目标目录已存在，请修改目录名或另选位置")
	}

	args := []string{"clone", "--progress"}
	if opts.Shallow {
		args = append(args, "--depth", "1")
	}
	if opts.Branch != "" {
		args = append(args, "--branch", opts.Branch, "--single-branch")
	}
	args = append(args, url, target)

	var lastPhase string
	var lastEmit time.Time
	go func() {
		defer a.finishTask(taskID)
		out, err := gitx.RunProgress(ctx, parent, env, secrets,
			func(line string) {
				phase, pct, text := gitx.ParseProgressLine(line)
				now := time.Now()
				if now.Sub(lastEmit) < 150*time.Millisecond {
					return
				}
				lastEmit = now
				if phase != "" && phase != "info" {
					lastPhase = phase
					emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: "clone", Phase: phase, Pct: pct, Text: text})
				} else if text != "" {
					emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: "clone", Phase: lastPhase, Pct: -1, Text: text})
				}
			},
			func(cmd *exec.Cmd) {
				a.taskMu.Lock()
				if t := a.tasks[taskID]; t != nil {
					t.Cmd = cmd
				}
				a.taskMu.Unlock()
			},
			args...)
		if ctx.Err() != nil {
			emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: "clone", Done: true, Text: "已取消"})
			return
		}
		if err != nil {
			// 清理半成品目录
			if _, e := os.Stat(target); e == nil {
				_ = os.RemoveAll(target)
			}
			emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: "clone", Done: true, Failed: true, Error: err.Error()})
			return
		}
		_ = out
		a.Store.AddCloneRecord(url, target, opts.Shallow)
		emitTask(a.ctx, dto.TaskProgress{TaskID: taskID, Kind: "clone", Done: true, Pct: 100, Phase: "done", Text: target})
	}()
	return taskID, nil
}

// repoNameFromURL 从 URL 提取仓库名
func repoNameFromURL(url string) string {
	s := strings.TrimSuffix(strings.TrimSpace(url), "/")
	s = strings.TrimSuffix(s, ".git")
	if i := strings.LastIndexAny(s, "/:"); i >= 0 {
		return s[i+1:]
	}
	return s
}

// GetCloneHistory 克隆历史
func (a *App) GetCloneHistory() []dto.CloneRecord {
	return a.Store.CloneHistory()
}

// RemoveCloneHistory 删除克隆历史
func (a *App) RemoveCloneHistory(index int) {
	a.Store.RemoveCloneRecord(index)
}

// ---------------------------------------------------------------- 最近仓库

// GetRecentRepos 最近仓库
func (a *App) GetRecentRepos() []dto.RepoRecord {
	return a.Store.RecentRepos()
}

// RemoveRecentRepo 移除最近仓库记录
func (a *App) RemoveRecentRepo(path string) {
	a.Store.RemoveRecent(path)
}
