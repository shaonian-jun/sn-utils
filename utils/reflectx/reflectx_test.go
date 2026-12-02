package reflectx

import (
	"reflect"
	"testing"
)

// sample 含导出与非导出字段，用于验证反射读取的可见性边界。
type sample struct {
	Name   string
	hidden string
}

// TestGetFieldValueAcceptsValueStruct 回归：值结构体与指针结构体都可读取，不再无条件 Elem()。
func TestGetFieldValueAcceptsValueStruct(t *testing.T) {
	// 原实现无条件调用 Elem()，传入非指针结构体会 panic。
	if got := GetFieldValue(sample{Name: "x"}, "Name"); got != "x" {
		t.Fatalf("got %#v", got)
	}
	if got := GetFieldValue(&sample{Name: "y"}, "Name"); got != "y" {
		t.Fatalf("got %#v", got)
	}
}

// TestGetFieldValueEdgeCases 覆盖缺失字段、非导出字段、nil、typed nil 与非结构体。
func TestGetFieldValueEdgeCases(t *testing.T) {
	if got := GetFieldValue(&sample{}, "Missing"); got != nil {
		t.Fatalf("missing field = %#v", got)
	}
	if got := GetFieldValue(&sample{}, "hidden"); got != nil {
		t.Fatalf("unexported field = %#v", got)
	}
	if got := GetFieldValue(nil, "Name"); got != nil {
		t.Fatalf("nil input = %#v", got)
	}
	var p *sample
	if got := GetFieldValue(p, "Name"); got != nil {
		t.Fatalf("typed nil pointer = %#v", got)
	}
	if got := GetFieldValue(42, "Name"); got != nil {
		t.Fatalf("non-struct = %#v", got)
	}
}

// TestCheckHelpersWithNil 验证 nil 不被判定为任何有效类型，基础类型判定正常。
func TestCheckHelpersWithNil(t *testing.T) {
	if CheckString(nil) || CheckBool(nil) || CheckArray(nil) || CheckNumber(nil) {
		t.Fatal("nil input should never be classified as a valid kind")
	}
	if !CheckString("abc") || !CheckArray([]int{1}) || !CheckNumber(1) {
		t.Fatal("basic kind checks regressed")
	}
}

// TestGetFieldNameAndInArray 验证字段名枚举与 InArray 对非集合入参的安全处理。
func TestGetFieldNameAndInArray(t *testing.T) {
	got := GetFieldName(&sample{})
	if !reflect.DeepEqual(got, []string{"Name", "hidden"}) {
		t.Fatalf("GetFieldName = %#v", got)
	}
	if GetFieldName(nil) != nil {
		t.Fatal("nil should give nil fields")
	}
	if !InArray(2, []int{1, 2, 3}) || InArray(9, []int{1, 2, 3}) {
		t.Fatal("InArray regressed")
	}
	if InArray(1, 42) {
		t.Fatal("non-collection should not panic or match")
	}
}
