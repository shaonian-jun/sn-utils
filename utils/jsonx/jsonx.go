// Package jsonx 提供 JSON 与 map/结构体互转及 JSON 文件读写工具。
package jsonx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/shaonian-jun/sn-utils/utils/constant"
	"github.com/sirupsen/logrus"
)

// IsJSON 判断字符串是否为合法的 JSON 值。
// 解码目标为 json.RawMessage，因此对象、数组、字符串、数字、布尔与 null 均返回 true。
func IsJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}

// JSONToMap json转map函数，通用。
// 解析失败返回 nil 而不 panic；需要错误详情时请直接使用 json.Unmarshal。
func JSONToMap(str string) map[string]interface{} {
	if len(str) == 0 {
		return nil
	}

	var tempMap map[string]interface{}
	if err := json.Unmarshal([]byte(str), &tempMap); err != nil {
		logrus.Errorf("JSONToMap unmarshal error:[%v]\n", err)
		return nil
	}
	return tempMap
}

// Json2Struct 将数据通过json转换为指定的结构体，注意：model参数需要在调用该接口前完成初始化,否则会报错
func Json2Struct(data interface{}, model interface{}) error {
	marshal, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(marshal, model)
}

// MapToJSON map转json；序列化失败返回空字符串。
func MapToJSON(tempMap *map[string]interface{}) string {
	data, err := json.Marshal(tempMap)
	if err != nil {
		return ""
	}
	return string(data)
}

// StructToMap 按 tag 取字段值；空指针、非结构体、未导出字段均做安全处理。
func StructToMap(in interface{}, tagName string) (map[string]interface{}, error) {
	if in == nil {
		return nil, fmt.Errorf("ToMap only accepts struct or struct pointer; got <nil>")
	}
	v := reflect.ValueOf(in)
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil, fmt.Errorf("ToMap only accepts struct or struct pointer; got %T", in)
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("ToMap only accepts struct or struct pointer; got %T", in)
	}

	out := make(map[string]interface{})
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		fi := t.Field(i)
		if tagValue := fi.Tag.Get(tagName); tagValue != "" {
			if fv := v.Field(i); fv.CanInterface() {
				out[tagValue] = fv.Interface()
			}
		}
	}
	return out, nil
}

// Model2Map 通过 JSON 序列化把对象转换为 map；失败时返回空 map。
func Model2Map(obj interface{}) map[string]interface{} {
	var mbp = make(map[string]interface{})
	marshal, err := json.Marshal(obj)
	if err != nil {
		return mbp
	}
	if err = json.Unmarshal(marshal, &mbp); err != nil {
		return mbp
	}
	return mbp
}

// Struct2Map 按字段名取值；移除了无意义的 println 调试输出，并支持指针与非结构体入参。
func Struct2Map(obj interface{}) map[string]interface{} {
	data := make(map[string]interface{})
	if obj == nil {
		return data
	}
	objType := reflect.TypeOf(obj)
	objValue := reflect.ValueOf(obj)
	for objType.Kind() == reflect.Ptr {
		if objValue.IsNil() {
			return data
		}
		objType = objType.Elem()
		objValue = objValue.Elem()
	}
	if objType.Kind() != reflect.Struct {
		return data
	}
	for i := 0; i < objType.NumField(); i++ {
		if fv := objValue.Field(i); fv.CanInterface() {
			data[objType.Field(i).Name] = fv.Interface()
		}
	}
	return data
}

// StructToJson 转换从json的字段必须首字母大写；失败返回空字符串而不是错误文本。
func StructToJson(obj interface{}) string {
	jsonByte, err := json.MarshalIndent(obj, "", " ")
	if err != nil {
		logrus.Errorf("StructToJson json.MarshalIndent error:[%v]\n", err)
		return ""
	}
	return string(jsonByte)
}

// WriteJson 写入json文件。
// 原实现中 else 分支用 := 遮蔽了外层 err，导致 json.Indent 的错误被静默忽略、
// 可能写出空文件；此处统一处理并检查每一步错误。
func WriteJson(dataModel interface{}, path string) error {
	if dataModel == nil {
		return fmt.Errorf("WriteJson: nil data")
	}

	var raw []byte
	if s, ok := dataModel.(string); ok {
		raw = []byte(s)
	} else {
		data, err := json.Marshal(dataModel)
		if err != nil {
			logrus.Errorf("WriteJson json.Marshal err:[%v]\n", err)
			return err
		}
		raw = data
	}

	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "\t"); err != nil {
		logrus.Errorf("WriteJson json.Indent err:[%v]\n", err)
		return err
	}
	if err := os.WriteFile(path, out.Bytes(), constant.PermPublicFile); err != nil {
		logrus.Errorf("WriteJson WriteFile err:[%v]\n", err)
		return err
	}
	return nil
}

// ReadJson 读取json文件并填充调用方传入的 model。
// 原实现解码到 &info（*interface{}），实际内容被解成 map，model 从未被填充。
func ReadJson(model interface{}, jsonPath string) interface{} {
	jsonFile, err := os.Open(filepath.Clean(jsonPath))
	if err != nil {
		logrus.Printf("ReadJson open json file_util %v error [ %v ]", jsonPath, err)
		return nil
	}
	defer jsonFile.Close()

	if err = json.NewDecoder(jsonFile).Decode(model); err != nil {
		logrus.Printf("ReadJson decode error [ %v ]", err)
		return nil
	}
	return model
}
