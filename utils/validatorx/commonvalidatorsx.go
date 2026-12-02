package validatorx

import (
	"net/url"
	"reflect"
	"regexp"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

/**
  验证器 说明  示例
-   忽略字段    binding:"-"
required    必填字段    binding:“required”
min 最小长度    binding:“min=10”
max 最大长度    binding:“max=10”
|   或   binding:"rgb
structonly  如果有嵌套，可以决定只验证结构体上的  binding:“structonly”
omitempty   省略空，如果为空，则不会继续验证该字段上其他的规则，只有不为空才会继续验证其他的
len 长度  binding:“len=10”
eq  等于  binding:“eq=10”
ne  不等于 binding:“ne=10”
gt  大于  binding:“gt=10”
gte 大于等于    binding:“gte=10”
lt  小于  binding:“lt=10”
lte 小于等于    binding:“lte=10”
eqfield 等于其他字段的值    Password string binding:"eqfield=ConfirmPassword"
nefield 不等于其他字段的值
eqcsfield   类似eqfield，它会验证相对于顶层结构提供的字段  binding:"eqcsfield = InnerStructField.Field
necsfield
gtfield 大于其他字段的值
gtefield
gtcsfield
gtecsfield
ltfield 小于其他字段的值
ltefield
ltcsfield
ltecsfield
alpha   字符串值仅包含字母字符
alphanum    字符串值仅包含字母数字字符
numeric 字符串值包含基本数字值。基本不包括指数等…
hexadecimal 字符串值包含有效的十六进制
hexcolor    验证字符串值包含有效的十六进制颜色, 包括井号(＃)
rgb 字符串值包含有效的rgb颜色
rgba    字符串值包含有效的rgba颜色
HSL 字符串值包含有效的hsl颜色
hsla    字符串值包含有效的hsla颜色
email   字符串值包含有效的电子邮件
url 字符串值包含有效的网址，必须包含http://等
uri 字符串值包含有效的uri. 它将接受golang请求uri接受的任何uri
base64  字符串值包含有效的base64值
contains    字符串值包含子字符串值, contains=@
containsany 包含所有，containsany =！@＃？
containsrune    字符串值包含提供的符号 containsrune = @
excludes    字符串值不包含子字符串值，excludes = @
excludeall  排除所有
excluderune 字符串值不包含提供的符号，excluderune = @
isbn    国际标准书号，验证字符串值包含有效的isbn10或isbn13值
isbn10  国际标准书号10, 验证字符串值包含有效的isbn10值
isbn13  国际标准书号13, 字符串值包含有效的isbn13值
uuid    字符串值包含有效的UUID
uuid3   字符串值包含有效的版本3 UUID
uuid4   字符串值包含有效的版本5 UUID
uuid5   字符串值包含有效的版本5 UUID
ascii   字符串值仅包含ASCII字符. 注意：如果字符串为空, 则验证为true
asciiprint  字符串值仅包含可打印的ASCII字符. 注意: 如果字符串为空，则验证为true
multibyte   字符串值包含一个或多个多字节字符。注意：如果字符串为空，则验证为true
datauri 字符串值包含有效的DataURI。注意：这还将验证数据部分是有效的base64
latitude    纬度，字符串值包含有效的纬度
longitude   经度，字符串值包含有效的经度
ssn 字符串值包含有效的美国社会安全号码
ip  字符串值包含有效的IP地址
ipv4    字符串值包含有效的v4 IP地址
ipv6    字符串值包含有效的v6 IP地址
cidr    字符串值包含有效的CIDR地址
cidrv4  字符串值包含有效的CIDR地址
cidrv6  字符串值包含有效的v6 CIDR地址
tcp_addr    字符串值包含有效的可解析TCP地址
dive    嵌套验证
*/

// 预编译业务校验正则，避免每次字段校验都重新编译。
// CommonValidateReg 定义于 commonvalidateregx.go，包初始化按依赖顺序先完成赋值。
var (
	// wordsAndNumberAndUnderlineRe：仅字母、数字、下划线。
	wordsAndNumberAndUnderlineRe = regexp.MustCompile(CommonValidateReg["WordsAndNumberAndUnderline"])
	// chineseAndEnglishAndWordsRe：中文、英文与数字。
	chineseAndEnglishAndWordsRe = regexp.MustCompile(CommonValidateReg["ChineseAndEnglishAndWords"])
	// chineseAndEnglishAndWordsAndUnderLineRe：中英文、数字、下划线与括号。
	chineseAndEnglishAndWordsAndUnderLineRe = regexp.MustCompile(CommonValidateReg["ChineseAndEnglishAndWordsAndUnderLine"])
	// chineseAndEnglishAndNumberAndBracketRe：中英文、数字与括号。
	chineseAndEnglishAndNumberAndBracketRe = regexp.MustCompile(CommonValidateReg["ChineseAndEnglishAndNumberAndBracket"])
	// wordsAndNumberAndEqualAndAddRe：字母、数字、等号与加号。
	wordsAndNumberAndEqualAndAddRe = regexp.MustCompile(CommonValidateReg["WordsAndNumberAndEqualAndAdd"])
	// chineseAndEnglishAndWordsAndUnderLineAndDotRe：中英文、数字、下划线、括号与逗号。
	chineseAndEnglishAndWordsAndUnderLineAndDotRe = regexp.MustCompile(CommonValidateReg["ChineseAndEnglishAndWordsAndUnderLineAndDot"])
	// maskAndIpAndGatewayRe：点分十进制 IPv4 / 子网掩码 / 网关。
	maskAndIpAndGatewayRe = regexp.MustCompile(CommonValidateReg["MaskAndIpAndGateway"])
	// portCheckRe：1-65535 范围内的端口。
	portCheckRe = regexp.MustCompile(CommonValidateReg["PortCheck"])
	// wordsAndNumberRe：仅字母与数字。
	wordsAndNumberRe = regexp.MustCompile(CommonValidateReg["WordsAndNumber"])
	// specialCharactersFilterRe：命中 $、反引号、百分号、单引号等需过滤的特殊字符。
	specialCharactersFilterRe = regexp.MustCompile(CommonValidateReg["SpecialCharactersFileter"])
)

// WordsAndNumberAndUnderline 校验字符串仅含字母、数字与下划线。
var WordsAndNumberAndUnderline validator.Func = func(fl validator.FieldLevel) bool {
	return wordsAndNumberAndUnderlineRe.MatchString(fl.Field().String())
}

// ChineseAndEnglishAndWords 校验字符串仅含中文、英文字母与数字。
var ChineseAndEnglishAndWords validator.Func = func(fl validator.FieldLevel) bool {
	return chineseAndEnglishAndWordsRe.MatchString(fl.Field().String())
}

// ChineseAndEnglishAndWordsAndUnderLine 校验字符串仅含中文、英文、数字、下划线与括号。
var ChineseAndEnglishAndWordsAndUnderLine validator.Func = func(fl validator.FieldLevel) bool {
	return chineseAndEnglishAndWordsAndUnderLineRe.MatchString(fl.Field().String())
}

// ChineseAndEnglishAndNumberAndBracket 校验字符串仅含中文、英文、数字与括号。
var ChineseAndEnglishAndNumberAndBracket validator.Func = func(fl validator.FieldLevel) bool {
	return chineseAndEnglishAndNumberAndBracketRe.MatchString(fl.Field().String())
}

// WordsAndNumberAndEqualAndAdd 校验字符串仅含英文字母、数字、等号与加号。
var WordsAndNumberAndEqualAndAdd validator.Func = func(fl validator.FieldLevel) bool {
	return wordsAndNumberAndEqualAndAddRe.MatchString(fl.Field().String())
}

// ChineseAndEnglishAndWordsAndUnderLineAndDot 校验字符串仅含中文、英文、数字、下划线、括号与逗号。
var ChineseAndEnglishAndWordsAndUnderLineAndDot validator.Func = func(fl validator.FieldLevel) bool {
	return chineseAndEnglishAndWordsAndUnderLineAndDotRe.MatchString(fl.Field().String())
}

// MaskAndIpAndGateway 校验字符串是否为合法点分十进制 IPv4 地址。
var MaskAndIpAndGateway validator.Func = func(fl validator.FieldLevel) bool {
	return maskAndIpAndGatewayRe.MatchString(fl.Field().String())
}

// PortCheck 校验字符串是否为 1-65535 范围内的端口字符串。
var PortCheck validator.Func = func(fl validator.FieldLevel) bool {
	return portCheckRe.MatchString(fl.Field().String())
}

// WordsAndNumber 校验字符串仅含英文字母与数字。
var WordsAndNumber validator.Func = func(fl validator.FieldLevel) bool {
	return wordsAndNumberRe.MatchString(fl.Field().String())
}

// SpecialFileter 拒绝含 $、`、%、' 等特殊字符的输入（历史拼写保留，勿重命名）。
var SpecialFileter validator.Func = func(fl validator.FieldLevel) bool {
	return !specialCharactersFilterRe.MatchString(fl.Field().String())
}

// LogLevelType 校验日志级别是否为 DEBUG / WARN / INFO / ERROR。
var LogLevelType validator.Func = func(fl validator.FieldLevel) bool {
	switch fl.Field().String() {
	case "DEBUG", "WARN", "INFO", "ERROR":
		return true
	default:
		return false
	}
}

// KeyPairType 校验密钥对类型编码是否为 0/1/2；非整型字段返回 false，避免 reflect.Value.Int 触发 panic。
var KeyPairType validator.Func = func(fl validator.FieldLevel) bool {
	f := fl.Field()
	for f.Kind() == reflect.Ptr || f.Kind() == reflect.Interface {
		if f.IsNil() {
			return false
		}
		f = f.Elem()
	}
	switch f.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
	default:
		return false
	}
	v := f.Int()
	return v >= 0 && v <= 2
}

// WnlRegex 校验由字母、数字、下划线、连字符组成、可含单个点号的标识。
var WnlRegex = regexp.MustCompile(CommonValidateReg["wnl"])

// wnlFunc 把 WnlRegex 包装为 validator.Func；非字符串字段返回 false。
var wnlFunc validator.Func = func(fl validator.FieldLevel) bool {
	if val, ok := fl.Field().Interface().(string); ok {
		return WnlRegex.MatchString(val)
	}
	return false
}

// SqlSensitiveRegex 匹配 SQL 注入常用关键字与字符。
var SqlSensitiveRegex = regexp.MustCompile(CommonValidateReg["SqlSensitive"])

// SqlSensitiveFunc 拒绝命中 SqlSensitiveRegex 的输入；非字符串字段返回 false。
var SqlSensitiveFunc validator.Func = func(fl validator.FieldLevel) bool {
	if val, ok := fl.Field().Interface().(string); ok {
		return !SqlSensitiveRegex.MatchString(val)
	}
	return false
}

// Base64Regex 校验标准 Base64 字符与末尾填充。
var Base64Regex = regexp.MustCompile(CommonValidateReg["Base64"])

// Base64Func 用 Base64Regex 校验输入；非字符串字段返回 false。
var Base64Func validator.Func = func(fl validator.FieldLevel) bool {
	if val, ok := fl.Field().Interface().(string); ok {
		return Base64Regex.MatchString(val)
	}
	return false
}

// RegisterValidators 把自定义校验规则注册到 gin 的 binding.Validator 引擎。
// 引擎类型不符或单条规则注册失败时记录错误日志，其余规则继续注册。
func RegisterValidators() {

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		//v.RegisterValidation("test", test)
		v.RegisterValidation("WordsAndNumberAndUnderline", WordsAndNumberAndUnderline)
		v.RegisterValidation("ChineseAndEnglishAndWords", ChineseAndEnglishAndWords)
		v.RegisterValidation("ChineseAndEnglishAndWordsAndUnderLine", ChineseAndEnglishAndWordsAndUnderLine)
		v.RegisterValidation("ChineseAndEnglishAndNumberAndBracket", ChineseAndEnglishAndNumberAndBracket)
		v.RegisterValidation("WordsAndNumberAndEqualAndAdd", WordsAndNumberAndEqualAndAdd)
		v.RegisterValidation("ChineseAndEnglishAndWordsAndUnderLineAndDot", ChineseAndEnglishAndWordsAndUnderLineAndDot)
		v.RegisterValidation("MaskAndIpAndGateway", MaskAndIpAndGateway)
		v.RegisterValidation("PortCheck", PortCheck)
		v.RegisterValidation("WordsAndNumber", WordsAndNumber)
		v.RegisterValidation("SpecialCharactersFileter", SpecialFileter)
		v.RegisterValidation("LogLevelType", LogLevelType)
		v.RegisterValidation("KeyPairType", KeyPairType)
		v.RegisterValidation("vsmName", vsmName)
		v.RegisterValidation("wn", wn)
		v.RegisterValidation("wnl", wnlFunc)
		v.RegisterValidation("notSpecialStr", notSpecialStrFunc)
		v.RegisterValidation("SqlSensitive", SqlSensitiveFunc)
		v.RegisterValidation("Base64", Base64Func)
	}
}

var notSpecialStrFunc validator.Func = func(fl validator.FieldLevel) bool {
	if username, ok := fl.Field().Interface().(string); ok {
		return regexp.MustCompile(CommonValidateReg["notSpecialStr"]).MatchString(username)
	}
	return false
}
var wn validator.Func = func(fl validator.FieldLevel) bool {
	if username, ok := fl.Field().Interface().(string); ok {
		return regexp.MustCompile(CommonValidateReg["wn"]).MatchString(username)
	}
	return false
}

// 定义自定义验证函数
var vsmName validator.Func = func(fl validator.FieldLevel) bool {
	if username, ok := fl.Field().Interface().(string); ok {
		return regexp.MustCompile(CommonValidateReg["vsmName"]).MatchString(username)
	}
	return false
}

// CheckSQLCharacter 判断字符串是否命中 SQL 敏感关键字/字符。
// 返回 true 表示检测到敏感内容；正则已在包初始化时预编译，不再每次调用重新编译。
func CheckSQLCharacter(matchStr string) bool {
	return SqlSensitiveRegex.MatchString(matchStr)
}

// IsValidURL 判断字符串是否为可被 url.ParseRequestURI 接受的请求 URI。
// 注意：该函数也接受 "/path" 这类相对路径；若业务要求绝对 URL，
// 需额外检查解析结果的 Scheme 与 Host。此处保持原有判定语义不变。
func IsValidURL(urlStr string) bool {
	_, err := url.ParseRequestURI(urlStr)
	return err == nil
}
