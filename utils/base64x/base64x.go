// Package base64x 提供标准 Base64 编解码的轻量封装。
package base64x

import (
	"encoding/base64"
)

// Base64Encode 使用标准 Base64 编码把字节序列转换为字符串。
func Base64Encode(b []byte) string {
	str := base64.StdEncoding.EncodeToString(b)
	return str
}

// Base64Decode 解码标准 Base64 字符串；输入非法时返回 nil，不返回错误。
func Base64Decode(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err == nil {
		return b
	} else {
		return nil
	}
}
