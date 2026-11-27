package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gitool/internal/dto"
	"gitool/internal/gitx"
	"gitool/internal/sysutil"
)

// ---------------------------------------------------------------- Diff

// GetDiff 统一 diff 入口
// mode: worktree | staged | head | commits | commit-worktree
func (a *App) GetDiff(mode, path, commitA, commitB string) (dto.DiffResult, error) {
	root, err := a.repo()
	if err != nil {
		return dto.DiffResult{}, err
	}
	var paths []string
	if path != "" {
		paths = []string{path}
	}
	return gitx.DiffText(a.ctx, root, paths, mode, commitA, commitB)
}

// ---------------------------------------------------------------- 暂存区操作

// StagePaths 暂存文件
func (a *App) StagePaths(paths []string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return nil
	}
	_, err = gitx.RunOut(a.ctx, root, append([]string{"add", "--"}, paths...)...)
	return err
}

// StageAll 全部暂存
func (a *App) StageAll() error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "add", "-A")
	return err
}

// UnstagePaths 移出暂存区
func (a *App) UnstagePaths(paths []string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return nil
	}
	_, err = gitx.RunOut(a.ctx, root, append([]string{"restore", "--staged", "--"}, paths...)...)
	return err
}

// UnstageAll 全部移出暂存区
func (a *App) UnstageAll() error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "restore", "--staged", ".")
	return err
}

// DiscardPaths 丢弃工作区改动（L2 高危：untracked 文件直接删除）
func (a *App) DiscardPaths(paths []string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	snap, _ := gitx.StatusSnapshot(a.ctx, root)
	untracked := map[string]bool{}
	for _, f := range snap.Untracked {
		untracked[f.Path] = true
	}
	var tracked []string
	var untrackedPaths []string
	for _, p := range paths {
		if untracked[p] {
			untrackedPaths = append(untrackedPaths, p)
		} else {
			tracked = append(tracked, p)
		}
	}
	if len(untrackedPaths) > 0 {
		for _, p := range untrackedPaths {
			full := filepath.Join(root, filepath.FromSlash(p))
			if fi, err := os.Stat(full); err == nil {
				if fi.IsDir() {
					_ = os.RemoveAll(full)
				} else {
					_ = os.Remove(full)
				}
			}
		}
		// 已暂存的新文件需从索引移除
		_, _ = gitx.RunOut(a.ctx, root, append([]string{"restore", "--staged", "--"}, untrackedPaths...)...)
	}
	if len(tracked) > 0 {
		if _, err := gitx.RunOut(a.ctx, root, append([]string{"restore", "--"}, tracked...)...); err != nil {
			return err
		}
	}
	return nil
}

// applyPatchStdin 通过 stdin 传入补丁执行 git apply
func (a *App) applyPatchStdin(root, patch string, target ...string) error {
	args := append([]string{"-c", "core.safecrlf=false", "apply", "--whitespace=nowarn"}, target...)
	cmd := exec.Command("git", args...)
	sysutil.HideConsole(cmd)
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(patch)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// buildHunkPatch 由前端传来的 hunk 重建补丁
func buildHunkPatch(path string, hunk dto.DiffHunk) string {
	isNew := hunk.OldStart == 0 && hunk.OldLines == 0
	isDeleted := hunk.NewStart == 0 && hunk.NewLines == 0
	var sb strings.Builder
	sb.WriteString("diff --git a/" + path + " b/" + path + "\n")
	if isNew {
		sb.WriteString("new file mode 100644\n")
	}
	if isDeleted {
		sb.WriteString("deleted file mode 100644\n")
	}
	if isNew {
		sb.WriteString("--- /dev/null\n")
	} else {
		sb.WriteString("--- a/" + path + "\n")
	}
	if isDeleted {
		sb.WriteString("+++ /dev/null\n")
	} else {
		sb.WriteString("+++ b/" + path + "\n")
	}
	sb.WriteString(hunk.Header + "\n")
	for _, l := range hunk.Lines {
		switch l.Kind {
		case 0:
			sb.WriteString(" " + l.Text + "\n")
		case 1:
			sb.WriteString("+" + l.Text + "\n")
		case 2:
			sb.WriteString("-" + l.Text + "\n")
		}
	}
	return sb.String()
}

// StageHunk 暂存指定改动块（工作区 → 暂存区）
func (a *App) StageHunk(path string, hunk dto.DiffHunk) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return a.applyPatchStdin(root, buildHunkPatch(path, hunk), "--cached")
}

// UnstageHunk 移出暂存区指定改动块（暂存区 → 工作区）
func (a *App) UnstageHunk(path string, hunk dto.DiffHunk) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return a.applyPatchStdin(root, buildHunkPatch(path, hunk), "-R", "--cached")
}

// DiscardHunk 丢弃工作区指定改动块
func (a *App) DiscardHunk(path string, hunk dto.DiffHunk) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return a.applyPatchStdin(root, buildHunkPatch(path, hunk), "-R")
}

// ---------------------------------------------------------------- 提交

// Commit 创建提交（遵循自动暂存设置）
func (a *App) Commit(subject, body string) (string, error) {
	root, err := a.repo()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(subject) == "" {
		return "", fmt.Errorf("提交信息不能为空")
	}
	if a.settings.AutoStageAll {
		_, _ = gitx.RunOut(a.ctx, root, "add", "-A")
	}
	args := []string{"commit", "-m", strings.TrimSpace(subject)}
	if strings.TrimSpace(body) != "" {
		args = append(args, "-m", strings.TrimSpace(body))
	}
	if _, err := gitx.RunOut(a.ctx, root, args...); err != nil {
		return "", err
	}
	rev, _ := gitx.RunOut(a.ctx, root, "rev-parse", "HEAD")
	return strings.TrimSpace(rev), nil
}

// CommitAndPush 提交并推送（严格按当前生效认证执行）
func (a *App) CommitAndPush(subject, body string) (string, error) {
	hash, err := a.Commit(subject, body)
	if err != nil {
		return "", err
	}
	root, _ := a.repo()
	branch, _ := gitx.RunOut(a.ctx, root, "branch", "--show-current")
	branch = strings.TrimSpace(branch)
	snap, _ := a.RefreshStatus()
	remote := a.defaultRemoteName()
	if snap.Upstream == "" {
		err = a.PushBranch(remote, branch, true)
	} else {
		err = a.PushBranch(remote, branch, false)
	}
	if err != nil {
		return hash, fmt.Errorf("提交成功但推送失败: %w", err)
	}
	return hash, nil
}

// AmendMessage 修正最近提交信息
func (a *App) AmendMessage(subject, body string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if strings.TrimSpace(subject) == "" {
		return fmt.Errorf("提交信息不能为空")
	}
	args := []string{"commit", "--amend", "-m", strings.TrimSpace(subject)}
	if strings.TrimSpace(body) != "" {
		args = append(args, "-m", strings.TrimSpace(body))
	}
	_, err = gitx.RunOut(a.ctx, root, args...)
	return err
}

// AmendAppendStaged 向最近提交追加已暂存改动
func (a *App) AmendAppendStaged() error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "commit", "--amend", "--no-edit")
	return err
}

// IsCommitPushed 提交是否已推送
func (a *App) IsCommitPushed(hash string) bool {
	root, err := a.repo()
	if err != nil {
		return false
	}
	return gitx.CommitPushed(a.ctx, root, hash)
}

// ---------------------------------------------------------------- 撤销与回滚（PRD 3.14）

// SoftResetTo 软回退：所选提交之后的全部改动回到暂存区
func (a *App) SoftResetTo(commit string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "reset", "--soft", commit)
	return err
}

// RevertCommit 安全回滚：生成内容相反的新提交
func (a *App) RevertCommit(commit string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "revert", "--no-edit", commit)
	return err
}

// ResetHardToRemote 强制对齐远端历史（L3 高危）
func (a *App) ResetHardToRemote(remoteRef string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "reset", "--hard", remoteRef)
	return err
}

// GetReflog reflog 时间线（PRD 3.14 第五层找回）
func (a *App) GetReflog() ([]dto.ReflogEntry, error) {
	root, err := a.repo()
	if err != nil {
		return nil, err
	}
	return gitx.Reflog(a.ctx, root)
}

// RecoverCreateBranch 从 reflog 状态创建分支找回（推荐路径）
func (a *App) RecoverCreateBranch(name, ref string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "branch", name, ref)
	return err
}

// RecoverCheckout 检出历史状态（分离头指针警告由前端处理）
func (a *App) RecoverCheckout(ref string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "checkout", ref)
	return err
}

// ---------------------------------------------------------------- 历史与 Blame

// GetCommitLog 提交日志（拓扑序）
func (a *App) GetCommitLog(limit, skip int, branch, author, keyword, since, until string) ([]dto.Commit, error) {
	root, err := a.repo()
	if err != nil {
		return nil, err
	}
	f := gitx.LogFilter{Author: author, Keyword: keyword, Since: since, Until: until}
	refs := branch
	if refs == "" {
		refs = "--all"
	}
	return gitx.CommitLog(a.ctx, root, limit, skip, refs, f)
}

// GetCommitDetail 提交详情
func (a *App) GetCommitDetail(hash string) (dto.CommitDetail, error) {
	root, err := a.repo()
	if err != nil {
		return dto.CommitDetail{}, err
	}
	return gitx.CommitDetail(a.ctx, root, hash)
}

// GetBlame 逐行溯源
func (a *App) GetBlame(ref, path string) ([]dto.BlameLine, error) {
	root, err := a.repo()
	if err != nil {
		return nil, err
	}
	return gitx.Blame(a.ctx, root, ref, path)
}

// ---------------------------------------------------------------- 分支

// GetBranchList 分支列表
func (a *App) GetBranchList() (dto.BranchList, error) {
	root, err := a.repo()
	if err != nil {
		return dto.BranchList{}, err
	}
	return gitx.BranchList(a.ctx, root)
}

// CreateBranch 创建分支（可选起点/立即切换/上游）
func (a *App) CreateBranch(name, startPoint string, checkout bool, upstream string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.CreateBranch(a.ctx, root, name, startPoint, checkout, upstream)
}

// SwitchBranch 切换分支
func (a *App) SwitchBranch(name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.SwitchBranch(a.ctx, root, name)
}

// RenameBranch 重命名
func (a *App) RenameBranch(oldName, newName string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.RenameBranch(a.ctx, root, oldName, newName)
}

// DeleteBranch 删除本地分支
func (a *App) DeleteBranch(name string, force bool) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.DeleteBranch(a.ctx, root, name, force)
}

// DeleteRemoteBranch 删除远程分支（高危）
func (a *App) DeleteRemoteBranch(remote, name string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	env, secrets, _, err2 := a.networkEnv(remote)
	if err2 != nil {
		return err2
	}
	_, err = gitx.RunOutEnv(a.ctx, root, env, secrets, "push", remote, "--delete", name)
	return err
}

// BranchMerged 分支是否已合并（用于 UI 分级删除）
func (a *App) BranchMerged(name string) bool {
	root, err := a.repo()
	if err != nil {
		return false
	}
	return gitx.BranchMerged(a.ctx, root, name)
}

// CheckoutRef 检出任意引用
func (a *App) CheckoutRef(ref string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return gitx.CheckoutRef(a.ctx, root, ref)
}
