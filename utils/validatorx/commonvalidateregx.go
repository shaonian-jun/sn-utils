package validatorx

import "github.com/shaonian-jun/sn-utils/utils/constant"

// CommonValidateReg 常用校验规则名到正则表达式的映射，供业务侧按名称取用。
var CommonValidateReg = map[string]string{
	"WordsAndNumberAndUnderline":                  "^\\w+$",                                                                                                                                                                        //字母数字下划线
	"ChineseAndEnglishAndWords":                   "^[\u4E00-\u9FA5A-Za-z0-9]+$",                                                                                                                                                   //中文英文数字
	"ChineseAndEnglishAndWordsAndUnderLine":       "^[\u4E00-\u9FA5A-Za-z0-9_()]+$",                                                                                                                                                //中文英文数字下划线括号
	"ChineseAndEnglishAndNumberAndBracket":        "^[\u4E00-\u9FA5A-Za-z0-9()]+$",                                                                                                                                                 //中文英文数字括号
	"WordsAndNumberAndEqualAndAdd":                "^[A-Za-z0-9=+]+$",                                                                                                                                                              //英文数字等号加号
	"ChineseAndEnglishAndWordsAndUnderLineAndDot": "^[\u4E00-\u9FA5A-Za-z0-9_(),]+$",                                                                                                                                               //中文英文数字下划线括号逗号
	"MaskAndIpAndGateway":                         "^(1\\d{2}|2[0-4]\\d|25[0-5]|[1-9]\\d|[1-9])\\.(1\\d{2}|2[0-4]\\d|25[0-5]|[1-9]\\d|\\d)\\.(1\\d{2}|2[0-4]\\d|25[0-5]|[1-9]\\d|\\d)\\.(1\\d{2}|2[0-4]\\d|25[0-5]|[1-9]\\d|\\d)$", //子网掩码
	"PortCheck":                                   "^([1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]{1}|6553[0-5])$",
	"WordsAndNumber":                              "^[A-Za-z0-9]+$",
	"SpecialCharactersFileter":                    "\\$|\\`|\\%|\\'",
	"wn":                                          "^[A-Za-z0-9-_]+$",
	"wnl":                                         `^[a-zA-Z0-9_-]+\.[a-zA-Z0-9_-]+$|^[a-zA-Z0-9_-]+$`,
	"SqlSensitive":                                constant.SqlSensitive,
	"Base64":                                      "^[A-Za-z0-9+/]*={0,2}$",
	"vsmName":                                     "^[\u4E00-\u9FA5\uff08\uff09A-Za-z0-9_().-]+$", //中文英文数字下划线括号
}
