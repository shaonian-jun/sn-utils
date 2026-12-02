package filex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shaonian-jun/sn-utils/utils/constant"
)

// TestSafeJoinUnderBaseAllowsDoubleDotName 回归：原实现用 strings.Contains(rel, "..")
// 会把 "a..b" 这类合法文件名误判为路径穿越。
func TestSafeJoinUnderBaseAllowsDoubleDotName(t *testing.T) {
	base := t.TempDir()
	got, err := SafeJoinUnderBase(base, "a..b.txt")
	if err != nil {
		t.Fatalf("a..b.txt 应被允许: %v", err)
	}
	if want := filepath.Join(base, "a..b.txt"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestSafeJoinUnderBaseRejectsTraversal 覆盖绝对路径、Windows 盘符、上级目录与空路径的拒绝。
func TestSafeJoinUnderBaseRejectsTraversal(t *testing.T) {
	base := t.TempDir()
	for _, rel := range []string{"../x", "a/../../x", "/etc/passwd", `C:\Windows\system32`, `..\x`, ""} {
		if _, err := SafeJoinUnderBase(base, rel); err == nil {
			t.Fatalf("%q 应被拒绝", rel)
		}
	}
}

// TestSafeJoinUnderBaseRelativeBase 回归：base 为 "." 时原前缀判断会误拒全部条目。
func TestSafeJoinUnderBaseRelativeBase(t *testing.T) {
	got, err := SafeJoinUnderBase(".", "a/b.txt")
	if err != nil {
		t.Fatalf("base 为 . 时不应报错: %v", err)
	}
	if want := filepath.Join("a", "b.txt"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestSafeTmpSubPath 验证含双点的合法文件名被允许，而路径穿越与非法 ID 被拒绝。
func TestSafeTmpSubPath(t *testing.T) {
	base := t.TempDir()
	_, fp, err := SafeTmpSubPath(base, "id_1", "a..b.zip")
	if err != nil {
		t.Fatalf("a..b.zip 应被允许: %v", err)
	}
	if filepath.Base(fp) != "a..b.zip" {
		t.Fatalf("got %q", fp)
	}
	if _, _, err := SafeTmpSubPath(base, "id_1", "../evil.zip"); err == nil {
		t.Fatal("应拒绝含上级目录的文件名")
	}
	if _, _, err := SafeTmpSubPath(base, "../id", ""); err == nil {
		t.Fatal("应拒绝非法 dstpathID")
	}
}

// TestLimitFileCheckCodes 回归：原实现用 math.MinInt8 / math.MaxInt8 充当状态码。
func TestLimitFileCheckCodes(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "small.txt")
	if err := os.WriteFile(small, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := LimitFileCheck(small, "10"); code != FileCheckOK || err != nil {
		t.Fatalf("通过场景 got code=%d err=%v", code, err)
	}
	if code, err := LimitFileCheck(small, "abc"); code != FileCheckInvalidLimit || err == nil {
		t.Fatalf("参数非法场景 got code=%d err=%v", code, err)
	}

	big := filepath.Join(dir, "big.bin")
	if err := os.WriteFile(big, make([]byte, 2*1024*1024), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := LimitFileCheck(big, "1"); code != FileCheckExceedLimit || err == nil {
		t.Fatalf("超限场景 got code=%d err=%v", code, err)
	}
	if _, err := LimitFileCheck(filepath.Join(dir, "missing"), "10"); err == nil {
		t.Fatal("文件不存在应返回错误")
	}
}

// TestIsNonRootPath 回归：a..b 这类合法名称不应因包含双点被误拒。
func TestIsNonRootPath(t *testing.T) {
	if !IsNonRootPath("a..b") {
		t.Fatal("a..b 是合法路径，不应被拒绝")
	}
	for _, p := range []string{"", "/", "../a", `..\a`} {
		if IsNonRootPath(p) {
			t.Fatalf("%q 应被拒绝", p)
		}
	}
}

// TestPublicPermsAreNotWorldWritable 回归：公共权限常量原为 0777，
// 会创建全局可写的目录与文件。
func TestPublicPermsAreNotWorldWritable(t *testing.T) {
	if constant.PermPublicEntry&0o002 != 0 {
		t.Fatalf("公共目录权限 %o 不应全局可写", constant.PermPublicEntry)
	}
	if constant.PermPublicFile&0o002 != 0 {
		t.Fatalf("公共文件权限 %o 不应全局可写", constant.PermPublicFile)
	}
}
