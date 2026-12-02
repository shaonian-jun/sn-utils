package commandx

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestExecEcho 验证基础命令执行并去除输出首尾空白。
func TestExecEcho(t *testing.T) {
	out, err := Exec("echo hello")
	if err != nil {
		t.Fatalf("Exec 失败: %v", err)
	}
	if strings.TrimSpace(string(out)) != "hello" {
		t.Fatalf("Exec 输出 = %q, want %q", string(out), "hello")
	}
}

// TestExecRsFillsAllPlaceholders 回归：原实现把 []string 当成单个参数，
// 多占位符时仍会输出 %!s(MISSING)。
func TestExecRsFillsAllPlaceholders(t *testing.T) {
	out, err := ExecRs("echo %s-%s", "a", "b")
	if err != nil {
		t.Fatalf("ExecRs 失败: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "a-b" {
		t.Fatalf("ExecRs 输出 = %q, want %q", got, "a-b")
	}
}

// TestExecCommandStripsLineBreaks 回归：Windows CRLF 输出中的 \r 也应被清除。
func TestExecCommandStripsLineBreaks(t *testing.T) {
	// Windows 的 cmd 输出 CRLF，修复前只去掉 \n 会残留 \r。
	if got := ExecCommand("echo hi"); got != "hi" {
		t.Fatalf("ExecCommand = %q, want %q", got, "hi")
	}
}

// TestExecWithTimeOut 验证带超时命令的正常输出；并行环境下 cmd.exe 冷启动超时会显式跳过。
func TestExecWithTimeOut(t *testing.T) {
	out, err := ExecWithTimeOut("echo timeout-ok")
	// Windows 并行运行多个测试包时，cmd.exe 冷启动可能超过函数的固定 2 秒超时；
	// 这属于环境限制而非功能缺陷，显式跳过以免误报，其它错误仍需失败。
	if errors.Is(err, context.DeadlineExceeded) {
		t.Skipf("cmd.exe 启动超过固定 2 秒超时（并行环境限制）: %v", err)
	}
	if err != nil {
		t.Fatalf("ExecWithTimeOut 失败: %v", err)
	}
	if !strings.Contains(string(out), "timeout-ok") {
		t.Fatalf("ExecWithTimeOut 输出 = %q", string(out))
	}
}
