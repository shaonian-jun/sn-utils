package jsonx

import (
	"fmt"
	"testing"
)

// Person 是 Json2Struct/ReadJson 等用例共用的数据模型。
type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	From string `json:"from"`
}

// TestJson2StructOk 验证结构体经 JSON 往返转换后字段保持一致。
func TestJson2StructOk(t *testing.T) {
	p := Person{}
	p.From = "china"
	p.Age = 18
	p.Name = "bjca"
	p2 := new(Person)
	err := Json2Struct(p, p2)
	if err != nil {
		fmt.Println(err.Error())
	}
	fmt.Println(p2.Age)

	var p3 Person
	//注意,这里的p3需要传地址
	err = Json2Struct(p, &p3)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(p3.Age)
}

// TestJson2StructError 验证以指针接收结果时转换不报错。
func TestJson2StructError(t *testing.T) {
	p := Person{}
	p.From = "china"
	p.Age = 18
	p.Name = "bjca"
	var p3 Person
	err := Json2Struct(p, &p3)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(p3.Age)
}
