package stringx

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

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

func TestShorten4StringUsesRunes(t *testing.T) {
	if got := Shorten4String("中文测试abc"); got != "中文bc" {
		t.Fatalf("got %q", got)
	}
	if got := Shorten4String("abcd"); got != "abcd" {
		t.Fatalf("got %q", got)
	}
}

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

func TestIsNilZeroStruct(t *testing.T) {
	if !IsNil(struct{ A int }{}) {
		t.Fatal("zero struct should be nil-equivalent")
	}
	if IsNil(struct{ A int }{A: 1}) {
		t.Fatal("non-zero struct should not be nil-equivalent")
	}
}

func TestCheckRequestId(t *testing.T) {
	if !CheckRequestId("abc.def-1") || !CheckRequestId("abc_1") {
		t.Fatal("valid requestId rejected")
	}
	if CheckRequestId("abc/def") || CheckRequestId("") {
		t.Fatal("invalid requestId accepted")
	}
}
