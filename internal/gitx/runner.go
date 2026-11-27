// Package gitx 封装官方 git CLI 子进程调用。
// 安全约定：参数一律以数组传递，绝不经 shell 拼接；输出统一脱敏。
package gitx

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gitool/internal/sysutil"
)

// Runner 执行器
type Runner struct {
	Dir        string            // 工作目录
	Env        []string          // 额外环境变量（认证注入等）
	Secrets    []string          // 需要在输出中脱敏的明文
	TaskID     string            // 关联任务（进度事件）
	OnOutput   func(chunk string) // stderr 进度回调
	parentDir  string
}

var (
	logMu    sync.Mutex
	auditLog []AuditRecord
)

// AuditRecord 命令审计记录（脱敏后）
type AuditRecord struct {
	When   int64
	Cmd    string
	Dir    string
	OK     bool
	Output string
}

// AppendAudit 追加审计记录
func AppendAudit(r AuditRecord) {
	logMu.Lock()
	defer logMu.Unlock()
	auditLog = append(auditLog, r)
	if len(auditLog) > 500 {
		auditLog = auditLog[len(auditLog)-500:]
	}
}

// AuditSnapshot 返回审计日志快照
func AuditSnapshot() []AuditRecord {
	logMu.Lock()
	defer logMu.Unlock()
	out := make([]AuditRecord, len(auditLog))
	copy(out, auditLog)
	return out
}

// maskLog 对输出做脱敏
func maskLog(s string, secrets []string) string {
	for _, sec := range secrets {
		if sec == "" {
			continue
		}
		s = strings.ReplaceAll(s, sec, "********")
	}
	return s
}

// RunOut 执行 git 命令，返回合并后的 stdout 文本
func RunOut(ctx context.Context, dir string, args ...string) (string, error) {
	return RunOutEnv(ctx, dir, nil, nil, args...)
}

// RunOutEnv 带环境变量与脱敏列表执行
func RunOutEnv(ctx context.Context, dir string, env []string, secrets []string, args ...string) (string, error) {
	return run(ctx, dir, env, secrets, "", nil, args...)
}

func run(ctx context.Context, dir string, env []string, secrets []string, _ string, onOut func(string), args ...string) (string, error) {
	if dir == "" {
		dir = userHome()
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	sysutil.HideConsole(cmd)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	// 标准环境加固
	base := []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=0",
		"LC_ALL=C.UTF-8",
	}
	if cmd.Env == nil {
		cmd.Env = append(os.Environ(), base...)
	} else {
		cmd.Env = append(cmd.Env, base...)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// 进度流式转发（stderr）
	if onOut != nil {
		stderrPipe, err := cmd.StderrPipe()
		if err == nil {
			go func() {
				buf := make([]byte, 4096)
				for {
					n, err := stderrPipe.Read(buf)
					if n > 0 {
						onOut(string(buf[:n]))
					}
					if err != nil {
						return
					}
				}
			}()
		}
	}

	err := cmd.Run()
	out := stdout.String()
	errText := stderr.String()
	display := strings.TrimSpace(out + "\n" + errText)
	display = maskLog(display, secrets)

	AppendAudit(AuditRecord{
		When:   time.Now().Unix(),
		Cmd:    "git " + strings.Join(maskArgs(args, secrets), " "),
		Dir:    dir,
		OK:     err == nil,
		Output: truncate(display, 4000),
	})

	if err != nil {
		// 优先返回 git 的 stderr 说明
		msg := strings.TrimSpace(errText)
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("%s", msg)
	}
	return out, nil
}

// maskArgs 参数脱敏（用于审计日志）
func maskArgs(args []string, secrets []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		a2 := a
		for _, s := range secrets {
			if s != "" && strings.Contains(a, s) {
				a2 = strings.ReplaceAll(a2, s, "********")
			}
		}
		if looksLikeSecret(a) {
			a2 = "********"
		}
		out[i] = a2
	}
	return out
}

func looksLikeSecret(a string) bool {
	// 简单启发式：URL 内嵌账号密码
	if i := strings.Index(a, "://"); i > 0 {
		rest := a[i+3:]
		if j := strings.Index(rest, "@"); j > 0 && strings.Contains(rest[:j], ":") {
			return true
		}
	}
	return false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func userHome() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}

// FindRepoRoot 自目录起逐级向上查找 .git（目录或文件，兼容 worktree）
func FindRepoRoot(start string) (string, bool) {
	cur := start
	for i := 0; i < 32; i++ {
		fi, err := os.Stat(filepath.Join(cur, ".git"))
		if err == nil && (fi.IsDir() || fi.Mode().IsRegular()) {
			return cur, true
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", false
		}
		cur = parent
	}
	return "", false
}

// IsRepoPath 目录是否为仓库根（.git 存在）
func IsRepoPath(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && fi.IsDir()
}
