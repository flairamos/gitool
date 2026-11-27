// Package watcher 工作区文件监听：外部编辑器改动时自动刷新状态区。
// 有界递归监听（跳过 .git、node_modules 等），防抖后通知前端。
package watcher

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher 文件监听器
type Watcher struct {
	onChanged func()
	w         *fsnotify.Watcher
	cancel    context.CancelFunc
	mu        sync.Mutex
	closed    bool
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true,
	"build": true, "target": true, "out": true, ".venv": true, "venv": true,
	"__pycache__": true, ".idea": true, ".gradle": true, "coverage": true,
	".next": true, ".cache": true, "Pods": true, ".turbo": true, "bin": true,
	"obj": true, ".svn": true, ".hg": true, "cmake-build-debug": true,
}

// Start 开始监听仓库目录
func Start(root string, onChanged func()) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	wt := &Watcher{onChanged: onChanged, w: w, cancel: cancel}

	// 有界递归注册（深度 ≤ 3）
	go func() {
		_ = addDirs(w, root, 0, 3)
	}()

	var debounce *time.Timer
	var fireMu sync.Mutex
	fire := func() {
		fireMu.Lock()
		defer fireMu.Unlock()
		if debounce != nil {
			debounce.Stop()
		}
		debounce = time.AfterFunc(400*time.Millisecond, func() {
			if wt.onChanged != nil {
				wt.onChanged()
			}
		})
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				name := filepath.ToSlash(ev.Name)
				// 忽略 .git 与临时文件
				if strings.Contains(name, "/.git/") || strings.HasSuffix(name, "/.git") ||
					strings.HasSuffix(name, ".tmp") || strings.HasSuffix(name, "~") ||
					strings.Contains(name, "/.git") {
					continue
				}
				if ev.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename|fsnotify.Write) != 0 {
					// 新建目录时补充监听
					if ev.Op&fsnotify.Create != 0 {
						if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
							base := filepath.Base(ev.Name)
							if !skipDirs[base] {
								_ = w.Add(ev.Name)
							}
						}
					}
					fire()
				}
			case err, ok := <-w.Errors:
				if !ok {
					return
				}
				_ = err
			}
		}
	}()
	return wt, nil
}

func addDirs(w *fsnotify.Watcher, root string, depth, maxDepth int) error {
	if depth > maxDepth {
		return nil
	}
	if err := w.Add(root); err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if skipDirs[name] || strings.HasPrefix(name, ".") && name != "." {
			// 隐藏目录大多无监控价值，但保留常规项目目录
			continue
		}
		_ = addDirs(w, filepath.Join(root, name), depth+1, maxDepth)
	}
	return nil
}

// Stop 停止监听
func (wt *Watcher) Stop() {
	wt.mu.Lock()
	defer wt.mu.Unlock()
	if wt.closed {
		return
	}
	wt.closed = true
	if wt.cancel != nil {
		wt.cancel()
	}
	_ = wt.w.Close()
}
