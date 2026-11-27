//go:build !windows

package sysutil

import "os/exec"

// HideConsole 非 Windows 平台无控制台窗口问题，空实现
func HideConsole(cmd *exec.Cmd) {}
