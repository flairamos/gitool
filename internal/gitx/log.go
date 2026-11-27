package gitx

import (
	"context"
	"errors"
	"strings"

	"gitool/internal/dto"
)

var errNotFound = errors.New("提交不存在")

const logSep = "\x00" // 解析用（git 实际输出的 NUL）
const logRec = "\x01"
const fmtSep = "%x00" // 构造 git format 参数用（git 展开为 NUL）
const fmtRec = "%x01"

// CommitLog 结构化提交日志（拓扑序，供前端绘制图形）
// refs 参数：--all 或指定分支
func CommitLog(ctx context.Context, root string, limit, skip int, refs string, filters LogFilter) ([]dto.Commit, error) {
	format := "%H" + fmtSep + "%P" + fmtSep + "%an" + fmtSep + "%ae" + fmtSep + "%at" + fmtSep + "%s" + fmtSep + "%b" + fmtSep + "%D" + fmtRec
	args := []string{"log", "--topo-order", "--no-color"}
	if limit > 0 {
		args = append(args, "--max-count="+itoa(limit))
	}
	if skip > 0 {
		args = append(args, "--skip="+itoa(skip))
	}
	if refs != "" {
		args = append(args, refs)
	} else {
		args = append(args, "--all")
	}
	if filters.Author != "" {
		args = append(args, "--author="+filters.Author)
	}
	if filters.Keyword != "" {
		args = append(args, "--grep="+filters.Keyword)
	}
	if filters.Since != "" {
		args = append(args, "--since="+filters.Since)
	}
	if filters.Until != "" {
		args = append(args, "--until="+filters.Until)
	}
	args = append(args, "--format="+format)

	out, err := RunOut(ctx, root, args...)
	if err != nil {
		// 仓库无提交时 log 会失败——返回空列表
		return []dto.Commit{}, nil
	}
	return parseLog(out), nil
}

// LogFilter 日志筛选
type LogFilter struct {
	Author  string `json:"author"`
	Keyword string `json:"keyword"`
	Branch  string `json:"branch"`
	Since   string `json:"since"`
	Until   string `json:"until"`
}

func parseLog(out string) []dto.Commit {
	commits := []dto.Commit{}
	for _, rec := range strings.Split(out, logRec) {
		rec = strings.Trim(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		f := strings.Split(rec, logSep)
		if len(f) < 8 {
			continue
		}
		c := dto.Commit{
			Hash:    f[0],
			Short:   shortHash(f[0]),
			Parents: strings.Fields(f[1]),
			Author:  f[2],
			Email:   f[3],
			Subject: f[5],
			Body:    strings.TrimRight(f[6], "\n"),
			Refs:    strings.TrimRight(f[7], " \n"),
		}
		c.Date = int64(atoi(f[4]))
		commits = append(commits, c)
	}
	return commits
}

func shortHash(h string) string {
	if len(h) > 8 {
		return h[:8]
	}
	return h
}

// CommitDetail 提交详情：元信息 + 文件清单
func CommitDetail(ctx context.Context, root, hash string) (dto.CommitDetail, error) {
	var cd dto.CommitDetail
	format := "%H" + fmtSep + "%P" + fmtSep + "%an" + fmtSep + "%ae" + fmtSep + "%at" + fmtSep + "%s" + fmtSep + "%b" + fmtSep + "%D" + fmtRec
	out, err := RunOut(ctx, root, "log", "-1", "--format="+format, hash)
	if err != nil {
		return cd, err
	}
	commits := parseLog(out)
	if len(commits) == 0 {
		return cd, errNotFound
	}
	cd.Commit = commits[0]

	// 文件清单（统一用与第一父提交的比较，兼容根提交与合并提交）
	var nsOut string
	if len(cd.Commit.Parents) > 0 {
		nsOut, _ = RunOut(ctx, root, "diff-tree", "-r", "--no-commit-id", "--name-status", "-M",
			cd.Commit.Parents[0], cd.Commit.Hash)
	} else {
		nsOut, _ = RunOut(ctx, root, "diff-tree", "-r", "--no-commit-id", "--name-status", "--root", "-M", cd.Commit.Hash)
	}
	files := []dto.CommitFile{}
	for _, line := range strings.Split(nsOut, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		fc := dto.CommitFile{Status: parts[0]}
		switch parts[0][0] {
		case 'R', 'C':
			if len(parts) >= 3 {
				fc.OldPath = parts[1]
				fc.Path = parts[2]
			}
		default:
			fc.Path = parts[len(parts)-1]
		}
		files = append(files, fc)
	}

	// 增删行数（同样基于第一父提交比较）
	var numOut string
	if len(cd.Commit.Parents) > 0 {
		numOut, _ = RunOut(ctx, root, "diff", "--numstat", "-M", cd.Commit.Parents[0], cd.Commit.Hash)
	} else {
		numOut, _ = RunOut(ctx, root, "show", "--numstat", "--format=", "-M", "--root", hash)
	}
	numMap := map[string][2]int{}
	for _, line := range strings.Split(numOut, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) >= 3 {
			add, del := -1, -1
			if parts[0] != "-" {
				add = atoi(parts[0])
			}
			if parts[1] != "-" {
				del = atoi(parts[1])
			}
			path := parts[len(parts)-1]
			if strings.Contains(path, "=>") {
				// 重命名路径展开
				path = expandRenamePath(path)
			}
			numMap[path] = [2]int{add, del}
		}
	}
	for i := range files {
		if v, ok := numMap[files[i].Path]; ok {
			files[i].Additions = v[0]
			files[i].Deletions = v[1]
			if v[0] < 0 || v[1] < 0 {
				files[i].Binary = true
			}
			cd.TotalAdd += max0(v[0])
			cd.TotalDel += max0(v[1])
		}
	}
	cd.Files = files

	// 是否已推送
	cd.Pushed = CommitPushed(ctx, root, cd.Commit.Hash)
	return cd, nil
}

func expandRenamePath(p string) string {
	// 格式如 old => new 或 dir/{old => new}/rest
	if i := strings.Index(p, "=>"); i >= 0 {
		left := strings.TrimSpace(p[:i])
		right := strings.TrimSpace(p[i+2:])
		if strings.HasSuffix(left, "{") && strings.HasPrefix(right, "}") {
			// dir/{old => new}/rest
			return left[:len(left)-1] + right[1:]
		}
		return right
	}
	return p
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// CommitPushed 提交是否存在于任一远程分支
func CommitPushed(ctx context.Context, root, hash string) bool {
	out, err := RunOut(ctx, root, "branch", "-r", "--contains", hash)
	return err == nil && strings.TrimSpace(out) != ""
}

// Reflog HEAD 引用日志时间线
func Reflog(ctx context.Context, root string) ([]dto.ReflogEntry, error) {
	out, err := RunOut(ctx, root, "reflog", "show", "--format=%H"+fmtSep+"%gd"+fmtSep+"%gs"+fmtSep+"%at"+fmtRec, "--date=unix")
	if err != nil {
		return []dto.ReflogEntry{}, nil
	}
	entries := []dto.ReflogEntry{}
	for _, rec := range strings.Split(out, logRec) {
		rec = strings.Trim(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		f := strings.Split(rec, logSep)
		if len(f) < 4 {
			continue
		}
		e := dto.ReflogEntry{
			Hash:   f[0],
			Short:  shortHash(f[0]),
			Action: f[2],
			When:   int64(atoi(f[3])),
		}
		// 解析 HEAD@{n}
		if i := strings.Index(f[1], "@{"); i >= 0 {
			e.Index = atoi(strings.TrimSuffix(strings.TrimPrefix(f[1][i:], "@{"), "}"))
		}
		entries = append(entries, e)
	}
	return entries, nil
}
