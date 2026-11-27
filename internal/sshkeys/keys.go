// Package sshkeys SSH 密钥全生命周期管理（PRD 3.2）。
// 私钥文件固定在 ~/.ssh 目录，工具不复制私钥内容；仅维护登记簿。
package sshkeys

import (
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gitool/internal/appdata"
	"gitool/internal/dto"
	"gitool/internal/sysutil"
	"gitool/internal/vault"
)

// Manager SSH 密钥管理器
type Manager struct {
	Store *appdata.Store
	Vault *vault.Vault
}

// NewManager 创建
func NewManager(store *appdata.Store, v *vault.Vault) *Manager {
	return &Manager{Store: store, Vault: v}
}

func sshDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ssh")
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// ListKeys 密钥列表
func (m *Manager) ListKeys() []dto.SSHKeyInfo {
	recs := m.Store.ListSSHKeys()
	out := []dto.SSHKeyInfo{}
	for _, r := range recs {
		k := dto.SSHKeyInfo{
			ID: r.ID, Name: r.Name, Path: r.Path, Algo: r.Algo,
			Comment: r.Comment, CreatedAt: r.CreatedAt, HasPassphrase: r.HasPassphrase,
		}
		// 读取公钥内容
		if data, err := os.ReadFile(r.Path + ".pub"); err == nil {
			k.PubKey = strings.TrimSpace(string(data))
		}
		out = append(out, k)
	}
	return out
}

// GenerateKey 生成密钥对（PRD：ssh-keygen -t ed25519 -C <注释> -f <路径>，口令可选）
func (m *Manager) GenerateKey(name, algo, comment, passphrase string) (dto.SSHKeyInfo, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "gitool_" + newID()
	}
	// 名称合法性
	if !keyNameRe.MatchString(name) {
		return dto.SSHKeyInfo{}, fmt.Errorf("密钥名称仅允许字母、数字、下划线与连字符")
	}
	if algo != "ed25519" && algo != "rsa" {
		return dto.SSHKeyInfo{}, fmt.Errorf("算法仅支持 ed25519 或 rsa")
	}
	dir := sshDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return dto.SSHKeyInfo{}, err
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err == nil {
		return dto.SSHKeyInfo{}, fmt.Errorf("同名密钥文件已存在于 %s", path)
	}
	args := []string{"-t", algo}
	if algo == "rsa" {
		args = append(args, "-b", "4096")
	}
	args = append(args, "-C", comment, "-f", path)
	if passphrase != "" {
		args = append(args, "-N", passphrase)
	} else {
		args = append(args, "-N", "")
	}
	gen := exec.Command("ssh-keygen", args...)
	sysutil.HideConsole(gen)
	out, err := gen.CombinedOutput()
	if err != nil {
		return dto.SSHKeyInfo{}, fmt.Errorf("ssh-keygen 失败: %s", strings.TrimSpace(string(out)))
	}
	// 权限 600（类 Unix 有效，Windows 由用户目录 ACL 保护）
	_ = os.Chmod(path, 0o600)

	rec := appdata.SSHKeyRecord{
		ID:            newID(),
		Name:          name,
		Path:          path,
		Algo:          algo,
		Comment:       comment,
		CreatedAt:     time.Now().Unix(),
		HasPassphrase: passphrase != "",
	}
	m.Store.AddSSHKey(rec)
	if passphrase != "" {
		_ = m.Vault.SetSSHKeyPassphrase(rec.ID, passphrase)
	}
	return m.keyToInfo(rec), nil
}

// ImportKey 导入已有密钥（仅登记路径，不复制私钥内容）
func (m *Manager) ImportKey(name, path string) (dto.SSHKeyInfo, error) {
	path = filepath.Clean(path)
	if _, err := os.Stat(path); err != nil {
		return dto.SSHKeyInfo{}, fmt.Errorf("私钥文件不存在: %s", path)
	}
	if _, err := os.Stat(path + ".pub"); err != nil {
		return dto.SSHKeyInfo{}, fmt.Errorf("未找到对应公钥文件 %s.pub（请先通过 ssh-keygen -y 生成）", path)
	}
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	algo := detectAlgo(path + ".pub")
	rec := appdata.SSHKeyRecord{
		ID:        newID(),
		Name:      name,
		Path:      path,
		Algo:      algo,
		Comment:   "",
		CreatedAt: time.Now().Unix(),
	}
	m.Store.AddSSHKey(rec)
	return m.keyToInfo(rec), nil
}

// SaveKeyPassphrase 保存私钥口令（加密存储，内存注入）
func (m *Manager) SaveKeyPassphrase(keyID, passphrase string) error {
	if err := m.Vault.SetSSHKeyPassphrase(keyID, passphrase); err != nil {
		return err
	}
	m.Store.UpdateSSHKey(keyID, func(r *appdata.SSHKeyRecord) {
		r.HasPassphrase = passphrase != ""
	})
	return nil
}

// DeleteKey 删除密钥（可同时删除文件，需前端确认）
func (m *Manager) DeleteKey(id string, deleteFiles bool) error {
	return m.Store.RemoveSSHKey(id, deleteFiles)
}

// TestConnection 连接测试（ssh -T git@host）
func (m *Manager) TestConnection(keyID, host string) (string, error) {
	if host == "" {
		return "", fmt.Errorf("主机不能为空")
	}
	rec := m.Store.FindSSHKey(keyID)
	sshArgs := []string{
		"-o", "BatchMode=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "ConnectTimeout=12",
	}
	if rec != nil {
		sshArgs = append(sshArgs, "-i", rec.Path, "-o", "IdentitiesOnly=yes")
	}
	sshArgs = append(sshArgs, "-T", "git@"+host)
	cmd := exec.Command("ssh", sshArgs...)
	sysutil.HideConsole(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	cmd.Stdout = nil
	err := cmd.Run()
	output := stderr.String()
	// ssh -T 成功的标志也在 stderr 且退出码可能非 0
	if strings.Contains(output, "successfully authenticated") ||
		strings.Contains(output, "Welcome to") ||
		strings.Contains(output, "Hi ") {
		return strings.TrimSpace(output), nil
	}
	if err != nil {
		return output, fmt.Errorf("%s", strings.TrimSpace(output))
	}
	return output, nil
}

func (m *Manager) keyToInfo(r appdata.SSHKeyRecord) dto.SSHKeyInfo {
	k := dto.SSHKeyInfo{
		ID: r.ID, Name: r.Name, Path: r.Path, Algo: r.Algo,
		Comment: r.Comment, CreatedAt: r.CreatedAt, HasPassphrase: r.HasPassphrase,
	}
	if data, err := os.ReadFile(r.Path + ".pub"); err == nil {
		k.PubKey = strings.TrimSpace(string(data))
	}
	return k
}

func detectAlgo(pubPath string) string {
	data, err := os.ReadFile(pubPath)
	if err != nil {
		return ""
	}
	first := strings.TrimSpace(strings.SplitN(string(data), " ", 2)[0])
	switch first {
	case "ssh-ed25519":
		return "ed25519"
	case "ssh-rsa":
		return "rsa"
	default:
		return first
	}
}

var keyNameRe = regexp.MustCompile(`^[A-Za-z0-9_\-.]+$`)
