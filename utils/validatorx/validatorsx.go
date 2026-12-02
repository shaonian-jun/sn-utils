package validatorx

import (
	// "errors"
	"fmt"
	"net"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/shaonian-jun/sn-utils/utils/reflectx"
)

// 预编译正则，避免每次调用都重新编译；正则文本与原实现保持一致。
var (
	ipv4Reg        = regexp.MustCompile(`^(([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.)(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){2}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$`)
	validDomainReg = regexp.MustCompile(`^(?i)([a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9]\.)+[a-zA-Z]{2,}$`)
	ipFromURLReg   = regexp.MustCompile(`\d+\.\d+\.\d+\.\d+`)
	portFromURLReg = regexp.MustCompile(`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}:\d{1,5}`)
)

// 验证接口
type Validator interface {
	Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error)
}

// 验证函数
type ValidatorF func(params map[string]interface{}, val reflect.Value, args ...string) (bool, error)

// Validate 使 ValidatorF 实现 Validator 接口，直接调用函数本身。
func (f ValidatorF) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	return f(params, val, args...)
}

// Range 保存区间校验的上下界及其解析结果，供各数值与长度校验器复用。
type Range struct {
	Min       string
	Max       string
	min       string
	max       string
	RangeEMsg map[string]string //keys: lessThan,equal,atLeast,between
}

// 将structTag中的min和max解析到结构体中
func (self *Range) InitRangeNum(eParamsMap map[string]string, args ...string) error {
	self.min, self.max = self.Min, self.Max
	argsL := len(args)
	if (self.Min == "" && argsL == 0) || argsL > 2 {
		return formatError("[name] validator range error", eParamsMap)
	}
	if argsL == 1 {
		self.min = args[0]
	} else if argsL == 2 {
		self.min = args[0]
		self.max = args[1]
	}
	return nil
}

// CompareFloat 校验 valNum 是否落在配置区间内，越界时返回带字段名的错误。
func (self *Range) CompareFloat(valNum float64, eParamsMap map[string]string, errorMap map[string]string) error {
	if self.min == "" ||
		(self.min != VALIDATOR_IGNORE_SIGN && !regexp.MustCompile(FLOAT_REG).MatchString(self.min)) ||
		(self.max != VALIDATOR_IGNORE_SIGN && !regexp.MustCompile(FLOAT_REG).MatchString(self.max) && self.max != "") {
		return formatError("[name] validator range error", eParamsMap)
	}
	if self.min == VALIDATOR_IGNORE_SIGN && (self.max == VALIDATOR_IGNORE_SIGN || self.max == "") {
		return nil
	}
	var min, max float64
	var ok bool
	var errKey, errStr string
	if self.min == VALIDATOR_IGNORE_SIGN {
		max, _ = strconv.ParseFloat(self.max, 64)
		if valNum > max {
			errKey = "lessThan"
			eParamsMap["max"] = self.max
		}
	} else if self.max == VALIDATOR_IGNORE_SIGN {
		min, _ = strconv.ParseFloat(self.min, 64)
		if valNum < min {
			errKey = "atLeast"
			eParamsMap["min"] = self.min
		}
	} else if self.max == "" {
		min, _ = strconv.ParseFloat(self.min, 64)
		if valNum != min {
			errKey = "equal"
			eParamsMap["min"] = self.min
		}
	} else {
		max, _ = strconv.ParseFloat(self.max, 64)
		min, _ = strconv.ParseFloat(self.min, 64)
		if valNum < min || valNum > max {
			errKey = "between"
			eParamsMap["min"] = self.min
			eParamsMap["max"] = self.max
		}
	}
	if errKey == "" {
		return nil
	}
	if errStr, ok = self.RangeEMsg[errKey]; !ok {
		errStr = errorMap[errKey]
	}
	return formatError(errStr, eParamsMap)
}

// CompareInteger 校验 valNum 是否落在配置区间内，越界时返回带字段名的错误。
func (self *Range) CompareInteger(valNum int64, eParamsMap map[string]string, errorMap map[string]string) error {
	if self.min == "" ||
		(self.min != VALIDATOR_IGNORE_SIGN && !regexp.MustCompile(INTEGER_REG).MatchString(self.min)) ||
		(self.max != VALIDATOR_IGNORE_SIGN && !regexp.MustCompile(INTEGER_REG).MatchString(self.max) && self.max != "") {
		return formatError("[name] validator range error", eParamsMap)
	}
	if self.min == VALIDATOR_IGNORE_SIGN && (self.max == VALIDATOR_IGNORE_SIGN || self.max == "") {
		return nil
	}

	var min, max int64
	var ok bool
	var errKey, errStr string
	if self.min == VALIDATOR_IGNORE_SIGN {
		max, _ = strconv.ParseInt(self.max, 10, 64)
		if valNum > max {
			errKey = "lessThan"
			eParamsMap["max"] = self.max
		}
	} else if self.max == VALIDATOR_IGNORE_SIGN {
		min, _ = strconv.ParseInt(self.min, 10, 64)
		if valNum < min {
			errKey = "atLeast"
			eParamsMap["min"] = self.min
		}
	} else if self.max == "" {
		min, _ = strconv.ParseInt(self.min, 10, 64)
		if valNum != min {
			errKey = "equal"
			eParamsMap["min"] = self.min
		}
	} else {
		max, _ = strconv.ParseInt(self.max, 10, 64)
		min, _ = strconv.ParseInt(self.min, 10, 64)
		if min >= max {
			return formatError("[name] validator range error", eParamsMap)
		}
		if valNum < min || valNum > max {
			errKey = "between"
			eParamsMap["min"] = self.min
			eParamsMap["max"] = self.max
		}
	}
	if errKey == "" {
		return nil
	}
	if errStr, ok = self.RangeEMsg[errKey]; !ok {
		errStr = errorMap[errKey]
	}
	return formatError(errStr, eParamsMap)
}

// RequiredValidator 校验字段非零值；EMsg 可覆盖默认错误模板。
type RequiredValidator struct {
	EMsg string
}

// Validate 实现 Validator：字段为零值时返回 false 与格式化错误。
func (self *RequiredValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is must required"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}

	if reflectx.IsZeroValue(val) {
		return false, formatError(eMsg, eParamsMap)
	}
	return true, nil
}

/**
 * 当只有 Min 或者 Max 的值，另一个值为 nil 时，验证器为等于有值的对应值
 * 当只有 Min 或者 Max 的值，另一个值为 _ 时，验证器为忽略带 _ 的值
 * 栗子
 * string=1,2 表示 Min=1,Max=2,就是说 1 <= len(str) <= 2
 * string=1 表示 Min=1,Max=nil,就是说 len(str) = 1
 * string=1,_ 表示 Min=1,Max=_,就是说 1 <= len(str)
 */
// StringValidator 校验字符串类型及其长度（按 rune 计数）区间。
type StringValidator struct {
	EMsg string
	Range
}

// Validate 实现 Validator：先检查类型，再按参数校验长度。
func (self *StringValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a string"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}

	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}
	//后边不接参数，表示只判断类型
	if len(args) == 0 {
		return true, nil
	}
	err := self.InitRangeNum(eParamsMap, args...)
	if err != nil {
		return false, err
	}
	strNum := utf8.RuneCountInString(val.String())
	err = self.CompareInteger(int64(strNum), eParamsMap, stringErrorMap)
	if err != nil {
		return false, err
	}
	return true, nil
}

/**
 * 当只有 Min 或者 Max 的值，另一个值为 nil 时，验证器为等于有值的对应值
 * 当只有 Min 或者 Max 的值，另一个值为 _ 时，验证器为忽略带 _ 的值
 * 栗子
 * integer=1,2 表示 Min=1,Max=2,就是说 1 <= num <= 2
 * integer=1 表示 Min=1,Max=nil,就是说 num = 1
 * integer=1,_ 表示 Min=1,Max=_,就是说 1 <= num
 */
// IntegerValidator 校验整数类型及其取值区间。
type IntegerValidator struct {
	EMsg string
	Range
}

// Validate 实现 Validator：先检查类型，再按参数校验数值范围。
func (self *IntegerValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a integer"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}
	if !reflectx.CheckNumber(val.Kind(), reflectx.INTEGER_KIND) {
		return false, formatError(eMsg, eParamsMap)
	}
	//后边不接参数，表示只判断类型
	if len(args) == 0 {
		return true, nil
	}
	err := self.InitRangeNum(eParamsMap, args...)
	if err != nil {
		return false, err
	}
	err = self.CompareInteger(val.Int(), eParamsMap, numberErrorMap)
	if err != nil {
		return false, err
	}
	return true, nil
}

/**
 * 当只有 Min 或者 Max 的值，另一个值为 nil 时，验证器为等于有值的对应值
 * 当只有 Min 或者 Max 的值，另一个值为 _ 时，验证器为忽略带 _ 的值
 * 栗子
 * string=1,2 表示 Min=1,Max=2,就是说 1 <= len(array) <= 2
 * string=1 表示 Min=1,Max=nil,就是说 len(array) = 1
 * string=1,_ 表示 Min=1,Max=_,就是说 1 <= len(array)
 */
// ArrayValidator 校验 array/map/slice 类型及其元素个数区间。
type ArrayValidator struct {
	EMsg string
	Range
}

// Validate 实现 Validator：先检查类型，再按参数校验长度。
func (self *ArrayValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a array/map/slice"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}

	if !reflectx.CheckArray(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}

	//后边不接参数，表示只判断类型
	if len(args) == 0 {
		return true, nil
	}
	err := self.InitRangeNum(eParamsMap, args...)
	if err != nil {
		return false, err
	}
	err = self.CompareInteger(int64(val.Len()), eParamsMap, arrayErrorMap)
	if err != nil {
		return false, err
	}
	return true, nil
}

/**
 * 仅支持 string、float、int、bool 类型
 * 或值类型为 string、float、int、bool 类型的array、slice、map
 */
// InValidator 校验值（或集合中的每个值）是否全部出现在参数列表中。
type InValidator struct {
	EMsg     string
	TypeEMsg string
}

// Validate 实现 Validator：支持 string、bool、数值及它们的集合类型。
func (self *InValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not in params [args]"
	typeEMsg := "[name] type invalid"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
		"args": fmt.Sprintf("%v", args),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}
	if self.TypeEMsg != "" {
		typeEMsg = self.TypeEMsg
	}
	var valsI []reflect.Value
	var argsI []interface{}
	kind := val.Kind()
	switch kind {
	case reflect.Slice, reflect.Array:
		kind = val.Type().Elem().Kind()
		arrLen := val.Len()
		for i := 0; i < arrLen; i++ {
			valsI = append(valsI, val.Index(i))
		}
	case reflect.Map:
		kind = val.Type().Elem().Kind()
		keys := val.MapKeys()
		for _, key := range keys {
			valsI = append(valsI, val.MapIndex(key))
		}
	default:
		valsI = append(valsI, val)
	}
	if !reflectx.CheckBool(kind) && !reflectx.CheckNumber(kind) && !reflectx.CheckString(kind) {
		return false, formatError(typeEMsg, eParamsMap)
	}
	if len(valsI) == 0 {
		return false, formatError(eMsg, eParamsMap)
	}
	//根据 val 类型将 args 转为对应格式
	for _, arg := range args {
		tmpArg, err := reflectx.ParseStr(arg, kind)
		if err != nil {
			return false, formatError(eMsg, eParamsMap)
		}
		argsI = append(argsI, tmpArg)
	}
	for _, valI := range valsI {
		if !reflectx.InArray(reflectx.ParseReflectV(valI, kind), argsI) {
			return false, formatError(eMsg, eParamsMap)
		}
	}
	return true, nil
}

// EmailValidator 用 MAIL_REG（或自定义 Reg）校验邮箱格式。
type EmailValidator struct {
	EMsg string
	Reg  string
}

// Validate 实现 Validator：非字符串或正则不匹配时返回错误。
func (self *EmailValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a email address"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}
	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}
	reg := MAIL_REG
	if self.Reg != "" {
		reg = self.Reg
	}
	if !regexp.MustCompile(reg).MatchString(val.String()) {
		return false, formatError(eMsg, eParamsMap)
	}
	return true, nil
}

// IpValidator 用 net.ParseIP 校验 IP 地址格式，同时支持 IPv4 与 IPv6。
type IpValidator struct {
	EMsg string
}

// Validate 实现 Validator：非字符串或非法 IP 时返回错误。
func (self *IpValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a ip"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}

	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}

	if net.ParseIP(val.String()) == nil {
		return false, formatError(eMsg, eParamsMap)
	}
	return true, nil
}

// PortValidator 校验字符串表示的端口，有效范围为 1-65535。
type PortValidator struct {
	EMsg string
}

// Validate 实现 Validator：非字符串或端口越界时返回错误。
func (self *PortValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a port"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}

	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}

	if i, err := strconv.Atoi(val.String()); err != nil || i < 1 || i > 65535 {
		return false, formatError(eMsg, eParamsMap)
	}
	return true, nil
}

// StrNumValidator 校验数字字符串，可附带数值区间约束。
type StrNumValidator struct {
	EMsg string
	Range
}

// Validate 实现 Validator：无参数时只校验数字格式，有参数时同时校验区间。
func (self *StrNumValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	var strNum int
	eMsg := "[name] is not a number"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}

	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}
	//后边不接参数，表示只判断类型
	if len(args) == 0 {
		reg := NUM_REG
		if !regexp.MustCompile(reg).MatchString(val.String()) {
			return false, formatError(eMsg, eParamsMap)
		}
		return true, nil
	}
	err := self.InitRangeNum(eParamsMap, args...)
	if err != nil {
		return false, err
	}
	strNum, err = strconv.Atoi(val.String())
	if err != nil {
		return false, formatError(eMsg, eParamsMap)
	}
	err = self.CompareInteger(int64(strNum), eParamsMap, numberErrorMap)
	if err != nil {
		return false, err
	}
	return true, nil
}

// UrlValidator 用 URL_REG（或自定义 Reg）校验 URL 格式。
type UrlValidator struct {
	EMsg string
	Reg  string
}

// Validate 实现 Validator：非字符串或正则不匹配时返回错误。
func (self *UrlValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a url"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}
	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}
	reg := URL_REG
	if self.Reg != "" {
		reg = self.Reg
	}
	if !regexp.MustCompile(reg).MatchString(val.String()) {
		return false, formatError(eMsg, eParamsMap)
	}
	return true, nil
}

// DateTimeValidator 按 FmtStr（默认 Y-m-d H:i:s）拼接正则校验日期时间字符串。
type DateTimeValidator struct {
	EMsg   string
	FmtStr string
}

// Validate 实现 Validator：日期格式可用 args[0] 覆盖。
func (self *DateTimeValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not a date time"
	fmtStr := "Y-m-d H:i:s"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}
	if self.FmtStr != "" {
		fmtStr = self.FmtStr
	}
	if len(args) != 0 {
		fmtStr = args[0]
	}
	if !reflectx.CheckString(val.Kind()) {
		return false, formatError(eMsg, eParamsMap)
	}
	//拼接
	replaceArr := []string{
		"Y", YEAR_REG, "m", MONTH_REF, "d", DAY_REF, "H", HOUR_REF, "i", MINUTE_REF, "s", SECOND_REF,
	}
	replacer := strings.NewReplacer(replaceArr...)
	reg := `^` + replacer.Replace(fmtStr) + `$`
	if !regexp.MustCompile(reg).MatchString(val.String()) {
		return false, formatError(eMsg, eParamsMap)
	}
	return true, nil
}

/**
 * 仅支持 string、float、int、bool 类型
 * 或值类型为 string、float、int、bool 类型的array、slice、map
 */
// UniqueValidator 校验值在本次校验上下文中未重复出现，依赖 syncMap 记录。
type UniqueValidator struct {
	EMsg string
}

// Validate 实现 Validator：集合类型逐元素检查去重。
func (self *UniqueValidator) Validate(params map[string]interface{}, val reflect.Value, args ...string) (bool, error) {
	eMsg := "[name] is not unique"
	typeEMsg := "[name] type invalid"
	eParamsMap := map[string]string{
		"name": params["name"].(string),
	}
	if self.EMsg != "" {
		eMsg = self.EMsg
	}
	allKey := params["allKey"].(string)
	syncMap := params["syncMap"].(*sync.Map)

	kind := val.Kind()
	switch kind {
	case reflect.Slice, reflect.Array:
		kind = val.Type().Elem().Kind()
		if !reflectx.CheckBool(kind) && !reflectx.CheckNumber(kind) && !reflectx.CheckString(kind) {
			return false, formatError(typeEMsg, eParamsMap)
		}
		arrLen := val.Len()
		for i := 0; i < arrLen; i++ {
			tmpV := val.Index(i)
			tmpK := fmt.Sprintf("%v_%v", allKey, tmpV)
			//logrus.Info("------->", tmpK)
			_, ok := syncMap.Load(tmpK)
			if ok {
				return false, formatError(eMsg, eParamsMap)
			}
			syncMap.Store(tmpK, true)
		}
	default:
		if !reflectx.CheckBool(kind) && !reflectx.CheckNumber(kind) && !reflectx.CheckString(kind) {
			return false, formatError(typeEMsg, eParamsMap)
		}
		tmpK := fmt.Sprintf("%v_%v", allKey, val)
		_, ok := syncMap.Load(tmpK)
		//logrus.Info("=====>", syncMap)
		if ok {
			return false, formatError(eMsg, eParamsMap)
		}
		syncMap.Store(tmpK, true)
	}
	return true, nil
}

// ValidateIp 用正则校验点分十进制 IPv4 地址（每段 0-255）。
func ValidateIp(ip string) bool {
	return ipv4Reg.MatchString(strings.Trim(ip, " "))
}

// IsValidDomain 检查给定字符串是否为有效的域名
func IsValidDomain(domain string) bool {
	return validDomainReg.MatchString(domain)
}

// IsValidPort 判断整数端口是否在 1-65535 范围内。
func IsValidPort(port int) bool {
	return 0 < port && port <= 65535
}

// GetIpFromUrl 从字符串中提取首个点分十进制 IP 片段；未匹配时返回空字符串。
func GetIpFromUrl(str string) string {
	return string(ipFromURLReg.Find([]byte(str)))
}

// GetPortFromUrl 从字符串中提取形如 IP:端口 的首个片段；未匹配时返回空字符串。
func GetPortFromUrl(str string) string {
	return string(portFromURLReg.Find([]byte(str)))
}

func CheckIp(ip string) bool {
	addr := strings.Trim(ip, " ")
	if len(addr) == 0 {
		return false
	}
	regStr := `^(([1-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.)(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){2}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$`
	if match, _ := regexp.MatchString(regStr, addr); match {
		return true
	}
	return false
}
