// 真空预压塑料排水板间距计算 · 桌面版
// 单文件可执行程序：内置界面，启动本地服务并自动打开浏览器窗口。
// 依据 HG/T 20578—2026《真空预压法加固软土地基技术规范》4.3.3、4.7.1、4.7.2、7.1.2、3.0.4、5.8.2
package main

import (
	"embed"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

const appTitle = "真空预压塑料排水板间距计算"

//go:embed index.html
var indexHTML []byte

//go:embed assets
var assetsFS embed.FS

var lastHit int64 // 最近一次请求时间（UnixNano）

func touch() { atomic.StoreInt64(&lastHit, time.Now().UnixNano()) }

func main() {
	noopen := flag.Bool("noopen", false, "启动后不自动打开浏览器")
	port := flag.Int("port", 0, "指定本地端口（默认随机空闲端口）")
	flag.Parse()

	url := "http://127.0.0.1:" + fmt.Sprint(*port) + "/"

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		msgBox(appTitle, "本地端口占用，启动失败：\n"+err.Error())
		os.Exit(1)
	}
	addr := ln.Addr().(*net.TCPAddr)
	url = fmt.Sprintf("http://127.0.0.1:%d/", addr.Port)

	mux := http.NewServeMux()
	mux.Handle("/assets/", http.FileServerFS(assetsFS))
	mux.HandleFunc("/", handle)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	touch()
	go func() {
		// 兜底：长时间完全无请求则退出，避免残留进程
		for {
			time.Sleep(2 * time.Minute)
			if time.Since(time.Unix(0, atomic.LoadInt64(&lastHit))) > 2*time.Hour {
				os.Exit(0)
			}
		}
	}()

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			msgBox(appTitle, "服务异常：\n"+err.Error())
			os.Exit(1)
		}
	}()

	// 由各平台实现：Windows 用内嵌 WebView2 原生窗口，其余平台回退到系统浏览器
	runUI(url, *noopen)
}

func handle(w http.ResponseWriter, r *http.Request) {
	touch()
	byeAt := atomic.LoadInt64(&lastHit) // 本请求的到达时刻；此后若有新请求，值会变大

	switch r.URL.Path {
	case "/health":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok")
	case "/bye":
		w.WriteHeader(http.StatusNoContent)
		// 页面关闭：留 8 秒宽限，期间若有新请求（刷新、多标签切换）则取消退出
		go func(base int64) {
			for i := 0; i < 16; i++ {
				time.Sleep(500 * time.Millisecond)
				if atomic.LoadInt64(&lastHit) > base {
					return
				}
			}
			os.Exit(0)
		}(byeAt)
	case "/", "/index.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(page())
	case "/docx":
		// 导出 Word：POST 计算书正文（纯文本），返回生成文件的绝对路径
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		path, err := exportDocx(string(body))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, "ERR "+err.Error())
			return
		}
		_, _ = io.WriteString(w, "OK "+path)
	case "/favicon.ico":
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

// page 在页面尾部注入桌面版增强脚本（仅本程序内置服务返回的页面生效，在线发布版不受影响）：
//  1. 页面关闭/刷新时通知宿主退出，避免残留后台进程
//
// 导出结果、首页、关于等按钮已内置于 index.html；页面检测到 window.goDoc（桌面版绑定）时
// 由宿主生成 .docx，浏览器环境则退回下载纯文本计算书。
func page() []byte {
	h := string(indexHTML)
	hook := `<script>
(function(){
  var sent=false;
  function bye(){ if(sent)return; sent=true; try{ navigator.sendBeacon? navigator.sendBeacon('/bye','1') : fetch('/bye',{method:'POST',keepalive:true}); }catch(e){} }
  window.addEventListener('pagehide', bye);
  window.addEventListener('beforeunload', bye);
})();
</script>`
	if i := strings.LastIndex(strings.ToLower(h), "</body>"); i >= 0 {
		return []byte(h[:i] + hook + h[i:])
	}
	return []byte(h + hook)
}

func openBrowser(url string) {
	switch runtime.GOOS {
	case "windows":
		if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err == nil {
			return
		}
		_ = exec.Command("cmd", "/c", "start", "", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}
