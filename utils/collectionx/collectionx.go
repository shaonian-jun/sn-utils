// Package collectionx 提供切片与 map 的去重、集合运算及结构体转 map 等通用操作。
package collectionx

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// UniqStrEle 通过 map 键的唯一性去重，保持元素首次出现的顺序。
func UniqStrEle(s []string) []string {
	result := make([]string, 0, len(s))
	m := make(map[string]struct{}, len(s))
	for _, v := range s {
		if _, ok := m[v]; !ok {
			result = append(result, v)
			m[v] = struct{}{}
		}
	}
	return result
}

// Find 获取一个切片并在其中查找元素。如果找到它，它将返回它的密钥，否则它将返回-1和一个错误的bool。
func Find(slice []string, val string) (int, bool) {
	for i, item := range slice {
		if item == val {
			return i, true
		}
	}
	return -1, false
}

// GMinus 两个数组求差集
func GMinus(removeDp, origi []string) [][]string {
	var c [][]string
	for _, val := range removeDp {
		var tmp []string
		for _, val2 := range origi {
			if val == val2 {
				tmp = append(tmp, val2)
			}
		}
		c = append(c, tmp)
	}
	return c
}

// ToMap 将结构体转为单层 map，支持嵌套结构体。
// 修复要点：嵌套结构体字段不再用 break 中断同层遍历；空指针字段跳过而不 panic；
// 未导出字段不调用 Interface；错误信息使用入参本身的类型。
func ToMap(in interface{}, tag string) (map[string]interface{}, error) {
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
	type item struct {
		value reflect.Value
		depth int
	}
	const maxDepth = 32 // 防止指针自引用的结构体无限展开
	queue := []item{{value: v}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		t := cur.value.Type()
		for i := 0; i < cur.value.NumField(); i++ {
			fieldType := t.Field(i)
			fv := cur.value.Field(i)
			for fv.Kind() == reflect.Ptr || fv.Kind() == reflect.Interface {
				if fv.IsNil() {
					fv = reflect.Value{}
					break
				}
				fv = fv.Elem()
			}
			if !fv.IsValid() || !fv.CanInterface() {
				continue
			}
			if fv.Kind() == reflect.Struct {
				if cur.depth < maxDepth {
					queue = append(queue, item{value: fv, depth: cur.depth + 1})
				}
				continue
			}
			if tagValue := fieldType.Tag.Get(tag); tagValue != "" {
				out[tagValue] = fv.Interface()
			}
		}
	}
	return out, nil
}

// MapUnion map 求并集，key 相同时保留 y 的 value（与原实现语义一致）。
// 原实现为 O(n*m) 且当 y 为空时返回空 map，属于明显错误。
func MapUnion(x, y map[string]string) map[string]string {
	mbp := make(map[string]string, len(x)+len(y))
	for k, v := range x {
		mbp[k] = v
	}
	for k, v := range y {
		mbp[k] = v
	}
	return mbp
}

// MapXUnion map求并集，并且在key相同的情况下保留x的value
func MapXUnion(x, y map[string]string) map[string]string {
	mbp := make(map[string]string, len(x)+len(y))
	for k, v := range x {
		mbp[k] = v
	}
	for k, v := range y {
		if _, ok := mbp[k]; !ok {
			mbp[k] = v
		}
	}
	return mbp
}

// IsEmpty 判断集合是否为空
func IsEmpty(collection any) bool {
	if collection == nil {
		return true
	}
	v := reflect.ValueOf(collection)
	switch v.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
		return v.Len() == 0
	default:
		return false
	}
}

// IsNotEmpty 判断集合是否为空
func IsNotEmpty(collection any) bool {
	return !IsEmpty(collection)
}

// ReverseAny 数组/切片反转（原地）。对不支持的类型静默返回，不再 panic。
func ReverseAny(s interface{}) {
	if s == nil {
		return
	}
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return
	}
	if v.Kind() == reflect.Array && !v.CanSet() {
		return
	}
	n := v.Len()
	if n < 2 {
		return
	}
	tmp := reflect.New(v.Type().Elem()).Elem()
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		tmp.Set(v.Index(i))
		v.Index(i).Set(v.Index(j))
		v.Index(j).Set(tmp)
	}
}

// Unique 去重函数，返回一个去重后的切片
func Unique[T comparable](arr []T) []T {
	seen := make(map[T]struct{}, len(arr))
	result := make([]T, 0, len(arr))
	for _, v := range arr {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// Intersect 求交集函数，返回两个切片的交集
func Intersect[T comparable](arr1, arr2 []T) []T {
	seen := make(map[T]struct{}, len(arr1))
	for _, v := range arr1 {
		seen[v] = struct{}{}
	}
	result := make([]T, 0, min(len(arr1), len(arr2)))
	for _, v := range arr2 {
		if _, ok := seen[v]; ok {
			result = append(result, v)
			delete(seen, v) // 避免重复添加
		}
	}
	return result
}

// Difference 求差集函数，返回两个切片的差集
func Difference[T comparable](arr1, arr2 []T) []T {
	seen := make(map[T]struct{}, len(arr2))
	for _, v := range arr2 {
		seen[v] = struct{}{}
	}
	result := make([]T, 0, len(arr1))
	for _, v := range arr1 {
		if _, ok := seen[v]; !ok {
			result = append(result, v)
		}
	}
	return result
}

// BidirectionalDifference 同时返回 arr1-arr2 与 arr2-arr1 两个方向的差集。
func BidirectionalDifference[T comparable](arr1, arr2 []T) ([]T, []T) {
	diff1 := Difference(arr1, arr2)
	diff2 := Difference(arr2, arr1)
	return diff1, diff2
}

// Union 求并集函数，返回两个切片的并集
func Union[T comparable](arr1, arr2 []T) []T {
	seen := make(map[T]struct{}, len(arr1)+len(arr2))
	result := make([]T, 0, len(arr1)+len(arr2))
	for _, slice := range [][]T{arr1, arr2} {
		for _, v := range slice {
			if _, ok := seen[v]; !ok {
				seen[v] = struct{}{}
				result = append(result, v)
			}
		}
	}
	return result
}

// UnionAll 对任意多个切片求并集，保持元素首次出现的顺序。
func UnionAll[T comparable](slices ...[]T) []T {
	total := 0
	for _, slice := range slices {
		total += len(slice)
	}
	seen := make(map[T]struct{}, total)
	result := make([]T, 0, total)
	for _, slice := range slices {
		for _, v := range slice {
			if _, ok := seen[v]; !ok {
				seen[v] = struct{}{}
				result = append(result, v)
			}
		}
	}
	return result
}

// ContainsFast 快速对比查找数组中是否包含指定值。
// 原实现就地排序入参切片，会静默修改调用方数据；此处改为在副本上排序。
func ContainsFast(values []string, target string) bool {
	sorted := append([]string(nil), values...)
	sort.Strings(sorted)
	index := sort.SearchStrings(sorted, target)
	return index < len(sorted) && sorted[index] == target
}

// TrimSpaceAndFilter 字符串切片：每个元素去空格 + 过滤空字符串，返回新数组
func TrimSpaceAndFilter(arr []string) []string {
	result := make([]string, 0, len(arr))
	for _, s := range arr {
		trimmed := strings.TrimSpace(s)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// IsEmptyMap 判断map是否为空
func IsEmptyMap[K comparable, V any](m map[K]V) bool {
	return len(m) == 0
}

// MapContainsKey 判断map是否包含key
func MapContainsKey[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}

// IntJoin 用 sep 连接整数切片；空切片返回空字符串。
func IntJoin(arr []int, sep string) string {
	if len(arr) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(strconv.Itoa(arr[0]))
	for _, v := range arr[1:] {
		sb.WriteString(sep)
		sb.WriteString(strconv.Itoa(v))
	}
	return sb.String()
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
