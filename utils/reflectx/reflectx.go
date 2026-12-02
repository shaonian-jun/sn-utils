// Package reflectx 提供基于反射的类型判定、结构体字段读取与字符串/值转换工具。
package reflectx

import (
	"log"
	"reflect"
	"strconv"
)

// Kind 是本包对 reflect.Kind 的粗分类，用于 CheckArray / CheckNumber 的细分匹配。
type Kind uint

const (
	// ALL_KIND 表示不区分子类型，匹配该大类下的全部类型。
	ALL_KIND Kind = iota
	// ARRAY_KIND 数组类型。
	ARRAY_KIND
	// SLICE_KIND 切片类型。
	SLICE_KIND
	// MAP_KIND map 类型。
	MAP_KIND
	// STRING_KIND 字符串类型。
	STRING_KIND
	// INTEGER_KIND 整数类型（含有符号与无符号）。
	INTEGER_KIND
	// FLOAT_KIND 浮点类型。
	FLOAT_KIND
	// BOOL_KIND 布尔类型。
	BOOL_KIND
)

// 判断是否为 array、map、slice 的 map
var arrayMap = map[reflect.Kind]Kind{
	reflect.Array: ARRAY_KIND,
	reflect.Slice: SLICE_KIND,
	reflect.Map:   MAP_KIND,
}

// 判断是否为字符串
var stringMap = map[reflect.Kind]Kind{
	reflect.String: STRING_KIND,
}

// 判断是否为布尔类型
var boolMap = map[reflect.Kind]Kind{
	reflect.Bool: BOOL_KIND,
}

// 判断是否为数字
var numberMap = map[reflect.Kind]Kind{
	reflect.Int:     INTEGER_KIND,
	reflect.Int8:    INTEGER_KIND,
	reflect.Int16:   INTEGER_KIND,
	reflect.Int32:   INTEGER_KIND,
	reflect.Int64:   INTEGER_KIND,
	reflect.Uint:    INTEGER_KIND,
	reflect.Uint8:   INTEGER_KIND,
	reflect.Uint16:  INTEGER_KIND,
	reflect.Uint32:  INTEGER_KIND,
	reflect.Uint64:  INTEGER_KIND,
	reflect.Float32: FLOAT_KIND,
	reflect.Float64: FLOAT_KIND,
}

// IsContain 是否包含某字段
func IsContain(items []string, item string) bool {
	for _, eachItem := range items {
		if eachItem == item {
			return true
		}
	}
	return false
}

// GetFieldName 获取结构体中字段的名称
func GetFieldName(structName interface{}) []string {
	if structName == nil {
		return nil
	}
	t := reflect.TypeOf(structName)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		log.Println("Check type error not Struct")
		return nil
	}
	fieldNum := t.NumField()
	result := make([]string, 0, fieldNum)
	for i := 0; i < fieldNum; i++ {
		result = append(result, t.Field(i).Name)
	}
	return result
}

// GetFieldValue 获取某字段的值。
// 原实现无条件调用 ValueOf(...).Elem()，传入非指针结构体时会 panic；
// 且字段不存在或未导出时调用 Interface() 也会 panic。
func GetFieldValue(structName interface{}, field string) interface{} {
	if structName == nil {
		return nil
	}
	t := reflect.TypeOf(structName)
	v := reflect.ValueOf(structName)
	for t.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		t = t.Elem()
		v = v.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	fv := v.FieldByName(field)
	if !fv.IsValid() || !fv.CanInterface() {
		return nil
	}
	return fv.Interface()
}

// IsZeroValue 判断 reflect.Value 是否为零值（含空字符串、空集合、nil 指针等）。
func IsZeroValue(val reflect.Value) bool {
	typeKind := val.Kind()
	switch typeKind {
	case reflect.String, reflect.Array:
		return val.Len() == 0
	case reflect.Map, reflect.Slice:
		return val.Len() == 0 || val.IsNil()
	case reflect.Bool:
		return !val.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return val.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return val.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return val.Float() == 0
	case reflect.Interface, reflect.Ptr:
		return val.IsNil()
	}
	return reflect.DeepEqual(val.Interface(), reflect.Zero(val.Type()).Interface())
}

// CheckString 判断 v（值或 reflect.Kind）是否为字符串类型。
func CheckString(v interface{}) (ok bool) {
	var typeKind reflect.Kind
	if k, isKind := v.(reflect.Kind); isKind {
		typeKind = k
	} else {
		if v == nil {
			return false
		}
		typeKind = reflect.TypeOf(v).Kind()
	}
	_, ok = stringMap[typeKind]
	return
}

// CheckBool 判断 v（值或 reflect.Kind）是否为布尔类型。
func CheckBool(v interface{}) (ok bool) {
	var typeKind reflect.Kind
	if k, isKind := v.(reflect.Kind); isKind {
		typeKind = k
	} else {
		if v == nil {
			return false
		}
		typeKind = reflect.TypeOf(v).Kind()
	}
	_, ok = boolMap[typeKind]
	return
}

// val is kind or val
func CheckArray(v interface{}, args ...interface{}) (ok bool) {
	var t Kind = ALL_KIND
	var typeKind reflect.Kind
	if k, isKind := v.(reflect.Kind); isKind {
		typeKind = k
	} else {
		if v == nil {
			return false
		}
		typeKind = reflect.TypeOf(v).Kind()
	}
	if len(args) > 0 {
		var valid bool
		if t, valid = args[0].(Kind); !valid {
			return false
		}
	}
	kind, ok := arrayMap[typeKind]
	if !ok || t == ALL_KIND {
		return
	}
	ok = kind == t
	return
}

// 检查 array、map、slice 中的值是否含有 array、map、slice、struct
func CheckArrayValueIsMulti(value reflect.Value) (ok bool, fieldNum int) {
	if !value.IsValid() {
		return false, 0
	}
	kind := value.Type().Kind()

	//检查类型是否是 array、map、slice
	ok = CheckArray(kind)
	if !ok {
		return
	}
	//检查值的类型是不是 map、array、slice 或 struct
	valueKind := value.Type().Elem().Kind()

	ok = CheckArray(valueKind)
	if !ok && valueKind != reflect.Struct {
		return
	}
	fieldNum = value.Len()
	if fieldNum > 0 {
		ok = true
	}
	return
}

// InArray 用 reflect.DeepEqual 判断 val 是否存在于切片或数组 listArr 中。
func InArray(val interface{}, listArr interface{}) (re bool) {
	if listArr == nil {
		return false
	}
	lv := reflect.ValueOf(listArr)
	if lv.Kind() != reflect.Slice && lv.Kind() != reflect.Array {
		return false
	}
	l := lv.Len()
	for i := 0; i < l; i++ {
		if reflect.DeepEqual(val, lv.Index(i).Interface()) {
			re = true
			break
		}
	}
	return
}

// ParseStr 按指定 reflect.Kind 把字符串解析为对应的基本类型值。
func ParseStr(val string, kind reflect.Kind) (re interface{}, err error) {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		re, err = strconv.ParseInt(val, 10, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		re, err = strconv.ParseUint(val, 10, 64)
	case reflect.Bool:
		re, err = strconv.ParseBool(val)
	case reflect.Float32, reflect.Float64:
		re, err = strconv.ParseFloat(val, 64)
	case reflect.String:
		re = val
	}
	return
}

// ParseReflectV 按指定 reflect.Kind 从 reflect.Value 中提取基本类型值。
func ParseReflectV(val reflect.Value, kind reflect.Kind) (re interface{}) {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		re = val.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		re = val.Uint()
	case reflect.Bool:
		re = val.Bool()
	case reflect.Float32, reflect.Float64:
		re = val.Float()
	case reflect.String:
		re = val.String()
	}
	return
}

// CheckNumber  val is kind or val
func CheckNumber(v interface{}, args ...interface{}) (ok bool) {
	var t Kind = ALL_KIND
	var typeKind reflect.Kind
	if k, isKind := v.(reflect.Kind); isKind {
		typeKind = k
	} else {
		if v == nil {
			return false
		}
		typeKind = reflect.TypeOf(v).Kind()
	}
	if len(args) > 0 {
		var valid bool
		if t, valid = args[0].(Kind); !valid {
			return false
		}
	}
	kind, ok := numberMap[typeKind]
	if !ok || t == ALL_KIND {
		return
	}
	ok = kind == t
	return
}

// IsString 是否是字符串类型
func IsString(str any) bool {
	return reflect.TypeOf(str).Kind() != reflect.String
}
