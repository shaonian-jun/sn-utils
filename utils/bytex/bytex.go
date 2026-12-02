// Package bytex 提供字节切片拼接、字节序转换与 GBK/UTF-8 编码转换。
package bytex

import (
	"bytes"
	"encoding/binary"
	"io"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// IsEmpty 检查字节切片是否为空(不区分nil和空切片)
func IsEmpty(b []byte) bool {
	return b == nil || len(b) == 0
}

// IsNotEmpty 检查给定的字节切片是否不为空。
// 该函数通过调用 IsEmpty 函数并返回其相反的布尔结果来判断。
// 参数:
//
//	b []byte - 待检查的字节切片。
//
// 返回值:
//
//	bool - 如果字节切片不为空，则返回 true；否则返回 false。
func IsNotEmpty(b []byte) bool {
	return !IsEmpty(b)
}

// Combine 按顺序拼接多个字节切片，不插入分隔符。
func Combine(pBytes ...[]byte) []byte {
	return bytes.Join(pBytes, nil)
}

// XOR 按位取反。注意：该函数就地修改入参，需要保留原数据时请先拷贝。
func XOR(dataBytes []byte) []byte {
	for index, b := range dataBytes {
		dataBytes[index] = b ^ 0xff
	}
	return dataBytes
}

// GBK2UTF8  将GBK的字节转为UTF8的字符串
func GBK2UTF8(GBKBytes []byte) ([]byte, error) {
	bytesReader := bytes.NewReader(GBKBytes)
	transReader := transform.NewReader(bytesReader, simplifiedchinese.GBK.NewDecoder())
	utf8Bytes, err := io.ReadAll(transReader)
	if err != nil {
		return nil, err
	}
	return utf8Bytes, nil
}

// Int2Bytes 将 int 按大端序编码为 8 字节；与 Bytes2Int 互逆。
func Int2Bytes(n int) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(int64(n)))
	return buf
}

// Bytes2Int 与 Int2Bytes 互逆；长度不足 8 字节时返回 0 而不是静默读取错误。
func Bytes2Int(bys []byte) int {
	if len(bys) < 8 {
		return 0
	}
	return int(int64(binary.BigEndian.Uint64(bys[:8])))
}

// Int32ToBytes 将 int32 按大端序编码为 4 字节；与 Bytes2Int32 互逆。
func Int32ToBytes(i int32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(i))
	return buf
}

// Bytes2Int32 长度不足 4 字节时返回 0，避免 binary.BigEndian.Uint32 越界 panic。
func Bytes2Int32(buf []byte) int32 {
	if len(buf) < 4 {
		return 0
	}
	return int32(binary.BigEndian.Uint32(buf))
}

// BytesToInt 长度不足 4 字节时返回 0，避免越界 panic。
func BytesToInt(buf []byte) int {
	if len(buf) < 4 {
		return 0
	}
	return int(binary.BigEndian.Uint32(buf))
}

// Str2GBK 将 utf-8 编码的字符串转换为 GBK 编码；无法编码的字符由 x/text 按替换规则处理。
func Str2GBK(str string) []byte {
	b, _ := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(str))
	return b
}
