package db

import (
	"bark-pusher/config"
	"bark-pusher/models"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	// "gorm.io/driver/sqlite"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 是全局的数据库连接实例
var DB *gorm.DB

// DatabaseMetrics 数据库指标
type DatabaseMetrics struct {
	ConnectionAttempts int64
	QueryErrors       int64
	LastError         error
	LastErrorTime     time.Time
}

var dbMetrics = &DatabaseMetrics{}

// GetDatabaseMetrics 获取数据库指标
func GetDatabaseMetrics() DatabaseMetrics {
	return *dbMetrics
}

// InitDB 初始化数据库连接
func InitDB() error {
	log.Println("Initializing database connection with enhanced error handling...")
	
	// 验证配置
	if config.Cfg.DatabasePath == "" {
		return errors.New("database path is not configured")
	}
	
	// 配置GORM日志级别
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}
	
	// 尝试连接数据库，带重试机制
	var err error
	maxRetries := 3
	for attempt := 1; attempt <= maxRetries; attempt++ {
		dbMetrics.ConnectionAttempts++
		
		DB, err = gorm.Open(sqlite.Open(config.Cfg.DatabasePath), gormConfig)
		if err == nil {
			// 测试连接
			if err = testDatabaseConnection(); err == nil {
				break
			}
		}
		
		dbMetrics.QueryErrors++
		dbMetrics.LastError = err
		dbMetrics.LastErrorTime = time.Now()
		
		if attempt < maxRetries {
			waitTime := time.Duration(attempt) * time.Second
			log.Printf("Database connection failed (attempt %d/%d), retrying in %v: %v", attempt, maxRetries, waitTime, err)
			time.Sleep(waitTime)
			continue
		}
		
		return fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
	}
	
	// 配置连接池
	if err = configureDatabasePool(); err != nil {
		return fmt.Errorf("failed to configure database pool: %w", err)
	}
	
	// 自动迁移模式，会根据 models.Task 结构体自动创建或更新表结构
	if err = performMigration(); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	
	log.Println("Database initialized successfully")
	return nil
}

// testDatabaseConnection 测试数据库连接
func testDatabaseConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB instance: %w", err)
	}
	
	return sqlDB.PingContext(ctx)
}

// configureDatabasePool 配置数据库连接池
func configureDatabasePool() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB instance: %w", err)
	}
	
	// 设置连接池参数
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)
	
	return nil
}

// performMigration 执行数据库迁移
func performMigration() error {
	log.Println("Performing database migration...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	// 使用带上下文的迁移
	return DB.WithContext(ctx).AutoMigrate(&models.Task{})
}

// HealthCheck 数据库健康检查
func HealthCheck() error {
	if DB == nil {
		return errors.New("database connection is nil")
	}
	
	return testDatabaseConnection()
}

// CloseDB 优雅关闭数据库连接
func CloseDB() error {
	if DB == nil {
		return nil
	}
	
	log.Println("Closing database connection...")
	
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB instance: %w", err)
	}
	
	return sqlDB.Close()
}

// ExecuteWithRetry 执行数据库操作，带重试机制
func ExecuteWithRetry(operation func() error, maxRetries int) error {
	var err error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		err = operation()
		if err == nil {
			return nil
		}
		
		dbMetrics.QueryErrors++
		dbMetrics.LastError = err
		dbMetrics.LastErrorTime = time.Now()
		
		// 检查是否是可重试的错误
		if !isRetryableError(err) {
			return err
		}
		
		if attempt < maxRetries {
			waitTime := time.Duration(attempt) * 100 * time.Millisecond
			log.Printf("Database operation failed (attempt %d/%d), retrying in %v: %v", attempt, maxRetries, waitTime, err)
			time.Sleep(waitTime)
		}
	}
	
	return fmt.Errorf("database operation failed after %d attempts: %w", maxRetries, err)
}

// isRetryableError 判断错误是否可重试
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	
	// SQLite特定的可重试错误
	errStr := err.Error()
	retryableErrors := []string{
		"database is locked",
		"database is busy",
		"disk I/O error",
		"connection reset",
		"timeout",
	}
	
	for _, retryableErr := range retryableErrors {
		if strings.Contains(strings.ToLower(errStr), strings.ToLower(retryableErr)) {
			return true
		}
	}
	
	// GORM特定错误
	if errors.Is(err, gorm.ErrInvalidTransaction) {
		return true
	}
	
	return false
}


