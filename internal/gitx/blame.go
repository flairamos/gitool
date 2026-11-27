package gitx

import (
	"context"
	"strings"

	"gitool/internal/dto"
)

// Blame 解析 git blame --porcelain 输出
func Blame(ctx context.Context, root, ref, path string) ([]dto.BlameLine, error) {
	args := []string{"blame", "--porcelain", "--date=unix"}
	if ref != "" {
		args = append(args, ref)
	}
	args = append(args, "--", path)
	out, err := RunOut(ctx, root, args...)
	if err != nil {
		return []dto.BlameLine{}, err
	}
	return parseBlameStrict(out), nil
}

func parseBlameStrict(out string) []dto.BlameLine {
	type commitMeta struct {
		short  string
		author string
		when   int64
	}
	metas := map[string]commitMeta{}
	result := []dto.BlameLine{}
	srcLines := strings.Split(out, "\n")
	i := 0
	for i < len(srcLines) {
		line := srcLines[i]
		if line == "" || strings.HasPrefix(line, "\t") {
			i++
			continue
		}
		hf := strings.Fields(line)
		if len(hf) < 3 || !isHex(strings.TrimPrefix(hf[0], "^")) {
			i++
			continue
		}
		hash := strings.TrimPrefix(hf[0], "^")
		boundary := strings.HasPrefix(hf[0], "^")
		// 头行格式: <hash> <原始行号> <最终行号> [<行数>]；续行（同提交）缺省 count
		// 最终行号恒为第 3 个字段
		lineNo := atoi(hf[2])
		count := 1
		if len(hf) >= 4 {
			count = atoi(hf[3])
		}
		// 读取元数据直到第一行内容
		j := i + 1
		author, when := "", int64(0)
		for ; j < len(srcLines); j++ {
			l := srcLines[j]
			if strings.HasPrefix(l, "\t") {
				break
			}
			switch {
			case strings.HasPrefix(l, "author "):
				author = strings.TrimPrefix(l, "author ")
			case strings.HasPrefix(l, "author-time "):
				when = int64(atoi(strings.TrimPrefix(l, "author-time "))) / 1000
			}
		}
		if _, ok := metas[hash]; !ok {
			metas[hash] = commitMeta{short: shortHash(hash), author: author, when: when}
		}
		m := metas[hash]
		for k := 0; k < count && j < len(srcLines); k++ {
			if strings.HasPrefix(srcLines[j], "\t") {
				result = append(result, dto.BlameLine{
					LineNo:   lineNo + k,
					Hash:     hash,
					Short:    m.short,
					Author:   m.author,
					Date:     m.when,
					LineText: strings.TrimPrefix(srcLines[j], "\t"),
					Boundary: boundary,
				})
				j++
			} else {
				break
			}
		}
		i = j
	}
	return result
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			continue
		}
		return false
	}
	return len(s) >= 7
}
