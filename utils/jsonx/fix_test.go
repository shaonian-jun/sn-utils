package jsonx

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReadJsonFillsModel 回归：ReadJson 必须填充调用方传入的对象，而非解码到临时 interface{}。
func TestReadJsonFillsModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "person.json")
	data := `{"name":"bjca","age":18,"from":"china"}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var p Person
	if got := ReadJson(&p, path); got == nil {
		t.Fatal("ReadJson returned nil")
	}
	if p.Name != "bjca" || p.Age != 18 || p.From != "china" {
		t.Fatalf("model was not filled: %+v", p)
	}
}

// TestWriteJsonReturnsIndentError 回归：json.Indent 失败与 nil 数据必须返回错误。
func TestWriteJsonReturnsIndentError(t *testing.T) {
	// 非法 JSON 字符串：json.Indent 的错误不能被静默忽略。
	if err := WriteJson("not-json", filepath.Join(t.TempDir(), "out.json")); err == nil {
		t.Fatal("expected an indent error")
	}
	if err := WriteJson(nil, filepath.Join(t.TempDir(), "out.json")); err == nil {
		t.Fatal("expected an error for nil data")
	}
}

// TestWriteJsonWritesValidContent 验证合法数据写出非空格式化内容。
func TestWriteJsonWritesValidContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	if err := WriteJson(map[string]int{"a": 1}, path); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatal("empty file written")
	}
}

// TestJSONToMapInvalidDoesNotPanic 验证非法 JSON 返回 nil，合法对象数值按 float64 解析。
func TestJSONToMapInvalidDoesNotPanic(t *testing.T) {
	if got := JSONToMap("{invalid"); got != nil {
		t.Fatalf("invalid json should return nil, got %#v", got)
	}
	if got := JSONToMap(`{"a":1}`); got["a"] != float64(1) {
		t.Fatalf("unexpected map: %#v", got)
	}
}

// TestStruct2MapSafe 验证非结构体入参返回空 map，结构体字段按字段名映射。
func TestStruct2MapSafe(t *testing.T) {
	if got := Struct2Map(42); len(got) != 0 {
		t.Fatalf("non-struct should give empty map: %#v", got)
	}
	p := &Person{Name: "n", Age: 3}
	got := Struct2Map(p)
	if got["Name"] != "n" || got["Age"] != 3 {
		t.Fatalf("Struct2Map = %#v", got)
	}
}

// TestStructToJsonFailureReturnsEmpty 验证不可序列化类型（chan）返回空字符串。
func TestStructToJsonFailureReturnsEmpty(t *testing.T) {
	if got := StructToJson(make(chan int)); got != "" {
		t.Fatalf("expected empty string on marshal failure, got %q", got)
	}
}
