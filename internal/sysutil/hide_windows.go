//go:build windows

// Package sysutil Windows 子进程控制台窗口抑制。
// GUI 应用派生控制台程序（git/ssh/taskkill 等）时，Windows 会为其分配
// 新的控制台窗口并在任务结束时销毁——表现为一闪而过的黑色"弹窗"。
// 统一通过 CREATE_NO_WINDOW 创建标志消除。
package sysutil

import (
	"os/exec"
	"syscall"
)

// createNoWindow = CREATE_NO_WINDOW
const createNoWindow = 0x08000000

// HideConsole 隐藏子进程的控制台窗口（对 GUI 子进程无副作用）
func HideConsole(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
