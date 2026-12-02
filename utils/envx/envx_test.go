package envx

import (
	"os"
	"testing"
)

// TestSetGetClearEnv 回归：原实现写入 ".Env"、读取 ".env"，
// 写入后读不到，且读取失败时可能用空内容覆盖配置。
func TestSetGetClearEnv(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := SetEnvMap(map[string]string{"APP_MODE": "test"}); err != nil {
		t.Fatalf("SetEnvMap 失败: %v", err)
	}
	if got := GetEnv("APP_MODE"); got != "test" {
		t.Fatalf("GetEnv = %q, want %q", got, "test")
	}
	if _, err := os.Stat(".env"); err != nil {
		t.Fatalf("应写入 .env 文件: %v", err)
	}

	SetEnv("APP_NAME", "sn-utils")
	if got := GetEnv("APP_NAME"); got != "sn-utils" {
		t.Fatalf("SetEnv 后 GetEnv = %q", got)
	}
	if got := GetEnv("APP_MODE"); got != "test" {
		t.Fatalf("SetEnv 不应覆盖其他配置，APP_MODE = %q", got)
	}

	if err := Clear("APP_MODE"); err != nil {
		t.Fatalf("Clear 失败: %v", err)
	}
	if got := GetEnv("APP_MODE"); got != "" {
		t.Fatalf("Clear 后应为空，got %q", got)
	}
	if got := GetEnv("APP_NAME"); got != "sn-utils" {
		t.Fatalf("Clear 不应影响其他配置，got %q", got)
	}
}

// TestEnvironMissingFile 回归：.env 不存在时返回空 map 而非 nil。
func TestEnvironMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	// 文件不存在时按空配置处理，不应返回 nil 导致调用方拿不到 map。
	if m := Environ(); m == nil {
		t.Fatal("配置文件不存在时应返回空 map 而非 nil")
	}
}
