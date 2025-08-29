// scheduler/scheduler.go
package scheduler

import (
	"bark-pusher/config"
	"bark-pusher/db"
	"bark-pusher/models"
	"bytes" // 导入 bytes
	"context"
	"encoding/json" // 导入 json
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings" // 导入 strings
	"sync"
	"time"
)

// 全局变量用于优雅关闭
var (
	shutdownChan   = make(chan struct{})
	schedulerWG    sync.WaitGroup
	isShuttingDown bool
	shutdownMutex  sync.RWMutex
)

// SchedulerMetrics 调度器指标
type SchedulerMetrics struct {
	TotalTasksProcessed int64
	SuccessfulPushes    int64
	FailedPushes        int64
	RetryAttempts       int64
	LastCheckTime       time.Time
	mutex               sync.RWMutex
}

var metrics = &SchedulerMetrics{}

// GetMetrics 获取调度器指标
func GetMetrics() SchedulerMetrics {
	metrics.mutex.RLock()
	defer metrics.mutex.RUnlock()
	
	// 避免拷贝锁，只返回数据字段
	return SchedulerMetrics{
		TotalTasksProcessed: metrics.TotalTasksProcessed,
		SuccessfulPushes:   metrics.SuccessfulPushes,
		FailedPushes:       metrics.FailedPushes,
		RetryAttempts:      metrics.RetryAttempts,
		LastCheckTime:      metrics.LastCheckTime,
		// 不拷贝mutex
	}
}

// updateMetrics 更新指标
func (m *SchedulerMetrics) updateMetrics(processed, successful, failed, retries int64) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.TotalTasksProcessed += processed
	m.SuccessfulPushes += successful
	m.FailedPushes += failed
	m.RetryAttempts += retries
	m.LastCheckTime = time.Now()
}

// ... Start, runSchedulerLoop, checkForDueTasks 函数保持不变 ...
// (为了完整性，这里也贴出来，你直接全量替换即可)

// Start 启动一个与时钟分钟同步的调度器
func Start() error {
	shutdownMutex.Lock()
	defer shutdownMutex.Unlock()

	if isShuttingDown {
		return errors.New("scheduler is shutting down")
	}

	log.Println("Starting synchronized scheduler with enhanced error handling...")

	// 测试数据库连接
	if db.DB == nil {
		return errors.New("database connection is not initialized")
	}

	// 验证配置
	if config.Cfg.BarkBaseURL == "" {
		return errors.New("bark base URL is not configured")
	}

	schedulerWG.Add(1)
	go func() {
		defer schedulerWG.Done()
		runSchedulerLoop()
	}()

	log.Println("Scheduler started successfully")
	return nil
}

// Shutdown 优雅关闭调度器
func Shutdown(ctx context.Context) error {
	shutdownMutex.Lock()
	defer shutdownMutex.Unlock()

	if isShuttingDown {
		return nil
	}

	log.Println("Shutting down scheduler...")
	isShuttingDown = true
	close(shutdownChan)

	// 等待所有goroutine完成或超时
	done := make(chan struct{})
	go func() {
		schedulerWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Scheduler stopped gracefully")
		return nil
	case <-ctx.Done():
		log.Println("Scheduler shutdown timeout")
		return ctx.Err()
	}
}

// runSchedulerLoop 是调度器的核心循环
func runSchedulerLoop() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Scheduler panic recovered: %v", r)
			// 如果不是在关闭过程中，重启调度器
			shutdownMutex.RLock()
			shouldRestart := !isShuttingDown
			shutdownMutex.RUnlock()

			if shouldRestart {
				log.Println("Restarting scheduler after panic...")
				time.Sleep(5 * time.Second) // 等待5秒后重启
				schedulerWG.Add(1)
				go func() {
					defer schedulerWG.Done()
					runSchedulerLoop()
				}()
			}
		}
	}()

	log.Println("Performing initial check for any pending tasks...")
	checkForDueTasksWithRecovery()

	for {
		// 检查是否需要关闭
		select {
		case <-shutdownChan:
			log.Println("Scheduler loop received shutdown signal")
			return
		default:
		}

		now := time.Now()
		nextMinute := now.Truncate(time.Minute).Add(time.Minute)
		sleepDuration := time.Until(nextMinute)
		if sleepDuration < time.Second {
			sleepDuration += time.Minute
		}

		log.Printf("Scheduler sleeping for %v, next check at %s", sleepDuration.Truncate(time.Second), nextMinute.Format("15:04:05"))

		// 使用可中断的睡眠
		select {
		case <-time.After(sleepDuration):
			checkForDueTasksWithRecovery()
		case <-shutdownChan:
			log.Println("Scheduler loop interrupted by shutdown signal")
			return
		}
	}
}

// checkForDueTasksWithRecovery 带有panic恢复的任务检查
func checkForDueTasksWithRecovery() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Task checking panic recovered: %v", r)
			metrics.updateMetrics(0, 0, 1, 0) // 记录失败
		}
	}()

	checkForDueTasks()
}

// checkForDueTasks 检查并处理所有到期或已过期的任务
func checkForDueTasks() {
	// 检查是否在关闭过程中
	shutdownMutex.RLock()
	if isShuttingDown {
		shutdownMutex.RUnlock()
		return
	}
	shutdownMutex.RUnlock()

	now := time.Now().UTC()
	log.Printf("Checking for tasks due at or before %s", now.Format(time.RFC3339))

	var tasks []models.Task
	result := db.DB.Where("is_pushed = ? AND push_time <= ?", false, now).Find(&tasks)
	if result.Error != nil {
		log.Printf("Database error while finding tasks: %v", result.Error)
		metrics.updateMetrics(0, 0, 1, 0) // 记录数据库错误
		return
	}

	if len(tasks) == 0 {
		log.Println("No tasks to push at this time.")
		metrics.updateMetrics(0, 0, 0, 0) // 更新最后检查时间
		return
	}

	log.Printf("Found %d tasks to push.", len(tasks))

	// 使用channel限制并发数量
	semaphore := make(chan struct{}, 10) // 最多10个并发任务
	var taskWG sync.WaitGroup

	for _, task := range tasks {
		// 检查是否在关闭过程中
		shutdownMutex.RLock()
		if isShuttingDown {
			shutdownMutex.RUnlock()
			break
		}
		shutdownMutex.RUnlock()

		taskWG.Add(1)
		go func(t models.Task) {
			defer taskWG.Done()

			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			processTaskWithRetry(t)
		}(task)
	}

	// 等待所有任务完成
	taskWG.Wait()
	log.Printf("Finished processing %d tasks", len(tasks))
}

// processTaskWithRetry 处理单个任务，包含重试逻辑
func processTaskWithRetry(task models.Task) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Task %d processing panic recovered: %v", task.ID, r)
			metrics.updateMetrics(1, 0, 1, 0)
		}
	}()

	log.Printf("Processing task %d: title='%s', body='%s', push_time='%s'",
		task.ID, task.Title, task.Body, task.PushTime.Format(time.RFC3339))

	err := sendToBarkWithTimeout(task, 30*time.Second)
	if err == nil {
		log.Printf("Task %d pushed successfully. Marking as pushed.", task.ID)
		updateErr := updateTaskStatus(task.ID, true, "")
		if updateErr != nil {
			log.Printf("Failed to mark task %d as pushed in database: %v", task.ID, updateErr)
			metrics.updateMetrics(1, 0, 1, 0) // 数据库错误
		} else {
			metrics.updateMetrics(1, 1, 0, 0) // 成功
		}
	} else {
		log.Printf("Failed to push task %d: %v", task.ID, err)

		if task.RetryCount < config.Cfg.MaxRetryCount {
			retryErr := updateTaskRetry(task.ID, task.RetryCount+1, err.Error())
			if retryErr != nil {
				log.Printf("Failed to update retry count for task %d: %v", task.ID, retryErr)
				metrics.updateMetrics(1, 0, 1, 0)
			} else {
				log.Printf("Task %d will be retried (attempt %d/%d)", task.ID, task.RetryCount+1, config.Cfg.MaxRetryCount)
				metrics.updateMetrics(1, 0, 0, 1) // 重试
			}
		} else {
			log.Printf("Task %d exceeded max retry attempts, marking as failed", task.ID)
			finalErr := updateTaskRetry(task.ID, task.RetryCount, fmt.Sprintf("Max retries exceeded: %v", err))
			if finalErr != nil {
				log.Printf("Failed to update final error for task %d: %v", task.ID, finalErr)
			}
			metrics.updateMetrics(1, 0, 1, 0) // 最终失败
		}
	}
}

// updateTaskStatus 更新任务状态
func updateTaskStatus(taskID uint, isPushed bool, lastError string) error {
	updates := map[string]interface{}{
		"is_pushed": isPushed,
	}
	if lastError != "" {
		updates["last_error"] = lastError
	}

	return db.DB.Model(&models.Task{}).Where("id = ?", taskID).Updates(updates).Error
}

// updateTaskRetry 更新任务重试信息
func updateTaskRetry(taskID uint, retryCount int, lastError string) error {
	return db.DB.Model(&models.Task{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"retry_count": retryCount,
		"last_error":  lastError,
	}).Error
}

// --- 以下是被重写的核心函数 ---

// BarkPushRequest 定义了 POST 请求的 JSON 结构体
type BarkPushRequest struct {
	Title      string   `json:"title,omitempty"`
	Body       string   `json:"body"`
	DeviceKeys []string `json:"device_keys"`
	Group      string   `json:"group,omitempty"` // 分组
	Copy       string   `json:"copy,omitempty"`  // 复制内容
	Sound      string   `json:"sound,omitempty"` // 铃声
	Icon       string   `json:"icon,omitempty"`  // 图标
	URL        string   `json:"url,omitempty"`   // 跳转URL
}

// sendToBarkWithTimeout 带超时的发送任务到 Bark API
func sendToBarkWithTimeout(task models.Task, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- sendToBark(task)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("bark push timeout after %v", timeout)
	}
}

// sendToBark 发送任务到 Bark API (全新版本)
func sendToBark(task models.Task) error {
	// 判断是使用新的 POST 方法还是旧的 GET 方法
	// 如果 DeviceKeys 包含逗号，或者 BaseURL 并非本地部署的格式，则倾向于使用新的 POST 方法
	if strings.Contains(task.DeviceKeys, ",") {
		return sendViaPost(task)
	} else {
		// 如果只有一个 key，继续使用简单的 GET 方法以保持兼容性
		return sendViaGet(task)
	}
}

// sendViaGet 使用 GET 方法发送推送
// 支持三种URL格式:
// /:key/:body
// /:key/:title/:body
// /:key/:title/:subtitle/:body
func sendViaGet(task models.Task) error {
	// 构建路径，根据是否有title和subtitle决定格式
	path := fmt.Sprintf("/%s", url.PathEscape(task.DeviceKeys))

	if task.Title != "" && task.Subtitle != "" {
		// 格式: /:key/:title/:subtitle/:body
		path += fmt.Sprintf("/%s/%s/%s",
			url.PathEscape(task.Title),
			url.PathEscape(task.Subtitle),
			url.PathEscape(task.Body))
	} else if task.Title != "" {
		// 格式: /:key/:title/:body
		path += fmt.Sprintf("/%s/%s",
			url.PathEscape(task.Title),
			url.PathEscape(task.Body))
	} else {
		// 格式: /:key/:body
		path += fmt.Sprintf("/%s", url.PathEscape(task.Body))
	}

	// 构建查询参数
	params := url.Values{}
	if task.Group != "" {
		params.Set("group", task.Group)
	}
	if task.Copy != "" {
		params.Set("copy", task.Copy)
	}
	if task.Sound != "" {
		params.Set("sound", task.Sound)
	}
	if task.Icon != "" {
		params.Set("icon", task.Icon)
	}
	if task.URL != "" {
		params.Set("url", task.URL)
	}

	fullURL := config.Cfg.BarkBaseURL + path
	if len(params) > 0 {
		fullURL += "?" + params.Encode()
	}

	log.Printf("Sending via GET to: %s", fullURL)

	client := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:       10,
			IdleConnTimeout:    30 * time.Second,
			DisableCompression: false,
		},
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create GET request: %w", err)
	}

	// 添加User-Agent，避免被Cloudflare拦截
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	// 添加重试机制
	maxRetries := 3
	var resp *http.Response
	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err = client.Do(req)
		if err == nil {
			break
		}

		if attempt < maxRetries {
			waitTime := time.Duration(attempt) * time.Second
			log.Printf("GET request failed (attempt %d/%d), retrying in %v: %v", attempt, maxRetries, waitTime, err)
			time.Sleep(waitTime)
			continue
		}

		return fmt.Errorf("GET request failed after %d attempts: %w", maxRetries, err)
	}
	defer resp.Body.Close()

	// 安全地读取响应体
	respBody := make([]byte, 2048)
	n, readErr := resp.Body.Read(respBody)
	respContent := ""
	if readErr == nil || n > 0 {
		respContent = string(respBody[:n])
	}

	log.Printf("Bark GET response: status=%d, body=%s", resp.StatusCode, respContent)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bark server returned status %d via GET: %s, response: %s", resp.StatusCode, resp.Status, respContent)
	}
	return nil
}

// sendViaPost 使用新的 JSON POST 方法发送推送
func sendViaPost(task models.Task) error {
	// 将逗号分隔的字符串 Key 转换为字符串切片
	keys := strings.Split(task.DeviceKeys, ",")
	var trimmedKeys []string
	for _, key := range keys {
		trimmedKey := strings.TrimSpace(key)
		if trimmedKey != "" {
			trimmedKeys = append(trimmedKeys, trimmedKey)
		}
	}

	// 构建请求体
	payload := BarkPushRequest{
		Title:      task.Title, // 注意：新的 API 没有 subtitle，通常合并到 title 或 body
		Body:       task.Body,
		DeviceKeys: trimmedKeys,
		Group:      task.Group,
		Copy:       task.Copy,
		Sound:      task.Sound,
		Icon:       task.Icon,
		URL:        task.URL,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON payload: %w", err)
	}

	// POST 请求的目标 URL 是 /push
	fullURL := config.Cfg.BarkBaseURL + "/push"
	log.Printf("Sending via POST to: %s with payload: %s", fullURL, string(jsonData))

	client := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        10,
			IdleConnTimeout:     30 * time.Second,
			DisableCompression:  false,
		},
	}
	
	// 添加重试机制
	maxRetries := 3
	var resp *http.Response
	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
		if err != nil {
			return fmt.Errorf("failed to create POST request: %w", err)
		}
		
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
		req.Header.Set("Accept", "application/json, text/plain, */*")

		resp, err = client.Do(req)
		if err == nil {
			break
		}
		
		if attempt < maxRetries {
			waitTime := time.Duration(attempt) * time.Second
			log.Printf("POST request failed (attempt %d/%d), retrying in %v: %v", attempt, maxRetries, waitTime, err)
			time.Sleep(waitTime)
			continue
		}
		
		return fmt.Errorf("POST request failed after %d attempts: %w", maxRetries, err)
	}
	defer resp.Body.Close()

	// 安全地读取响应体
	respBody := make([]byte, 2048)
	n, readErr := resp.Body.Read(respBody)
	respContent := ""
	if readErr == nil || n > 0 {
		respContent = string(respBody[:n])
	}

	log.Printf("Bark POST response: status=%d, body=%s", resp.StatusCode, respContent)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bark server returned status %d via POST: %s, response: %s", resp.StatusCode, resp.Status, respContent)
	}
	return nil
}
