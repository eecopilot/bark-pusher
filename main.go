package main

import (
	"bark-pusher/api"
	"bark-pusher/config"
	"bark-pusher/db"
	"bark-pusher/logger"
	"bark-pusher/monitor"
	"bark-pusher/scheduler"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化日志系统
	logger.SetLevelByString("INFO")
	logger.SetPrefix("[BARK-PUSHER] ")

	logger.Info("Starting Bark Pusher with enhanced error handling and stability...")

	// 加载配置
	config.LoadConfig()

	// 根据配置设置日志级别
	logger.SetLevelByString(config.Cfg.LogLevel)

	logger.WithFields(map[string]interface{}{
		"server_port": config.Cfg.ServerPort,
		"bark_url":    config.Cfg.BarkBaseURL,
		"db_path":     config.Cfg.DatabasePath,
		"log_level":   config.Cfg.LogLevel,
	}).Info("Configuration loaded")

	// 初始化监控系统
	monitor.Init()
	monitor.LogSystemInfo()
	monitor.StartPerformanceMonitor()

	// 初始化数据库
	if err := db.InitDB(); err != nil {
		logger.Fatal("Failed to initialize database: %v", err)
	}

	// 启动后台任务调度器
	if err := scheduler.Start(); err != nil {
		logger.Fatal("Failed to start scheduler: %v", err)
	}

	// 创建 Gin 引擎
	if config.Cfg.LogLevel != "DEBUG" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// 添加恢复中间件
	r.Use(gin.Recovery())

	// 添加请求日志中间件
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))

	// 加载HTML模板
	if err := loadTemplates(r); err != nil {
		logger.Warn("Failed to load templates: %v", err)
	}

	// 设置健康检查端点
	r.GET("/health", func(c *gin.Context) {
		healthStatus := monitor.HealthCheck()
		if healthStatus["status"] == "healthy" {
			c.JSON(http.StatusOK, healthStatus)
		} else {
			c.JSON(http.StatusServiceUnavailable, healthStatus)
		}
	})

	// 设置指标端点
	r.GET("/metrics", func(c *gin.Context) {
		metrics := monitor.GetMetricsForJSON()
		c.JSON(http.StatusOK, metrics)
	})

	// 设置一个路由来提供Web页面
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// 注册API路由
	apiRoutes := r.Group("/api")
	{
		apiRoutes.GET("/tasks", api.GetTasks)
		apiRoutes.POST("/tasks", api.CreateTask)
		apiRoutes.PUT("/tasks/:id", api.UpdateTask)
		apiRoutes.DELETE("/tasks/:id", api.DeleteTask)
	}

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:         ":" + config.Cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 在单独的goroutine中启动服务器
	go func() {
		logger.Info("Server starting on port %s", config.Cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	logger.Info("Received shutdown signal, shutting down server...")

	// 创建一个30秒的超时上下文用于关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭调度器
	logger.Info("Shutting down scheduler...")
	if err := scheduler.Shutdown(ctx); err != nil {
		logger.Error("Scheduler forced to shutdown: %v", err)
	} else {
		logger.Info("Scheduler shutdown successfully")
	}

	// 关闭HTTP服务器
	logger.Info("Shutting down HTTP server...")
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown: %v", err)
	} else {
		logger.Info("HTTP server shutdown successfully")
	}

	// 关闭数据库连接
	logger.Info("Closing database connection...")
	if err := db.CloseDB(); err != nil {
		logger.Error("Error closing database: %v", err)
	} else {
		logger.Info("Database connection closed successfully")
	}

	uptime := monitor.GetUptime()
	logger.WithField("uptime", uptime.String()).Info("Server exited gracefully")
}

// loadTemplates 安全地加载模板
func loadTemplates(r *gin.Engine) error {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("Panic while loading templates: %v", r)
		}
	}()

	r.LoadHTMLGlob("templates/*")
	return nil
}
