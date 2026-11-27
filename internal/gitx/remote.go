package gitx

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitool/internal/dto"
)

// RemoteList 远程列表
func RemoteList(ctx context.Context, root string, lastSyncFn func(string) int64) ([]dto.RemoteInfo, error) {
	out, err := RunOut(ctx, root, "remote", "-v")
	if err != nil {
		return []dto.RemoteInfo{}, err
	}
	fetchURLs := map[string]string{}
	pushURLs := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		name, url, kind := parts[0], parts[1], strings.Trim(parts[2], "()")
		if kind == "fetch" {
			fetchURLs[name] = url
		} else {
			pushURLs[name] = url
		}
	}
	list := []dto.RemoteInfo{}
	for name, url := range fetchURLs {
		proto, host := ParseURLProto(url)
		list = append(list, dto.RemoteInfo{
			Name:     name,
			FetchURL: url,
			PushURL:  orElse(pushURLs[name], url),
			Protocol: proto,
			Host:     host,
			LastSync: lastSyncFn(name),
		})
	}
	return list, nil
}

func orElse(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ParseURLProto 解析远程 URL 的协议与主机
// 支持 https://、ssh://、git@host:path（SCP 风格）、file://、本地路径
func ParseURLProto(url string) (string, string) {
	u := strings.TrimSpace(url)
	lower := strings.ToLower(u)
	switch {
	case strings.HasPrefix(lower, "https://"):
		return "https", hostOf(u[8:])
	case strings.HasPrefix(lower, "http://"):
		return "http", hostOf(u[7:])
	case strings.HasPrefix(lower, "ssh://"):
		rest := u[6:]
		// ssh://[user@]host[:port]/path
		rest = strings.TrimPrefix(rest, "/")
		if i := strings.Index(rest, "@"); i >= 0 {
			rest = rest[i+1:]
		}
		return "ssh", hostOf(rest)
	case strings.HasPrefix(lower, "git://"):
		return "git", hostOf(u[7:])
	case strings.HasPrefix(lower, "file://"):
		return "file", ""
	}
	// SCP 风格: user@host:path
	if i := strings.Index(u, "@"); i > 0 {
		if j := strings.Index(u[i:], ":"); j > 0 {
			return "ssh", u[i+1 : i+j]
		}
	}
	return "local", ""
}

func hostOf(s string) string {
	if i := strings.IndexAny(s, "/:"); i >= 0 {
		return s[:i]
	}
	return s
}

// RemoteAdd 添加远程
func RemoteAdd(ctx context.Context, root, name, url string) error {
	_, err := RunOut(ctx, root, "remote", "add", name, url)
	return err
}

// RemoteSetURL 修改 URL
func RemoteSetURL(ctx context.Context, root, name, url string) error {
	_, err := RunOut(ctx, root, "remote", "set-url", name, url)
	return err
}

// RemoteRename 重命名
func RemoteRename(ctx context.Context, root, oldName, newName string) error {
	_, err := RunOut(ctx, root, "remote", "rename", oldName, newName)
	return err
}

// RemoteRemove 删除
func RemoteRemove(ctx context.Context, root, name string) error {
	_, err := RunOut(ctx, root, "remote", "remove", name)
	return err
}

// RemotePrunePreview 预览将被清理的失效远程跟踪分支
func RemotePrunePreview(ctx context.Context, root, name string) ([]dto.PrunePreviewEntry, error) {
	out, err := RunOut(ctx, root, "remote", "prune", name, "--dry-run")
	if err != nil {
		return []dto.PrunePreviewEntry{}, err
	}
	entries := []dto.PrunePreviewEntry{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "would prune") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				entries = append(entries, dto.PrunePreviewEntry{Branch: fields[len(fields)-1]})
			}
		}
	}
	return entries, nil
}

// RemotePrune 执行清理
func RemotePrune(ctx context.Context, root, name string) error {
	_, err := RunOut(ctx, root, "remote", "prune", name)
	return err
}

// ---------------------------------------------------------------- 标签

// TagList 标签列表
func TagList(ctx context.Context, root string) ([]dto.TagInfo, error) {
	out, err := RunOut(ctx, root,
		"for-each-ref", "refs/tags", "--sort=-creatordate",
		"--format=%(refname:short)\x1f%(objecttype)\x1f%(objectname:short)\x1f%(*objectname:short)\x1f%(creatordate:unix)\x1f%(contents:subject)")
	if err != nil {
		return []dto.TagInfo{}, err
	}
	tags := []dto.TagInfo{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x1f")
		if len(f) < 6 {
			continue
		}
		t := dto.TagInfo{
			Name:      f[0],
			Annotated: f[1] == "tag",
			Hash:      f[2],
			Commit:    orElse(f[3], f[2]),
			When:      int64(atoi(f[4])),
			Subject:   f[5],
		}
		tags = append(tags, t)
	}
	return tags, nil
}

// TagCreate 创建标签（annotated=true 时 message 必填）
func TagCreate(ctx context.Context, root, name, ref, message string, annotated bool) error {
	if ref == "" {
		ref = "HEAD"
	}
	var err error
	if annotated {
		_, err = RunOut(ctx, root, "tag", "-a", name, "-m", message, ref)
	} else {
		_, err = RunOut(ctx, root, "tag", name, ref)
	}
	return err
}

// TagPush 推送标签（单个或全部）
func TagPush(ctx context.Context, root, remote, name string, all bool) error {
	if all {
		_, err := RunOut(ctx, root, "push", remote, "--tags")
		return err
	}
	_, err := RunOut(ctx, root, "push", remote, name)
	return err
}

// TagDelete 删除本地标签
func TagDelete(ctx context.Context, root, name string) error {
	_, err := RunOut(ctx, root, "tag", "-d", name)
	return err
}

// TagDeleteRemote 删除远程标签（高危）
func TagDeleteRemote(ctx context.Context, root, remote, name string) error {
	_, err := RunOut(ctx, root, "push", remote, "--delete", name)
	return err
}

// TagCheckout 检出标签（进入分离头指针）
func TagCheckout(ctx context.Context, root, name string) error {
	_, err := RunOut(ctx, root, "checkout", name)
	return err
}

// ---------------------------------------------------------------- 暂存草稿

// StashPush 创建草稿
func StashPush(ctx context.Context, root, message string, includeUntracked bool) error {
	args := []string{"stash", "push"}
	if includeUntracked {
		args = append(args, "-u")
	}
	if message != "" {
		args = append(args, "-m", message)
	}
	out, err := RunOut(ctx, root, args...)
	if err != nil {
		return err
	}
	if strings.Contains(out, "No local changes to save") {
		return fmt.Errorf("没有可暂存的本地更改")
	}
	return nil
}

// StashList 草稿列表
func StashList(ctx context.Context, root string) ([]dto.StashInfo, error) {
	out, err := RunOut(ctx, root, "stash", "list", "--format=%gd%x00%gs%x00%at")
	if err != nil {
		return []dto.StashInfo{}, nil
	}
	list := []dto.StashInfo{}
	for _, line := range strings.Split(out, "\x01") {
		line = strings.Trim(line, "\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x00")
		if len(f) < 3 {
			continue
		}
		idx := 0
		if i := strings.Index(f[0], "@{"); i >= 0 {
			idx = atoi(strings.TrimSuffix(strings.TrimPrefix(f[0][i:], "@{"), "}"))
		}
		subject := f[1]
		branch := ""
		if strings.HasPrefix(subject, "WIP on ") {
			rest := strings.TrimPrefix(subject, "WIP on ")
			if c := strings.Index(rest, ":"); c > 0 {
				branch = rest[:c]
			}
		} else if strings.HasPrefix(subject, "On ") {
			rest := strings.TrimPrefix(subject, "On ")
			if c := strings.Index(rest, ":"); c > 0 {
				branch = rest[:c]
				subject = strings.TrimSpace(rest[c+1:])
			}
		}
		st := dto.StashInfo{Index: idx, Message: subject, Branch: branch, When: int64(atoi(f[2]))}

		// 文件统计
		numOut, e := RunOut(ctx, root, "stash", "show", fmt.Sprintf("stash@{%d}", idx), "--numstat")
		if e == nil {
			for _, l := range strings.Split(numOut, "\n") {
				l = strings.TrimRight(l, "\r")
				if l == "" {
					continue
				}
				parts := strings.Split(l, "\t")
				if len(parts) >= 3 {
					st.Files++
					if parts[0] != "-" {
						st.Adds += atoi(parts[0])
					} else {
						st.Adds++
					}
					if parts[1] != "-" {
						st.Dels += atoi(parts[1])
					} else {
						st.Dels++
					}
					st.FilePaths = append(st.FilePaths, parts[2])
				}
			}
		}
		list = append(list, st)
	}
	return list, nil
}

// StashApply 应用草稿（pop 时同时删除）
func StashApply(ctx context.Context, root string, index int, pop bool) error {
	ref := fmt.Sprintf("stash@{%d}", index)
	var err error
	if pop {
		_, err = RunOut(ctx, root, "stash", "pop", ref)
	} else {
		_, err = RunOut(ctx, root, "stash", "apply", ref)
	}
	return err
}

// StashDrop 删除草稿
func StashDrop(ctx context.Context, root string, index int) error {
	_, err := RunOut(ctx, root, "stash", "drop", fmt.Sprintf("stash@{%d}", index))
	return err
}

// StashClear 清空全部草稿
func StashClear(ctx context.Context, root string) error {
	_, err := RunOut(ctx, root, "stash", "clear")
	return err
}

var _ = time.Now
