//go:build windows

package vault

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// entropy 附加熵，绑定到 gitool
var entropy = []byte("gitool.v1.credential.master")

// keychainAvailable Windows 下 DPAPI 恒可用
func keychainAvailable(dataDir string) (bool, string) {
	return true, ""
}

// keychainProtect 用 DPAPI CryptProtectData 保护主密钥
func keychainProtect(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, errors.New("empty key")
	}
	desc, _ := windows.UTF16PtrFromString("gitool master key")
	in := &windows.DataBlob{Size: uint32(len(plain)), Data: &plain[0]}
	entropyBlob := &windows.DataBlob{Size: uint32(len(entropy)), Data: &entropy[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(in, desc, entropyBlob, 0, nil, 0x1, &out); err != nil {
		return nil, fmt.Errorf("DPAPI CryptProtectData: %w", err)
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	data := make([]byte, out.Size)
	copy(data, unsafe.Slice(out.Data, out.Size))
	return data, nil
}

// keychainUnprotect 解开 DPAPI 保护的主密钥
func keychainUnprotect(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty blob")
	}
	in := &windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	entropyBlob := &windows.DataBlob{Size: uint32(len(entropy)), Data: &entropy[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(in, nil, entropyBlob, 0, nil, 0, &out); err != nil {
		return nil, fmt.Errorf("DPAPI CryptUnprotectData: %w", err)
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	plain := make([]byte, out.Size)
	copy(plain, unsafe.Slice(out.Data, out.Size))
	return plain, nil
}
