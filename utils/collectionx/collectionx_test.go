package collectionx

import (
	"reflect"
	"testing"
)

// inner 用作 ToMap 嵌套结构体字段的测试数据。
type inner struct {
	Code string `json:"code"`
}

// 把嵌套结构体放在首位：原实现遇到 struct 字段会 break，
// 导致后续 Name/Age 字段全部丢失。
type outer struct {
	Inner  inner  `json:"inner"`
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Nil    *inner
	hidden string
}

// TestToMapNestedAndFollowingFields 回归：嵌套结构体位于首位时后续字段不再被 break 丢弃。
func TestToMapNestedAndFollowingFields(t *testing.T) {
	in := outer{Inner: inner{Code: "c"}, Name: "n", Age: 7, hidden: "x"}
	got, err := ToMap(in, "json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{"code": "c", "name": "n", "age": 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ToMap() = %#v, want %#v", got, want)
	}
}

// TestToMapPointerAndInvalidInput 覆盖指针入参，并要求 nil 指针与非结构体返回错误。
func TestToMapPointerAndInvalidInput(t *testing.T) {
	got, err := ToMap(&outer{Inner: inner{Code: "c"}, Name: "n"}, "json")
	if err != nil {
		t.Fatal(err)
	}
	if got["code"] != "c" || got["name"] != "n" {
		t.Fatalf("ToMap(pointer) = %#v", got)
	}
	if _, err = ToMap((*outer)(nil), "json"); err == nil {
		t.Fatal("nil struct pointer should return error")
	}
	if _, err = ToMap(123, "json"); err == nil {
		t.Fatal("non-struct should return error")
	}
}

// TestMapUnionWithEmptySecondMap 回归：第二个 map 为空时不应返回空结果，冲突键由后者覆盖。
func TestMapUnionWithEmptySecondMap(t *testing.T) {
	x := map[string]string{"a": "1", "b": "2"}
	got := MapUnion(x, map[string]string{})
	if !reflect.DeepEqual(got, x) {
		t.Fatalf("MapUnion(x, empty) = %#v, want %#v", got, x)
	}
	got = MapUnion(x, map[string]string{"a": "9"})
	if got["a"] != "9" || got["b"] != "2" {
		t.Fatalf("MapUnion conflict = %#v", got)
	}
}

// TestContainsFastDoesNotMutateInput 回归：查找过程不得就地排序修改入参切片。
func TestContainsFastDoesNotMutateInput(t *testing.T) {
	in := []string{"c", "a", "b"}
	if !ContainsFast(in, "b") {
		t.Fatal("expected to find b")
	}
	if in[0] != "c" || in[1] != "a" || in[2] != "b" {
		t.Fatalf("input was mutated: %#v", in)
	}
	if ContainsFast(in, "z") {
		t.Fatal("unexpected match")
	}
}

// TestReverseAny 验证切片反转，以及非集合类型与 nil 安全返回。
func TestReverseAny(t *testing.T) {
	s := []int{1, 2, 3}
	ReverseAny(s)
	if !reflect.DeepEqual(s, []int{3, 2, 1}) {
		t.Fatalf("ReverseAny = %#v", s)
	}
	// 非集合类型应安全返回，不应 panic。
	ReverseAny(42)
	ReverseAny(nil)
}

// TestSetOperations 覆盖 Unique/Intersect/Union/Difference 的基本结果与去重。
func TestSetOperations(t *testing.T) {
	if got := Unique([]int{1, 1, 2}); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("Unique = %#v", got)
	}
	if got := Intersect([]int{1, 2, 2, 3}, []int{2, 2, 4}); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("Intersect = %#v", got)
	}
	if got := Union([]int{1, 2}, []int{2, 3}); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Union = %#v", got)
	}
	if got := Difference([]int{1, 2, 3}, []int{2}); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatalf("Difference = %#v", got)
	}
}
