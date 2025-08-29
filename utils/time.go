package utils

import (
	"fmt"
	"time"
)

// TimeUtils 时间工具集合
type TimeUtils struct{}

// Time 全局时间工具实例
var Time = &TimeUtils{}

// FormatDuration 格式化时间间隔为人类可读的字符串
func (t *TimeUtils) FormatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%.0fms", float64(d)/float64(time.Millisecond))
	}

	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}

	if d < time.Hour {
		minutes := int(d.Minutes())
		seconds := int(d.Seconds()) % 60
		if seconds == 0 {
			return fmt.Sprintf("%dm", minutes)
		}
		return fmt.Sprintf("%dm%ds", minutes, seconds)
	}

	if d < 24*time.Hour {
		hours := int(d.Hours())
		minutes := int(d.Minutes()) % 60
		if minutes == 0 {
			return fmt.Sprintf("%dh", hours)
		}
		return fmt.Sprintf("%dh%dm", hours, minutes)
	}

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	if hours == 0 {
		return fmt.Sprintf("%dd", days)
	}
	return fmt.Sprintf("%dd%dh", days, hours)
}

// FormatTimestamp 格式化时间戳
func (t *TimeUtils) FormatTimestamp(timestamp time.Time) string {
	return timestamp.Format("2006-01-02 15:04:05")
}

// FormatTimestampUTC 格式化UTC时间戳
func (t *TimeUtils) FormatTimestampUTC(timestamp time.Time) string {
	return timestamp.UTC().Format("2006-01-02T15:04:05Z")
}

// FormatRelativeTime 格式化相对时间（如：2分钟前）
func (t *TimeUtils) FormatRelativeTime(timestamp time.Time) string {
	now := time.Now()
	diff := now.Sub(timestamp)

	if diff < 0 {
		// 未来时间
		diff = -diff
		if diff < time.Minute {
			return "in a moment"
		}
		if diff < time.Hour {
			minutes := int(diff.Minutes())
			return fmt.Sprintf("in %d minute(s)", minutes)
		}
		if diff < 24*time.Hour {
			hours := int(diff.Hours())
			return fmt.Sprintf("in %d hour(s)", hours)
		}
		days := int(diff.Hours()) / 24
		return fmt.Sprintf("in %d day(s)", days)
	}

	// 过去时间
	if diff < time.Minute {
		return "just now"
	}
	if diff < time.Hour {
		minutes := int(diff.Minutes())
		return fmt.Sprintf("%d minute(s) ago", minutes)
	}
	if diff < 24*time.Hour {
		hours := int(diff.Hours())
		return fmt.Sprintf("%d hour(s) ago", hours)
	}
	days := int(diff.Hours()) / 24
	return fmt.Sprintf("%d day(s) ago", days)
}

// IsToday 检查时间是否是今天
func (t *TimeUtils) IsToday(timestamp time.Time) bool {
	now := time.Now()
	return timestamp.Year() == now.Year() &&
		timestamp.Month() == now.Month() &&
		timestamp.Day() == now.Day()
}

// IsThisWeek 检查时间是否是本周
func (t *TimeUtils) IsThisWeek(timestamp time.Time) bool {
	now := time.Now()
	year, week := now.ISOWeek()
	tYear, tWeek := timestamp.ISOWeek()
	return year == tYear && week == tWeek
}

// IsThisMonth 检查时间是否是本月
func (t *TimeUtils) IsThisMonth(timestamp time.Time) bool {
	now := time.Now()
	return timestamp.Year() == now.Year() && timestamp.Month() == now.Month()
}

// IsThisYear 检查时间是否是今年
func (t *TimeUtils) IsThisYear(timestamp time.Time) bool {
	now := time.Now()
	return timestamp.Year() == now.Year()
}

// StartOfDay 获取某天的开始时间
func (t *TimeUtils) StartOfDay(timestamp time.Time) time.Time {
	return time.Date(timestamp.Year(), timestamp.Month(), timestamp.Day(), 0, 0, 0, 0, timestamp.Location())
}

// EndOfDay 获取某天的结束时间
func (t *TimeUtils) EndOfDay(timestamp time.Time) time.Time {
	return time.Date(timestamp.Year(), timestamp.Month(), timestamp.Day(), 23, 59, 59, 999999999, timestamp.Location())
}

// StartOfWeek 获取本周的开始时间（周一）
func (t *TimeUtils) StartOfWeek(timestamp time.Time) time.Time {
	weekday := timestamp.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	days := int(weekday) - 1
	return t.StartOfDay(timestamp.AddDate(0, 0, -days))
}

// EndOfWeek 获取本周的结束时间（周日）
func (t *TimeUtils) EndOfWeek(timestamp time.Time) time.Time {
	return t.EndOfDay(t.StartOfWeek(timestamp).AddDate(0, 0, 6))
}

// StartOfMonth 获取本月的开始时间
func (t *TimeUtils) StartOfMonth(timestamp time.Time) time.Time {
	return time.Date(timestamp.Year(), timestamp.Month(), 1, 0, 0, 0, 0, timestamp.Location())
}

// EndOfMonth 获取本月的结束时间
func (t *TimeUtils) EndOfMonth(timestamp time.Time) time.Time {
	return t.StartOfMonth(timestamp).AddDate(0, 1, 0).Add(-time.Nanosecond)
}

// AddBusinessDays 添加工作日（排除周末）
func (t *TimeUtils) AddBusinessDays(timestamp time.Time, days int) time.Time {
	result := timestamp
	remaining := days

	if days > 0 {
		for remaining > 0 {
			result = result.AddDate(0, 0, 1)
			if result.Weekday() != time.Saturday && result.Weekday() != time.Sunday {
				remaining--
			}
		}
	} else if days < 0 {
		remaining = -remaining
		for remaining > 0 {
			result = result.AddDate(0, 0, -1)
			if result.Weekday() != time.Saturday && result.Weekday() != time.Sunday {
				remaining--
			}
		}
	}

	return result
}

// IsBusinessDay 检查是否是工作日
func (t *TimeUtils) IsBusinessDay(timestamp time.Time) bool {
	weekday := timestamp.Weekday()
	return weekday != time.Saturday && weekday != time.Sunday
}

// BusinessDaysBetween 计算两个日期之间的工作日数量
func (t *TimeUtils) BusinessDaysBetween(start, end time.Time) int {
	if start.After(end) {
		start, end = end, start
	}

	count := 0
	current := t.StartOfDay(start)
	endDay := t.StartOfDay(end)

	for current.Before(endDay) || current.Equal(endDay) {
		if t.IsBusinessDay(current) {
			count++
		}
		current = current.AddDate(0, 0, 1)
	}

	return count
}

// ParseFlexibleTime 灵活解析时间字符串
func (t *TimeUtils) ParseFlexibleTime(timeStr string) (time.Time, error) {
	// 常见的时间格式
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"2006-01-02",
		"01/02/2006 15:04:05",
		"01/02/2006 15:04",
		"01/02/2006",
		"2006/01/02 15:04:05",
		"2006/01/02 15:04",
		"2006/01/02",
	}

	for _, format := range formats {
		if parsed, err := time.Parse(format, timeStr); err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse time string: %s", timeStr)
}

// Timeout 创建带超时的上下文
func (t *TimeUtils) WithTimeout(timeout time.Duration) (func(), <-chan time.Time) {
	timer := time.NewTimer(timeout)
	return func() { timer.Stop() }, timer.C
}

// Ticker 创建定时器
func (t *TimeUtils) NewTicker(interval time.Duration) *time.Ticker {
	return time.NewTicker(interval)
}

// Sleep 睡眠指定时间
func (t *TimeUtils) Sleep(duration time.Duration) {
	time.Sleep(duration)
}

// Now 获取当前时间
func (t *TimeUtils) Now() time.Time {
	return time.Now()
}

// NowUTC 获取当前UTC时间
func (t *TimeUtils) NowUTC() time.Time {
	return time.Now().UTC()
}

// Unix 从Unix时间戳创建时间
func (t *TimeUtils) Unix(sec int64, nsec int64) time.Time {
	return time.Unix(sec, nsec)
}

// ToUnix 转换为Unix时间戳
func (t *TimeUtils) ToUnix(timestamp time.Time) int64 {
	return timestamp.Unix()
}

// ToUnixMilli 转换为毫秒时间戳
func (t *TimeUtils) ToUnixMilli(timestamp time.Time) int64 {
	return timestamp.UnixNano() / int64(time.Millisecond)
}

// FromUnixMilli 从毫秒时间戳创建时间
func (t *TimeUtils) FromUnixMilli(milli int64) time.Time {
	return time.Unix(0, milli*int64(time.Millisecond))
}
