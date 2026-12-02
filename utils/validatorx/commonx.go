package validatorx

import (
	"errors"
	"strings"
)

func formatError(format string, eParamsMap map[string]string) error {
	var params []string
	for k, v := range eParamsMap {
		params = append(params, "["+k+"]", v)
	}
	replacer := strings.NewReplacer(params...)
	return errors.New(replacer.Replace(format))
}
