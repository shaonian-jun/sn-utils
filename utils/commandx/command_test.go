package commandx

import (
	"strings"
	"testing"
)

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

func TestExecCommandStripsLineBreaks(t *testing.T) {
	// Windows 的 cmd 输出 CRLF，修复前只去掉 \n 会残留 \r。
	if got := ExecCommand("echo hi"); got != "hi" {
		t.Fatalf("ExecCommand = %q, want %q", got, "hi")
	}
}

func TestExecWithTimeOut(t *testing.T) {
	out, err := ExecWithTimeOut("echo timeout-ok")
	if err != nil {
		t.Fatalf("ExecWithTimeOut 失败: %v", err)
	}
	if !strings.Contains(string(out), "timeout-ok") {
		t.Fatalf("ExecWithTimeOut 输出 = %q", string(out))
	}
}
