// 计算书 → Word(.docx) 导出
// 纯标准库实现：把 buildSheet() 生成的纯文本计算书按规范体例重排为 docx：
//
//	· 变量斜体（Times New Roman 斜体）、上下标还原（k_h → k 下标 h）
//	· 公式独立成行、居中排版、右侧标注条文式号（如 4.7.1-4）
//	· 参数条目用制表位对齐，对照表用三线表
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

type runOpt struct {
	bold   bool
	italic bool
	sub    bool
	sup    bool
	sz     int // 半磅；0 表示继承
}

// ---------- 符号表：复合记号 → 主体 + 下标 ----------

type sym struct {
	raw  string
	base string
	sub  string
}

var symTable = []sym{
	{"Ū_rz", "Ū", "rz"}, {"Ū_z", "Ū", "z"}, {"Ū_r", "Ū", "r"},
	{"k_h", "k", "h"}, {"k_s", "k", "s"}, {"k_v", "k", "v"},
	{"C_h", "C", "h"}, {"C_v", "C", "v"},
	{"d_w", "d", "w"}, {"d_e", "d", "e"},
	{"q_w", "q", "w"},
	{"S_t", "S", "t"},
	{"F_n", "F", "n"}, {"F_s", "F", "s"}, {"F_r", "F", "r"},
	{"T_v", "T", "v"}, {"T_h", "T", "h"},
	{"a_v", "a", "v"}, {"γ_w", "γ", "w"},
	{"e_0", "e", "0"}, {"e0", "e", "0"},
	{"H0", "H", "0"},
	{"H_0", "H", "0"}, {"H_1", "H", "1"}, {"H_2", "H", "2"}, {"H′", "H′", ""},
	{"H1", "H", "1"}, {"H2", "H", "2"},
	{"α₁", "α", "1"},
}

// 单字母变量白名单（不含 B/C 型、单位等易混项）
var singleVars = map[rune]bool{
	'L': true, 'd': true, 'n': true, 's': true, 'F': true, 'K': true, 'A': true,
	'b': true, 't': true, 'U': true, 'H': true, 'T': true, 'C': true, 'e': true,
	'a': true, 'k': true, 'α': true, 'δ': true, 'π': true, 'Ū': true,
}

type tok struct {
	text string
	opt  runOpt
}

// inline 把一行文本拆成"普通文本 / 斜体变量 / 下标"若干片段
func inline(s string) []tok {
	var out []tok
	var buf []rune
	flush := func() {
		if len(buf) > 0 {
			out = append(out, tok{text: string(buf)})
			buf = nil
		}
	}
	r := []rune(s)
	i := 0
	for i < len(r) {
		matched := false
		for _, sy := range symTable {
			sr := []rune(sy.raw)
			if i+len(sr) <= len(r) && string(r[i:i+len(sr)]) == sy.raw {
				// 带下标的复合符号一律识别（如 8T_h 中的 T_h）
				flush()
				out = append(out, tok{text: sy.base, opt: runOpt{italic: true}})
				out = append(out, tok{text: sy.sub, opt: runOpt{sub: true}})
				i += len(sr)
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		c := r[i]
		if singleVars[c] {
			prevOK := true
			if i > 0 {
				p := r[i-1]
				if isAlnum(p) {
					prevOK = false
				}
				// "120 d" 中的 d 是单位（天）
				if p == ' ' && i > 1 && unicode.IsDigit(r[i-2]) {
					prevOK = false
				}
				// 单位与标准号里的字母不是变量：cm/s、cm²/s、cm³/s、m/s、HG/T
				if p == '/' {
					prevOK = false
				}
			}
			nextOK := true
			if i+1 < len(r) {
				n := r[i+1]
				if isAlnum(n) {
					nextOK = false
				}
				// "A 型" 是型号，不作变量
				if n == ' ' && i+2 < len(r) && r[i+2] == '型' {
					nextOK = false
				}
			}
			if prevOK && nextOK {
				flush()
				out = append(out, tok{text: string(c), opt: runOpt{italic: true}})
				i++
				continue
			}
		}
		buf = append(buf, c)
		i++
	}
	flush()
	return out
}

func isAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || unicode.IsDigit(r)
}

func esc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

func runXML(t tok, base runOpt) string {
	if t.text == "" {
		return ""
	}
	o := base
	if t.opt.bold {
		o.bold = true
	}
	if t.opt.italic {
		o.italic = true
	}
	if t.opt.sub {
		o.sub = true
	}
	if t.opt.sup {
		o.sup = true
	}
	var b strings.Builder
	b.WriteString("<w:r><w:rPr>")
	if o.bold {
		b.WriteString("<w:b/>")
	}
	if o.italic {
		b.WriteString("<w:i/>")
	}
	if o.sub {
		b.WriteString(`<w:vertAlign w:val="subscript"/>`)
	}
	if o.sup {
		b.WriteString(`<w:vertAlign w:val="superscript"/>`)
	}
	if o.sz > 0 {
		fmt.Fprintf(&b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, o.sz, o.sz)
	}
	b.WriteString("</w:rPr>")
	fmt.Fprintf(&b, `<w:t xml:space="preserve">%s</w:t></w:r>`, esc(t.text))
	return b.String()
}

func runsXML(s string, base runOpt) string {
	var b strings.Builder
	for _, t := range inline(s) {
		b.WriteString(runXML(t, base))
	}
	return b.String()
}

// ---------- 段落构造 ----------

type tabDef struct {
	pos int
	val string // left / center / right
}

type paraOpt struct {
	style       string // Normal / Heading1 / Heading2
	align       string // center / right / ""
	firstLine   int    // twips
	leftInd     int
	hanging     int
	tabs        []tabDef
	base        runOpt
	keepNext    bool
	spaceBefore int
	spaceAfter  int
}

func para(o paraOpt, runs string) string {
	var b strings.Builder
	b.WriteString("<w:p><w:pPr>")
	if o.style != "" {
		fmt.Fprintf(&b, `<w:pStyle w:val="%s"/>`, o.style)
	}
	if len(o.tabs) > 0 {
		b.WriteString("<w:tabs>")
		for _, t := range o.tabs {
			fmt.Fprintf(&b, `<w:tab w:val="%s" w:pos="%d"/>`, t.val, t.pos)
		}
		b.WriteString("</w:tabs>")
	}
	if o.keepNext {
		b.WriteString("<w:keepNext/>")
	}
	if o.align != "" {
		fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, o.align)
	}
	if o.hanging > 0 {
		fmt.Fprintf(&b, `<w:ind w:left="%d" w:hanging="%d"/>`, o.leftInd, o.hanging)
	} else if o.firstLine > 0 || o.leftInd > 0 {
		fmt.Fprintf(&b, `<w:ind w:left="%d" w:firstLine="%d"/>`, o.leftInd, o.firstLine)
	}
	if o.spaceBefore > 0 || o.spaceAfter > 0 {
		fmt.Fprintf(&b, `<w:spacing w:before="%d" w:after="%d" w:line="280" w:lineRule="auto"/>`, o.spaceBefore, o.spaceAfter)
	}
	b.WriteString("</w:pPr>")
	b.WriteString(runs)
	b.WriteString("</w:p>")
	return b.String()
}

func textPara(s string, o paraOpt) string {
	return para(o, runsXML(s, o.base))
}

// 公式行：居中公式 + 右侧式号（Word 制表位惯例）；过长公式另起编号行
func formulaPara(num, body string) string {
	if displayWidth(body) > 40 {
		return para(paraOpt{align: "center", spaceBefore: 30, spaceAfter: 0}, runsXML(body, runOpt{})) +
			para(paraOpt{align: "right", spaceBefore: 0, spaceAfter: 30}, runsXML("（"+num+"）", runOpt{sz: 21}))
	}
	runs := `<w:r><w:tab/></w:r>` + runsXML(body, runOpt{}) +
		`<w:r><w:tab/></w:r>` + runsXML("（"+num+"）", runOpt{sz: 21})
	return para(paraOpt{
		tabs:        []tabDef{{4300, "center"}, {9000, "right"}},
		spaceBefore: 30,
		spaceAfter:  30,
	}, runs)
}

// 表格：三线表
func tableXML(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	ncol := 0
	for _, r := range rows {
		if len(r) > ncol {
			ncol = len(r)
		}
	}
	// 列宽：按各列最长显示宽度分配
	widths := make([]int, ncol)
	for _, r := range rows {
		for i, c := range r {
			if w := displayWidth(c); w > widths[i] {
				widths[i] = w
			}
		}
	}
	total := 0
	for _, w := range widths {
		if w < 4 {
			w = 4
		}
		total += w
	}
	const tableW = 9072
	colW := make([]int, ncol)
	acc := 0
	for i, w := range widths {
		if w < 4 {
			w = 4
		}
		cw := tableW * w / total
		if cw < 700 {
			cw = 700
		}
		colW[i] = cw
		acc += cw
	}
	// 尾差补到最后一列
	if acc != tableW && ncol > 0 {
		colW[ncol-1] += tableW - acc
		if colW[ncol-1] < 700 {
			colW[ncol-1] = 700
		}
	}

	var b strings.Builder
	b.WriteString(`<w:tbl><w:tblPr>`)
	fmt.Fprintf(&b, `<w:tblW w:w="%d" w:type="dxa"/>`, tableW)
	b.WriteString(`<w:tblBorders>`)
	b.WriteString(`<w:top w:val="single" w:sz="12" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:bottom w:val="single" w:sz="12" w:space="0" w:color="000000"/>`)
	b.WriteString(`<w:left w:val="none" w:sz="0" w:space="0" w:color="auto"/>`)
	b.WriteString(`<w:right w:val="none" w:sz="0" w:space="0" w:color="auto"/>`)
	b.WriteString(`</w:tblBorders>`)
	b.WriteString(`<w:tblLayout w:type="fixed"/>`)
	b.WriteString(`<w:tblCellMar><w:top w:w="40" w:type="dxa"/><w:left w:w="80" w:type="dxa"/><w:bottom w:w="40" w:type="dxa"/><w:right w:w="80" w:type="dxa"/></w:tblCellMar>`)
	b.WriteString(`</w:tblPr><w:tblGrid>`)
	for _, w := range colW {
		fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, w)
	}
	b.WriteString(`</w:tblGrid>`)

	for ri, row := range rows {
		b.WriteString("<w:tr>")
		if ri == 0 {
			b.WriteString(`<w:trPr><w:tblHeader/></w:trPr>`)
		}
		for i := 0; i < ncol; i++ {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			b.WriteString(`<w:tc><w:tcPr>`)
			fmt.Fprintf(&b, `<w:tcW w:w="%d" w:type="dxa"/>`, colW[i])
			if ri == 0 {
				b.WriteString(`<w:tcBorders><w:bottom w:val="single" w:sz="8" w:space="0" w:color="000000"/></w:tcBorders>`)
			}
			b.WriteString(`</w:tcPr>`)
			align := ""
			if i > 0 {
				align = "center"
				// 文字较长的说明列左对齐
				if displayWidth(cell) > 12 {
					align = "left"
				}
			}
			b.WriteString(para(paraOpt{align: align, base: runOpt{sz: 20}}, runsXML(cell, runOpt{sz: 20})))
			b.WriteString("</w:tc>")
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
	// 表后补一个空段，避免与下文粘连
	b.WriteString(`<w:p><w:pPr><w:spacing w:line="200" w:lineRule="auto"/></w:pPr></w:p>`)
	return b.String()
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if r > 0x2E80 {
			w += 2
		} else {
			w++
		}
	}
	return w
}

var (
	reSep     = regexp.MustCompile(`^[─=－—]{8,}$`)
	reChapter = regexp.MustCompile(`^[一二三四五六七八九十]+、`)
	reSection = regexp.MustCompile(`^\d{1,2}\.\d{1,2}[ \t]+\p{Han}`)
	reFormula = regexp.MustCompile(`^（(\d+(?:\.\d+)+-\d+)）\s*(.+)$`)
	reCols    = regexp.MustCompile(`[ \t]{2,}`)
	reIndent  = regexp.MustCompile(`^[ \t]+`)
)

// buildDocx 把计算书纯文本转成 docx 字节
func buildDocx(text string) ([]byte, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	var body strings.Builder
	var tableBuf [][]string

	flushTable := func() {
		if len(tableBuf) > 0 {
			body.WriteString(tableXML(tableBuf))
			tableBuf = nil
		}
	}

	isTableRow := func(cells []string) bool {
		// 至少 3 段，且首段不像"标签：值"的长句
		if len(cells) < 3 {
			return false
		}
		for _, c := range cells[:len(cells)-1] {
			if displayWidth(strings.TrimSpace(c)) > 26 {
				return false
			}
		}
		return true
	}

	for idx, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flushTable()
			continue
		}
		if reSep.MatchString(trimmed) {
			flushTable()
			continue
		}

		// 文档标题
		if idx == 0 {
			flushTable()
			body.WriteString(para(paraOpt{align: "center", spaceAfter: 240, base: runOpt{bold: true, sz: 32}},
				runsXML(trimmed, runOpt{bold: true, sz: 32})))
			continue
		}
		// 结束行
		if strings.HasPrefix(trimmed, "（计算书结束）") {
			flushTable()
			body.WriteString(para(paraOpt{align: "center", spaceBefore: 200, base: runOpt{sz: 18}},
				runsXML(trimmed, runOpt{sz: 18})))
			continue
		}
		// 一、二、三…
		if reChapter.MatchString(trimmed) {
			flushTable()
			body.WriteString(para(paraOpt{style: "Heading1", spaceBefore: 240, spaceAfter: 120, keepNext: true},
				runsXML(trimmed, runOpt{bold: true, sz: 28})))
			continue
		}
		// 1.1 / 3.4 小节
		if reSection.MatchString(trimmed) {
			flushTable()
			body.WriteString(para(paraOpt{style: "Heading2", spaceBefore: 180, spaceAfter: 80, keepNext: true},
				runsXML(trimmed, runOpt{bold: true, sz: 24})))
			continue
		}
		// 公式行：编号 + 公式
		if m := reFormula.FindStringSubmatch(trimmed); m != nil {
			flushTable()
			body.WriteString(formulaPara(m[1], strings.TrimSpace(m[2])))
			continue
		}

		indent := len(reIndent.FindString(line))
		cells := reCols.Split(strings.TrimSpace(line), -1)

		if isTableRow(cells) {
			clean := make([]string, len(cells))
			for i, c := range cells {
				clean[i] = strings.TrimSpace(c)
			}
			tableBuf = append(tableBuf, clean)
			continue
		}
		flushTable()

		switch {
		case len(cells) == 2 && indent <= 2:
			// 参数条目：标签 + 制表位 + 值
			label := strings.TrimSpace(cells[0])
			val := strings.TrimSpace(cells[1])
			runs := runsXML(label, runOpt{}) + `<w:r><w:tab/></w:r>` + runsXML(val, runOpt{})
			body.WriteString(para(paraOpt{tabs: []tabDef{{3800, "left"}}, leftInd: 3800, hanging: 3800, spaceBefore: 20, spaceAfter: 20}, runs))
		case len(cells) == 2 && indent > 2:
			// 计算过程：缩进 + 标签 + 制表位 + 算式
			label := strings.TrimSpace(cells[0])
			val := strings.TrimSpace(cells[1])
			runs := runsXML(label, runOpt{}) + `<w:r><w:tab/></w:r>` + runsXML(val, runOpt{})
			body.WriteString(para(paraOpt{tabs: []tabDef{{2600, "left"}}, leftInd: 2600, hanging: 2600, spaceBefore: 20, spaceAfter: 20}, runs))
		case indent >= 4:
			// 续行 / 迭代行
			body.WriteString(textPara(trimmed, paraOpt{leftInd: 480, spaceBefore: 20, spaceAfter: 20}))
		default:
			body.WriteString(textPara(trimmed, paraOpt{firstLine: 420, spaceBefore: 40, spaceAfter: 40}))
		}
	}
	flushTable()

	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>` +
		body.String() +
		`<w:sectPr><w:footerReference w:type="default" r:id="rId2"/><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1417" w:right="1417" w:bottom="1417" w:left="1417" w:header="851" w:footer="992" w:gutter="0"/><w:docGrid w:type="lines" w:linePitch="312"/></w:sectPr></w:body></w:document>`

	styles := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:eastAsia="宋体" w:cs="Times New Roman"/><w:sz w:val="21"/><w:szCs w:val="21"/></w:rPr></w:rPrDefault>
<w:pPrDefault><w:pPr><w:spacing w:line="320" w:lineRule="auto" w:before="0" w:after="0"/></w:pPr></w:pPrDefault></w:docDefaults>
<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>
<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:rFonts w:ascii="Times New Roman" w:eastAsia="黑体"/><w:b/><w:sz w:val="28"/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:rFonts w:ascii="Times New Roman" w:eastAsia="黑体"/><w:b/><w:sz w:val="24"/></w:rPr></w:style>
</w:styles>`

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
<Override PartName="/word/footer1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"/>
</Types>`

	rootRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

	docRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" Target="footer1.xml"/>
</Relationships>`

	// 页脚：— 页码 —（PAGE 域）
	footer := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<w:p><w:pPr><w:jc w:val="center"/></w:pPr>
<w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t xml:space="preserve">— </w:t></w:r>
<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve"> PAGE </w:instrText></w:r>
<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>1</w:t></w:r>
<w:r><w:fldChar w:fldCharType="end"/></w:r>
<w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t xml:space="preserve"> —</w:t></w:r>
</w:p></w:ftr>`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := []struct {
		name string
		data string
	}{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRels},
		{"word/document.xml", doc},
		{"word/styles.xml", styles},
		{"word/_rels/document.xml.rels", docRels},
		{"word/footer1.xml", footer},
	}
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.data)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// exportDocx 生成 docx 并写到桌面，返回文件绝对路径
func exportDocx(text string) (string, error) {
	data, err := buildDocx(text)
	if err != nil {
		return "", err
	}
	name := "真空预压间距计算书_" + time.Now().Format("20060102_150405") + ".docx"
	dst := filepath.Join(desktopDir(), name)
	if err := os.WriteFile(dst, data, 0644); err != nil {
		alt := filepath.Join(os.TempDir(), name)
		if err2 := os.WriteFile(alt, data, 0644); err2 != nil {
			return "", err2
		}
		return alt, nil
	}
	return dst, nil
}
