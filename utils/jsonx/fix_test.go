package json_util

import (
	"os"
	"path/filepath"
	"testing"
)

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

func TestWriteJsonReturnsIndentError(t *testing.T) {
	// 非法 JSON 字符串：json.Indent 的错误不能被静默忽略。
	if err := WriteJson("not-json", filepath.Join(t.TempDir(), "out.json")); err == nil {
		t.Fatal("expected an indent error")
	}
	if err := WriteJson(nil, filepath.Join(t.TempDir(), "out.json")); err == nil {
		t.Fatal("expected an error for nil data")
	}
}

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

func TestJSONToMapInvalidDoesNotPanic(t *testing.T) {
	if got := JSONToMap("{invalid"); got != nil {
		t.Fatalf("invalid json should return nil, got %#v", got)
	}
	if got := JSONToMap(`{"a":1}`); got["a"] != float64(1) {
		t.Fatalf("unexpected map: %#v", got)
	}
}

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

func TestStructToJsonFailureReturnsEmpty(t *testing.T) {
	if got := StructToJson(make(chan int)); got != "" {
		t.Fatalf("expected empty string on marshal failure, got %q", got)
	}
}
