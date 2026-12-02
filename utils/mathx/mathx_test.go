package mathx

import "testing"

// TestFloatRound 覆盖四舍五入、负数、0 位小数与负精度保持不变。
func TestFloatRound(t *testing.T) {
	cases := []struct {
		in   float64
		n    int
		want float64
	}{
		{1.23456, 2, 1.23},
		{1.23556, 2, 1.24},
		{-1.23556, 2, -1.24},
		{3.14159, 0, 3},
		{3.14, -1, 3.14},
		{0, 3, 0},
	}
	for _, c := range cases {
		if got := FloatRound(c.in, c.n); got != c.want {
			t.Fatalf("FloatRound(%v, %d) = %v, want %v", c.in, c.n, got, c.want)
		}
	}
}

// TestFloatRoundSlice 验证批量舍入，并要求 nil 输入返回非 nil 空切片。
func TestFloatRoundSlice(t *testing.T) {
	got := FloatRoundSlice([]float64{1.234, 5.678}, 1)
	if len(got) != 2 || got[0] != 1.2 || got[1] != 5.7 {
		t.Fatalf("FloatRoundSlice = %v, want [1.2 5.7]", got)
	}
	if FloatRoundSlice(nil, 2) == nil {
		t.Fatal("空切片应返回非 nil 空切片，便于调用方安全遍历")
	}
}

// TestTableSizeFor 验证容量向上取到 2 的幂。
func TestTableSizeFor(t *testing.T) {
	cases := map[int]int{3: 4, 4: 4, 5: 8, 16: 16}
	for in, want := range cases {
		if got := TableSizeFor(in); got != want {
			t.Fatalf("TableSizeFor(%d) = %d, want %d", in, got, want)
		}
	}
}
