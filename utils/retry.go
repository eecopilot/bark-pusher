package utils

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// RetryConfig 重试配置
type RetryConfig struct {
	MaxRetries    int           // 最大重试次数
	InitialDelay  time.Duration // 初始延迟
	MaxDelay      time.Duration // 最大延迟
	Multiplier    float64       // 延迟倍数
	JitterEnabled bool          // 是否启用抖动
}

// DefaultRetryConfig 默认重试配置
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:    3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      5 * time.Second,
		Multiplier:    2.0,
		JitterEnabled: true,
	}
}

// RetryableError 可重试错误接口
type RetryableError interface {
	error
	IsRetryable() bool
}

// retryableError 实现RetryableError接口
type retryableError struct {
	err       error
	retryable bool
}

func (e *retryableError) Error() string {
	return e.err.Error()
}

func (e *retryableError) IsRetryable() bool {
	return e.retryable
}

// NewRetryableError 创建可重试错误
func NewRetryableError(err error) RetryableError {
	return &retryableError{err: err, retryable: true}
}

// NewNonRetryableError 创建不可重试错误
func NewNonRetryableError(err error) RetryableError {
	return &retryableError{err: err, retryable: false}
}

// ExecuteWithRetry 执行操作，带重试机制
func ExecuteWithRetry(operation func() error, config RetryConfig) error {
	return ExecuteWithRetryContext(context.Background(), operation, config)
}

// ExecuteWithRetryContext 带上下文的重试执行
func ExecuteWithRetryContext(ctx context.Context, operation func() error, config RetryConfig) error {
	var lastErr error

	for attempt := 1; attempt <= config.MaxRetries+1; attempt++ {
		// 检查上下文是否已取消
		if ctx.Err() != nil {
			return ctx.Err()
		}

		lastErr = operation()
		if lastErr == nil {
			return nil
		}

		// 检查是否可重试
		if !isRetryableError(lastErr) {
			return lastErr
		}

		// 最后一次尝试，不再重试
		if attempt > config.MaxRetries {
			break
		}

		// 计算延迟时间
		delay := calculateDelay(attempt-1, config)

		// 等待重试
		select {
		case <-time.After(delay):
			continue
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", config.MaxRetries+1, lastErr)
}

// calculateDelay 计算延迟时间
func calculateDelay(attempt int, config RetryConfig) time.Duration {
	delay := time.Duration(float64(config.InitialDelay) * pow(config.Multiplier, float64(attempt)))

	if delay > config.MaxDelay {
		delay = config.MaxDelay
	}

	// 添加抖动
	if config.JitterEnabled {
		jitter := time.Duration(float64(delay) * 0.1) // 10% 抖动
		delay += time.Duration(float64(jitter) * (2*randFloat() - 1))
	}

	if delay < 0 {
		delay = config.InitialDelay
	}

	return delay
}

// pow 简单的幂运算
func pow(base float64, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}

// randFloat 生成0-1之间的随机数（简化版）
func randFloat() float64 {
	// 使用当前时间纳秒作为简单的伪随机数
	ns := time.Now().UnixNano()
	return float64(ns%1000) / 1000.0
}

// isRetryableError 判断错误是否可重试
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否实现了RetryableError接口
	if retryable, ok := err.(RetryableError); ok {
		return retryable.IsRetryable()
	}

	// 检查常见的可重试错误
	errStr := strings.ToLower(err.Error())

	// 网络错误
	networkErrors := []string{
		"connection refused",
		"connection reset",
		"connection timeout",
		"timeout",
		"temporary failure",
		"network is unreachable",
		"no route to host",
		"context deadline exceeded",
	}

	for _, netErr := range networkErrors {
		if strings.Contains(errStr, netErr) {
			return true
		}
	}

	// 数据库错误
	databaseErrors := []string{
		"database is locked",
		"database is busy",
		"disk i/o error",
		"connection lost",
		"deadlock",
	}

	for _, dbErr := range databaseErrors {
		if strings.Contains(errStr, dbErr) {
			return true
		}
	}

	// GORM特定错误
	if errors.Is(err, gorm.ErrInvalidTransaction) {
		return true
	}

	// HTTP状态码相关的可重试错误
	httpRetryableErrors := []string{
		"500 internal server error",
		"502 bad gateway",
		"503 service unavailable",
		"504 gateway timeout",
		"429 too many requests",
	}

	for _, httpErr := range httpRetryableErrors {
		if strings.Contains(errStr, httpErr) {
			return true
		}
	}

	return false
}

// RetryWithBackoff 使用指数退避的简化重试函数
func RetryWithBackoff(operation func() error, maxRetries int) error {
	config := RetryConfig{
		MaxRetries:    maxRetries,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      5 * time.Second,
		Multiplier:    2.0,
		JitterEnabled: true,
	}
	return ExecuteWithRetry(operation, config)
}

// RetryDatabaseOperation 数据库操作重试
func RetryDatabaseOperation(operation func() error) error {
	return RetryWithBackoff(operation, 3)
}

// RetryNetworkOperation 网络操作重试
func RetryNetworkOperation(operation func() error) error {
	config := RetryConfig{
		MaxRetries:    5,
		InitialDelay:  200 * time.Millisecond,
		MaxDelay:      10 * time.Second,
		Multiplier:    2.0,
		JitterEnabled: true,
	}
	return ExecuteWithRetry(operation, config)
}
