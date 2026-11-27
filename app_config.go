package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitool/internal/auth"
	"gitool/internal/dto"
	"gitool/internal/gitx"
)

// ---------------------------------------------------------------- Git 配置管理（PRD 3.3）

// GetConfigList 三级配置合并展示
func (a *App) GetConfigList() (dto.ConfigList, error) {
	root, _ := a.repo()
	system, global, local := gitx.GetConfigMaps(a.ctx, root)
	cl := dto.ConfigList{Global: []dto.ConfigEntry{}, Local: []dto.ConfigEntry{}, System: []dto.ConfigEntry{}}

	for k, v := range system {
		cl.System = append(cl.System, dto.ConfigEntry{Key: k, Value: v, Scope: "SYSTEM", Active: v})
	}
	// 全局：生效值 = local 覆盖后的
	for k, v := range global {
		active := v
		if lv, ok := local[k]; ok {
			active = lv
		}
		cl.Global = append(cl.Global, dto.ConfigEntry{Key: k, Value: v, Scope: "GLOBAL", Active: active})
	}
	// 本地
	for k, v := range local {
		active := v
		if gv, ok := global[k]; ok && active == gv {
			// 与全局一致——仍然标注 LOCAL 来源
			_ = gv
		}
		cl.Local = append(cl.Local, dto.ConfigEntry{Key: k, Value: v, Scope: "LOCAL", Active: active})
	}
	sortEntries(cl.System)
	sortEntries(cl.Global)
	sortEntries(cl.Local)
	return cl, nil
}

func sortEntries(es []dto.ConfigEntry) {
	for i := 1; i < len(es); i++ {
		for j := i; j > 0 && es[j].Key < es[j-1].Key; j-- {
			es[j], es[j-1] = es[j-1], es[j]
		}
	}
}

// SetConfig 写入配置
func (a *App) SetConfig(key, value, scope string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if scope != "global" && scope != "local" {
		return fmt.Errorf("作用域必须为 global 或 local")
	}
	return gitx.ConfigSet(a.ctx, root, scope, key, value)
}

// UnsetConfig 删除配置
func (a *App) UnsetConfig(key, scope string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if scope != "global" && scope != "local" {
		return fmt.Errorf("作用域必须为 global 或 local")
	}
	return gitx.ConfigUnset(a.ctx, root, scope, key)
}

// GetCommonConfigKeys 常用配置键
func (a *App) GetCommonConfigKeys() []dto.CommonConfigKey {
	return []dto.CommonConfigKey{
		{Key: "user.name", Desc: "提交作者姓名 / Commit author name"},
		{Key: "user.email", Desc: "提交作者邮箱 / Commit author email"},
		{Key: "init.defaultBranch", Desc: "默认分支名 / Default branch name"},
		{Key: "pull.rebase", Desc: "拉取策略（true=rebase） / Pull strategy"},
		{Key: "core.autocrlf", Desc: "换行符转换 / Line ending conversion"},
		{Key: "core.editor", Desc: "默认编辑器 / Default editor"},
		{Key: "http.proxy", Desc: "HTTP 代理 / HTTP proxy"},
		{Key: "https.proxy", Desc: "HTTPS 代理 / HTTPS proxy"},
		{Key: "push.default", Desc: "推送行为 / Push behavior"},
		{Key: "fetch.prune", Desc: "获取时自动清理（true） / Auto prune on fetch"},
		{Key: "commit.gpgsign", Desc: "GPG 签名提交 / Sign commits with GPG"},
		{Key: "core.ignorecase", Desc: "忽略大小写 / Ignore filename case"},
	}
}

// ---------------------------------------------------------------- 认证（PRD 3.2）

// GetCredentials 凭据列表（掩码）
func (a *App) GetCredentials() []dto.CredentialInfo {
	creds, err := a.Vault.ListCredentials()
	out := []dto.CredentialInfo{}
	for _, c := range creds {
		out = append(out, dto.CredentialInfo{
			ID:        c.ID,
			Host:      c.Host,
			Username:  auth.MaskedUsername(c.Username),
			Label:     c.Label,
			Scope:     c.Scope,
			RepoPath:  c.RepoPath,
			CreatedAt: c.CreatedAt,
			LastUsed:  c.LastUsed,
		})
	}
	_ = err
	return out
}

// SaveCredential 保存凭据（加密存储）
func (a *App) SaveCredential(host, username, password, label, scope string) (dto.CredentialInfo, error) {
	if strings.TrimSpace(host) == "" || strings.TrimSpace(username) == "" || password == "" {
		return dto.CredentialInfo{}, fmt.Errorf("主机、用户名与密码均不能为空")
	}
	repoPath := ""
	if scope == "repo" {
		root, err := a.repo()
		if err != nil {
			return dto.CredentialInfo{}, err
		}
		repoPath = root
	}
	c, err := a.Vault.AddCredential(strings.TrimSpace(host), strings.TrimSpace(username), password, label, scope, repoPath)
	if err != nil {
		return dto.CredentialInfo{}, err
	}
	return dto.CredentialInfo{
		ID: c.ID, Host: c.Host, Username: auth.MaskedUsername(c.Username),
		Label: c.Label, Scope: c.Scope, RepoPath: c.RepoPath,
		CreatedAt: c.CreatedAt, LastUsed: c.LastUsed,
	}, nil
}

// DeleteCredential 删除凭据
func (a *App) DeleteCredential(id string) error {
	return a.Vault.DeleteCredential(id)
}

// ClearCredentials 清空全部凭据（高危）
func (a *App) ClearCredentials() error {
	return a.Vault.ClearAll()
}

// GetAuthStatus 当前认证徽标状态
func (a *App) GetAuthStatus() dto.AuthStatus {
	root, err := a.repo()
	if err != nil {
		return dto.AuthStatus{Mode: "none", Source: "none"}
	}
	url := a.remoteURL(root, "")
	ov := a.repoAuthOverride(root)
	a.Auth.DefaultCredID = a.settings.DefaultCredID
	a.Auth.DefaultKeyID = a.settings.DefaultKeyID
	return a.Auth.StatusForUI(root, url, ov, a.settings)
}

// SetRepoCredentialOverride 绑定仓库专用凭据（空清除）
func (a *App) SetRepoCredentialOverride(credID string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if credID == "" {
		return gitx.ConfigUnset(a.ctx, root, "local", "gitool.credential")
	}
	return gitx.ConfigSet(a.ctx, root, "local", "gitool.credential", credID)
}

// SetRepoSSHKeyOverride 绑定仓库专用 SSH 密钥（空清除）
func (a *App) SetRepoSSHKeyOverride(keyID string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	if keyID == "" {
		return gitx.ConfigUnset(a.ctx, root, "local", "gitool.sshkey")
	}
	return gitx.ConfigSet(a.ctx, root, "local", "gitool.sshkey", keyID)
}

// GetRepoAuthOverride 读取仓库级认证覆盖
func (a *App) GetRepoAuthOverride() map[string]string {
	root, _ := a.repo()
	if root == "" {
		return map[string]string{"credential": "", "sshkey": ""}
	}
	ov := a.repoAuthOverride(root)
	return map[string]string{"credential": ov.CredID, "sshkey": ov.KeyID}
}

// ---------------------------------------------------------------- SSH 密钥管理（PRD 3.2）

// GetSSHKeys 密钥列表
func (a *App) GetSSHKeys() []dto.SSHKeyInfo {
	return a.Keys.ListKeys()
}

// GenerateSSHKey 生成密钥对（Ed25519/RSA4096，口令可选并加密保存）
func (a *App) GenerateSSHKey(name, algo, comment, passphrase string) (dto.SSHKeyInfo, error) {
	return a.Keys.GenerateKey(name, algo, comment, passphrase)
}

// ImportSSHKey 导入已有密钥（仅登记路径，不复制私钥内容）
func (a *App) ImportSSHKey(name, path string) (dto.SSHKeyInfo, error) {
	return a.Keys.ImportKey(name, path)
}

// SaveSSHKeyPassphrase 保存私钥口令（AES-256-GCM 加密存储）
func (a *App) SaveSSHKeyPassphrase(keyID, passphrase string) error {
	return a.Keys.SaveKeyPassphrase(keyID, passphrase)
}

// DeleteSSHKey 删除密钥（可选同时删除 ~/.ssh 中的文件）
func (a *App) DeleteSSHKey(id string, deleteFiles bool) error {
	return a.Keys.DeleteKey(id, deleteFiles)
}

// TestSSHConnection 连接测试（ssh -T git@host）
func (a *App) TestSSHConnection(keyID, host string) (string, error) {
	return a.Keys.TestConnection(keyID, host)
}

// ParseRemoteURL 解析远程地址（协议/主机/路径回显）
func (a *App) ParseRemoteURL(url string) map[string]string {
	proto, host := gitx.ParseURLProto(url)
	return map[string]string{
		"protocol": proto,
		"host":     host,
		"valid":    fmt.Sprint(proto == "https" || proto == "ssh" || proto == "file" || proto == "local"),
	}
}

// ---------------------------------------------------------------- .gitignore 管理（PRD 3.9）

// GetGitignoreTemplates 模板列表
func (a *App) GetGitignoreTemplates() []string {
	names := []string{}
	for k := range gitx.GitignoreTemplates {
		names = append(names, k)
	}
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	return names
}

// GetGitignoreTemplateContent 模板内容
func (a *App) GetGitignoreTemplateContent(name string) string {
	lines, ok := gitx.GitignoreTemplates[name]
	if !ok {
		return ""
	}
	return "# " + name + "\n" + strings.Join(lines, "\n")
}

// ReadGitignore 读取仓库根 .gitignore
func (a *App) ReadGitignore() string {
	root, err := a.repo()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		return ""
	}
	return string(data)
}

// WriteGitignore 写入 .gitignore
func (a *App) WriteGitignore(content string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, ".gitignore"), []byte(content), 0o644)
}

// AppendGitignore 追加忽略规则（含去重）
func (a *App) AppendGitignore(rules []string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	p := filepath.Join(root, ".gitignore")
	data, _ := os.ReadFile(p)
	content := string(data)
	changed := false
	for _, r := range rules {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if strings.Contains(content, "\n"+r+"\n") || content == r || strings.HasPrefix(content, r+"\n") {
			continue
		}
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += r + "\n"
		changed = true
	}
	if changed {
		return os.WriteFile(p, []byte(content), 0o644)
	}
	return nil
}

// PreviewIgnoreRule 规则命中预览（本地匹配实现）
func (a *App) PreviewIgnoreRule(rule string) []string {
	root, err := a.repo()
	if err != nil {
		return []string{}
	}
	return gitx.IgnoreRulePreview(root, rule, 500)
}

// UntrackFile 取消跟踪（保留本地文件）
func (a *App) UntrackFile(path string) error {
	root, err := a.repo()
	if err != nil {
		return err
	}
	_, err = gitx.RunOut(a.ctx, root, "rm", "--cached", "--", path)
	return err
}

// CheckIgnorePaths 检查路径命中的忽略规则
func (a *App) CheckIgnorePaths(paths []string) map[string]string {
	root, err := a.repo()
	if err != nil {
		return map[string]string{}
	}
	return gitx.CheckIgnoreFiles(a.ctx, root, paths)
}
