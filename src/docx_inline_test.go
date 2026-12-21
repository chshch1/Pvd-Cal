package main

import "testing"

// 单位与标准号里的字母不能排成斜体变量（cm/s、cm²/s、cm³/s、HG/T）。
func TestInlineUnitsNotItalic(t *testing.T) {
	// 纯单位/标准号串：整段都不应出现斜体
	for _, s := range []string{"cm/s", "cm²/s", "cm³/s", "m/s", "HG/T 20578—2026"} {
		for _, tk := range inline(s) {
			if tk.opt.italic {
				t.Errorf("%q: %q 被排成了斜体", s, tk.text)
			}
		}
	}
	// 含符号的行：单位末尾的 s / 标准号里的 T 不应单独成为斜体变量
	for _, s := range []string{"q_w = 25 cm³/s", "k_h = 6.00×10⁻⁸ cm/s", "计算依据 HG/T 20578—2026"} {
		for _, tk := range inline(s) {
			if tk.opt.italic && (tk.text == "s" || tk.text == "T") {
				t.Errorf("%q: %q 被排成了斜体变量", s, tk.text)
			}
		}
	}
}

// H_0 必须排成 斜体 H + 下标 0，不能留成 "H_0" 文本。
func TestInlineH0Subscript(t *testing.T) {
	toks := inline("软土层厚度 H_0 = 14.50 m")
	var got []string
	for _, tk := range toks {
		got = append(got, tk.text)
	}
	if len(toks) < 3 || toks[1].text != "H" || !toks[1].opt.italic || toks[2].text != "0" || !toks[2].opt.sub {
		t.Fatalf("H_0 解析错误：%q", got)
	}
}
