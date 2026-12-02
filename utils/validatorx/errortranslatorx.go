package validatorx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

// FormatError 把模板中的 [key] 占位符替换为 eParamsMap 中的值，生成错误。
func FormatError(format string, eParamsMap map[string]interface{}) error {
	var params []string
	for k, v := range eParamsMap {
		params = append(params, "["+k+"]", "'"+fmt.Sprint(v)+"'")
	}
	replacer := strings.NewReplacer(params...)
	return errors.New(replacer.Replace(format))
}

// translationMap 是 validator 标签到中文错误模板的映射。
// 模板中的 [paramName]/[paramVal]/[paramTag] 等占位符由 FormatError 替换；
// 标签未直接命中时按字段 Kind 尝试 -string/-items/-number 变体，最终回退 default。
var translationMap = map[string]string{
	"default":   "参数[paramName]校验不通过，标签[paramTag]的错误描述未定义",
	"required":  "参数[paramName]为必填字段，不能为空",
	"ip":        "无效的值[paramVal]，参数[paramName]必须是一个有效的IP地址",
	"ip_addr":   "无效的值[paramVal]，参数[paramName]必须是一个有效的IP地址",
	"ipv4":      "无效的值[paramVal]，参数[paramName]必须是一个有效的IPv4地址",
	"ip4_addr":  "无效的值[paramVal]，参数[paramName]必须是一个有效的IPv4地址",
	"ipv6":      "无效的值[paramVal]，参数[paramName]必须是一个有效的IPv6地址",
	"ipv6_addr": "无效的值[paramVal]，参数[paramName]必须是一个有效的IPv6地址",
	"email":     "无效的值[paramVal]，参数[paramName]必须是一个有效的邮箱",
	"url":       "无效的值[paramVal]，参数[paramName]必须是一个有效的URL",
	"uri":       "无效的值[paramVal]，参数[paramName]必须是一个有效的URI",
	"base64":    "参数[paramName]必须是一个有效的Base64字符串",
	"numeric":   "无效的值[paramVal]，参数[paramName]必须是一个有效的数值",
	"number":    "无效的值[paramVal]，参数[paramName]只能包含数字",
	"alphanum":  "无效的值[paramVal]，参数[paramName]只能包含字母和数字",
	"contains":  "无效的值[paramVal]，参数[paramName]必须包含文本[paramTagVal]",
	"oneof":     "无效的值[paramVal]，参数[paramName]必须是[[paramTagVal]]中的一个",
	"mac":       "无效的值[paramVal]，参数[paramName]必须是一个有效的MAC地址",
	"eqfield":   "无效的值[paramVal],参数[paramName]必须等于参数[paramTagVal]的值",
	"necsfield": "无效的值[paramVal],参数[paramName]与参数[paramTagVal]的值不能相同",

	"len-string":                            "无效的值[paramVal]，参数[paramName]长度必须是[paramTagVal]",
	"len-items":                             "无效的值[paramVal]，参数[paramName]必须包含[paramTagVal]个元素",
	"len-number":                            "无效的值[paramVal]，参数[paramName]值必须为[paramTagVal]",
	"min-string":                            "无效的值[paramVal]，参数[paramName]长度至少为[paramTagVal]",
	"min-items":                             "无效的值[paramVal]，参数[paramName]至少包含[paramTagVal]个元素",
	"min-number":                            "无效的值[paramVal]，参数[paramName]最小为[paramTagVal]",
	"max-string":                            "无效的值[paramVal]，参数[paramName]最大长度为[paramTagVal]",
	"max-items":                             "无效的值[paramVal]，参数[paramName]最多包含[paramTagVal]个元素",
	"max-number":                            "无效的值[paramVal]，参数[paramName]最大为[paramTagVal]",
	"lt-string":                             "无效的值[paramVal]，参数[paramName]长度必须小于[paramTagVal]",
	"lt-items":                              "无效的值[paramVal]，参数[paramName]包含元素个数必须小于[paramTagVal]",
	"lt-number":                             "无效的值[paramVal]，参数[paramName]必须小于[paramTagVal]",
	"lt-datetime":                           "无效的值[paramVal]，参数[paramName]必须小于时间[paramTagVal]",
	"lte-string":                            "无效的值[paramVal]，参数[paramName]长度不能超过[paramTagVal]",
	"lte-items":                             "无效的值[paramVal]，参数[paramName]包含元素个数不能超过[paramTagVal]",
	"lte-number":                            "无效的值[paramVal]，参数[paramName]必须小于或等于[paramTagVal]",
	"lte-datatime":                          "无效的值[paramVal]，参数[paramName]必须小于或等于时间[paramTagVal]",
	"gt-string":                             "无效的值[paramVal]，参数[paramName]长度必须大于[paramTagVal]",
	"gt-items":                              "无效的值[paramVal]，参数[paramName]包含元素个数必须大于[paramTagVal]",
	"gt-number":                             "无效的值[paramVal]，参数[paramName]必须大于[paramTagVal]",
	"gt-datetime":                           "无效的值[paramVal]，参数[paramName]必须大于时间[paramTagVal]",
	"gte-string":                            "无效的值[paramVal]，参数[paramName]长度不能小于[paramTagVal]",
	"gte-items":                             "无效的值[paramVal]，参数[paramName]包含元素个数不能小于[paramTagVal]",
	"gte-number":                            "无效的值[paramVal]，参数[paramName]必须大于或等于[paramTagVal]",
	"gte-datatime":                          "无效的值[paramVal]，参数[paramName]必须大于或等于时间[paramTagVal]",
	"WordsAndNumberAndUnderline":            "无效的值[paramVal]，参数[paramName]只能包含字母数字下划线",
	"ChineseAndEnglishAndWords":             "无效的值[paramVal]，参数[paramName]只能包含中文英文数字",
	"ChineseAndEnglishAndWordsAndUnderLine": "无效的值[paramVal]，参数[paramName]只能包含中文英文数字下划线括号",
	"ChineseAndEnglishAndNumberAndBracket":  "无效的值[paramVal]，参数[paramName]只能包含中文英文数字括号",
	"WordsAndNumberAndEqualAndAdd":          "无效的值[paramVal]，参数[paramName]只能包英文数字等号加号",
	"ChineseAndEnglishAndWordsAndUnderLineAndDot": "无效的值[paramVal]，参数[paramName]只能包含中文英文数字下划线括号逗号",
	"SpecialCharactersFileter":                    "无效的值[paramVal]，参数[paramName]不能包含特殊字符",
	"LogLevelType":                                "无效的值[paramVal]，参数[paramName]不是正常的日志参数取值",
	"KeyPairType":                                 "无效的值[paramVal],参数[paramName]不是正常的密钥对类型取值",
}

// TranslateErrors 把 go-playground/validator 或 JSON 解析错误转换为中文提示字符串。
func TranslateErrors(errors interface{}) string {
	var errMsg string
	if validationErrors, ok := errors.(validator.ValidationErrors); ok {
		errMsg = translateValidatorError(validationErrors)
	} else if unmarshalTypeError, ok := errors.(*json.UnmarshalTypeError); ok {
		errMsg = translateJsonParseError(unmarshalTypeError)
	} else {
		logrus.Info(reflect.TypeOf(errors))
		// 未识别的错误：避免对非 error 入参做强转而 panic。
		if e, ok := errors.(error); ok {
			errMsg = e.Error()
		} else {
			errMsg = fmt.Sprint(errors)
		}
	}
	return errMsg
}

// TranslateErrorsToError 与 TranslateErrors 相同，但以 error 类型返回。
func TranslateErrorsToError(errs interface{}) error {
	return errors.New(TranslateErrors(errs))
}

// 转义JSON解析的错误
func translateJsonParseError(error *json.UnmarshalTypeError) string {
	return fmt.Sprintf("JSON转换错误，参数对象'%+v'的'%+v'属性类型定义为'%+v',传入类型为'%+v'", error.Struct, error.Field, error.Type, error.Value)
}

// formatValidatorError 把单个 validator.FieldError 转为中文错误描述。
// 标签未命中 translationMap 时按字段类型查变体，仍缺失则使用 default 模板。
func formatValidatorError(fieldErr validator.FieldError) (errMsg string) {
	paramVal := fieldErr.Value()
	paramName := fieldErr.Field()
	paramType := fieldErr.Type()
	paramTag := fieldErr.Tag()
	paramTagVal := fieldErr.Param()

	paramMap := make(map[string]interface{}, 5)
	paramMap["paramName"] = paramName
	paramMap["paramVal"] = paramVal
	paramMap["paramType"] = paramType
	paramMap["paramTag"] = paramTag
	paramMap["paramTagVal"] = paramTagVal

	logrus.Debugf("errMapInfo=%+v", paramMap)

	// 先判断错误里面是否有错误描述

	if translation, ok := translationMap[paramTag]; ok {
		errMsg = FormatError(translation, paramMap).Error()
		//errMsg = fmt.Errorf("%s", translation)
	} else {
		// 判断是否存在扩展描述
		kind := fieldErr.Kind()
		if kind == reflect.Ptr {
			kind = fieldErr.Type().Elem().Kind()
		}
		switch kind {
		case reflect.String:
			translation, ok = translationMap[paramTag+"-string"]
		case reflect.Slice, reflect.Map, reflect.Array:
			translation, ok = translationMap[paramTag+"-items"]
		case reflect.Struct:
			if fieldErr.Type() == reflect.TypeOf(time.Time{}) {
				translation, ok = translationMap[paramTag+"-datatime"]
			}
		default:
			translation, ok = translationMap[paramTag+"-number"]
		}
		if !ok {
			translation = translationMap["default"]
		}
		errMsg = FormatError(translation, paramMap).Error()
	}
	return errMsg
}

// 转义参数验证错误
func translateValidatorError(errors validator.ValidationErrors) string {
	var stringBuilder bytes.Buffer
	size := len(errors) - 1
	for index, fieldErr := range errors {
		stringBuilder.WriteString(formatValidatorError(fieldErr))
		if index < size {
			stringBuilder.WriteString(";")
		}
	}
	return stringBuilder.String()
}
