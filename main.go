package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"gitool/internal/vault"
)

//go:embed all:frontend/dist
var assets embed.FS

// version 应用版本
const version = "1.0.0"

func main() {
	// askpass 辅助进程模式：git 子进程通过 GIT_ASKPASS 调用本程序注入凭据。
	// 凭据在内存中解密后仅写入 stdout 管道，全程不落盘、不写日志（PRD 3.2 / 5.1）。
	if os.Getenv("GITOOL_ASKPASS_CHILD") == "1" {
		runAskpassChild()
		return
	}

	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "gitool",
		Width:     1360,
		Height:    860,
		MinWidth:  1080,
		MinHeight: 700,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 13, G: 15, B: 20, A: 1},
		Frameless:        true,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "gitool-single-instance-lock-v1",
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				// 已有实例运行时，聚焦已有窗口（避免双实例并发操作同一配置与仓库）
				app.focusWindow()
			},
		},
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			// 拖拽文件夹入窗口 → 通知前端（PRD 3.1）
			wruntime.OnFileDrop(app.ctx, func(_ int, _ int, paths []string) {
				if len(paths) > 0 {
					wruntime.EventsEmit(app.ctx, "gitool:file-drop", paths)
				}
			})
		},
		OnShutdown: app.shutdown,
		Bind:       []interface{}{app},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
			CSSDropProperty:    "--wails-drop-target",
		},
		Windows: &windows.Options{
			Theme:        windows.Dark,
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar:   rgb(13, 15, 20),
				DarkModeTitleText:  rgb(222, 226, 235),
				DarkModeBorder:     rgb(35, 40, 50),
				LightModeTitleBar:  rgb(244, 245, 248),
				LightModeTitleText: rgb(30, 34, 40),
				LightModeBorder:    rgb(225, 228, 235),
			},
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

func rgb(r, g, b byte) int32 { return int32(uint32(r) | uint32(g)<<8 | uint32(b)<<16) }

// runAskpassChild 处理 git 的凭据询问
func runAskpassChild() {
	defer func() { _ = recover() }()
	prompt := ""
	if len(os.Args) > 1 {
		prompt = strings.Join(os.Args[1:], " ")
	}
	dataDir := dataDirPath()
	v := vault.New(dataDir)

	// SSH 私钥口令询问
	if keyID := os.Getenv("GITOOL_SSH_KEY_ID"); keyID != "" {
		if pass, ok, _ := v.GetSSHKeyPassphrase(keyID); ok {
			fmt.Println(pass)
		}
		return
	}
	// HTTPS 凭据询问
	credID := os.Getenv("GITOOL_CRED_ID")
	if credID == "" {
		return
	}
	cred, err := v.GetCredential(credID)
	if err != nil {
		return
	}
	p := strings.ToLower(prompt)
	if strings.Contains(p, "username") {
		fmt.Println(cred.Username)
	} else {
		fmt.Println(cred.Secret)
	}
}
