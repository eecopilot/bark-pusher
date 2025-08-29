package monitor

import (
	"bark-pusher/api"
	"bark-pusher/db"
	"bark-pusher/logger"
	"bark-pusher/scheduler"
	"bark-pusher/utils"
	"fmt"
	"sync"
	"time"
)

// SystemMetrics 系统指标
// SystemMetrics 系统指标（用于JSON传输，不包含锁）
type SystemMetrics struct {
	// 系统资源
	CPUUsage       float64       `json:"cpu_usage"`
	MemoryUsage    float64       `json:"memory_usage"`
	GoroutineCount int           `json:"goroutine_count"`
	Uptime         time.Duration `json:"uptime"`

	// 应用指标
	Scheduler scheduler.SchedulerMetrics `json:"scheduler"`
	Database  db.DatabaseMetrics         `json:"database"`
	API       api.APIMetrics             `json:"api"`

	// 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// systemMetricsInternal 内部使用的系统指标（包含锁）
type systemMetricsInternal struct {
	// 系统资源
	CPUUsage       float64
	MemoryUsage    float64
	GoroutineCount int
	Uptime         time.Duration

	// 应用指标
	Scheduler scheduler.SchedulerMetrics
	Database  db.DatabaseMetrics
	API       api.APIMetrics

	// 时间戳
	Timestamp time.Time

	mutex sync.RWMutex
}

var (
	globalMetrics *systemMetricsInternal
	startTime     time.Time
	once          sync.Once
)

// Init 初始化监控系统
func Init() {
	once.Do(func() {
		startTime = time.Now()
		globalMetrics = &systemMetricsInternal{
			Timestamp: time.Now(),
		}

		// 启动定期收集指标的goroutine
		go collectMetricsPeriodically()

		logger.Info("Monitoring system initialized")
	})
}

// collectMetricsPeriodically 定期收集指标
func collectMetricsPeriodically() {
	ticker := time.NewTicker(30 * time.Second) // 每30秒收集一次
	defer ticker.Stop()

	for range ticker.C {
		updateMetrics()
	}
}

// updateMetrics 更新指标
func updateMetrics() {
	if globalMetrics == nil {
		return
	}

	globalMetrics.mutex.Lock()
	defer globalMetrics.mutex.Unlock()

	// 使用utils包的系统工具获取指标
	globalMetrics.MemoryUsage = utils.Sys.GetMemoryUsageMB()
	globalMetrics.GoroutineCount = utils.Sys.GetGoroutineCount()
	globalMetrics.Uptime = utils.Sys.GetUptime()

	// 获取应用指标
	globalMetrics.Scheduler = scheduler.GetMetrics()
	globalMetrics.Database = db.GetDatabaseMetrics()
	globalMetrics.API = api.GetAPIMetrics()

	globalMetrics.Timestamp = time.Now()

	// 记录关键指标到日志
	if globalMetrics.GoroutineCount > 100 {
		logger.Warn("High goroutine count detected: %d", globalMetrics.GoroutineCount)
	}

	if globalMetrics.MemoryUsage > 100 { // 100MB
		logger.Warn("High memory usage detected: %.2f MB", globalMetrics.MemoryUsage)
	}

	// 检查错误率
	if globalMetrics.API.TotalRequests > 0 {
		errorRate := float64(globalMetrics.API.FailedReqs) / float64(globalMetrics.API.TotalRequests)
		if errorRate > 0.1 { // 10% 错误率
			logger.WithFields(map[string]interface{}{
				"error_rate":      errorRate,
				"total_requests":  globalMetrics.API.TotalRequests,
				"failed_requests": globalMetrics.API.FailedReqs,
			}).Warn("High API error rate detected")
		}
	}

	// 检查调度器健康状态
	if time.Since(globalMetrics.Scheduler.LastCheckTime) > 10*time.Minute {
		logger.Warn("Scheduler hasn't checked for tasks in %v", time.Since(globalMetrics.Scheduler.LastCheckTime))
	}
}

// GetMetrics 获取当前指标快照
func GetMetrics() SystemMetrics {
	if globalMetrics == nil {
		Init()
	}

	// 实时更新一次
	updateMetrics()

	globalMetrics.mutex.RLock()
	defer globalMetrics.mutex.RUnlock()

	// 获取调度器指标数据，避免拷贝锁
	return SystemMetrics{
		CPUUsage:       globalMetrics.CPUUsage,
		MemoryUsage:    globalMetrics.MemoryUsage,
		GoroutineCount: globalMetrics.GoroutineCount,
		Uptime:         globalMetrics.Uptime,
		Scheduler:      scheduler.GetMetrics(),
		Database:       globalMetrics.Database,
		API:            globalMetrics.API,
		Timestamp:      globalMetrics.Timestamp,
	}
}

// HealthCheck 健康检查
func HealthCheck() map[string]interface{} {
	metrics := GetMetrics()

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks":    map[string]string{},
		"metrics":   GetMetricsForJSON(),
	}

	checks := health["checks"].(map[string]string)

	// 检查数据库
	if err := db.HealthCheck(); err != nil {
		checks["database"] = "unhealthy: " + err.Error()
		health["status"] = "unhealthy"
	} else {
		checks["database"] = "healthy"
	}

	// 检查调度器
	if time.Since(metrics.Scheduler.LastCheckTime) > 5*time.Minute {
		checks["scheduler"] = "warning: no recent activity"
		if health["status"] == "healthy" {
			health["status"] = "degraded"
		}
	} else {
		checks["scheduler"] = "healthy"
	}

	// 检查内存使用
	if metrics.MemoryUsage > 500 { // 500MB
		checks["memory"] = "warning: high memory usage"
		if health["status"] == "healthy" {
			health["status"] = "degraded"
		}
	} else {
		checks["memory"] = "healthy"
	}

	// 检查goroutine数量
	if metrics.GoroutineCount > 200 {
		checks["goroutines"] = "warning: high goroutine count"
		if health["status"] == "healthy" {
			health["status"] = "degraded"
		}
	} else {
		checks["goroutines"] = "healthy"
	}

	// 检查API错误率
	if metrics.API.TotalRequests > 10 {
		errorRate := float64(metrics.API.FailedReqs) / float64(metrics.API.TotalRequests)
		if errorRate > 0.2 { // 20%
			checks["api"] = "unhealthy: high error rate"
			health["status"] = "unhealthy"
		} else if errorRate > 0.1 { // 10%
			checks["api"] = "warning: elevated error rate"
			if health["status"] == "healthy" {
				health["status"] = "degraded"
			}
		} else {
			checks["api"] = "healthy"
		}
	} else {
		checks["api"] = "healthy"
	}

	return health
}

// GetMetricsForJSON 获取用于JSON序列化的指标（避免拷贝锁）
func GetMetricsForJSON() map[string]interface{} {
	metrics := GetMetrics()
	schedulerData := scheduler.GetMetricsData()

	return map[string]interface{}{
		"cpu_usage":       metrics.CPUUsage,
		"memory_usage":    metrics.MemoryUsage,
		"goroutine_count": metrics.GoroutineCount,
		"uptime":          metrics.Uptime,
		"scheduler":       schedulerData,
		"database":        metrics.Database,
		"api":             metrics.API,
		"timestamp":       metrics.Timestamp,
	}
}

// LogSystemInfo 记录系统信息（使用utils包的系统工具）
func LogSystemInfo() {
	sysInfo := utils.Sys.GetSystemInfo()
	logger.WithFields(map[string]interface{}{
		"go_version": sysInfo.GoVersion,
		"os":         sysInfo.OS,
		"arch":       sysInfo.Arch,
		"num_cpu":    sysInfo.NumCPU,
		"start_time": sysInfo.StartTime.Format(time.RFC3339),
	}).Info("System information")
}

// AlertManager 告警管理器
type AlertManager struct {
	alerts map[string]time.Time
	mutex  sync.RWMutex
}

var alertManager = &AlertManager{
	alerts: make(map[string]time.Time),
}

// SendAlert 发送告警（防止重复发送）
func SendAlert(alertKey, message string, cooldown time.Duration) {
	alertManager.mutex.Lock()
	defer alertManager.mutex.Unlock()

	lastSent, exists := alertManager.alerts[alertKey]
	if exists && time.Since(lastSent) < cooldown {
		return // 在冷却期内，不发送重复告警
	}

	logger.WithField("alert_key", alertKey).Error("ALERT: %s", message)
	alertManager.alerts[alertKey] = time.Now()
}

// StartPerformanceMonitor 启动性能监控
func StartPerformanceMonitor() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute) // 每5分钟检查一次
		defer ticker.Stop()

		for range ticker.C {
			checkPerformanceAlerts()
		}
	}()

	logger.Info("Performance monitor started")
}

// checkPerformanceAlerts 检查性能告警
func checkPerformanceAlerts() {
	metrics := GetMetrics()

	// 内存告警
	if metrics.MemoryUsage > 1000 { // 1GB
		SendAlert("high_memory",
			fmt.Sprintf("High memory usage: %.2f MB", metrics.MemoryUsage),
			10*time.Minute)
	}

	// Goroutine告警
	if metrics.GoroutineCount > 500 {
		SendAlert("high_goroutines",
			fmt.Sprintf("High goroutine count: %d", metrics.GoroutineCount),
			10*time.Minute)
	}

	// 调度器告警
	if time.Since(metrics.Scheduler.LastCheckTime) > 15*time.Minute {
		SendAlert("scheduler_inactive",
			"Scheduler has been inactive for more than 15 minutes",
			30*time.Minute)
	}

	// 推送失败率告警
	if metrics.Scheduler.TotalTasksProcessed > 0 {
		failureRate := float64(metrics.Scheduler.FailedPushes) / float64(metrics.Scheduler.TotalTasksProcessed)
		if failureRate > 0.5 { // 50% 失败率
			SendAlert("high_push_failure_rate",
				fmt.Sprintf("High push failure rate: %.2f%%", failureRate*100),
				15*time.Minute)
		}
	}
}

// GetUptime 获取运行时间
func GetUptime() time.Duration {
	return time.Since(startTime)
}
