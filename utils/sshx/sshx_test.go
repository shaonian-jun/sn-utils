package sshx

import (
	"runtime"
	"testing"
)

// isolateHome 把用户主目录指向空目录，保证测试环境没有 known_hosts。
func isolateHome(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
}

// TestClientConfigRequiresKnownHosts 回归：原实现 HostKeyCallback 恒返回 nil，
// 等价于跳过主机密钥校验；现在缺少 known_hosts 必须报错而不是静默放行。
func TestClientConfigRequiresKnownHosts(t *testing.T) {
	isolateHome(t)
	SetInsecureSkipHostKeyCheck(false)
	t.Cleanup(func() { SetInsecureSkipHostKeyCheck(false) })

	if _, err := newClientConfig("user", "pwd"); err == nil {
		t.Fatal("缺少 known_hosts 时应返回错误")
	}
}

// TestClientConfigInsecureSkip 验证显式跳过主机密钥校验后回调接受任意主机。
func TestClientConfigInsecureSkip(t *testing.T) {
	SetInsecureSkipHostKeyCheck(true)
	t.Cleanup(func() { SetInsecureSkipHostKeyCheck(false) })

	cfg, err := newClientConfig("user", "pwd")
	if err != nil {
		t.Fatalf("显式跳过后不应报错: %v", err)
	}
	if cfg.HostKeyCallback == nil {
		t.Fatal("HostKeyCallback 不应为 nil")
	}
	if err := cfg.HostKeyCallback("example.com", nil, nil); err != nil {
		t.Fatalf("跳过校验的回调应接受任意主机: %v", err)
	}
}

// TestCloseSessionNil 验证传入 nil session 时安全返回 nil。
func TestCloseSessionNil(t *testing.T) {
	if err := CloseSession(nil); err != nil {
		t.Fatalf("CloseSession(nil) = %v, want nil", err)
	}
}
