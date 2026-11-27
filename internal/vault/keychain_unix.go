//go:build !windows

package vault

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// keychainAvailable 检测平台安全存储可用性
// macOS: security CLI；Linux: secret-tool (libsecret)；其他: 降级加密文件
func keychainAvailable(dataDir string) (bool, string) {
	switch runtime.GOOS {
	case "darwin":
		if _, err := exec.LookPath("security"); err == nil {
			return true, ""
		}
		return false, "未找到 macOS security 工具，主密钥降级为本地加密文件存储"
	case "linux":
		if _, err := exec.LookPath("secret-tool"); err == nil {
			return true, ""
		}
		return false, "未安装 libsecret (secret-tool)，主密钥降级为本地加密文件存储"
	}
	return false, "当前平台无系统密钥库，主密钥降级为本地加密文件存储"
}

const service = "gitool.masterkey"
const account = "master"

func secItemSet(key []byte) error {
	hexKey := fmt.Sprintf("%x", key)
	switch runtime.GOOS {
	case "darwin":
		return runCmd("security", "add-generic-password", "-U",
			"-s", service, "-a", account, "-w", hexKey)
	case "linux":
		return runCmd("secret-tool", "store", "--label=gitool master key",
			"application", "gitool", "account", account, "--unset", "-", "-w", hexKey)
	}
	return errors.New("unsupported")
}

func secItemGet() ([]byte, error) {
	switch runtime.GOOS {
	case "darwin":
		out, err := runCmdOut("security", "find-generic-password", "-s", service, "-a", account, "-w")
		if err != nil {
			return nil, err
		}
		return decodeHex(strings.TrimSpace(out))
	case "linux":
		out, err := runCmdOut("secret-tool", "lookup", "application", "gitool", "account", account)
		if err != nil {
			return nil, err
		}
		return decodeHex(strings.TrimSpace(out))
	}
	return nil, errors.New("unsupported")
}

func decodeHex(s string) ([]byte, error) {
	return hexDecode(s)
}

// marker 写入 master.bin 的占位内容：真实主密钥存于系统密钥库
var marker = []byte("gitool:keychain:v1")

// keychainProtect 主密钥写入系统密钥库（macOS/Linux CLI 方式），文件仅留占位
func keychainProtect(plain []byte) ([]byte, error) {
	if err := secItemSet(plain); err != nil {
		return nil, err
	}
	return marker, nil
}

func keychainUnprotect(data []byte) ([]byte, error) {
	if string(data) == string(marker) {
		return secItemGet()
	}
	// 兼容：旧版本直接存明文密钥
	return data, nil
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}

func runCmdOut(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return string(out), err
}

func hexDecode(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, errors.New("bad hex")
	}
	b := make([]byte, len(s)/2)
	for i := 0; i < len(b); i++ {
		hi := hexVal(s[2*i])
		lo := hexVal(s[2*i+1])
		b[i] = hi<<4 | lo
	}
	return b, nil
}

func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}

var _ = os.MkdirAll
var _ = filepath.Join
