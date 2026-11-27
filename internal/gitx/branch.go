package gitx

import (
	"context"
	"strings"

	"gitool/internal/dto"
)

// BranchList 读取本地与远程分支（for-each-ref 结构化输出）
func BranchList(ctx context.Context, root string) (dto.BranchList, error) {
	bl := dto.BranchList{Local: []dto.BranchInfo{}, Remote: []dto.RemoteBranchInfo{}}

	// 当前分支
	headOut, err := RunOut(ctx, root, "branch", "--show-current")
	if err == nil {
		bl.Current = strings.TrimSpace(headOut)
	}

	// 本地分支（for-each-ref 不支持 %x00，用单元分隔符 \x1f 切分）
	out, err := RunOut(ctx, root,
		"for-each-ref", "refs/heads",
		"--format=%(refname:short)\x1f%(HEAD)\x1f%(upstream:short)\x1f%(upstream:track)\x1f%(objectname:short)\x1f%(contents:subject)")
	if err != nil {
		return bl, err
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x1f")
		b := dto.BranchInfo{}
		if len(f) > 0 {
			b.Name = f[0]
		}
		if len(f) > 1 {
			b.Current = f[1] == "*"
		}
		if len(f) > 2 {
			b.Upstream = f[2]
		}
		if len(f) > 3 {
			b.Ahead, b.Behind = parseTrack(strings.Trim(f[3], "[]"))
		}
		if len(f) > 4 {
			b.Head = f[4]
		}
		if len(f) > 5 {
			b.Subject = f[5]
		}
		bl.Local = append(bl.Local, b)
	}

	// 远程跟踪分支
	out2, err2 := RunOut(ctx, root,
		"for-each-ref", "refs/remotes",
		"--format=%(refname:short)\x1f%(objectname:short)\x1f%(contents:subject)")
	if err2 == nil {
		for _, line := range strings.Split(out2, "\n") {
			line = strings.TrimRight(line, "\r")
			if strings.TrimSpace(line) == "" {
				continue
			}
			f := strings.Split(line, "\x1f")
			if len(f) < 3 {
				continue
			}
			name := f[0]
			// 过滤 origin/HEAD 这类符号引用
			if strings.HasSuffix(name, "/HEAD") {
				continue
			}
			parts := strings.SplitN(name, "/", 2)
			rb := dto.RemoteBranchInfo{Name: name, Head: f[1], Subject: f[2]}
			if len(parts) == 2 {
				rb.Remote = parts[0]
				rb.Short = parts[1]
			}
			bl.Remote = append(bl.Remote, rb)
		}
	}
	return bl, nil
}

// CreateBranch 创建分支（可选起点/立即切换/上游）
func CreateBranch(ctx context.Context, root, name, startPoint string, checkout bool, upstream string) error {
	if checkout {
		args := []string{"switch", "-c", name}
		if startPoint != "" {
			args = append(args, startPoint)
		}
		if _, err := RunOut(ctx, root, args...); err != nil {
			return err
		}
	} else {
		args := []string{"branch", name}
		if startPoint != "" {
			args = append(args, startPoint)
		}
		if _, err := RunOut(ctx, root, args...); err != nil {
			return err
		}
	}
	if upstream != "" {
		_, err := RunOut(ctx, root, "branch", "-u", upstream, name)
		return err
	}
	return nil
}

// SwitchBranch 切换分支
func SwitchBranch(ctx context.Context, root, name string) error {
	_, err := RunOut(ctx, root, "switch", name)
	return err
}

// RenameBranch 重命名
func RenameBranch(ctx context.Context, root, oldName, newName string) error {
	_, err := RunOut(ctx, root, "branch", "-m", oldName, newName)
	return err
}

// DeleteBranch 删除本地分支（force 时 -D）
func DeleteBranch(ctx context.Context, root, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := RunOut(ctx, root, "branch", flag, name)
	return err
}

// BranchMerged 判断分支是否已合并（用于 UI 分级）
func BranchMerged(ctx context.Context, root, name string) bool {
	_, err := RunOut(ctx, root, "merge-base", "--is-ancestor", name, "HEAD")
	return err == nil
}

// CheckoutRef 检出任意引用（提交/标签/远程分支）—— 可能分离头指针
func CheckoutRef(ctx context.Context, root, ref string) error {
	_, err := RunOut(ctx, root, "checkout", ref)
	return err
}

// IsDetached 当前是否分离头指针
func IsDetached(ctx context.Context, root string) bool {
	out, err := RunOut(ctx, root, "branch", "--show-current")
	return err == nil && strings.TrimSpace(out) == ""
}
