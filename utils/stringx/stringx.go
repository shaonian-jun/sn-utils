// Package stringx 提供字符串判空、类型转换、脱敏与格式校验工具。
package stringx

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/shaonian-jun/sn-utils/utils/constant"
	"github.com/sirupsen/logrus"
)

// BankStr 单个空格字符串常量。
const BankStr = " "

var (
	// 预编译正则表达式，避免每次调用重复编译。
	sqlInjectRe = regexp.MustCompile(constant.SqlSensitive)
	// requestIDRe 校验 requestId：单段，或由点分隔的两段字母、数字、下划线、连字符。
	requestIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.[a-zA-Z0-9_-]+$|^[a-zA-Z0-9_-]+$`)
)

// ToString 将任意类型转换为字符串
func ToString(this any) string {
	if this == nil {
		return ""
	}
	switch val := this.(type) {
	case int:
		return strconv.Itoa(val)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	case string:
		return val
	default:
		marshal, err := json.Marshal(this)
		if err != nil {
			return ""
		}
		return string(marshal)
	}
}

// IsEmpty 检查字符串是否为空或特定的空值。
func IsEmpty(result string) bool {
	result = strings.TrimSpace(result)
	return result == "" || result == "null" || result == "[]" || result == "{}"
}

// IsNotEmpty 是 IsEmpty 的取反：非空且不为 null、[] 或 {}。
func IsNotEmpty(result string) bool {
	return !IsEmpty(result)
}

// IsNil 判断给定的对象是否为空。
func IsNil(obj any) bool {
	if obj == nil {
		return true
	}
	v := reflect.ValueOf(obj)
	switch v.Kind() {
	case reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	default:
		return v.IsZero()
	}
}

// IsNotNil 是 IsNil 的取反。
func IsNotNil(obj any) bool {
	return !IsNil(obj)
}

// ValueToString 将基本类型或任意值转为字符串；不再对非基本类型 panic。
func ValueToString(value interface{}) string {
	val := reflect.ValueOf(value)
	if !val.IsValid() {
		return ""
	}
	switch val.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(val.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(val.Uint(), 10)
	case reflect.Float32:
		return strconv.FormatFloat(val.Float(), 'g', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(val.Float(), 'g', -1, 64)
	case reflect.Complex64, reflect.Complex128:
		c := val.Complex()
		return strconv.FormatFloat(real(c), 'g', -1, 64) + "+" + strconv.FormatFloat(imag(c), 'g', -1, 64) + "i"
	case reflect.String:
		return val.String()
	case reflect.Bool:
		return strconv.FormatBool(val.Bool())
	default:
		if val.CanInterface() {
			return fmt.Sprint(val.Interface())
		}
		return ""
	}
}

// ChecKStrExistSame 判断可变参数中是否存在去除首尾空白后重复的字符串。
func ChecKStrExistSame(args ...string) bool {
	mapp := make(map[string]struct{}, len(args))
	for _, arg := range args {
		mapp[strings.TrimSpace(arg)] = struct{}{}
	}
	return len(mapp) != len(args)
}

// IsChinese 判断字符串中是否包含汉字（Unicode Han）。
func IsChinese(str string) bool {
	for _, v := range str {
		if unicode.Is(unicode.Han, v) {
			return true
		}
	}
	return false
}

// CapitalizeFirstLetter 将字符串的首字母转换为大写
func CapitalizeFirstLetter(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// LowercaseFirstLetter 将字符串的首字母转换为小写
func LowercaseFirstLetter(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

// InterfaceConvert interface{} 转 string 数组。
// 原实现在 nil 入参或非 string 元素时 panic，此处做安全处理。
func InterfaceConvert(origin interface{}) []string {
	if origin == nil {
		return nil
	}
	v := reflect.ValueOf(origin)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		logrus.Errorf("InterfaceConvert Error")
		return nil
	}
	result := make([]string, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i)
		if item.CanInterface() {
			result = append(result, ValueToString(item.Interface()))
		} else {
			result = append(result, fmt.Sprint(item))
		}
	}
	return result
}

// CheckSQLCharater 检查字符串中是否包含 SQL 注入关键字或特殊字符
// 返回 true：字符串安全（不包含 SQL 注入关键字）
// 返回 false：字符串不安全（包含 SQL 注入关键字）
func CheckSQLCharater(matchStrs ...string) bool {
	for _, matchStr := range matchStrs {
		if sqlInjectRe.MatchString(matchStr) {
			return false
		}
	}
	return true
}

// Desensitize 脱敏并加密
func Desensitize(data string, dataType string) (string, error) {
	switch dataType {
	case constant.Oid:
		return maskOid(data)
	case constant.Phone:
		return maskPhone(data)
	case constant.Email:
		return maskEmail(data)
	default:
		return "", errors.New("invalid dataType")
	}
}

// oid脱敏 去除开头的字符后 取前四位和后四位，如果不足8位直接报错，替换的字符不足4位时自动填充4个*
func maskOid(id string) (string, error) {
	_, tail, headLength := SplitHead(id)
	if len(tail) < 8 {
		logrus.Errorf("tail:[%s]", tail)
		return "", errors.New("invalid oid format")
	}

	prefix := id[:4]
	suffix := id[len(id)-4:]
	count := 8
	if headLength > 0 {
		prefix = id[:headLength+4]
		count = headLength + 8
	}
	replaceCount := len(id) - count
	if replaceCount < 4 {
		replaceCount = 4
	}
	return prefix + strings.Repeat("*", replaceCount) + suffix, nil
}

// 手机号脱敏
func maskPhone(phone string) (string, error) {
	if len(phone) != 11 {
		return "", errors.New("invalid phone format")
	}
	return phone[:3] + "****" + phone[7:], nil
}

// 邮箱脱敏（按 rune 处理本地部分，避免非 ASCII 字符被截断）
func maskEmail(email string) (string, error) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[1]) == 0 {
		return "", errors.New("invalid email format")
	}

	local := []rune(parts[0])
	domain := parts[1]
	if !strings.Contains(domain, ".") {
		return "", errors.New("invalid email format")
	}
	replaceCount := len(local) - 1
	if replaceCount < 3 {
		replaceCount = 3
	}
	return string(local[0]) + strings.Repeat("*", replaceCount) + "@" + domain, nil
}

// SplitHead 分隔字符串的字符头
// 返回:
//
//	head - 开头的连续字母部分
//	tail - 剩余部分
//	headLength - 字符头的字节长度（可用作字符串切片偏移）
func SplitHead(s string) (head, tail string, headLength int) {
	if s == "" {
		return "", "", 0
	}
	// 用 range 的字节下标切分。原实现按 rune 计数再用字节切片，
	// 遇到多字节字母前缀会切出非法 UTF-8。
	for i, r := range s {
		if !unicode.IsLetter(r) {
			return s[:i], s[i:], i
		}
	}
	return s, "", len(s)
}

// CheckRequestId 检查字符串是否符合requestId规范
func CheckRequestId(requestId string) bool {
	if IsEmpty(requestId) {
		return false
	}
	return requestIDRe.MatchString(requestId)
}

// Shorten4String 长度>4取前2+后2，否则返回原字符串（按字符而非字节计算）。
func Shorten4String(s string) string {
	runes := []rune(s)
	if len(runes) <= 4 {
		return s
	}
	return string(runes[:2]) + string(runes[len(runes)-2:])
}
