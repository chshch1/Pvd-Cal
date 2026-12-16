//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"time"
)

// 非 Windows 平台没有 WebView2，回退到系统浏览器打开本地界面
func runUI(url string, noopen bool) {
	if !noopen {
		time.Sleep(150 * time.Millisecond)
		openBrowser(url)
	}
	for {
		time.Sleep(time.Hour)
	}
}

func desktopDir() string {
	home, _ := os.UserHomeDir()
	for _, c := range []string{filepath.Join(home, "Desktop"), filepath.Join(home, "桌面"), os.TempDir()} {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return os.TempDir()
}
