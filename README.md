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
  <a href="https://chshch1.github.io/Pvd-Cal/">
    <img src="https://img.shields.io/badge/Web%20Demo-live-0A7C86?style=flat&logo=githubpages&logoColor=white" alt="Web" />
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
- **一条链路算到底**：先由地层算出打设深度 *L*，再按 *L* 选型（A/B/C 型）→ 涂抹效应 *F*<sub>s</sub> 与井阻 *F*<sub>r</sub> 按 §4.7.2 三条件判定 → 反算 *F·d*<sub>e</sub>² 二分迭代 → 耦合竖向固结度给出总固结度校核。
- **规范口径可比对**：公式、取值区间、校核条款逐条对应 **HG/T 20578—2026《真空预压法加固软土地基技术规范》**，空态时右侧「这些参数从哪来」表 14 行逐项标注条款号（同类参数已合并成行，且随「固结系数取值」增减行）（填入参数后自动隐藏，避免干扰判读）。

> 🌐 **在线版（免安装）**：<https://chshch1.github.io/Pvd-Cal/> — 浏览器直接打开即可计算，与 exe 内嵌页面同源。

---

## ✨ 功能

### 计算内核

- **间距反算**：径向 Barron 轴对称解（式 4.7.2-1），*F* = *F*<sub>n</sub> + *F*<sub>s</sub> + *F*<sub>r</sub>（式 4.7.2-2～4），对等效影响直径 *d*<sub>e</sub> 二分迭代，*d* = *d*<sub>e</sub>/α₁。
- **总固结度校核**：*Ū*<sub>rz</sub> = 1−(1−*Ū*<sub>z</sub>)(1−*Ū*<sub>r</sub>)，直排式仅计径向；*H* 按单面 / 双面排水取 *H*₀ 或 *H*₀/2，单双面由「下卧层类型」（不透水（气）层／透水（气）层）自动判定。
- **竖向固结度**：按 *T*<sub>v</sub> 分段取精确解——*T*<sub>v</sub>≤0.05 用半无限体小时间解 2√(*T*<sub>v</sub>/π)，*T*<sub>v</sub>≥0.2 用式 4.7.1-2，其间取级数。规范式 4.7.1-2 为级数首项，*T*<sub>v</sub> 小时它恒 ≥1−8/π²≈18.9%，会高估 *Ū*<sub>z</sub>、使反算间距偏大（偏不安全）。
- **打设深度自动**：*L* = *H*′+*H*₀±0.5（不透水（气）层 +0.5 穿入封闭、透水（气）层 −0.5 避让，±0.5 为本工具约定），*H*′ 留空按 0 计。
- **排水板选型**：按打设深度 L 自动判定 A 型（≤15 m）/ B 型（≤25 m）/ C 型（≤35 m），带出 *b×δ*、*q*<sub>w</sub> 下限（§7.1.2、表 7.1.2-1）。
- **涂抹与井阻**：*S*<sub>t</sub>>2、*d*<1.0 m、*L*>20 m 任一成立即计入，井阻须与 *F*<sub>s</sub> 一并计入（§4.7.2）。
- **固结系数双通道**：手工填写试验值，或由 *k*<sub>h</sub>、*k*<sub>v</sub>、*e*₀、*a*<sub>v</sub> 自动换算（*C* = *k*<sub>h</sub>(1+*e*₀)/(*a*<sub>v</sub>·γ<sub>w</sub>)）。
- **不同间距对照**：0.6~1.5 m 按 10 cm 步进逐档给出 120 d 总固结度、达标工期与井径比，并标出反算值与建议档位。
- **固结度—时间曲线**：按建议间距绘制总固结度随预压时间的增长，标出目标固结度线、达标时刻与当前工期点。

### 桌面程序

- **另存为对话框**：优先 PowerShell + .NET `SaveFileDialog`，并挂一个置顶隐形 owner，避免被主窗口遮挡；无 PowerShell 或组策略禁用脚本时自动存到桌面（不再直接失败）。取消不落盘，覆盖有提示。
- **参数存取**：整份输入存为 `.json`，文件带保存时间；工程名称同时作为默认文件名。
- **计算书导出**：纯标准库手写 OOXML，A4、五号、1.2 倍行距、三线表、公式居中带式号、页脚页码。

### 界面

- **空态即给参数来源**：14 行表格逐项标注「按表 7.1.2-1 选型」「§3.0.5 第 1 款」等出处，不必翻规范。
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
├── .github/workflows/pages.yml    GitHub Pages 自动部署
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
| 版本元数据 | `go-winres` 生成 syso，文件版本 0.1.0.0，产品名 Pvd-Cal，内部原始文件名 PVDCal.exe（发行前按命名规则重命名） |
| 体积 | exe 6,833,152 B（6.52 MB），源码 zip 约 3.1 MB |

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

# 回归测试
# 1) 计算书行内排版：单位/标准号不斜体、H_0 下标
# 2) 竖向固结度 UzOf：t=0 归零、与精确级数差 <0.1pp、Tv≥0.2 与首项式一致、单调
# 3) 计算内核 solveDe / UOf / timeForTarget / consolOf：反解自洽与单调、invalid/vertical 分支、两套 UOf 口径
#    （2、3 需 node，缺失则自动跳过）
go test ./...
```

构建产物重命名为 `PvdCal_v0.1.0_release.exe` 后挂到 Release，双击即用，无需安装；命名规则见下节。

---

## 📦 在线版与发布规范

### 在线版

浏览器直接打开：**<https://chshch1.github.io/Pvd-Cal/>**（GitHub Pages）。

站点与 exe 内嵌的 `src/index.html` 同源，由 GitHub Actions 在每次 push 到 `main` 时自动从 `src/` 组装并部署（`.github/workflows/pages.yml`），无需手工上传。网页版为只读计算与打印；桌面版另有「打开 / 保存 / 导出计算书」。

### 文件命名规则

| 对象 | 规则 | v0.1.0 示例 |
| :--- | :--- | :--- |
| Git tag | `v` + 三段式语义版本 | `v0.1.0` |
| Release 标题 | `板距计算V` + 版本号（大写 V，紧随不留空格） | `板距计算V0.1.0` |
| Release 资产 | `PvdCal_v` + 版本号 + `_release.exe` | `PvdCal_v0.1.0_release.exe` |
| exe 文件属性 | 版本号补足四段 | `0.1.0.0` |
| 关于弹窗 | `v` + 版本号（发布日期） | `v0.1.0（2026.12.21）` |
| 源码包 | 不进 Release，用 GitHub 自动生成的 Source code | — |

- 资产名固定为 `PvdCal_v{版本}_release.exe`，**不附加** `win64`、`portable`、`with-source` 等后缀；一个 Release 只挂这一个 exe。
- 构建产物的内部原始文件名固定 `PVDCal.exe`（由 syso 版本元数据写入），**上传前重命名**为上表规范名。
- 版本号三处必须一致：Git tag、Release 标题与资产名、exe 文件属性；关于弹窗的日期取该版本发布日。
- `docs/使用说明.txt` 首行的版本标识同步更新（当前 `v0.1.0（2026-12-21）`）。

### 为什么不加壳

exe **不使用 UPX 或任何压缩壳**，6.52 MB 原样分发。实测同样功能下：

| 版本 | 体积 | VirusTotal 检出 |
| :--- | ---: | ---: |
| 未加壳（当前发布） | 6.52 MB | 1/69 |
| UPX `--lzma` | 2.20 MB | 6/69 |

加壳省下的 4 MB 会让 SentinelOne、Elastic、Cynet、SecureAge、Arctic Wolf 这类基于 PE 结构与熵的 ML 引擎报出可疑（国内 Microsoft、火绒、腾讯、金山、瑞星、深信服、安天、江民均正常）。工程软件在企业内网被 EDR 拦住比多下 4 MB 麻烦得多，因此选择体积换省心。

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

[MIT License](LICENSE) © 2026 CCGEC · chshch

可自由使用、修改、再分发，保留版权与许可声明即可。
