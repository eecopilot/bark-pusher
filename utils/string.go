package utils

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// StringUtils 字符串工具集合
type StringUtils struct{}

// Str 全局字符串工具实例
var Str = &StringUtils{}

// IsEmpty 检查字符串是否为空（包括只有空白字符的情况）
func (s *StringUtils) IsEmpty(str string) bool {
	return strings.TrimSpace(str) == ""
}

// IsNotEmpty 检查字符串是否不为空
func (s *StringUtils) IsNotEmpty(str string) bool {
	return !s.IsEmpty(str)
}

// TrimSpace 去除首尾空白字符
func (s *StringUtils) TrimSpace(str string) string {
	return strings.TrimSpace(str)
}

// Contains 检查字符串是否包含子字符串（不区分大小写）
func (s *StringUtils) ContainsIgnoreCase(str, substr string) bool {
	return strings.Contains(strings.ToLower(str), strings.ToLower(substr))
}

// HasPrefix 检查字符串是否以指定前缀开始（不区分大小写）
func (s *StringUtils) HasPrefixIgnoreCase(str, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(str), strings.ToLower(prefix))
}

// HasSuffix 检查字符串是否以指定后缀结束（不区分大小写）
func (s *StringUtils) HasSuffixIgnoreCase(str, suffix string) bool {
	return strings.HasSuffix(strings.ToLower(str), strings.ToLower(suffix))
}

// Capitalize 首字母大写
func (s *StringUtils) Capitalize(str string) string {
	if str == "" {
		return str
	}

	runes := []rune(str)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// CamelCase 转换为驼峰命名
func (s *StringUtils) CamelCase(str string) string {
	if str == "" {
		return str
	}

	// 替换非字母数字字符为空格
	reg := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	str = reg.ReplaceAllString(str, " ")

	words := strings.Fields(str)
	if len(words) == 0 {
		return ""
	}

	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		result += s.Capitalize(strings.ToLower(words[i]))
	}

	return result
}

// PascalCase 转换为帕斯卡命名
func (s *StringUtils) PascalCase(str string) string {
	camel := s.CamelCase(str)
	if camel == "" {
		return camel
	}
	return s.Capitalize(camel)
}

// SnakeCase 转换为蛇形命名
func (s *StringUtils) SnakeCase(str string) string {
	if str == "" {
		return str
	}

	// 在大写字母前插入下划线
	reg := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	str = reg.ReplaceAllString(str, "${1}_${2}")

	// 替换非字母数字字符为下划线
	reg = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	str = reg.ReplaceAllString(str, "_")

	// 转为小写并清理多余的下划线
	str = strings.ToLower(str)
	str = regexp.MustCompile(`_+`).ReplaceAllString(str, "_")
	str = strings.Trim(str, "_")

	return str
}

// KebabCase 转换为短横线命名
func (s *StringUtils) KebabCase(str string) string {
	snake := s.SnakeCase(str)
	return strings.ReplaceAll(snake, "_", "-")
}

// Truncate 截断字符串到指定长度
func (s *StringUtils) Truncate(str string, length int, suffix string) string {
	if len(str) <= length {
		return str
	}

	if suffix == "" {
		suffix = "..."
	}

	if length <= len(suffix) {
		return suffix[:length]
	}

	return str[:length-len(suffix)] + suffix
}

// TruncateWords 按单词截断字符串
func (s *StringUtils) TruncateWords(str string, wordCount int, suffix string) string {
	words := strings.Fields(str)
	if len(words) <= wordCount {
		return str
	}

	if suffix == "" {
		suffix = "..."
	}

	truncated := strings.Join(words[:wordCount], " ")
	return truncated + suffix
}

// Reverse 反转字符串
func (s *StringUtils) Reverse(str string) string {
	runes := []rune(str)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Repeat 重复字符串
func (s *StringUtils) Repeat(str string, count int) string {
	if count <= 0 {
		return ""
	}
	return strings.Repeat(str, count)
}

// PadLeft 左填充字符串
func (s *StringUtils) PadLeft(str string, length int, padStr string) string {
	if len(str) >= length {
		return str
	}

	if padStr == "" {
		padStr = " "
	}

	padLength := length - len(str)
	padCount := (padLength + len(padStr) - 1) / len(padStr)
	padding := strings.Repeat(padStr, padCount)[:padLength]

	return padding + str
}

// PadRight 右填充字符串
func (s *StringUtils) PadRight(str string, length int, padStr string) string {
	if len(str) >= length {
		return str
	}

	if padStr == "" {
		padStr = " "
	}

	padLength := length - len(str)
	padCount := (padLength + len(padStr) - 1) / len(padStr)
	padding := strings.Repeat(padStr, padCount)[:padLength]

	return str + padding
}

// PadCenter 居中填充字符串
func (s *StringUtils) PadCenter(str string, length int, padStr string) string {
	if len(str) >= length {
		return str
	}

	if padStr == "" {
		padStr = " "
	}

	padLength := length - len(str)
	leftPad := padLength / 2
	rightPad := padLength - leftPad

	leftPadCount := (leftPad + len(padStr) - 1) / len(padStr)
	rightPadCount := (rightPad + len(padStr) - 1) / len(padStr)

	leftPadding := strings.Repeat(padStr, leftPadCount)[:leftPad]
	rightPadding := strings.Repeat(padStr, rightPadCount)[:rightPad]

	return leftPadding + str + rightPadding
}

// RemoveSpaces 移除所有空白字符
func (s *StringUtils) RemoveSpaces(str string) string {
	return regexp.MustCompile(`\s+`).ReplaceAllString(str, "")
}

// NormalizeSpaces 标准化空白字符（多个空白字符合并为一个空格）
func (s *StringUtils) NormalizeSpaces(str string) string {
	return strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(str, " "))
}

// SplitAndTrim 分割字符串并去除每个部分的空白字符
func (s *StringUtils) SplitAndTrim(str, sep string) []string {
	parts := strings.Split(str, sep)
	var result []string

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}

// Join 连接字符串数组
func (s *StringUtils) Join(strs []string, sep string) string {
	return strings.Join(strs, sep)
}

// JoinNonEmpty 连接非空字符串
func (s *StringUtils) JoinNonEmpty(strs []string, sep string) string {
	var nonEmpty []string
	for _, str := range strs {
		if s.IsNotEmpty(str) {
			nonEmpty = append(nonEmpty, str)
		}
	}
	return strings.Join(nonEmpty, sep)
}

// MD5 计算字符串的MD5哈希值
func (s *StringUtils) MD5(str string) string {
	hash := md5.Sum([]byte(str))
	return fmt.Sprintf("%x", hash)
}

// Mask 掩码字符串（用于敏感信息）
func (s *StringUtils) Mask(str string, start, end int, maskChar string) string {
	if str == "" || start < 0 || end < 0 || start >= len(str) {
		return str
	}

	if maskChar == "" {
		maskChar = "*"
	}

	if end > len(str) {
		end = len(str)
	}

	if start >= end {
		return str
	}

	masked := str[:start] + strings.Repeat(maskChar, end-start) + str[end:]
	return masked
}

// MaskEmail 掩码邮箱地址
func (s *StringUtils) MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}

	username := parts[0]
	domain := parts[1]

	if len(username) <= 2 {
		return email
	}

	maskedUsername := username[:1] + strings.Repeat("*", len(username)-2) + username[len(username)-1:]
	return maskedUsername + "@" + domain
}

// MaskPhone 掩码手机号码
func (s *StringUtils) MaskPhone(phone string) string {
	// 移除非数字字符
	digits := regexp.MustCompile(`\D`).ReplaceAllString(phone, "")

	if len(digits) < 7 {
		return phone
	}

	if len(digits) == 11 { // 中国手机号码
		return digits[:3] + "****" + digits[7:]
	}

	if len(digits) == 10 { // 美国手机号码
		return digits[:3] + "***" + digits[6:]
	}

	// 通用掩码：保留前3位和后3位
	if len(digits) > 6 {
		middle := strings.Repeat("*", len(digits)-6)
		return digits[:3] + middle + digits[len(digits)-3:]
	}

	return phone
}

// IsNumeric 检查字符串是否只包含数字
func (s *StringUtils) IsNumeric(str string) bool {
	if str == "" {
		return false
	}

	for _, char := range str {
		if !unicode.IsDigit(char) {
			return false
		}
	}
	return true
}

// IsAlpha 检查字符串是否只包含字母
func (s *StringUtils) IsAlpha(str string) bool {
	if str == "" {
		return false
	}

	for _, char := range str {
		if !unicode.IsLetter(char) {
			return false
		}
	}
	return true
}

// IsAlphaNumeric 检查字符串是否只包含字母和数字
func (s *StringUtils) IsAlphaNumeric(str string) bool {
	if str == "" {
		return false
	}

	for _, char := range str {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			return false
		}
	}
	return true
}

// Random 生成指定长度的随机字符串
func (s *StringUtils) Random(length int, charset string) string {
	if length <= 0 {
		return ""
	}

	if charset == "" {
		charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}

	// 使用当前时间作为简单的随机种子
	seed := s.MD5(fmt.Sprintf("%d", s.getCurrentNano()))

	result := make([]byte, length)
	for i := 0; i < length; i++ {
		// 简单的伪随机选择
		index := int(seed[i%len(seed)]) % len(charset)
		result[i] = charset[index]
	}

	return string(result)
}

// getCurrentNano 获取当前纳秒时间戳（用于随机数生成）
func (s *StringUtils) getCurrentNano() int64 {
	return time.Now().UnixNano()
}
