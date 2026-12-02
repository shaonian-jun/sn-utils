package validatorx

import (
	"errors"
	"strings"
)

// formatError 把模板中的 [key] 占位符替换为 eParamsMap 中的值并生成错误。
// 与导出的 FormatError 不同：参数值为 string，且不会额外加单引号。
func formatError(format string, eParamsMap map[string]string) error {
	var params []string
	for k, v := range eParamsMap {
		params = append(params, "["+k+"]", v)
	}
	replacer := strings.NewReplacer(params...)
	return errors.New(replacer.Replace(format))
}
