// Package appdata 应用自身数据持久化（设置、最近仓库、克隆历史、SSH 密钥登记簿、同步时间）。
// 凭据本体不在本包——见 vault 包（加密存储）。
package appdata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gitool/internal/dto"
)

// Store 应用数据目录管理器
type Store struct {
	DataDir string
	mu      sync.Mutex
}

func New(dataDir string) *Store {
	_ = os.MkdirAll(dataDir, 0o700)
	return &Store{DataDir: dataDir}
}

func (s *Store) settingsPath() string { return filepath.Join(s.DataDir, "settings.json") }
func (s *Store) recentsPath() string  { return filepath.Join(s.DataDir, "recent-repos.json") }
func (s *Store) clonesPath() string   { return filepath.Join(s.DataDir, "clone-history.json") }
func (s *Store) sshKeysPath() string  { return filepath.Join(s.DataDir, "ssh-keys.json") }
func (s *Store) syncPath() string     { return filepath.Join(s.DataDir, "sync-times.json") }

func readJSON(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, v)
}

func writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// ---------------------------------------------------------------- 设置

// DefaultSettings 默认设置
func DefaultSettings() dto.AppSettings {
	return dto.AppSettings{
		Language:      "system",
		Theme:         "dark",
		PullStrategy:  "",
		PullAutoFetch: true,
		DefaultBranch: "",
		CommandLog:    false,
	}
}

// LoadSettings 读取设置
func (s *Store) LoadSettings() (dto.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := DefaultSettings()
	if err := readJSON(s.settingsPath(), &st); err != nil {
		return DefaultSettings(), nil // 损坏则回默认
	}
	return st, nil
}

// SaveSettings 保存设置
func (s *Store) SaveSettings(st dto.AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSON(s.settingsPath(), &st)
}

// ---------------------------------------------------------------- 最近仓库

// TouchRecent 记录/前置最近仓库
func (s *Store) TouchRecent(path, branch string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []dto.RepoRecord
	_ = readJSON(s.recentsPath(), &recs)
	path = filepath.Clean(path)
	out := recs[:0]
	for _, r := range recs {
		if filepath.Clean(r.Path) != path {
			out = append(out, r)
		}
	}
	recs = append(out, dto.RepoRecord{
		Path:       path,
		Name:       filepath.Base(path),
		LastOpened: time.Now().Unix(),
		Branch:     branch,
	})
	if len(recs) > 12 {
		recs = recs[len(recs)-12:]
	}
	// 最新在前
	for i, j := 0, len(recs)-1; i < j; i, j = i+1, j-1 {
		recs[i], recs[j] = recs[j], recs[i]
	}
	_ = writeJSON(s.recentsPath(), &recs)
}

// RecentRepos 最近仓库列表（最新在前）
func (s *Store) RecentRepos() []dto.RepoRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []dto.RepoRecord
	_ = readJSON(s.recentsPath(), &recs)
	// 过滤已不存在的
	out := recs[:0]
	for _, r := range recs {
		if st, err := os.Stat(r.Path); err == nil && st.IsDir() {
			out = append(out, r)
		}
	}
	return out
}

// RemoveRecent 移除记录
func (s *Store) RemoveRecent(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []dto.RepoRecord
	_ = readJSON(s.recentsPath(), &recs)
	out := recs[:0]
	for _, r := range recs {
		if filepath.Clean(r.Path) != filepath.Clean(path) {
			out = append(out, r)
		}
	}
	_ = writeJSON(s.recentsPath(), &out)
}

// ---------------------------------------------------------------- 克隆历史

// AddCloneRecord 记录一次克隆
func (s *Store) AddCloneRecord(url, path string, shallow bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []dto.CloneRecord
	_ = readJSON(s.clonesPath(), &recs)
	recs = append(recs, dto.CloneRecord{URL: url, Path: path, When: time.Now().Unix(), Shallow: shallow})
	if len(recs) > 50 {
		recs = recs[len(recs)-50:]
	}
	// 最新在前
	for i, j := 0, len(recs)-1; i < j; i, j = i+1, j-1 {
		recs[i], recs[j] = recs[j], recs[i]
	}
	_ = writeJSON(s.clonesPath(), &recs)
}

// CloneHistory 克隆历史
func (s *Store) CloneHistory() []dto.CloneRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []dto.CloneRecord
	_ = readJSON(s.clonesPath(), &recs)
	return recs
}

// RemoveCloneRecord 删除一条克隆历史
func (s *Store) RemoveCloneRecord(index int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []dto.CloneRecord
	_ = readJSON(s.clonesPath(), &recs)
	if index < 0 || index >= len(recs) {
		return
	}
	recs = append(recs[:index], recs[index+1:]...)
	_ = writeJSON(s.clonesPath(), &recs)
}

// ---------------------------------------------------------------- SSH 密钥登记簿

// SSHKeyRecord 已登记的密钥（私钥本体仍留在 ~/.ssh，工具不复制内容）
type SSHKeyRecord struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	Algo          string `json:"algo"`
	Comment       string `json:"comment"`
	CreatedAt     int64  `json:"createdAt"`
	HasPassphrase bool   `json:"hasPassphrase"`
}

// ListSSHKeys 密钥列表
func (s *Store) ListSSHKeys() []SSHKeyRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []SSHKeyRecord
	_ = readJSON(s.sshKeysPath(), &recs)
	sort.Slice(recs, func(i, j int) bool { return recs[i].CreatedAt > recs[j].CreatedAt })
	return recs
}

// AddSSHKey 登记密钥
func (s *Store) AddSSHKey(rec SSHKeyRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []SSHKeyRecord
	_ = readJSON(s.sshKeysPath(), &recs)
	recs = append(recs, rec)
	_ = writeJSON(s.sshKeysPath(), &recs)
}

// UpdateSSHKey 更新（口令标志等）
func (s *Store) UpdateSSHKey(id string, fn func(*SSHKeyRecord)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []SSHKeyRecord
	_ = readJSON(s.sshKeysPath(), &recs)
	for i := range recs {
		if recs[i].ID == id {
			fn(&recs[i])
		}
	}
	_ = writeJSON(s.sshKeysPath(), &recs)
}

// RemoveSSHKey 移除登记（可同时删除文件）
func (s *Store) RemoveSSHKey(id string, deleteFiles bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recs []SSHKeyRecord
	_ = readJSON(s.sshKeysPath(), &recs)
	var removed *SSHKeyRecord
	out := recs[:0]
	for i := range recs {
		if recs[i].ID == id {
			r := recs[i]
			removed = &r
			continue
		}
		out = append(out, recs[i])
	}
	if err := writeJSON(s.sshKeysPath(), &out); err != nil {
		return err
	}
	if deleteFiles && removed != nil {
		_ = os.Remove(removed.Path)
		_ = os.Remove(removed.Path + ".pub")
	}
	return nil
}

// FindSSHKey 按 ID 查找
func (s *Store) FindSSHKey(id string) *SSHKeyRecord {
	recs := s.ListSSHKeys()
	for i := range recs {
		if recs[i].ID == id {
			return &recs[i]
		}
	}
	return nil
}

// ---------------------------------------------------------------- 同步时间

// SetLastSync 记录 repo+remote 的上次同步时间
func (s *Store) SetLastSync(repoPath, remote string, when int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var m map[string]map[string]int64
	_ = readJSON(s.syncPath(), &m)
	if m == nil {
		m = map[string]map[string]int64{}
	}
	key := strings.ToLower(filepath.Clean(repoPath))
	if m[key] == nil {
		m[key] = map[string]int64{}
	}
	m[key][remote] = when
	_ = writeJSON(s.syncPath(), &m)
}

// LastSync 读取上次同步时间
func (s *Store) LastSync(repoPath, remote string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var m map[string]map[string]int64
	_ = readJSON(s.syncPath(), &m)
	if m == nil {
		return 0
	}
	return m[strings.ToLower(filepath.Clean(repoPath))][remote]
}
