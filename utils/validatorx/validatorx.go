// Package validatorx 提供基于结构体 tag 的字段校验框架，以及 go-playground/validator 错误信息中文化。
package validatorx

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/shaonian-jun/sn-utils/utils/reflectx"
	"github.com/sirupsen/logrus"
)

const (
	// STRUCT_EMPTY 空结构体的错误模板。
	STRUCT_EMPTY = "struct %v is empty"
	// VALIDATOR_VALUE_SIGN tag 中校验器名与参数的分隔符。
	VALIDATOR_VALUE_SIGN = "="
	// VALIDATOR_RANGE_SPLIT tag 中多个区间参数的分隔符。
	VALIDATOR_RANGE_SPLIT = ","
	// VALIDATOR_IGNORE_SIGN tag 中表示忽略该侧边界的占位符。
	VALIDATOR_IGNORE_SIGN = "_"

	//字符串数字验证正则（原值为 `\\d+`，匹配的是字面反斜杠加 d）
	NUM_REG = `\d+`
	//邮箱验证正则（Go RE2 不支持 \A / \z，MustCompile 会直接 panic）
	MAIL_REG = `^[\w+\-.]+@[a-z\d\-]+(\.[a-z]+)*\.[a-z]+$`
	//url验证正则
	URL_REG = `^(http|ftp|https):\/\/[\w\-_]+(\.[\w\-_]+)+([\w\-\.,@?^=%&:/~\+#]*[\w\-\@?^=%&/~\+#])?$`
	//是否为整数正则
	INTEGER_REG = `^(-)?[0-9]+$`
	//是否为float正则（小数点必须转义，否则会匹配任意字符）
	FLOAT_REG = `^(-)?[0-9]+(\.[0-9]+)$`
	//年正则
	YEAR_REG = `(19|2[0-4])\d{2}`
	//月正则
	MONTH_REF = `(10|11|12|0[1-9])`
	//日正则
	DAY_REF = `(30|31|0[1-9]|[1-2][0-9])`
	//小时正则
	HOUR_REF = `(20|21|22|23|[0-1]\d)`
	//分钟正则
	MINUTE_REF = `([0-5]\d)`
	//秒正则
	SECOND_REF = `([0-5]\d)`

	// REGEXFORCRON 判断cron表达式
	REGEXFORCRON = `^([\-/\d\*\?,]+)\s+([\-/\d\*\?,]+)\s+([\-/\d\*\?,]+)\s+([\-/\d\*\?,]+)\s+([\-/\d\*\?,A-Za-z]+)\s+([\-/\d\*\?,A-Za-z]+)$`
)

// 以下三组 map 是 range 校验的英文错误模板，占位符为 [name]/[min]/[max]，
// 由 formatError 替换后作为错误信息返回。
// stringErrorMap 是字符串长度 range 校验的英文错误模板。
var stringErrorMap = map[string]string{
	"lessThan": "[name] should be less than [max] chars long",
	"equal":    "[name] should be equal [min] chars long",
	"atLeast":  "[name] should be at least [min] chars long",
	"between":  "[name] should be betwween [min] and [max] chars long",
}

// numberErrorMap 是数值 range 校验的英文错误模板。
var numberErrorMap = map[string]string{
	"lessThan": "[name] should be less than [max]",
	"equal":    "[name] should be equal [min]",
	"atLeast":  "[name] should be at least [min]",
	"between":  "[name] should be betwween [min] and [max]",
}

// arrayErrorMap 是数组长度 range 校验的英文错误模板。
var arrayErrorMap = map[string]string{
	"lessThan": "array [name] length should be less than [max]",
	"equal":    "array [name] length should be equal [min]",
	"atLeast":  "array [name] length should be at least [min]",
	"between":  "array [name] length should be betwween [min] and [max]",
}

// defaultValidator 是内置验证器注册表，键为 validate 标签名，值为 Validator 实例。
// New 会按实例复制该表，避免 SetValidator 修改全局 map 而污染其它实例。
var defaultValidator = map[string]interface{}{
	"required": &RequiredValidator{},
	"string":   &StringValidator{},
	"integer":  &IntegerValidator{},
	"array":    &ArrayValidator{},
	"email":    &EmailValidator{},
	"url":      &UrlValidator{},
	"in":       &InValidator{},
	"datetime": &DateTimeValidator{},
	"unique":   &UniqueValidator{},
	"ip":       &IpValidator{},
	"port":     &PortValidator{},
	"strnum":   &StrNumValidator{},
}

// errorMsg 为预留的按字段名聚合错误信息容器；当前实现未写入，仅保留声明。
var errorMsg map[string][]string

// goValidator 是校验器实例，持有 validate 标签名、标题标签、验证器表与空结构体跳过开关。
type goValidator struct {
	tagName           string
	skipOnStructEmpty bool
	validatorSplit    string
	TitleTag          string
	validator         map[string]interface{}
}

// New 创建校验器实例，默认标签为 validate、标题标签为 title，并复制默认验证器表。
func New() *goValidator {
	// 复制验证器表，避免 SetValidator / SetValidators 修改全局共享 map
	// 而污染其它实例。
	validators := make(map[string]interface{}, len(defaultValidator))
	for k, v := range defaultValidator {
		validators[k] = v
	}
	return &goValidator{
		tagName:           "validate",
		TitleTag:          "title",
		skipOnStructEmpty: true,
		validatorSplit:    "||",
		validator:         validators,
	}
}

// SetTag 设置用于读取校验规则的 struct tag 名称，返回自身以支持链式调用。
func (self *goValidator) SetTag(tag string) *goValidator {
	self.tagName = tag
	return self
}

// SetTitleTag 设置用于读取字段中文名的 struct tag 名称，返回自身。
func (self *goValidator) SetTitleTag(titleTag string) *goValidator {
	self.TitleTag = titleTag
	return self
}

// SetSkipOnStructEmpty 设置空结构体是否直接跳过校验，返回自身。
func (self *goValidator) SetSkipOnStructEmpty(skip bool) *goValidator {
	self.skipOnStructEmpty = skip
	return self
}

// SetValidatorSplit 设置同一 tag 内多个校验规则的分隔符，返回自身。
func (self *goValidator) SetValidatorSplit(str string) *goValidator {
	self.validatorSplit = str
	return self
}

// SetValidator 注册或覆盖单个命名校验器，返回自身。
func (self *goValidator) SetValidator(validatorK string, validator interface{}) *goValidator {
	self.validator[validatorK] = validator
	return self
}

// SetValidators 批量注册或覆盖校验器，返回自身。
func (self *goValidator) SetValidators(validatorMap map[string]interface{}) *goValidator {
	for validatorK, validatorV := range validatorMap {
		self.validator[validatorK] = validatorV
	}
	return self
}

// LazyValidate 校验结构体，遇到第一个错误立即返回。
func (self *goValidator) LazyValidate(s interface{}) (err error) {
	syncMap := &sync.Map{}
	parentKey := "validate"
	errArr := self.validate(s, true, syncMap, parentKey)
	syncMap = nil
	if errArr != nil {
		err = errArr[0]
	}
	return
}

// Validate 校验结构体并返回全部错误；无错误时返回 nil。
func (self *goValidator) Validate(s interface{}) (err []error) {
	syncMap := &sync.Map{}
	parentKey := "validate"
	err = self.validate(s, false, syncMap, parentKey)
	syncMap = nil
	return
}

// validate 递归校验结构体、切片与数组字段，并按 validate 标签逐字段执行验证器。
// lazyFlag 为真时遇到首个错误即提前返回；syncMap 用于在递归过程中共享状态。
func (self *goValidator) validate(s interface{}, lazyFlag bool, syncMap *sync.Map, parentKey string) (returnErr []error) {
	var errArr []error
	if s == nil {
		return nil
	}
	typeObj := reflect.TypeOf(s)
	typeValue := reflect.ValueOf(s)
	if typeObj.Kind() == reflect.Ptr {
		if typeValue.IsNil() {
			return nil
		}
		typeObj = typeObj.Elem()
		typeValue = typeValue.Elem()
	}
	switch typeObj.Kind() {
	case reflect.Slice, reflect.Array:
		//判断是否需要递归
		if ok, fieldNum := reflectx.CheckArrayValueIsMulti(typeValue); ok {
			for i := 0; i < fieldNum; i++ {
				tmpParentKey := fmt.Sprintf("%v_%v", parentKey, i)
				errArr = self.validate(typeValue.Index(i).Interface(), lazyFlag, syncMap, tmpParentKey)
				if len(errArr) > 0 {
					returnErr = append(returnErr, errArr...)
					if lazyFlag {
						return
					}
					continue
				}
			}
		} else {
			//不需要递归
			logrus.Info("======不递归=====>", typeValue)
		}
		break
	case reflect.Struct:
		numField := typeValue.NumField()
		if numField <= 0 {
			if self.skipOnStructEmpty {
				return
			}
			returnErr = append(returnErr, fmt.Errorf(STRUCT_EMPTY, typeObj.Name()))
			return
		}

		for i := 0; i < numField; i++ {
			fieldInfo := typeValue.Field(i)
			fieldTypeInfo := typeValue.Type().Field(i)
			fieldType := fieldInfo.Type().Kind()
			tag := fieldTypeInfo.Tag.Get(self.tagName)
			if tag != "" {
				//没有配置 required，并且 field 为 0 值的，直接跳过
				isZeroValue := reflectx.IsZeroValue(fieldInfo)
				if isZeroValue && !strings.Contains(tag, "required") && !self.skipOnStructEmpty {
					continue
				}
				errArr = self.validateValueFromTag(tag, lazyFlag, fieldTypeInfo, fieldInfo, syncMap, parentKey)
				if len(errArr) > 0 {
					returnErr = append(returnErr, errArr...)
					if lazyFlag {
						return
					}
					continue
				}
			}
			//判断是否需要递归
			if ok, fieldNum := reflectx.CheckArrayValueIsMulti(fieldInfo); ok {
				for i := 0; i < fieldNum; i++ {
					tmpParentKey := fmt.Sprintf("%v_%v", parentKey, fieldTypeInfo.Name)
					errArr = self.validate(fieldInfo.Index(i).Interface(), lazyFlag, syncMap, tmpParentKey)
					if len(errArr) > 0 {
						returnErr = append(returnErr, errArr...)
						if lazyFlag {
							return
						}
						continue
					}
				}
			}

			if fieldType == reflect.Struct {
				tmpParentKey := fmt.Sprintf("%v_%v", parentKey, fieldTypeInfo.Name)
				errArr = self.validate(fieldInfo.Interface(), lazyFlag, syncMap, tmpParentKey)
				if len(errArr) > 0 {
					returnErr = append(returnErr, errArr...)
					if lazyFlag {
						return
					}
					continue
				}
			}
		}
	}
	return
}

// 根据 tag 申请验证器进行验证
func (self *goValidator) validateValueFromTag(tag string, lazyFlag bool, fieldTypeInfo reflect.StructField, fieldInfo reflect.Value, syncMap *sync.Map, parentKey string) (returnErr []error) {
	validatorT := reflect.TypeOf((*Validator)(nil)).Elem()
	validatorFT := reflect.TypeOf((*ValidatorF)(nil)).Elem()
	title := fieldTypeInfo.Tag.Get(self.TitleTag)
	args := strings.Split(tag, self.validatorSplit)
	for _, argTmp := range args {
		var vK string = argTmp
		var vArgs []string
		//查找是否含有赋值符号
		num := strings.Index(argTmp, VALIDATOR_VALUE_SIGN)
		//等于 -1,说明不是像 required 这种不含有 = 号的，而是 array=1,2 这种的
		if num != -1 {
			vK = argTmp[0:num]
			vArgs = strings.Split(argTmp[num+1:], VALIDATOR_RANGE_SPLIT)
		}

		if _, ok := self.validator[vK]; !ok {
			returnErr = append(returnErr, fmt.Errorf("validator %v not exist", vK))
			if lazyFlag {
				return
			}
			continue
		}

		var validator Validator
		tmpValidator := self.validator[vK]
		vT := reflect.TypeOf(tmpValidator)
		if vT.ConvertibleTo(validatorFT) {
			tmpV, ok := tmpValidator.(func(params map[string]interface{}, val reflect.Value, args ...string) (bool, error))
			if !ok {
				returnErr = append(returnErr, fmt.Errorf("validator %v error", vK))
				if lazyFlag {
					return
				}
				continue
			}
			validator = ValidatorF(tmpV)
		} else if vT.Implements(validatorT) {
			validator = tmpValidator.(Validator)
		} else {
			returnErr = append(returnErr, fmt.Errorf("validator %v error", vK))
			if lazyFlag {
				return
			}
			continue
		}
		name := fieldTypeInfo.Name
		if title != "" {
			name = title
		}
		var params = map[string]interface{}{
			"name":    name,
			"syncMap": syncMap,
			"allKey":  parentKey + "_" + fieldTypeInfo.Name,
		}
		valid, err := validator.Validate(params, fieldInfo, vArgs...)
		if valid == false {
			returnErr = append(returnErr, err)
			if lazyFlag {
				return
			}
			continue
		}
	}
	return
}
