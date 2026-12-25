package main

import (
	"os/exec"
	"testing"
)

// TestCalc 用 node 跑 calc_test.js：抽取 index.html 的计算区块，验证 solveDe / UOf / consolOf 等。
func TestCalc(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("未安装 node，跳过 JS 计算内核测试")
	}
	out, err := exec.Command("node", "calc_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("计算内核回归失败：%v\n%s", err, out)
	}
	t.Log(string(out))
}
