<div align="center">

<img src="src/assets/logo.png" width="76" height="76" alt="Pvd-Cal Logo" />

# 真空预压板距计算 · Pvd-Cal

<p align="center">
  <strong>塑料排水板间距反算工具 · Windows 桌面 + 单文件网页</strong>
</p>

<p align="center">
  <a href="https://github.com/chshch1/Pvd-Cal/releases/latest">
    <img src="https://img.shields.io/github/v/release/chshch1/Pvd-Cal?label=Release&color=006874&logo=github&style=flat" alt="Release" />
  </a>
  <a href="https://golang.org">
    <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat&logo=go" alt="Go" />
  </a>
  <a href="https://learn.microsoft.com/microsoft-edge/webview2/">
    <img src="https://img.shields.io/badge/Windows%2010%2F11-x64-0078D4?style=flat&logo=windows" alt="Windows" />
  </a>
  <a href="https://github.com/chshch1/Pvd-Cal/releases/latest">
    <img src="https://img.shields.io/badge/exe%20FileVersion-0.1.0.0-0A7C86?style=flat" alt="FileVersion" />
  </a>
  <a href="https://www.chinaeae.com">
    <img src="https://img.shields.io/badge/HG%2FT%2020578-2026-E91E63?style=flat" alt="Standard" />
  </a>
  <a href="https://github.com/chshch1/Pvd-Cal/blob/main/LICENSE">
    <img src="https://img.shields.io/badge/License-MIT-3DA639?style=flat&logo=opensourceinitiative" alt="License" />
  </a>
</p>

</div>

---

## 📖 项目简介

**真空预压板距计算（Pvd-Cal）** 是面向 **真空预压软基处理** 的单用途工程工具，解决「定了工期与固结度要求，排水板间距该打多少」的反复试算问题。手算要解 Barron 轴对称方程，改一个参数就得从头推一遍；本工具三秒出结果，并直接生成规范体计算书。

- **Go 1.22** 纯标准库 + `go-webview2`，单文件绿色 exe，不联网、不写注册表，Win10/11 双击即用；系统缺 WebView2 时自动落回默认浏览器。
- **一条链路算到底**：按打设深度选型（A/B/C 型）→ 涂抹效应 *F*<sub>s</sub> 与井阻 *F*<sub>r</sub> 按 §4.7.2 三条件判定 → 反算 *F·d*<sub>e</sub>² 二分迭代 → 耦合竖向固结度给出总固结度校核。
- **规范口径可比对**：公式、取值区间、校核条款逐条对应 **HG/T 20578—2026《真空预压法加固软土地基技术规范》**，界面「这些参数从哪来」表 13 行逐项标注条款号。

---

## ✨ 功能

### 计算内核

- **间距反算**：径向 Barron 轴对称解（式 4.7.2-1），*F* = *F*<sub>n</sub> + *F*<sub>s</sub> + *F*<sub>r</sub>（式 4.7.2-2～4），对等效影响直径 *d*<sub>e</sub> 二分迭代，*d* = *d*<sub>e</sub>/α₁。
- **总固结度校核**：*Ū*<sub>rz</sub> = 1−(1−*Ū*<sub>z</sub>)(1−*Ū*<sub>r</sub>)，直排式仅计径向；*H* 按单面 / 双面排水取 *H*₀ 或 *H*₀/2。
- **排水板选型**：按打设深度 L 自动判定 A 型（≤15 m）/ B 型（≤25 m）/ C 型（≤35 m），带出 *b×δ*、*q*<sub>w</sub> 下限（§7.1.2、表 7.1.2-1）。
- **涂抹与井阻**：*S*<sub>t</sub>>2、*d*<1.0 m、*L*>20 m 任一成立即计入，井阻须与 *F*<sub>s</sub> 一并计入（§4.7.2）。
- **固结系数双通道**：手工填写试验值，或由 *k*<sub>h</sub>、*k*<sub>v</sub>、*e*₀、*a*<sub>v</sub> 自动换算（*C* = *k*<sub>h</sub>(1+*e*₀)/(*a*<sub>v</sub>·γ<sub>w</sub>)）。
- **敏感性对比**：工期 90 / 120 / 150 / 180 d 对应的间距与井径比并列成表。

### 桌面程序

- **另存为对话框**：PowerShell + .NET `SaveFileDialog`，取消不落盘，覆盖有提示。
- **参数存取**：整份输入存为 `.json`，文件带保存时间；工程名称同时作为默认文件名。
- **计算书导出**：纯标准库手写 OOXML，A4、五号、1.2 倍行距、三线表、公式居中带式号、页脚页码。

### 界面

- **空态即给参数来源**：13 行表格逐项标注「按表 7.1.2-1 选型」「§3.0.5 第 1 款」等出处，不必翻规范。
- **两栏底边自动对齐**：窗口尺寸变化、字体加载、状态切换后自动重算，卡片间距统一 8 px。
- **无焦点蓝框**：六键工具条，鼠标与键盘操作都不出现系统高亮。

---

## 🏗️ 目录结构

```text
Pvd-Cal/
├── src/                           Go 源码与内嵌页面
│   ├── main.go                    本地服务、参数文件、路由
│   ├── ui_windows.go              WebView2 窗口、另存为对话框
│   ├── ui_other.go                非 Windows 回退（默认浏览器）
│   ├── docx.go                    计算书 OOXML 生成
│   ├── index.html                 单文件前端，全部计算逻辑
│   ├── rsrc_windows_amd64.syso    图标 / 版本元数据 / DPI manifest
│   ├── app.ico、app.manifest       图标源与清单源
│   └── assets/                    标题图标
├── docs/                          使用说明、计算书示例
└── README.md
```

---

## 🛠️ 技术栈

| 模块 | 方案 |
| :--- | :--- |
| 语言 | Go 1.22+（纯标准库，无第三方计算依赖） |
| 窗口 | `github.com/jchv/go-webview2`，内嵌页面走 127.0.0.1 随机端口 |
| 前端 | 原生 JS + CSS，单文件 `index.html`，无框架、无外链、可离线 |
| 计算 | Barron 轴对称解 + 二分迭代，双精度，输入即重算 |
| 计算书 | 手写 WordprocessingML（OOXML），零外部库 |
| 平台 | Windows 10/11 x64 + WebView2 运行时，DPI per-monitor v2 |
| 版本元数据 | `go-winres` 生成 syso，文件版本 0.1.0.0，原始文件名 PVDCal.exe |
| 体积 | exe 6.79 MB，zip 3.27 MB |

---

## 🚀 构建与运行

```bash
cd src

# Windows 单文件 exe（图标、版本、manifest 由 syso 嵌入）
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildmode=exe -trimpath \
  -ldflags "-s -w -H=windowsgui" -o PVDCal.exe .

# Linux / macOS：仅浏览器模式
go build -o pvdcalc .

# 只起本地服务，便于调试页面
./pvdcalc -noopen -port 8080
```

Release 附件为 `PVDCal.exe`，双击即用，无需安装。

---

## 🔗 关联仓库

- [TV-Store](https://github.com/chshch1/TV-Store)：Android TV 应用商店与侧载工具。
- [TV-Launcher](https://github.com/chshch1/TV-Launcher)：小米电视桌面。
- [Csc-TV](https://github.com/chshch1/Csc-TV)：IPTV 播放列表、EPG 与频道台标仓库。
- [Csc-Bus](https://github.com/chshch1/Csc-Bus)：全国实时公交。

---

## ⚠️ 免责声明

本工具仅供工程计算辅助，结果须由注册岩土（或结构）工程师复核后方可用于设计。输入参数应取勘察报告与试验实测值，工具不预设勘察成果，也不代替现场判定；因使用本工具产生的工程后果由使用者承担。

## 📄 许可证

[MIT License](LICENSE) © 2026 chshch。

作者：CCGEC · chshch可自由使用、修改、再分发，保留版权与许可声明即可。
