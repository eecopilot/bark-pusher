package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   string `json:"value,omitempty"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", e.Field, e.Message)
}

// ValidationErrors 多个验证错误
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return "validation failed"
	}

	var messages []string
	for _, err := range e {
		messages = append(messages, err.Error())
	}
	return strings.Join(messages, "; ")
}

func (e ValidationErrors) HasErrors() bool {
	return len(e) > 0
}

func (e *ValidationErrors) Add(field, message string, value ...string) {
	val := ""
	if len(value) > 0 {
		val = value[0]
	}
	*e = append(*e, ValidationError{
		Field:   field,
		Message: message,
		Value:   val,
	})
}

// ValidateRequired 验证必填字段
func ValidateRequired(value string, fieldName string) error {
	if strings.TrimSpace(value) == "" {
		return ValidationError{
			Field:   fieldName,
			Message: "is required",
			Value:   value,
		}
	}
	return nil
}

// ValidateID 验证ID格式
func ValidateID(idStr string, fieldName string) (uint, error) {
	if idStr == "" {
		return 0, ValidationError{
			Field:   fieldName,
			Message: "is required",
		}
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, ValidationError{
			Field:   fieldName,
			Message: "must be a valid positive integer",
			Value:   idStr,
		}
	}

	if id == 0 {
		return 0, ValidationError{
			Field:   fieldName,
			Message: "must be greater than 0",
			Value:   idStr,
		}
	}

	return uint(id), nil
}

// ValidateEmail 验证邮箱格式
func ValidateEmail(email string, fieldName string) error {
	if email == "" {
		return nil // 空值由RequiredIf等其他验证器处理
	}

	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, err := regexp.MatchString(pattern, email)
	if err != nil {
		return ValidationError{
			Field:   fieldName,
			Message: "validation failed",
			Value:   email,
		}
	}

	if !matched {
		return ValidationError{
			Field:   fieldName,
			Message: "must be a valid email address",
			Value:   email,
		}
	}

	return nil
}

// ValidateLength 验证字符串长度
func ValidateLength(value string, fieldName string, min, max int) error {
	length := len(strings.TrimSpace(value))

	if min > 0 && length < min {
		return ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at least %d characters long", min),
			Value:   value,
		}
	}

	if max > 0 && length > max {
		return ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at most %d characters long", max),
			Value:   value,
		}
	}

	return nil
}

// ValidateRange 验证数值范围
func ValidateRange(value int64, fieldName string, min, max int64) error {
	if value < min {
		return ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at least %d", min),
			Value:   fmt.Sprintf("%d", value),
		}
	}

	if value > max {
		return ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at most %d", max),
			Value:   fmt.Sprintf("%d", value),
		}
	}

	return nil
}

// ValidateTime 验证时间格式
func ValidateTime(timeStr string, fieldName string) (time.Time, error) {
	if timeStr == "" {
		return time.Time{}, ValidationError{
			Field:   fieldName,
			Message: "is required",
		}
	}

	// 尝试多种时间格式
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, ValidationError{
		Field:   fieldName,
		Message: "must be a valid time format (RFC3339 recommended)",
		Value:   timeStr,
	}
}

// ValidateFutureTime 验证时间不能太久远
func ValidateFutureTime(t time.Time, fieldName string, maxPastDuration time.Duration) error {
	if t.IsZero() {
		return ValidationError{
			Field:   fieldName,
			Message: "is required",
		}
	}

	if t.Before(time.Now().Add(-maxPastDuration)) {
		return ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("cannot be more than %v in the past", maxPastDuration),
			Value:   t.Format(time.RFC3339),
		}
	}

	return nil
}

// ValidatePattern 验证正则表达式模式
func ValidatePattern(value string, fieldName string, pattern string, message string) error {
	if value == "" {
		return nil // 空值由其他验证器处理
	}

	matched, err := regexp.MatchString(pattern, value)
	if err != nil {
		return ValidationError{
			Field:   fieldName,
			Message: "validation pattern error",
			Value:   value,
		}
	}

	if !matched {
		if message == "" {
			message = "format is invalid"
		}
		return ValidationError{
			Field:   fieldName,
			Message: message,
			Value:   value,
		}
	}

	return nil
}

// ValidateOneOf 验证值是否在允许的列表中
func ValidateOneOf(value string, fieldName string, allowedValues []string) error {
	if value == "" {
		return nil // 空值由其他验证器处理
	}

	for _, allowed := range allowedValues {
		if value == allowed {
			return nil
		}
	}

	return ValidationError{
		Field:   fieldName,
		Message: fmt.Sprintf("must be one of: %s", strings.Join(allowedValues, ", ")),
		Value:   value,
	}
}

// ValidateURL 验证URL格式
func ValidateURL(urlStr string, fieldName string) error {
	if urlStr == "" {
		return nil // 空值由其他验证器处理
	}

	// 简单的URL验证
	pattern := `^https?://[^\s/$.?#].[^\s]*$`
	matched, err := regexp.MatchString(pattern, urlStr)
	if err != nil {
		return ValidationError{
			Field:   fieldName,
			Message: "URL validation failed",
			Value:   urlStr,
		}
	}

	if !matched {
		return ValidationError{
			Field:   fieldName,
			Message: "must be a valid URL",
			Value:   urlStr,
		}
	}

	return nil
}

// ValidateDeviceKeys 验证设备密钥格式
func ValidateDeviceKeys(deviceKeys string, fieldName string) error {
	if err := ValidateRequired(deviceKeys, fieldName); err != nil {
		return err
	}

	// 分割逗号分隔的密钥
	keys := strings.Split(deviceKeys, ",")
	var validKeys []string

	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}

		// 验证密钥格式（Bark密钥通常是字母数字组合）
		if err := ValidatePattern(key, fieldName, `^[a-zA-Z0-9]+$`, "device key must contain only letters and numbers"); err != nil {
			return err
		}

		// 验证密钥长度
		if err := ValidateLength(key, fieldName, 10, 50); err != nil {
			return err
		}

		validKeys = append(validKeys, key)
	}

	if len(validKeys) == 0 {
		return ValidationError{
			Field:   fieldName,
			Message: "must contain at least one valid device key",
			Value:   deviceKeys,
		}
	}

	return nil
}

// Validator 验证器结构体
type Validator struct {
	errors ValidationErrors
}

// NewValidator 创建新的验证器
func NewValidator() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// Required 添加必填验证
func (v *Validator) Required(value string, fieldName string) *Validator {
	if err := ValidateRequired(value, fieldName); err != nil {
		v.errors = append(v.errors, err.(ValidationError))
	}
	return v
}

// ID 添加ID验证
func (v *Validator) ID(idStr string, fieldName string) (uint, *Validator) {
	id, err := ValidateID(idStr, fieldName)
	if err != nil {
		v.errors = append(v.errors, err.(ValidationError))
		return 0, v
	}
	return id, v
}

// Email 添加邮箱验证
func (v *Validator) Email(email string, fieldName string) *Validator {
	if err := ValidateEmail(email, fieldName); err != nil {
		v.errors = append(v.errors, err.(ValidationError))
	}
	return v
}

// Length 添加长度验证
func (v *Validator) Length(value string, fieldName string, min, max int) *Validator {
	if err := ValidateLength(value, fieldName, min, max); err != nil {
		v.errors = append(v.errors, err.(ValidationError))
	}
	return v
}

// Time 添加时间验证
func (v *Validator) Time(timeStr string, fieldName string) (time.Time, *Validator) {
	t, err := ValidateTime(timeStr, fieldName)
	if err != nil {
		v.errors = append(v.errors, err.(ValidationError))
		return time.Time{}, v
	}
	return t, v
}

// DeviceKeys 添加设备密钥验证
func (v *Validator) DeviceKeys(deviceKeys string, fieldName string) *Validator {
	if err := ValidateDeviceKeys(deviceKeys, fieldName); err != nil {
		v.errors = append(v.errors, err.(ValidationError))
	}
	return v
}

// HasErrors 检查是否有验证错误
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// GetErrors 获取所有验证错误
func (v *Validator) GetErrors() ValidationErrors {
	return v.errors
}

// GetError 获取第一个验证错误
func (v *Validator) GetError() error {
	if len(v.errors) == 0 {
		return nil
	}
	return v.errors[0]
}

// GetAllErrors 获取所有错误作为单个错误
func (v *Validator) GetAllErrors() error {
	if len(v.errors) == 0 {
		return nil
	}
	return v.errors
}
