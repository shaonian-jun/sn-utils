// Package datex 提供基于 Asia/Shanghai 时区的时间格式化、解析与时间戳工具。
package datex

import (
	"fmt"
	"strings"
	"time"
)

// TimeTemplateNormal 常规时间格式：2006-01-02 15:04:05.000（带毫秒）。
const TimeTemplateNormal = "2006-01-02 15:04:05.000"

// TimeTemplateNormalSSS 带毫秒的常规格式，与 TimeTemplateNormal 相同。
// 原值为非法 layout 且末尾含空格，已修正。
const TimeTemplateNormalSSS = "2006-01-02 15:04:05.000"

// TimeTemplate2 斜杠分隔的日期时间格式。
const TimeTemplate2 = "2006/01/02 15:04:05"

// TimeTemplate3 月/日不补零的日期时间格式。
const TimeTemplate3 = "2006-1-2 15:04:05"

// TimeTemplate4 带连字符的紧凑日期时间格式。
const TimeTemplate4 = "20060102-150405"

// TimeTemplate_YYYYMMDDHHmmSS 审计日志存储格式：14 位紧凑时间。
const TimeTemplate_YYYYMMDDHHmmSS = "20060102150405"

// TimeTemplate_YYYYMMDDHHmmSSsss 带毫秒的 17 位紧凑时间格式。
// 原值末尾的 000 不是合法 Go layout，已修正为 .000。
const TimeTemplate_YYYYMMDDHHmmSSsss = "20060102150405.000"

// DateTemplate1 常规日期格式：2006-01-02。
const DateTemplate1 = "2006-01-02"

// TimeTemplate_YYYYMMDDHHmm 精确到分钟的 12 位紧凑格式。
const TimeTemplate_YYYYMMDDHHmm = "200601021504"

// TimeTemplate_YYYYMMDDTHHmmSSsss 带 T 分隔与毫秒的格式（时间部分用连字符）。
const TimeTemplate_YYYYMMDDTHHmmSSsss = "2006-01-02T15-04-05.000"

// TimeTemplate5 不带毫秒的常规时间格式，用于解析 19 位时间字符串。
const TimeTemplate5 = "2006-01-02 15:04:05"

// shanghaiLocation 只解析一次时区；LoadLocation 失败时（例如缺少 tzdata 的环境）
// 退化为固定 UTC+8，避免 localTime.In(nil) 触发 panic。
var shanghaiLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil || loc == nil {
		return time.FixedZone("CST", 8*60*60)
	}
	return loc
}()

// Format2Normal 按 YYYY-MM-DD HH:MM:SS.mmm 格式化时间（东八区）。
func Format2Normal(localTime time.Time) string {
	return localTime.In(shanghaiLocation).Format(TimeTemplateNormal)
}

// Format2NormalSSS 函数名中的 SSS 表示毫秒，使用带毫秒的模板。
func Format2NormalSSS(localTime time.Time) string {
	return localTime.In(shanghaiLocation).Format(TimeTemplateNormalSSS)
}

// FormatDate 按 YYYY-MM-DD 格式化日期（东八区）。
func FormatDate(localTime time.Time) string {
	return localTime.In(shanghaiLocation).Format(DateTemplate1)
}

// Format2YYYYMMDDHHmmSS 按 YYYYMMDDHHmmSS 格式化时间（东八区）。
func Format2YYYYMMDDHHmmSS(localTime time.Time) string {
	return localTime.In(shanghaiLocation).Format(TimeTemplate_YYYYMMDDHHmmSS)
}

// FormatWithTemp 使用调用方提供的 Go 时间布局格式化时间（东八区）。
func FormatWithTemp(localTime time.Time, temp string) string {
	return localTime.In(shanghaiLocation).Format(temp)
}

// GetNowTimeYYYYMMDDHHmmSSsss 返回当前时间的 17 位紧凑表示 YYYYMMDDHHmmSSsss。
func GetNowTimeYYYYMMDDHHmmSSsss() string {
	timeNow := time.Now().Format("20060102150405.000")
	return strings.ReplaceAll(timeNow, ".", "")
}

// ConvertDateToTime 按字符串长度识别常见时间格式并解析为东八区时间；不识别的格式返回错误。
func ConvertDateToTime(timeStr string) (time.Time, error) {
	switch {
	case len(timeStr) == 17 || len(timeStr) == 18:
		return time.ParseInLocation(TimeTemplate3, timeStr, shanghaiLocation)
	case len(timeStr) == 19:
		// 19 位字符串不带毫秒，必须用 TimeTemplate5；
		// 原实现使用带 .000 的 TimeTemplateNormal，解析恒失败。
		return time.ParseInLocation(TimeTemplate5, timeStr, shanghaiLocation)
	case len(timeStr) == 14:
		return time.ParseInLocation(TimeTemplate_YYYYMMDDHHmmSS, timeStr, shanghaiLocation)
	case len(timeStr) == 12:
		return time.ParseInLocation(TimeTemplate_YYYYMMDDHHmm, timeStr, shanghaiLocation)
	case len(timeStr) == 23 && strings.Contains(timeStr, "T"):
		return time.ParseInLocation(TimeTemplate_YYYYMMDDTHHmmSSsss, timeStr, shanghaiLocation)
	case len(timeStr) == 23:
		return time.ParseInLocation(TimeTemplateNormal, timeStr, shanghaiLocation)
	default:
		return time.Time{}, fmt.Errorf("不支持的时间格式")
	}
}

// CurrentTimeMillis 返回毫秒级时间戳；原实现返回 Unix()（秒），与函数名不符。
func CurrentTimeMillis() int64 {
	return time.Now().UnixMilli()
}

// FormatDateTime 按 YYYY-MM-DD HH:MM:SS 格式化时间（东八区）。
func FormatDateTime(localTime time.Time) string {
	return localTime.In(shanghaiLocation).Format(TimeTemplate5)
}

// GetCurrentTime 获取当前时间，格式为：YYYY-mm-dd HH:MM:SS
func GetCurrentTime() string {
	return Format2Normal(time.Now())
}
