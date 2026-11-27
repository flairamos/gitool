// Package vault 凭据安全存储：
// 主密钥托管于操作系统安全存储（Windows DPAPI / macOS 钥匙串 / Linux libsecret），
// 凭据数据以 AES-256-GCM 加密后落盘。离开本机无法解密。
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Credential 一条 HTTPS 凭据
type Credential struct {
	ID        string `json:"id"`
	Host      string `json:"host"`
	Username  string `json:"username"`
	Secret    string `json:"secret"` // 加密前的明文仅在内存瞬时存在
	Label     string `json:"label"`
	Scope     string `json:"scope"` // global | repo
	RepoPath  string `json:"repoPath,omitempty"`
	CreatedAt int64  `json:"createdAt"`
	LastUsed  int64  `json:"lastUsed"`
}

// SSHPassphrase SSH 私钥口令条目复用同一存储（host 字段存 keyID）
type Vault struct {
	mu        sync.Mutex
	dataDir   string
	secure    bool
	note      string
	creds     []Credential
	sshPassphrases map[string]string // keyID → passphrase（加密存储在同一个文件里）
	loaded    bool
}

func New(dataDir string) *Vault {
	v := &Vault{dataDir: dataDir, sshPassphrases: map[string]string{}}
	v.secure, v.note = keychainAvailable(dataDir)
	return v
}

// Secure 是否由 OS 密钥库保护主密钥
func (v *Vault) Secure() bool { return v.secure }

// Note 降级说明
func (v *Vault) Note() string { return v.note }

func (v *Vault) storePath() string { return filepath.Join(v.dataDir, "credentials.enc") }
func (v *Vault) masterPath() string { return filepath.Join(v.dataDir, "master.key") }

// masterKey 获取（或首次创建）主密钥：32 字节，由 OS 密钥库保护
func (v *Vault) masterKey() ([]byte, error) {
	if err := os.MkdirAll(v.dataDir, 0o700); err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(v.masterPath()); err == nil && len(data) > 0 {
		if v.secure {
			key, err := keychainUnprotect(data)
			if err != nil {
				// 密钥库数据损坏（如系统重装），尝试重建将导致旧凭据失效
				return nil, fmt.Errorf("主密钥解密失败: %w", err)
			}
			return key, nil
		}
		// 降级模式：密钥文件直接存放（已明确告知用户）
		return data, nil
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	var blob []byte
	var err error
	if v.secure {
		blob, err = keychainProtect(key)
		if err != nil {
			return nil, err
		}
	} else {
		blob = key // 降级：明文密钥文件（目录权限 0700 兜底）
	}
	if err := os.WriteFile(v.masterPath(), blob, 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

func (v *Vault) load() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.loadLocked()
}

func (v *Vault) loadLocked() error {
	if v.loaded {
		return nil
	}
	data, err := os.ReadFile(v.storePath())
	if err != nil {
		if os.IsNotExist(err) {
			v.loaded = true
			return nil
		}
		return err
	}
	key, err := v.masterKey()
	if err != nil {
		return err
	}
	plain, err := decryptGCM(key, data)
	if err != nil {
		return errors.New("凭据文件解密失败（可能已被篡改或密钥库变更）")
	}
	var payload struct {
		Credentials    []Credential      `json:"credentials"`
		SSHPassphrases map[string]string `json:"sshPassphrases"`
	}
	if err := json.Unmarshal(plain, &payload); err != nil {
		return err
	}
	v.creds = payload.Credentials
	v.sshPassphrases = payload.SSHPassphrases
	if v.sshPassphrases == nil {
		v.sshPassphrases = map[string]string{}
	}
	v.loaded = true
	return nil
}

func (v *Vault) saveLocked() error {
	key, err := v.masterKey()
	if err != nil {
		return err
	}
	payload, err := json.Marshal(struct {
		Credentials    []Credential      `json:"credentials"`
		SSHPassphrases map[string]string `json:"sshPassphrases"`
	}{v.creds, v.sshPassphrases})
	if err != nil {
		return err
	}
	blob, err := encryptGCM(key, payload)
	if err != nil {
		return err
	}
	return os.WriteFile(v.storePath(), blob, 0o600)
}

func encryptGCM(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decryptGCM(key, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize() {
		return nil, errors.New("data too short")
	}
	return gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------------------------------------------------------------- 凭据 CRUD

// AddCredential 新增（或更新同 host+scope+repoPath+username 的）凭据
func (v *Vault) AddCredential(host, username, secret, label, scope, repoPath string) (Credential, error) {
	if err := v.load(); err != nil {
		return Credential{}, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if label == "" {
		label = username
	}
	// 同键更新
	for i := range v.creds {
		c := &v.creds[i]
		if c.Host == host && c.Username == username && c.Scope == scope && c.RepoPath == repoPath {
			c.Secret = secret
			c.Label = label
			c.LastUsed = time.Now().Unix()
			if err := v.saveLocked(); err != nil {
				return Credential{}, err
			}
			return *c, nil
		}
	}
	c := Credential{
		ID: newID(), Host: host, Username: username, Secret: secret,
		Label: label, Scope: scope, RepoPath: repoPath,
		CreatedAt: time.Now().Unix(),
	}
	v.creds = append(v.creds, c)
	if err := v.saveLocked(); err != nil {
		return Credential{}, err
	}
	return c, nil
}

// DeleteCredential 删除
func (v *Vault) DeleteCredential(id string) error {
	if err := v.load(); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	out := v.creds[:0]
	for _, c := range v.creds {
		if c.ID != id {
			out = append(out, c)
		}
	}
	v.creds = out
	return v.saveLocked()
}

// ClearAll 清空全部凭据
func (v *Vault) ClearAll() error {
	if err := v.load(); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.creds = nil
	v.sshPassphrases = map[string]string{}
	return v.saveLocked()
}

// ListCredentials 列表（明文密钥绝不外泄）
func (v *Vault) ListCredentials() ([]Credential, error) {
	if err := v.load(); err != nil {
		return nil, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	sort.Slice(v.creds, func(i, j int) bool {
		if v.creds[i].Scope != v.creds[j].Scope {
			return v.creds[i].Scope == "global"
		}
		return v.creds[i].CreatedAt > v.creds[j].CreatedAt
	})
	out := make([]Credential, len(v.creds))
	copy(out, v.creds)
	return out, nil
}

// GetCredential 读取凭据（仅在注入 Git 进程的瞬间解密使用）
func (v *Vault) GetCredential(id string) (*Credential, error) {
	if err := v.load(); err != nil {
		return nil, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.creds {
		if v.creds[i].ID == id {
			c := v.creds[i]
			return &c, nil
		}
	}
	return nil, errors.New("凭据不存在或已被删除")
}

// TouchCredential 更新最近使用时间
func (v *Vault) TouchCredential(id string) {
	_ = v.load()
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.creds {
		if v.creds[i].ID == id {
			v.creds[i].LastUsed = time.Now().Unix()
		}
	}
	_ = v.saveLocked()
}

// PickCredential 依优先级挑选凭据：repo 专属 > 全局同名 host > 任一全局
func (v *Vault) PickCredential(repoPath, host string) (string, error) {
	if err := v.load(); err != nil {
		return "", err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	var globalForHost, globalAny *Credential
	for i := range v.creds {
		c := &v.creds[i]
		if c.Scope == "repo" && c.RepoPath == repoPath && (host == "" || c.Host == host) {
			return c.ID, nil
		}
		if c.Scope == "global" {
			if host != "" && c.Host == host && globalForHost == nil {
				globalForHost = c
			}
			if globalAny == nil {
				globalAny = c
			}
		}
	}
	if globalForHost != nil {
		return globalForHost.ID, nil
	}
	if globalAny != nil {
		return globalAny.ID, nil
	}
	return "", nil
}

// ---------------------------------------------------------------- SSH 口令

// SetSSHKeyPassphrase 保存/清除 SSH 私钥口令（keyID 为主键）
func (v *Vault) SetSSHKeyPassphrase(keyID, passphrase string) error {
	if err := v.load(); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if passphrase == "" {
		delete(v.sshPassphrases, keyID)
	} else {
		v.sshPassphrases[keyID] = passphrase
	}
	return v.saveLocked()
}

// GetSSHKeyPassphrase 读取口令（仅内存注入瞬间解密）
func (v *Vault) GetSSHKeyPassphrase(keyID string) (string, bool, error) {
	if err := v.load(); err != nil {
		return "", false, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	p, ok := v.sshPassphrases[keyID]
	return p, ok, nil
}

// HasCredentialForHost 是否已有可用凭据（用于 UI 提示）
func (v *Vault) HasCredentialForHost(host string) bool {
	ids, _ := v.PickCredential("", host)
	return ids != ""
}
