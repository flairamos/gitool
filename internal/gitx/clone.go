package gitx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"gitool/internal/dto"
)

// DetectFolder 检测文件夹（PRD 3.1）：逐级向上查找 .git
func DetectFolder(ctx context.Context, path string) dto.DetectResult {
	res := dto.DetectResult{Path: path}
	if st, err := os.Stat(path); err != nil || !st.IsDir() {
		return res
	}
	root, ok := FindRepoRoot(path)
	res.RepoRoot = root
	if ok {
		res.IsRepo = true
		res.InSubdir = filepath.Clean(root) != filepath.Clean(path)
		// 当前分支
		out, err := RunOut(ctx, root, "branch", "--show-current")
		res.Branch = strings.TrimSpace(out)
		if err == nil && res.Branch == "" {
			// 可能分离头指针或空仓库
			revOut, e := RunOut(ctx, root, "rev-parse", "--is-inside-work-tree")
			if e == nil && strings.TrimSpace(revOut) == "true" {
				_, e2 := RunOut(ctx, root, "rev-parse", "HEAD")
				if e2 != nil {
					res.Empty = true // 有仓库但无提交
				} else {
					res.Detached = true
				}
			}
		}
		// 远程数量
		remOut, e := RunOut(ctx, root, "remote")
		if e == nil {
			lines := strings.Fields(remOut)
			res.RemoteCount = len(lines)
		}
		// 变更摘要
		if snap, e := StatusSnapshot(ctx, root); e == nil {
			res.Changed = len(snap.Unstaged)
			res.Staged = len(snap.Staged)
			res.Untracked = len(snap.Untracked)
		}
	} else {
		entries, _ := os.ReadDir(path)
		res.Empty = len(entries) == 0
	}
	return res
}

// InitRepo 一键初始化（PRD 3.1）
func InitRepo(ctx context.Context, path, branch string) error {
	if branch == "" {
		branch = "main"
	}
	// 目录不存在时自动创建（拖拽竞态等边界）
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	_, err := RunOut(ctx, path, "init", "-b", branch)
	return err
}

// RevParseTopLevel 确认仓库根
func RevParseTopLevel(ctx context.Context, path string) (string, error) {
	out, err := RunOut(ctx, path, "rev-parse", "--show-toplevel")
	return strings.TrimSpace(out), err
}

// CloneCloneOptions 执行克隆（长任务，进度通过回调上报）
func CloneTask(ctx context.Context, parent, dir, url, branch string, shallow bool, credID, sshKeyID string,
	env []string, secrets []string, onProgress func(dto.TaskProgress), onSpawn func(*exec.Cmd)) (string, error) {
	target := filepath.Join(parent, dir)
	if _, err := os.Stat(target); err == nil {
		return "", errorString("目标目录已存在，请修改目录名或另选位置")
	}
	args := []string{"clone", "--progress"}
	if shallow {
		args = append(args, "--depth", "1")
	}
	if branch != "" {
		args = append(args, "--branch", branch, "--single-branch")
	}
	args = append(args, url, target)

	emit := func(phase string, pct int, text string) {
		if onProgress != nil {
			onProgress(dto.TaskProgress{TaskID: "clone", Kind: "clone", Phase: phase, Pct: pct, Text: text})
		}
	}

	out, err := RunProgress(ctx, parent, env, secrets, func(line string) {
		phase, pct, text := ParseProgressLine(line)
		if phase != "" && phase != "info" {
			emit(phase, pct, text)
		} else if text != "" {
			emit("info", -1, text)
		}
	}, onSpawn, args...)
	if err != nil {
		// 失败时清理残留目录
		if _, e := os.Stat(target); e == nil {
			_ = os.RemoveAll(target)
		}
		return "", err
	}
	_ = out
	return target, nil
}

var _ = filepath.Join

// Cancel 环境下杀进程树的辅助在 app 层实现（taskkill /T /F）

var scpLikeRe = regexp.MustCompile(`^[^/]+@[^:]+:`)

// LooksLikeURL 输入是否形如仓库地址
func LooksLikeURL(s string) bool {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "ssh://") || strings.HasPrefix(lower, "git://") {
		return true
	}
	return scpLikeRe.MatchString(s)
}
