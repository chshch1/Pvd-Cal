# Pvd_Cal

**真空预压塑料排水板间距计算 · Vacuum preloading PVD spacing calculator**

按打设深度、地基土参数与工期固结度要求，反算塑料排水板（PVD）的合理打设间距，并给出规范体计算书。
项目内所有公式、取值区间与校核条款均对应现行行业标准 **HG/T 20578—2026《真空预压法加固软土地基技术规范》**。

A single-purpose engineering tool: back-calculates the spacing of prefabricated vertical drains (PVD) for vacuum preloading ground improvement, and exports a code-compliant calculation report (Word). Provisions and formulas follow HG/T 20578—2026.

---

## 计算口径 | Calculation basis

| 项目 | 依据 |
| --- | --- |
| 排水板选型（A/B/C 型）与断面参数 | §7.1.2、表 7.1.2-1（按打设深度 L 自动选型） |
| 打设深度限值与端距要求 | §4.3.3 第 5 款 |
| 固结系数取样与换算 | §4.3.3、§4.7.1（C_h 由 k_h、C_v 由 k_v 换算，C=kh(1+e₀)/(a_v·γ_w)） |
| 涂抹效应 F_s、井阻 F_r | §4.7.2（S_t>2、d<1.0 m、L>20 m 任一成立即计入，井阻须与 F_s 一并计入） |
| 排水条件与等效直径 | §4.7.1（单面 H=H₀；双面 H=H₀/2；正方形 α₁=1.128） |
| 渗透系数取值与渗透试验 | §3.0.4、§3.0.5 |
| 预压工期与卸载标准 | §5.8.1、§5.8.2（满载抽真空不少于 90 d；实测固结度不小于 85%） |

输出：间距 d（m）、等效影响直径、井径比 n、涂抹区与井阻折减、固结度校核、敏感性（工期—间距）对比表。

## 三种使用形态 | Three deliverables

1. **Windows 桌面程序**：Go + go-webview2，单文件 exe，内嵌浏览器窗口，离线可用，自带另存为对话框、参数存取、计算书导出。见 [Releases](../../releases)。
2. **单文件网页**：原生 JS 实现，无框架、无外链、可离线打开，`src/index.html` 即完整程序。
3. **计算书导出**：纯标准库手写 OOXML，A4、五号、1.2 倍行距、三线表、公式居中带式号、页脚页码，符合工程计算书习惯。

## 构建 | Build

```bash
cd src
# Windows（需 Go 1.22+；图标、文件属性版本 v0.1.0.0 与 DPI manifest 均由 rsrc_windows_amd64.syso 嵌入）
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildmode=exe -trimpath \
  -ldflags "-s -w -H=windowsgui" -o PVD-Calc.exe .

# Linux / macOS（仅浏览器模式，无原生窗口）
go build -o pvdcalc .
```

运行 `pvdcalc -noopen -port 8080` 可只起本地 HTTP 服务，便于调试页面。

## 目录 | Layout

```
src/                 Go 源码 + 内嵌页面
  main.go            本地服务、参数文件、路由
  ui_windows.go      WebView2 窗口、另存为对话框
  ui_other.go        非 Windows 回退（浏览器）
  docx.go            计算书 OOXML 生成
  index.html         单文件前端（全部计算逻辑）
  assets/            标题图标
docs/                使用说明、计算书示例
```

## 版本 | Version

当前 `v0.1.0`（2026.12.16），exe 文件属性版本 0.1.0.0，见 [CHANGELOG.md](CHANGELOG.md)。

## 使用与免责 | Usage & disclaimer

- 仅供工程计算辅助，结果须由注册岩土（或结构）工程师复核后用于设计。
- 输入参数应取勘察报告与试验实测值；工具不预设勘察成果，也不代替现场判定。
- 作者不对因使用本工具产生的工程后果承担责任。

---

作者：程书昌 · 化学工业第一勘察设计院有限公司
