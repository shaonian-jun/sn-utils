package stringx

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

// TestSplitHeadMultibytePrefix 回归：按 rune 切分中文前缀，不再产生非法 UTF-8。
func TestSplitHeadMultibytePrefix(t *testing.T) {
	head, tail, n := SplitHead("中文ABC12345678")
	if head != "中文ABC" || tail != "12345678" || n != 9 {
		t.Fatalf("head=%q tail=%q n=%d", head, tail, n)
	}
	if !utf8.ValidString(head) || !utf8.ValidString(tail) {
		t.Fatal("SplitHead produced invalid UTF-8")
	}
	if h, tl, l := SplitHead("123abc"); h != "" || tl != "123abc" || l != 0 {
		t.Fatalf("no letter prefix: head=%q tail=%q n=%d", h, tl, l)
	}
}

// TestShorten4StringUsesRunes 回归：缩略按 rune 计数，中文与 ASCII 混合结果正确。
func TestShorten4StringUsesRunes(t *testing.T) {
	if got := Shorten4String("中文测试abc"); got != "中文bc" {
		t.Fatalf("got %q", got)
	}
	if got := Shorten4String("abcd"); got != "abcd" {
		t.Fatalf("got %q", got)
	}
}

// TestValueToStringNoPanic 回归：float32、不支持类型与 nil 均返回字符串而不 panic。
func TestValueToStringNoPanic(t *testing.T) {
	if got := ValueToString(float32(1.5)); got != "1.5" {
		t.Fatalf("float32 = %q", got)
	}
	if got := ValueToString([]int{1, 2}); got == "" {
		t.Fatal("unsupported type should be stringified, not panic")
	}
	if got := ValueToString(nil); got != "" {
		t.Fatalf("nil = %q", got)
	}
}

// TestInterfaceConvertSafe 回归：nil 与非切片入参返回 nil，切片元素转为字符串。
func TestInterfaceConvertSafe(t *testing.T) {
	if got := InterfaceConvert(nil); got != nil {
		t.Fatalf("nil input = %#v", got)
	}
	if got := InterfaceConvert("not-a-slice"); got != nil {
		t.Fatalf("non-slice input = %#v", got)
	}
	got := InterfaceConvert([]int{1, 2})
	if !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Fatalf("got %#v", got)
	}
}

// TestIsNilZeroStruct 验证零值结构体等价于 nil，非零结构体不等价。
func TestIsNilZeroStruct(t *testing.T) {
	if !IsNil(struct{ A int }{}) {
		t.Fatal("zero struct should be nil-equivalent")
	}
	if IsNil(struct{ A int }{A: 1}) {
		t.Fatal("non-zero struct should not be nil-equivalent")
	}
}

// TestCheckRequestId 验证合法 requestId 被接受、含斜杠与空串被拒绝。
func TestCheckRequestId(t *testing.T) {
	if !CheckRequestId("abc.def-1") || !CheckRequestId("abc_1") {
		t.Fatal("valid requestId rejected")
	}
	if CheckRequestId("abc/def") || CheckRequestId("") {
		t.Fatal("invalid requestId accepted")
	}
}
