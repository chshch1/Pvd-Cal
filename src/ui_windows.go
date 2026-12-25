//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows/registry"
)

const (
	wv2ClientKey = `Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
)

// runUI 创建内嵌 WebView2 的原生窗口（无地址栏、独立任务栏图标）
func runUI(url string, noopen bool) {
	if !hasWebView2() {
		msgBox(appTitle,
			"未检测到 Microsoft Edge WebView2 运行时，无法创建独立窗口。\n\n"+
				"本次将改用系统浏览器打开界面（功能完全相同）。\n"+
				"如需独立窗口，请在本机安装 WebView2 运行时（微软官网免费下载，Win11 通常已自带）。")
		if !noopen {
			openBrowser(url)
		}
		waitForever()
		return
	}

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  dataPath(),
		WindowOptions: webview2.WindowOptions{
			Title:  appTitle + " · HG/T 20578—2026",
			Width:  1380,
			Height: 940,
			Center: true,
			IconId: 1, // RT_GROUP_ICON 资源 ID（go-winres 生成，七档尺寸）
		},
	})
	if w == nil {
		msgBox(appTitle, "创建窗口失败，本次改用系统浏览器打开界面。")
		if !noopen {
			openBrowser(url)
		}
		waitForever()
		return
	}
	defer w.Destroy()

	// 打开即最大化：按屏幕工作区铺满，页面随后按高度等比放大，避免小窗滚动
	if hwnd := w.Window(); hwnd != nil {
		show := syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
		_, _, _ = show.Call(uintptr(hwnd), 3) // SW_MAXIMIZE
	}

	// 导出 Word：生成 .docx 保存到桌面并用 Word（或默认关联程序）打开
	_ = w.Bind("goDoc", func(text string) string {
		go func() {
			path, err := exportDocx(text)
			if err != nil {
				msgBox(appTitle, "导出 Word 失败：\n"+err.Error())
				return
			}
			_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
		}()
		return "started"
	})

	// 保存参数：弹出系统「另存为」对话框，由用户自行选择保存位置与文件名
	_ = w.Bind("goSave", func(text, name string) string {
		if name == "" {
			name = "真空预压间距参数_" + time.Now().Format("20060102_150405") + ".json"
		}
		path, err := pickSavePath(name)
		auto := false
		if err != nil {
			// 无 PowerShell 或脚本被组策略拦下：直接存到桌面，保证参数不丢
			path = defaultSavePath(name)
			auto = true
		}
		if path == "" {
			return "CANCEL"
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			return "ERR " + err.Error()
		}
		if auto {
			return "AUTO " + path
		}
		return "OK " + path
	})

	w.Navigate(url)
	w.Run()
}

func waitForever() {
	for {
		time.Sleep(time.Hour)
	}
}

func dataPath() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	p := filepath.Join(base, "HGVPSpacing", "WebView2")
	_ = os.MkdirAll(p, 0755)
	return p
}

// hasWebView2 检测 WebView2 运行时是否可用
func hasWebView2() bool {
	keys := []struct {
		root registry.Key
		flag uint32
	}{
		{registry.CURRENT_USER, registry.QUERY_VALUE},
		{registry.LOCAL_MACHINE, registry.QUERY_VALUE | registry.WOW64_32KEY},
		{registry.LOCAL_MACHINE, registry.QUERY_VALUE | registry.WOW64_64KEY},
	}
	for _, k := range keys {
		key, err := registry.OpenKey(k.root, wv2ClientKey, k.flag)
		if err != nil {
			continue
		}
		if pv, _, err := key.GetStringValue("pv"); err == nil {
			key.Close()
			if pv != "" && pv != "0.0.0.0" {
				return true
			}
			continue
		}
		key.Close()
	}
	dirs := []string{}
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "ProgramW6432"} {
		if root := os.Getenv(env); root != "" {
			dirs = append(dirs, filepath.Join(root, `Microsoft\EdgeWebView\Application`))
		}
	}
	for _, d := range dirs {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

func desktopDir() string {
	if k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Explorer\Shell Folders`, registry.QUERY_VALUE); err == nil {
		if p, _, err := k.GetStringValue("Desktop"); err == nil && p != "" {
			k.Close()
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				return p
			}
		} else {
			k.Close()
		}
	}
	if home := os.Getenv("USERPROFILE"); home != "" {
		p := filepath.Join(home, "Desktop")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return os.TempDir()
}

// saveDlgPS 调起系统「另存为」对话框（.NET SaveFileDialog），
// 读入 name 文件、输出所选路径到 out 文件，全程用 UTF-8 文件传递，避免命令行中文乱码。
const saveDlgPS = `Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
[System.Windows.Forms.Application]::EnableVisualStyles()
$name = ''
if (Test-Path -LiteralPath $env:VPS_IN) {
  $lines = @(Get-Content -LiteralPath $env:VPS_IN -Encoding UTF8)
  if ($lines.Count -gt 0) { $name = [string]$lines[0] }
}
$dlg = New-Object System.Windows.Forms.SaveFileDialog
$dlg.Title = '保存参数文件'
$dlg.Filter = '参数文件 (*.json)|*.json|所有文件 (*.*)|*.*'
$dlg.FilterIndex = 1
$dlg.DefaultExt = 'json'
$dlg.AddExtension = $true
$dlg.OverwritePrompt = $true
try { $dlg.InitialDirectory = [Environment]::GetFolderPath('Desktop') } catch {}
if ($name -ne '') { $dlg.FileName = $name }
$owner = New-Object System.Windows.Forms.Form
$owner.TopMost = $true
$owner.ShowInTaskbar = $false
$owner.FormBorderStyle = 'None'
$owner.Opacity = 0
$owner.StartPosition = 'CenterScreen'
$owner.Size = New-Object System.Drawing.Size(1, 1)
$owner.Show()
$enc = New-Object System.Text.UTF8Encoding($false)
if ($dlg.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) {
  [System.IO.File]::WriteAllText($env:VPS_OUT, $dlg.FileName, $enc)
} else {
  [System.IO.File]::WriteAllText($env:VPS_OUT, 'CANCEL', $enc)
}
$owner.Close()
`

// pickSavePath 弹出另存为对话框；返回空字符串表示用户取消。
func pickSavePath(name string) (string, error) {
	dir, err := os.MkdirTemp("", "pvdcal")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)

	inPath := filepath.Join(dir, "name.txt")
	outPath := filepath.Join(dir, "path.txt")
	psPath := filepath.Join(dir, "savedlg.ps1")
	if err := os.WriteFile(inPath, []byte(name), 0644); err != nil {
		return "", err
	}
	if err := os.WriteFile(psPath, []byte("\ufeff"+saveDlgPS), 0644); err != nil {
		return "", err
	}

	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA",
		"-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", psPath)
	cmd.Env = append(os.Environ(), "VPS_IN="+inPath, "VPS_OUT="+outPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return "", err
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		return "", err
	}
	p := strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	if p == "" || p == "CANCEL" {
		return "", nil
	}
	return p, nil
}

// defaultSavePath 无 PowerShell（或组策略禁用脚本）时兜底：直接落到桌面，再退回临时目录。
func defaultSavePath(name string) string {
	if h, err := os.UserHomeDir(); err == nil {
		if d := filepath.Join(h, "Desktop"); dirExists(d) {
			return filepath.Join(d, name)
		}
	}
	return filepath.Join(os.TempDir(), name)
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
