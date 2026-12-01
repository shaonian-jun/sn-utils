package xmlx

import (
	"os"
	"path/filepath"
	"testing"
)

type testConfig struct {
	Name string `xml:"name"`
	Port int    `xml:"port"`
}

func TestParseXMLFillsObject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.xml")
	data := `<?xml version="1.0" encoding="UTF-8"?><config><name>abc</name><port>8080</port></config>`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var cfg testConfig
	if err := ParseXML(path, &cfg); err != nil {
		t.Fatal(err)
	}
	// 原实现传入 &obj（*interface{}），调用方对象始终为空。
	if cfg.Name != "abc" || cfg.Port != 8080 {
		t.Fatalf("object not filled: %+v", cfg)
	}
}

func TestSaveAndParseXMLRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.xml")
	in := testConfig{Name: "xyz", Port: 9090}
	if err := SaveXmlObj(in, path); err != nil {
		t.Fatal(err)
	}
	var out testConfig
	if err := ParseXML(path, &out); err != nil {
		t.Fatal(err)
	}
	if out.Name != in.Name || out.Port != in.Port {
		t.Fatalf("round trip = %+v, want %+v", out, in)
	}
}

func TestReadXmlObjByBytesGBK(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="GBK"?><config><name>abc</name></config>`)
	var out testConfig
	if err := ReadXmlObjByBytes(data, &out); err != nil {
		t.Fatal(err)
	}
	if out.Name != "abc" {
		t.Fatalf("name = %q", out.Name)
	}
}
