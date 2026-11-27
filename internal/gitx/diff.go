package gitx

import (
	"context"
	"strings"

	"gitool/internal/dto"
)

const perFileDiffLimit = 1 << 20 // 单文件 diff 超 1MB 视为过大，截断渲染

// DiffText 生成文本差异并解析为结构化模型
// mode: "worktree"（工作区 vs 暂存区）| "staged"（暂存区 vs HEAD）| "head"（全部 vs HEAD）
// | "commits"（commitA vs commitB）| "commit-worktree"（commitA vs 工作区）
func DiffText(ctx context.Context, root string, paths []string, mode string, commitA, commitB string) (dto.DiffResult, error) {
	args := []string{"-c", "core.quotepath=false", "diff", "--no-color", "--unified=3", "-M", "--no-ext-diff"}
	switch mode {
	case "staged":
		args = append(args, "--cached")
	case "head":
		args = append(args, "HEAD")
	case "commits":
		if commitA != "" && commitB != "" {
			args = append(args, commitA, commitB)
		}
	case "commit-worktree":
		if commitA != "" {
			args = append(args, commitA)
		}
	}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	out, err := RunOut(ctx, root, args...)
	if err != nil {
		// 空仓库与 HEAD 比较会失败——返回空列表
		return dto.DiffResult{Files: []dto.DiffFile{}}, nil
	}
	return ParseDiff(out), nil
}

// ParseDiff 解析 unified diff 文本
func ParseDiff(out string) dto.DiffResult {
	res := dto.DiffResult{Files: []dto.DiffFile{}}
	var cur *dto.DiffFile
	var curHunk *dto.DiffHunk
	var oldCur, newCur int

	flushHunk := func() {
		if curHunk != nil && cur != nil {
			cur.Hunks = append(cur.Hunks, *curHunk)
			curHunk = nil
		}
	}
	flushFile := func() {
		flushHunk()
		if cur != nil {
			res.Files = append(res.Files, *cur)
			cur = nil
		}
	}

	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "diff --git "):
			flushFile()
			cur = &dto.DiffFile{Hunks: []dto.DiffHunk{}}
		case strings.HasPrefix(line, "new file mode"):
			if cur != nil {
				cur.Status = "A"
			}
		case strings.HasPrefix(line, "deleted file mode"):
			if cur != nil {
				cur.Status = "D"
			}
		case strings.HasPrefix(line, "rename from "):
			if cur != nil {
				cur.OldPath = strings.TrimPrefix(line, "rename from ")
				cur.Status = "R"
			}
		case strings.HasPrefix(line, "rename to "):
			if cur != nil {
				cur.Path = strings.TrimPrefix(line, "rename to ")
			}
		case strings.HasPrefix(line, "copy from "):
			if cur != nil {
				cur.OldPath = strings.TrimPrefix(line, "copy from ")
				cur.Status = "C"
			}
		case strings.HasPrefix(line, "copy to "):
			if cur != nil {
				cur.Path = strings.TrimPrefix(line, "copy to ")
			}
		case strings.HasPrefix(line, "--- "):
			if cur != nil && cur.OldPath == "" {
				p := strings.TrimPrefix(line, "--- ")
				p = strings.TrimPrefix(p, "a/")
				if p == "/dev/null" {
					p = ""
				}
				cur.OldPath = p
			}
		case strings.HasPrefix(line, "+++ "):
			if cur != nil && cur.Path == "" {
				p := strings.TrimPrefix(line, "+++ ")
				p = strings.TrimPrefix(p, "b/")
				if p == "/dev/null" {
					p = ""
				}
				cur.Path = p
			}
		case strings.HasPrefix(line, "Binary files ") || line == "GIT binary patch":
			if cur != nil {
				cur.IsBinary = true
			}
		case strings.HasPrefix(line, "@@"):
			if cur == nil {
				continue
			}
			flushHunk()
			h := parseHunkHeader(line)
			curHunk = &h
			oldCur = h.OldStart
			newCur = h.NewStart
		default:
			if cur == nil || curHunk == nil {
				continue
			}
			if line == "\\ No newline at end of file" {
				continue
			}
			if strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "old mode") ||
				strings.HasPrefix(line, "new mode") || strings.HasPrefix(line, "similarity ") ||
				strings.HasPrefix(line, "dissimilarity") {
				continue
			}
			if len(line) == 0 {
				curHunk.Lines = append(curHunk.Lines, dto.DiffLine{Kind: 0, OldNo: oldCur, NewNo: newCur, Text: ""})
				oldCur++
				newCur++
				continue
			}
			switch line[0] {
			case '+':
				cur.Adds++
				curHunk.Lines = append(curHunk.Lines, dto.DiffLine{Kind: 1, NewNo: newCur, Text: line[1:]})
				newCur++
			case '-':
				cur.Dels++
				curHunk.Lines = append(curHunk.Lines, dto.DiffLine{Kind: 2, OldNo: oldCur, Text: line[1:]})
				oldCur++
			case ' ':
				curHunk.Lines = append(curHunk.Lines, dto.DiffLine{Kind: 0, OldNo: oldCur, NewNo: newCur, Text: line[1:]})
				oldCur++
				newCur++
			}
		}
	}
	flushFile()
	for i := range res.Files {
		if fileDiffSize(&res.Files[i]) > perFileDiffLimit {
			res.Files[i].TooLarge = true
		}
	}
	if len(res.Files) > 400 {
		res.Files = res.Files[:400]
		res.Truncated = true
	}
	return res
}

func fileDiffSize(f *dto.DiffFile) int {
	n := 0
	for _, h := range f.Hunks {
		for _, l := range h.Lines {
			n += len(l.Text)
		}
	}
	return n
}

func parseHunkHeader(line string) dto.DiffHunk {
	h := dto.DiffHunk{Header: line}
	body := line
	if i := strings.Index(body, "@@"); i >= 0 {
		body = body[2:]
		if j := strings.Index(body, "@@"); j >= 0 {
			body = body[:j]
		}
	}
	fields := strings.Fields(body)
	for _, f := range fields {
		if strings.HasPrefix(f, "-") {
			h.OldStart, h.OldLines = parseRange(f[1:])
		} else if strings.HasPrefix(f, "+") {
			h.NewStart, h.NewLines = parseRange(f[1:])
		}
	}
	return h
}

func parseRange(s string) (int, int) {
	if i := strings.Index(s, ","); i >= 0 {
		return atoi(s[:i]), atoi(s[i+1:])
	}
	return atoi(s), 1
}
