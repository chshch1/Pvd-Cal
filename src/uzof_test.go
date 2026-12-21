package main

import (
	"os/exec"
	"testing"
)

// TestUzOf 用 node 跑 uzof_test.js：从 index.html 抽取 UzOf 与精确级数解比对。
// 未安装 node 时跳过（不影响纯 Go 环境构建）。
func TestUzOf(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("未安装 node，跳过 JS 计算内核测试")
	}
	out, err := exec.Command("node", "uzof_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("UzOf 回归失败：%v\n%s", err, out)
	}
	t.Log(string(out))
}
