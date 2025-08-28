// scheduler/scheduler.go
package scheduler

import (
	"bark-pusher/config"
	"bark-pusher/db"
	"bark-pusher/models"
	"bytes"         // 导入 bytes
	"encoding/json" // 导入 json
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings" // 导入 strings
	"time"
)

// ... Start, runSchedulerLoop, checkForDueTasks 函数保持不变 ...
// (为了完整性，这里也贴出来，你直接全量替换即可)

// Start 启动一个与时钟分钟同步的调度器
func Start() {
	log.Println("Synchronized scheduler started.")
	go runSchedulerLoop()
}

// runSchedulerLoop 是调度器的核心循环
func runSchedulerLoop() {
	log.Println("Performing initial check for any pending tasks...")
	go checkForDueTasks()

	for {
		now := time.Now()
		nextMinute := now.Truncate(time.Minute).Add(time.Minute)
		sleepDuration := time.Until(nextMinute)
		if sleepDuration < time.Second {
			sleepDuration += time.Minute
		}
		log.Printf("Scheduler sleeping for %v, next check at %s", sleepDuration.Truncate(time.Second), nextMinute.Format("15:04:05"))
		time.Sleep(sleepDuration)
		go checkForDueTasks()
	}
}

// checkForDueTasks 检查并处理所有到期或已过期的任务
func checkForDueTasks() {
	now := time.Now().UTC()
	log.Printf("Checking for tasks due at or before %s", now.Format(time.RFC3339))
	var tasks []models.Task
	result := db.DB.Where("is_pushed = ? AND push_time <= ?", false, now).Find(&tasks)
	if result.Error != nil {
		log.Println("Error finding tasks:", result.Error)
		return
	}
	if len(tasks) == 0 {
		log.Println("No tasks to push at this time.")
		return
	}
	log.Printf("Found %d tasks to push.", len(tasks))
	for _, task := range tasks {
		go func(t models.Task) {
			log.Printf("Processing task %d: title='%s', body='%s', push_time='%s'",
				t.ID, t.Title, t.Body, t.PushTime.Format(time.RFC3339))
			err := sendToBark(t)
			if err == nil {
				log.Printf("Task %d pushed successfully. Marking as pushed.", t.ID)
				updateErr := db.DB.Model(&t).Update("is_pushed", true).Error
				if updateErr != nil {
					log.Printf("Failed to mark task %d as pushed in database: %v", t.ID, updateErr)
				}
			} else {
				log.Printf("Failed to push task %d: %v", t.ID, err)
				// 增加重试逻辑
				if t.RetryCount < config.Cfg.MaxRetryCount { // 使用配置中的最大重试次数
					retryErr := db.DB.Model(&t).Updates(map[string]interface{}{
						"retry_count": t.RetryCount + 1,
						"last_error":  err.Error(),
					}).Error
					if retryErr != nil {
						log.Printf("Failed to update retry count for task %d: %v", t.ID, retryErr)
					} else {
						log.Printf("Task %d will be retried (attempt %d/%d)", t.ID, t.RetryCount+1, config.Cfg.MaxRetryCount)
					}
				} else {
					log.Printf("Task %d exceeded max retry attempts, marking as failed", t.ID)
					db.DB.Model(&t).Update("last_error", fmt.Sprintf("Max retries exceeded: %v", err))
				}
			}
		}(task)
	}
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

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create GET request: %w", err)
	}

	// 添加User-Agent，避免被Cloudflare拦截
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("GET request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体以获取更多调试信息
	respBody := make([]byte, 1024)
	n, _ := resp.Body.Read(respBody)
	respContent := string(respBody[:n])

	log.Printf("Bark response: status=%d, body=%s", resp.StatusCode, respContent)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bark server returned non-200 status via GET: %s, response: %s", resp.Status, respContent)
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

	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create POST request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("POST request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体以获取更多调试信息
	respBody := make([]byte, 1024)
	n, _ := resp.Body.Read(respBody)
	respContent := string(respBody[:n])

	log.Printf("Bark response: status=%d, body=%s", resp.StatusCode, respContent)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bark server returned non-200 status via POST: %s, response: %s", resp.Status, respContent)
	}
	return nil
}
