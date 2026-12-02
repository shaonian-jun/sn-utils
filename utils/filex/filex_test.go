package filex

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestReadFileBytesMissingFile 回归：文件打开失败时应返回错误，不再对 nil 句柄 defer Close。
func TestReadFileBytesMissingFile(t *testing.T) {
	// 原实现在 err 判断前 defer nil *os.File，会空指针解引用。
	if _, err := ReadFileBytes(filepath.Join(t.TempDir(), "missing.bin")); err == nil {
		t.Fatal("expected an error")
	}
}

// TestGetBetweenStr 覆盖正常提取、结束标记在前与标记缺失三种情形。
func TestGetBetweenStr(t *testing.T) {
	if got := GetBetweenStr("pre[value]post", "[", "]"); got != "value" {
		t.Fatalf("got %q", got)
	}
	// end 出现在 start 之前时，原实现切片越界 panic。
	if got := GetBetweenStr("END ... START ...", "START", "END"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
	if got := GetBetweenStr("abc", "[", "]"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

// TestWriteToFileFlushes 验证 bufio 刷盘生效，且创建失败返回错误而非 panic。
func TestWriteToFileFlushes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := WriteToFile(path, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "hello" {
		t.Fatalf("content = %q, err = %v", b, err)
	}
	if err = WriteToFile(filepath.Join(t.TempDir(), "no-such-dir", "a.txt"), []byte("x")); err == nil {
		t.Fatal("expected create error, not a nil-pointer panic")
	}
}

// TestIsZipFileShortRead 验证短于 ZIP 头的文件被判为非 ZIP 且不报错。
func TestIsZipFileShortRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "short.zip")
	if err := os.WriteFile(path, []byte("PK"), 0600); err != nil {
		t.Fatal(err)
	}
	ok, err := IsZipFile(path)
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

// TestIsTarArchiveShortFile 验证短于 tar 头的文件被判为非 tar 且不报错。
func TestIsTarArchiveShortFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "short.tar")
	if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	ok, err := IsTarArchive(path)
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

// TestDeCompressRejectsZipSlip 回归：包含 ../ 的条目必须被拒绝，防止解压路径穿越。
func TestDeCompressRejectsZipSlip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("../evil.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("x"))
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "bad.zip")
	if err = os.WriteFile(zipPath, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err = DeCompress(zipPath, t.TempDir()); err == nil {
		t.Fatal("expected zip-slip rejection")
	}
}

// TestDeCompressNormalEntry 回归：合法条目在修复路径判断后仍应正常解压。
func TestDeCompressNormalEntry(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("ok.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("hello"))
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "ok.zip")
	if err = os.WriteFile(zipPath, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "dest")
	if err = DeCompress(zipPath, dest); err != nil {
		t.Fatalf("normal extraction failed: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "ok.txt"))
	if err != nil || string(b) != "hello" {
		t.Fatalf("content = %q, err = %v", b, err)
	}
}
