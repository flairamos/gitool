package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// GitignoreTemplates 内置 .gitignore 模板片段
var GitignoreTemplates = map[string][]string{
	"Node.js": {
		"node_modules/", "dist/", "build/", "*.log", ".env", ".env.*",
		"npm-debug.log*", "yarn-debug.log*", "yarn-error.log*", ".pnpm-debug.log*",
		"coverage/", ".DS_Store", "Thumbs.db",
	},
	"Python": {
		"__pycache__/", "*.py[cod]", "*.egg-info/", "dist/", "build/",
		".venv/", "venv/", "env/", "*.egg", ".pytest_cache/", ".mypy_cache/",
		".coverage", "htmlcov/", ".env", ".DS_Store",
	},
	"Java": {
		"target/", "*.class", "*.jar", "*.war", "*.ear", "build/",
		".gradle/", ".idea/", "*.iml", "out/", ".DS_Store", "hs_err_pid*",
	},
	"Go": {
		"*.exe", "*.exe~", "*.test", "*.out", "dist/", "vendor/",
		".env", ".DS_Store",
	},
	"C/C++": {
		"*.o", "*.obj", "*.so", "*.dylib", "*.dll", "*.exe", "*.out",
		"build/", "bin/", "obj/", "cmake-build-*/", ".idea/", ".vscode/",
	},
	"Rust": {
		"target/", "Cargo.lock", "*.pdb", ".env", ".DS_Store",
	},
	"macOS": {
		".DS_Store", "._*", ".Spotlight-V100", ".Trashes", ".AppleDouble",
	},
	"Windows": {
		"Thumbs.db", "Thumbs.db:encryptable", "ehthumbs.db", "Desktop.ini",
		"$RECYCLE.BIN/", "*.lnk",
	},
	"IDE (VSCode)": {
		".vscode/*", "!.vscode/settings.json", "!.vscode/tasks.json",
		"!.vscode/launch.json", "history/",
	},
	"IDE (JetBrains)": {
		".idea/", "*.iml", "*.ipr", "*.iws", "out/",
	},
}

// IgnoreRulePreview 计算 .gitignore 新增规则对未跟踪文件的命中预览。
// 纯本地匹配实现（预览用途）；实际忽略行为仍以真实 .gitignore 为准。
func IgnoreRulePreview(repoRoot, newRule string, maxFiles int) []string {
	rules := ParseIgnoreRules([]string{newRule})
	if len(rules) == 0 {
		return []string{}
	}
	var hits []string
	count := 0
	filepath.Walk(repoRoot, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(repoRoot, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		// 跳过 .git 与已忽略目录
		if rel == ".git" || strings.HasPrefix(rel, ".git/") {
			return filepath.SkipDir
		}
		if info.IsDir() {
			if matchIgnore(rules, rel, true) {
				hits = append(hits, rel+"/")
				count++
				return filepath.SkipDir
			}
			if count >= maxFiles {
				return filepath.SkipAll
			}
			return nil
		}
		if matchIgnore(rules, rel, false) {
			hits = append(hits, rel)
			count++
			if count >= maxFiles {
				return filepath.SkipAll
			}
		}
		return nil
	})
	if hits == nil {
		hits = []string{}
	}
	return hits
}

// CheckIgnoreFiles 对一组路径执行 git check-ignore -v，返回命中的规则
func CheckIgnoreFiles(ctx context.Context, root string, paths []string) map[string]string {
	res := map[string]string{}
	for i := 0; i < len(paths); i += 100 {
		end := i + 100
		if end > len(paths) {
			end = len(paths)
		}
		args := append([]string{"check-ignore", "-v", "--"}, paths[i:end]...)
		out, err := RunOut(ctx, root, args...)
		if err != nil {
			continue // 无命中时退出码为 1
		}
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimRight(line, "\r")
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, ":", 4)
			if len(parts) == 4 {
				res[parts[3]] = parts[0] + ":" + parts[2]
			} else if len(parts) == 2 {
				res[parts[1]] = parts[0]
			}
		}
	}
	return res
}

// ---------------------------------------------------------------- 纯本地 gitignore 匹配器（预览用）

type ignoreRule struct {
	negate   bool
	dirOnly  bool
	anchored bool
	segments []segPattern
	raw      string
}

type segPattern struct {
	pattern string // 单段通配（* ? [...] 不跨 /）
}

// ParseIgnoreRules 解析规则行列表
func ParseIgnoreRules(lines []string) []ignoreRule {
	var rules []ignoreRule
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		r := ignoreRule{raw: line}
		if strings.HasPrefix(line, "!") {
			r.negate = true
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			r.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if strings.HasPrefix(line, "/") {
			r.anchored = true
			line = line[1:]
		} else if strings.Contains(line, "/") {
			// 中间含 / 同样锚定
			r.anchored = true
		}
		for _, seg := range strings.Split(line, "/") {
			if seg == "" {
				continue
			}
			r.segments = append(r.segments, segPattern{pattern: seg})
		}
		if len(r.segments) > 0 {
			rules = append(rules, r)
		}
	}
	return rules
}

// matchIgnore 最后一条匹配的规则生效（否定规则重新包含）
func matchIgnore(rules []ignoreRule, path string, isDir bool) bool {
	matched := false
	for _, r := range rules {
		if ruleMatches(r, path, isDir) {
			matched = !r.negate
		}
	}
	return matched
}

func ruleMatches(r ignoreRule, path string, isDir bool) bool {
	if r.dirOnly && !isDir {
		// 目录专属规则：路径位于该目录下也算命中
		if !matchPath(r.segments, path, true) {
			return false
		}
		return true
	}
	if matchPath(r.segments, path, isDir) {
		return true
	}
	// 未锚定规则可命中路径的任意后缀段
	if !r.anchored {
		segs := strings.Split(path, "/")
		for i := 1; i < len(segs); i++ {
			if matchPath(r.segments, strings.Join(segs[i:], "/"), isDir) {
				return true
			}
		}
	}
	return false
}

// matchPath 支持规则中的 "**" 跨段
func matchPath(segs []segPattern, path string, isDir bool) bool {
	pathSegs := strings.Split(path, "/")
	return matchSegs(segs, 0, pathSegs, 0)
}

func matchSegs(pat []segPattern, pi int, path []string, si int) bool {
	if pi == len(pat) {
		return si == len(path)
	}
	p := pat[pi].pattern
	if p == "**" {
		// 匹配零段或多段
		for k := si; k <= len(path); k++ {
			if matchSegs(pat, pi+1, path, k) {
				return true
			}
		}
		return false
	}
	if si >= len(path) {
		return false
	}
	if matchSegment(p, path[si]) {
		return matchSegs(pat, pi+1, path, si+1)
	}
	return false
}

// matchSegment 单段通配匹配（* ? [...]，不跨 /）
func matchSegment(pattern, s string) bool {
	// 简单回溯实现
	return globMatch(pattern, s)
}

func globMatch(pattern, s string) bool {
	pi, si := 0, 0
	starP, starS := -1, -1
	for si < len(s) {
		if pi < len(pattern) {
			c := pattern[pi]
			switch c {
			case '*':
				starP = pi
				starS = si
				pi++
				continue
			case '?':
				pi++
				si++
				continue
			case '[':
				if close := strings.IndexByte(pattern[pi:], ']'); close > 1 {
					if matchClass(pattern[pi+1:pi+close], s[si]) {
						pi += close + 1
						si++
						continue
					}
					// 匹配失败走回溯
					if starP >= 0 {
						starS++
						si = starS
						pi = starP + 1
						continue
					}
					return false
				}
			}
			if c == '\\' && pi+1 < len(pattern) {
				pi++
				c = pattern[pi]
			}
			if c == s[si] {
				pi++
				si++
				continue
			}
		} else if pi < len(pattern) && pattern[pi] == '*' {
			pi++
			continue
		}
		if starP >= 0 {
			starS++
			si = starS
			pi = starP + 1
			continue
		}
		return false
	}
	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}
	return pi == len(pattern)
}

func matchClass(class string, c byte) bool {
	negate := false
	if strings.HasPrefix(class, "!") || strings.HasPrefix(class, "^") {
		negate = true
		class = class[1:]
	}
	matched := false
	for i := 0; i < len(class); i++ {
		if i+2 < len(class) && class[i+1] == '-' {
			if c >= class[i] && c <= class[i+2] {
				matched = true
			}
			i += 2
			continue
		}
		if class[i] == c {
			matched = true
		}
	}
	if negate {
		return !matched
	}
	return matched
}
