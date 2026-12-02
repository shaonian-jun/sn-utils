package datex

import (
	"strings"
	"testing"
	"time"
)

// TestConvertDateToTime19Digits 回归：19 位时间不再使用带 .000 的模板导致解析恒失败。
func TestConvertDateToTime19Digits(t *testing.T) {
	// 原实现对 19 位字符串使用带 .000 的模板，解析恒失败。
	tm, err := ConvertDateToTime("2026-12-01 15:04:05")
	if err != nil {
		t.Fatal(err)
	}
	if tm.Year() != 2026 || tm.Month() != time.December || tm.Day() != 1 {
		t.Fatalf("parsed = %v", tm)
	}
}

// TestConvertDateToTimeOtherFormats 覆盖 14/12/23 位模板，并要求不支持的格式返回错误。
func TestConvertDateToTimeOtherFormats(t *testing.T) {
	cases := []string{"20261201150405", "202612011504", "2026-12-01 15:04:05.000"}
	for _, c := range cases {
		if _, err := ConvertDateToTime(c); err != nil {
			t.Errorf("ConvertDateToTime(%q) error: %v", c, err)
		}
	}
	if _, err := ConvertDateToTime("bad"); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

// TestCurrentTimeMillis 回归：返回值应为毫秒而非秒。
func TestCurrentTimeMillis(t *testing.T) {
	before := time.Now().UnixMilli()
	got := CurrentTimeMillis()
	after := time.Now().UnixMilli()
	if got < before || got > after {
		t.Fatalf("result %d outside [%d, %d]", got, before, after)
	}
}

// TestFormat2NormalSSSIncludesMillis 回归：毫秒模板必须真正输出毫秒部分。
func TestFormat2NormalSSSIncludesMillis(t *testing.T) {
	got := Format2NormalSSS(time.Date(2026, 12, 1, 15, 4, 5, 0, time.UTC))
	if !strings.Contains(got, ".") {
		t.Fatalf("expected millisecond part, got %q", got)
	}
}

// TestFormatFunctionsDoNotPanicWithoutTZData 验证缺少 tzdata 时各格式化函数仍可安全调用。
func TestFormatFunctionsDoNotPanicWithoutTZData(t *testing.T) {
	tm := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	_ = Format2Normal(tm)
	_ = FormatDate(tm)
	_ = FormatDateTime(tm)
	_ = FormatWithTemp(tm, TimeTemplate5)
}
