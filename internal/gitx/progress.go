package gitx

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"gitool/internal/sysutil"
)

func nowUnix() int64 { return time.Now().Unix() }

// RunProgress 执行会产生进度输出的长任务（clone/fetch/push/pull）
// onOut 接收 stderr 进度块；onSpawn 在进程启动后回调（用于取消时杀进程树）
func RunProgress(ctx context.Context, dir string, env []string, secrets []string, onOut func(string), onSpawn func(*exec.Cmd), args ...string) (string, error) {
	if dir == "" {
		dir = userHome()
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	sysutil.HideConsole(cmd)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), env...), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C.UTF-8")

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if onOut != nil {
		if pipe, err := cmd.StderrPipe(); err == nil {
			go func() {
				buf := make([]byte, 4096)
				var pending []byte
				for {
					n, err := pipe.Read(buf)
					if n > 0 {
						pending = append(pending, buf[:n]...)
						// 按行转发
						for {
							if i := indexByte(pending, '\r'); i >= 0 {
								onOut(string(pending[:i]))
								pending = pending[i+1:]
							} else if i := indexByte(pending, '\n'); i >= 0 {
								onOut(string(pending[:i]))
								pending = pending[i+1:]
							} else {
								break
							}
						}
					}
					if err != nil {
						if len(pending) > 0 {
							onOut(string(pending))
						}
						return
					}
				}
			}()
		}
	}
	if onSpawn != nil {
		if err := cmd.Start(); err != nil {
			return "", err
		}
		onSpawn(cmd)
		err := cmd.Wait()
		out := stdout.String()
		errText := stderr.String()
		display := strings.TrimSpace(out + "\n" + errText)
		display = maskLog(display, secrets)
		AppendAudit(AuditRecord{When: nowUnix(), Cmd: "git " + strings.Join(maskArgs(args, secrets), " "), Dir: dir, OK: err == nil, Output: truncate(display, 4000)})
		if err != nil {
			msg := strings.TrimSpace(errText)
			if msg == "" {
				msg = err.Error()
			}
			return out, contextErr(ctx, msg)
		}
		return out, nil
	}
	err := cmd.Run()
	out := stdout.String()
	errText := stderr.String()
	display := strings.TrimSpace(out + "\n" + errText)
	display = maskLog(display, secrets)
	AppendAudit(AuditRecord{When: nowUnix(), Cmd: "git " + strings.Join(maskArgs(args, secrets), " "), Dir: dir, OK: err == nil, Output: truncate(display, 4000)})
	if err != nil {
		msg := strings.TrimSpace(errText)
		if msg == "" {
			msg = err.Error()
		}
		return out, contextErr(ctx, msg)
	}
	return out, nil
}

func contextErr(ctx context.Context, msg string) error {
	if ctx.Err() != nil {
		return ErrCanceled
	}
	return errorString(msg)
}

func indexByte(s []byte, b byte) int {
	for i, c := range s {
		if c == b {
			return i
		}
	}
	return -1
}

// ErrCanceled 任务被取消
type cancelError struct{}

func (cancelError) Error() string { return "任务已取消" }

var ErrCanceled error = cancelError{}

func errorString(s string) error { return &simpleError{s} }

type simpleError struct{ msg string }

func (e *simpleError) Error() string { return e.msg }

// ProgressLine 解析进度行，返回 (phase, pct, text)
var progressRe = regexp.MustCompile(`(Receiving objects|Resolving deltas|Writing objects|Compressing objects|Enumerating objects|Updating files|Checking out files|Counting objects|Finding sources|Total):\s+(\d+)%\s*\((\d+)/(\d+)\)`)

func ParseProgressLine(line string) (string, int, string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", -1, ""
	}
	if m := progressRe.FindStringSubmatch(line); m != nil {
		pct := atoi(m[2])
		return m[1], pct, line
	}
	if strings.HasPrefix(line, "remote:") || strings.HasPrefix(line, "From ") ||
		strings.HasPrefix(line, "To ") || strings.Contains(line, "->") {
		return "info", -1, line
	}
	return "", -1, line
}
