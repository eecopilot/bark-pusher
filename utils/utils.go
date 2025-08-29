// Package utils 提供通用的工具函数集合
//
// 这个包包含了项目中常用的工具函数，分为以下几个模块：
//   - http: HTTP响应相关的工具函数
//   - retry: 重试机制相关的工具函数
//   - validator: 数据验证相关的工具函数
//   - time: 时间处理相关的工具函数
//   - string: 字符串处理相关的工具函数
//   - system: 系统信息相关的工具函数
//
// 使用示例：
//
//	import "bark-pusher/utils"
//
//	// HTTP响应
//	utils.RespondWithSuccess(c, 200, "操作成功", data)
//	utils.RespondWithError(c, 400, "BAD_REQUEST", "参数错误", "")
//
//	// 重试机制
//	err := utils.RetryWithBackoff(func() error {
//		return someOperation()
//	}, 3)
//
//	// 数据验证
//	validator := utils.NewValidator()
//	id, _ := validator.ID("123", "task_id")
//	validator.Required("test", "name")
//	if validator.HasErrors() {
//		return validator.GetError()
//	}
//
//	// 时间处理
//	formatted := utils.Time.FormatDuration(time.Hour * 2) // "2h"
//	relative := utils.Time.FormatRelativeTime(pastTime)   // "2 hours ago"
//
//	// 字符串处理
//	camelCase := utils.Str.CamelCase("hello_world")       // "helloWorld"
//	masked := utils.Str.MaskEmail("test@example.com")     // "t***@example.com"
//
//	// 系统信息
//	sysInfo := utils.Sys.GetSystemInfo()
//	memUsage := utils.Sys.GetMemoryUsageMB()
package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// 常用的重试配置
var (
	// DefaultRetry 默认重试配置
	DefaultRetry = DefaultRetryConfig()

	// DatabaseRetry 数据库操作重试配置
	DatabaseRetry = RetryConfig{
		MaxRetries:    3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      2 * time.Second,
		Multiplier:    2.0,
		JitterEnabled: true,
	}

	// NetworkRetry 网络操作重试配置
	NetworkRetry = RetryConfig{
		MaxRetries:    5,
		InitialDelay:  200 * time.Millisecond,
		MaxDelay:      10 * time.Second,
		Multiplier:    2.0,
		JitterEnabled: true,
	}
)

// 常用的验证时间配置
const (
	MaxPastDuration = 24 * time.Hour // 最大过去时间（24小时）
)

// QuickRetry 快速重试函数
func QuickRetry(operation func() error) error {
	return ExecuteWithRetry(operation, DefaultRetry)
}

// QuickRetryWithContext 带上下文的快速重试函数
func QuickRetryWithContext(ctx context.Context, operation func() error) error {
	return ExecuteWithRetryContext(ctx, operation, DefaultRetry)
}

// ValidateAndRespond 验证数据并根据结果响应
func ValidateAndRespond(c *gin.Context, validator *Validator) bool {
	if validator.HasErrors() {
		errors := validator.GetErrors()
		RespondWithValidationError(c, "Validation failed", errors.Error())
		return false
	}
	return true
}

// SafeExecute 安全执行函数，捕获panic
func SafeExecute(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = NewNonRetryableError(fmt.Errorf("panic: %v", r))
			}
		}
	}()

	return fn()
}

// SafeExecuteWithTimeout 带超时的安全执行
func SafeExecuteWithTimeout(fn func() error, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				if e, ok := r.(error); ok {
					done <- e
				} else {
					done <- fmt.Errorf("panic: %v", r)
				}
			}
		}()

		done <- fn()
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BatchProcess 批量处理函数
func BatchProcess[T any](items []T, batchSize int, processor func([]T) error) error {
	if len(items) == 0 {
		return nil
	}

	for i := 0; i < len(items); i += batchSize {
		end := i + batchSize
		if end > len(items) {
			end = len(items)
		}

		batch := items[i:end]
		if err := processor(batch); err != nil {
			return fmt.Errorf("batch processing failed at index %d: %w", i, err)
		}
	}

	return nil
}

// Conditional 条件执行函数
func Conditional(condition bool, trueFunc, falseFunc func()) {
	if condition {
		if trueFunc != nil {
			trueFunc()
		}
	} else {
		if falseFunc != nil {
			falseFunc()
		}
	}
}

// ConditionalReturn 条件返回函数
func ConditionalReturn[T any](condition bool, trueValue, falseValue T) T {
	if condition {
		return trueValue
	}
	return falseValue
}

// Must 断言函数，如果有错误则panic
func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// Ptr 返回值的指针
func Ptr[T any](value T) *T {
	return &value
}

// Deref 解引用指针，如果为nil则返回零值
func Deref[T any](ptr *T) T {
	if ptr == nil {
		var zero T
		return zero
	}
	return *ptr
}

// Ternary 三元操作符
func Ternary[T any](condition bool, trueValue, falseValue T) T {
	if condition {
		return trueValue
	}
	return falseValue
}

// Contains 检查切片是否包含元素
func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// Map 映射函数
func Map[T, R any](slice []T, mapper func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = mapper(v)
	}
	return result
}

// Filter 过滤函数
func Filter[T any](slice []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce 归约函数
func Reduce[T, R any](slice []T, initialValue R, reducer func(R, T) R) R {
	result := initialValue
	for _, v := range slice {
		result = reducer(result, v)
	}
	return result
}

// Unique 去重函数
func Unique[T comparable](slice []T) []T {
	keys := make(map[T]bool)
	var result []T

	for _, v := range slice {
		if !keys[v] {
			keys[v] = true
			result = append(result, v)
		}
	}

	return result
}

// MaxInt 获取整数最大值
func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// MinInt 获取整数最小值
func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MaxInt64 获取int64最大值
func MaxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// MinInt64 获取int64最小值
func MinInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// Abs 绝对值（仅用于数值类型）
func Abs[T interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

// ClampInt 限制整数值在指定范围内
func ClampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// ClampInt64 限制int64值在指定范围内
func ClampInt64(value, min, max int64) int64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
