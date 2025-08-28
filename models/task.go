package models

import (
	"time"

	"gorm.io/gorm"
)

// Task 代表一个推送任务
type Task struct {
	gorm.Model
	// 基本信息
	DeviceKeys string    `json:"device_keys" gorm:"not null"` // Bark 设备 Key，多个用逗号分隔
	Title      string    `json:"title"`
	Subtitle   string    `json:"subtitle"`
	Body       string    `json:"body" gorm:"not null"`
	PushTime   time.Time `json:"push_time" gorm:"not null"`
	IsPushed   bool      `json:"is_pushed" gorm:"default:false"`

	// 高级功能参数
	Group string `json:"group"` // 分组，支持分组查看
	Copy  string `json:"copy"`  // 复制内容，可复制到剪贴板
	Sound string `json:"sound"` // 自定义推送铃声
	Icon  string `json:"icon"`  // 推送图标URL
	URL   string `json:"url"`   // 点击推送后跳转的URL

	// 推送失败处理
	RetryCount int    `json:"retry_count" gorm:"default:0"` // 重试次数
	LastError  string `json:"last_error"`                   // 最后一次错误信息
}
