// Package auth 认证解析：为每次 Git 网络操作确定生效的认证通道，
// 并通过 GIT_ASKPASS / GIT_SSH_COMMAND 在内存中注入凭据。
package auth

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitool/internal/appdata"
	"gitool/internal/dto"
	"gitool/internal/gitx"
	"gitool/internal/vault"
)

// Resolver 认证解析器
type Resolver struct {
	Vault        *vault.Vault
	Store        *appdata.Store
	Exe          string // 当前可执行文件路径（askpass 辅助进程）
	DefaultCredID string // 全局默认凭据（设置中心维护）
	DefaultKeyID  string // 全局默认 SSH 密钥
}

// Result 一次解析的结果
type Result struct {
	Mode    string   // https | ssh | none
	Env     []string // 注入环境变量
	Secrets []string // 需脱敏的明文
	Source  string   // repo | global | none
	CredID  string
	KeyID   string
}

// RepoAuthOverride 仓库级认证覆盖（来自 git config）
type RepoAuthOverride struct {
	CredID  string // gitool.credential
	KeyID   string // gitool.sshkey
}

// Resolve 为一次网络操作解析认证
func (r *Resolver) Resolve(repoPath, remoteURL string, ov RepoAuthOverride) (Result, error) {
	proto, host := gitx.ParseURLProto(remoteURL)
	switch proto {
	case "http":
		return Result{}, fmt.Errorf("检测到未加密的 http:// 远程地址，为保证传输安全已禁用，请改用 https:// 或 SSH")
	case "ssh":
		return r.resolveSSH(ov), nil
	case "https", "git":
		return r.resolveHTTPS(repoPath, host, ov)
	default:
		// 本地路径 / file://，无需认证
		return Result{Mode: "none"}, nil
	}
}

func (r *Resolver) resolveHTTPS(repoPath, host string, ov RepoAuthOverride) (Result, error) {
	credID := ov.CredID
	source := "global"
	if credID != "" {
		if _, err := r.Vault.GetCredential(credID); err != nil {
			credID = "" // 登记的凭据已失效，回退自动挑选
		} else {
			source = "repo"
		}
	}
	if credID == "" {
		source = "global"
		id, _ := r.Vault.PickCredential(repoPath, host)
		credID = id
	}
	if credID == "" && r.DefaultCredID != "" {
		if _, err := r.Vault.GetCredential(r.DefaultCredID); err == nil {
			credID = r.DefaultCredID
			source = "global"
		}
	}
	res := Result{Mode: "https", Source: source}
	if credID == "" {
		// 无凭据：交给 git 自身机制（可能失败，由 UI 引导录入）
		res.Mode = "https"
		res.Source = "none"
		return res, nil
	}
	cred, err := r.Vault.GetCredential(credID)
	if err != nil {
		return res, nil
	}
	r.Vault.TouchCredential(credID)
	exe := r.Exe
	if exe == "" {
		exe, _ = os.Executable()
	}
	res.Env = []string{
		"GIT_ASKPASS=" + exe,
		"GITOOL_ASKPASS_CHILD=1",
		"GITOOL_CRED_ID=" + credID,
	}
	res.Secrets = []string{cred.Secret}
	res.CredID = credID
	return res, nil
}

func (r *Resolver) resolveSSH(ov RepoAuthOverride) Result {
	res := Result{Mode: "ssh"}
	keyID := ov.KeyID
	source := "repo"
	if keyID == "" {
		// 默认密钥：全局默认 → 第一个登记的密钥
		keyID = r.DefaultKeyID
		source = "global"
	}
	if keyID == "" {
		keys := r.Store.ListSSHKeys()
		if len(keys) > 0 {
			keyID = keys[0].ID
		}
	}
	if keyID == "" {
		// 无登记密钥：交给系统 ssh 默认行为
		res.Env = []string{"GIT_SSH_COMMAND=ssh -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new"}
		res.Source = "none"
		return res
	}
	rec := r.Store.FindSSHKey(keyID)
	if rec == nil {
		res.Env = []string{"GIT_SSH_COMMAND=ssh -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new"}
		res.Source = "none"
		return res
	}
	sshCmd := fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new", quotePath(rec.Path))

	// 口令保护密钥：通过 SSH_ASKPASS 注入（OpenSSH ≥ 8.4）
	if rec.HasPassphrase {
		if pass, ok, _ := r.Vault.GetSSHKeyPassphrase(keyID); ok && pass != "" {
			exe := r.Exe
			if exe == "" {
				exe, _ = os.Executable()
			}
			sshCmd += " -o BatchMode=no"
			res.Env = append(res.Env,
				"SSH_ASKPASS="+exe,
				"SSH_ASKPASS_REQUIRE=force",
				"SSH_ASKPASS_REQUIRE_FORCE=1",
				"GITOOL_ASKPASS_CHILD=1",
				"GITOOL_SSH_KEY_ID="+keyID,
			)
			res.Secrets = append(res.Secrets, pass)
		}
	}
	res.Env = append(res.Env, "GIT_SSH_COMMAND="+sshCmd)
	res.KeyID = keyID
	res.Source = source
	return res
}

func quotePath(p string) string {
	if strings.ContainsAny(p, " \"'") {
		return "\"" + strings.ReplaceAll(p, "\"", "\\\"") + "\""
	}
	return p
}

// MaskedUsername 掩码用户名：zhangsan → zhang***
func MaskedUsername(u string) string {
	if u == "" {
		return ""
	}
	runes := []rune(u)
	if len(runes) <= 2 {
		return u + "***"
	}
	return string(runes[:5]) + "***"
}

// MaskSecret 掩码口令
func MaskSecret(s string) string { return "********" }

// StatusForUI 计算当前认证徽标状态
func (r *Resolver) StatusForUI(repoPath, remoteURL string, ov RepoAuthOverride, settings dto.AppSettings) dto.AuthStatus {
	if remoteURL == "" {
		return dto.AuthStatus{Mode: "none", Source: "none"}
	}
	proto, host := gitx.ParseURLProto(remoteURL)
	switch proto {
	case "http":
		return dto.AuthStatus{Mode: "http", Source: "none"}
	case "local", "file":
		return dto.AuthStatus{Mode: "local", Source: "none"}
	case "ssh":
		res := r.resolveSSH(ov)
		st := dto.AuthStatus{Mode: "ssh", Source: res.Source, KeyID: res.KeyID}
		if rec := r.Store.FindSSHKey(res.KeyID); rec != nil {
			st.KeyName = rec.Name
		}
		return st
	case "https", "git":
		res, _ := r.resolveHTTPS(repoPath, host, ov)
		st := dto.AuthStatus{Mode: "https", Source: res.Source, CredID: res.CredID}
		if cred, err := r.Vault.GetCredential(res.CredID); err == nil {
			st.CredLabel = MaskedUsername(cred.Username) + " · " + host
		}
		return st
	}
	return dto.AuthStatus{Mode: "none", Source: "none"}
}

var _ = filepath.Join
