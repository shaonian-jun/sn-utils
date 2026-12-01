// Package mathx 提供数值取舍与 2 的幂次容量计算工具。
package mathx

import (
	"math"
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
