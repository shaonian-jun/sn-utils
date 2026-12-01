package datex

import (
	"testing"
	"time"
)

// TestTimeLayoutsAreValid 回归：TimeTemplateNormalSSS 与
// TimeTemplate_YYYYMMDDHHmmSSsss 原值都不是合法的 Go layout。
func TestTimeLayoutsAreValid(t *testing.T) {
	if _, err := time.Parse(TimeTemplate_YYYYMMDDHHmmSSsss, "20240506070809.123"); err != nil {
		t.Fatalf("TimeTemplate_YYYYMMDDHHmmSSsss 不是合法 layout: %v", err)
	}
	if _, err := time.Parse(TimeTemplateNormalSSS, "2024-05-06 07:08:09.123"); err != nil {
		t.Fatalf("TimeTemplateNormalSSS 不是合法 layout: %v", err)
	}
}

func TestFormatWithMillisTemplates(t *testing.T) {
	base := time.Date(2024, 5, 6, 7, 8, 9, 123000000, shanghaiLocation)

	if got, want := FormatWithTemp(base, TimeTemplate_YYYYMMDDHHmmSSsss), "20240506070809.123"; got != want {
		t.Fatalf("FormatWithTemp(YYYYMMDDHHmmSSsss) = %q, want %q", got, want)
	}
	if got, want := Format2NormalSSS(base), "2024-05-06 07:08:09.123"; got != want {
		t.Fatalf("Format2NormalSSS = %q, want %q", got, want)
	}
}

func TestConvertDateToTime19(t *testing.T) {
	got, err := ConvertDateToTime("2024-05-06 07:08:09")
	if err != nil {
		t.Fatalf("19 位时间解析失败: %v", err)
	}
	if got.Year() != 2024 || got.Month() != time.May || got.Day() != 6 || got.Hour() != 7 {
		t.Fatalf("解析结果错误: %v", got)
	}
}
