package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"gitool/internal/dto"
)

// StatusSnapshot 解析 git status --porcelain=v1 -z --branch
func StatusSnapshot(ctx context.Context, repoRoot string) (dto.StatusSnapshot, error) {
	snap := dto.StatusSnapshot{
		IsRepo:    true,
		Staged:    []dto.FileChange{},
		Unstaged:  []dto.FileChange{},
		Untracked: []dto.FileChange{},
		Conflicts: []dto.FileChange{},
	}
	out, err := RunOut(ctx, repoRoot, "status", "--porcelain=v1", "-z", "--branch", "-uall")
	if err != nil {
		return snap, err
	}
	parseStatus(out, &snap)

	// 冲突/进行中状态检测
	gd := filepath.Join(repoRoot, ".git")
	if stat, err := os.Stat(gd); err == nil && !stat.IsDir() {
		// worktree：.git 是文件，内容 "gitdir: <path>"
		data, _ := os.ReadFile(gd)
		line := strings.TrimSpace(string(data))
		if strings.HasPrefix(line, "gitdir:") {
			p := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
			if !filepath.IsAbs(p) {
				p = filepath.Join(repoRoot, p)
			}
			gd = p
		}
	}
	snap.InMerge = exists(filepath.Join(gd, "MERGE_HEAD"))
	snap.InCherry = exists(filepath.Join(gd, "CHERRY_PICK_HEAD"))
	rbMerge := filepath.Join(gd, "rebase-merge")
	rbApply := filepath.Join(gd, "rebase-apply")
	snap.InRebase = exists(rbMerge) || exists(rbApply)
	if snap.InRebase {
		if n, e := readIntFile(filepath.Join(rbMerge, "msgnum")); e == nil {
			if d, e2 := readIntFile(filepath.Join(rbMerge, "end")); e2 == nil {
				snap.RebaseStep = itoa(n) + "/" + itoa(d)
			}
		}
	}
	snap.InBisect = exists(filepath.Join(gd, "BISECT_LOG"))

	// 草稿数量
	stashOut, err2 := RunOut(ctx, repoRoot, "stash", "list")
	if err2 == nil {
		lines := strings.Count(strings.TrimSpace(stashOut), "\n") + 1
		if strings.TrimSpace(stashOut) == "" {
			lines = 0
		}
		snap.StashCount = lines
	}
	return snap, nil
}

func parseStatus(out string, snap *dto.StatusSnapshot) {
	fields := strings.Split(out, "\x00")
	idx := 0
	// 头部
	if len(fields) > 0 {
		head := fields[0]
		idx = 1
		if strings.HasPrefix(head, "## ") {
			line := strings.TrimPrefix(head, "## ")
			if strings.Contains(line, "No commits yet on") {
				snap.NoCommits = true
				snap.Branch = strings.TrimPrefix(line, "No commits yet on ")
			} else if line == "HEAD (no branch)" {
				snap.Detached = true
				snap.Branch = ""
			} else {
				parts := strings.SplitN(line, "...", 2)
				snap.Branch = parts[0]
				if len(parts) == 2 {
					up := parts[1]
					if b, _, found := strings.Cut(up, " "); found {
						up = strings.Trim(b, "[]")
						_ = up
					}
					// upstream 与 ahead/behind 混在后面
					upPart := parts[1]
					if sp := strings.Index(upPart, " ["); sp >= 0 {
						up = upPart[:sp]
						track := strings.Trim(upPart[sp+1:], "[]")
						snap.Ahead, snap.Behind = parseTrack(track)
					} else if strings.HasPrefix(upPart, "[") {
						track := strings.Trim(upPart, "[]")
						snap.Ahead, snap.Behind = parseTrack(track)
					} else {
						up = strings.TrimSuffix(upPart, " [gone]")
						if !strings.Contains(up, "[") {
							snap.Upstream = up
						}
					}
				}
			}
		}
	}
	for ; idx < len(fields); idx++ {
		f := fields[idx]
		if f == "" {
			continue
		}
		if len(f) < 4 {
			continue
		}
		xy := f[:2]
		path := f[3:]
		orig := ""
		// 重命名/复制：-z 模式下第二个 NUL 字段是原始路径
		if xy[0] == 'R' || xy[0] == 'C' || xy[1] == 'R' || xy[1] == 'C' {
			if idx+1 < len(fields) {
				idx++
				orig = fields[idx]
			}
		}
		fc := dto.FileChange{Path: path, OrigPath: orig, Code: xy}
		switch {
		case xy == "??":
			fc.Untracked = true
			fc.Code = "??"
			snap.Untracked = append(snap.Untracked, fc)
		case isConflictCode(xy):
			fc.Code = xy
			snap.Conflicts = append(snap.Conflicts, fc)
		default:
			if xy[0] != ' ' && xy[0] != '?' {
				fc.Code = string(xy[0])
				snap.Staged = append(snap.Staged, fc)
			}
			if xy[1] != ' ' && xy[1] != '?' {
				fc2 := dto.FileChange{Path: path, OrigPath: orig, Code: string(xy[1])}
				snap.Unstaged = append(snap.Unstaged, fc2)
			}
		}
	}
}

func parseTrack(track string) (int, int) {
	ahead, behind := 0, 0
	for _, part := range strings.Split(track, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "ahead ") {
			ahead = atoi(strings.TrimPrefix(part, "ahead "))
		} else if strings.HasPrefix(part, "behind ") {
			behind = atoi(strings.TrimPrefix(part, "behind "))
		}
	}
	return ahead, behind
}

func isConflictCode(xy string) bool {
	switch xy {
	case "DD", "AU", "UD", "UA", "DU", "AA", "UU":
		return true
	}
	return false
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func readIntFile(p string) (int, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return 0, err
	}
	return atoi(strings.TrimSpace(string(data))), nil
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

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}
