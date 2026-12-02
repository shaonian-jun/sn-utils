// Package mathx 提供数值取舍与 2 的幂次容量计算工具。
package mathx

import (
	"math"
	"math/big"
	"math/bits"
	"strconv"
)

// FloatRound 按四舍五入保留 n 位小数。
// 原实现把 []float64 传给 %f，fmt 会输出类似 [%!f(...)] 的内容，
// ParseFloat 恒失败并返回 0，函数实际不可用；项目内无调用方，
// 此处将入参修正为单个 float64，并用 FormatFloat 保证舍入稳定。
func FloatRound(f float64, n int) float64 {
	if n < 0 {
		return f
	}
	res, err := strconv.ParseFloat(strconv.FormatFloat(f, 'f', n, 64), 64)
	if err != nil {
		return f
	}
	return res
}

// FloatRoundSlice 对切片中每个元素保留 n 位小数，承接原来的批量语义。
func FloatRoundSlice(values []float64, n int) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = FloatRound(v, n)
	}
	return out
}

// TableSizeFor 一个数转化为2的次方
func TableSizeFor(cap int) int {
	var n = cap - 1
	n |= n >> 1
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	if n <= 0 {
		n = 1
	}
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	return n + 1
}

// _S 是 big.Word 的字节数，用于按字长展开大整数。
var _S = bits.UintSize / 8

// Bytes 把大整数按 big.Word 字长展开为大端字节序列，nil 返回 nil。
// 返回长度按机器字长对齐（例如值为 1 时仍返回 8 字节），
// 与 big.Int.FillBytes 按有效位截断的语义不同。
func Bytes(x *big.Int) []byte {
	if x == nil {
		return nil
	}
	buf := make([]byte, len(x.Bits())*_S)
	bytes(x, buf)
	return buf
}

// bytes 把 x 的每个字按小端写入 buf 尾部，最终形成大端序结果。
func bytes(x *big.Int, buf []byte) {
	i := len(buf)
	for _, d := range x.Bits() {
		for j := 0; j < _S; j++ {
			i--
			buf[i] = byte(d)
			d >>= 8
		}
	}
}
