package api

import (
	"bark-pusher/db"
	"bark-pusher/models"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ErrorResponse 统一错误响应结构
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

// SuccessResponse 统一成功响应结构
type SuccessResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// APIMetrics API指标
type APIMetrics struct {
	TotalRequests    int64
	SuccessfulReqs   int64
	FailedReqs       int64
	DatabaseErrors   int64
	ValidationErrors int64
}

var apiMetrics = &APIMetrics{}

// GetAPIMetrics 获取API指标
func GetAPIMetrics() APIMetrics {
	return *apiMetrics
}

// respondWithError 统一错误响应
func respondWithError(c *gin.Context, httpCode int, errorCode, message, details string) {
	apiMetrics.FailedReqs++

	log.Printf("API Error: %s - %s (details: %s)", errorCode, message, details)

	c.JSON(httpCode, ErrorResponse{
		Error:   message,
		Code:    errorCode,
		Details: details,
	})
}

// respondWithSuccess 统一成功响应
func respondWithSuccess(c *gin.Context, httpCode int, message string, data interface{}) {
	apiMetrics.SuccessfulReqs++

	if message == "" && data != nil {
		c.JSON(httpCode, data)
	} else {
		c.JSON(httpCode, SuccessResponse{
			Message: message,
			Data:    data,
		})
	}
}

// validateTaskID 验证任务ID
func validateTaskID(idStr string) (uint, error) {
	if idStr == "" {
		return 0, errors.New("task ID is required")
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid task ID format: %w", err)
	}

	if id == 0 {
		return 0, errors.New("task ID must be greater than 0")
	}

	return uint(id), nil
}

// validateTask 验证任务数据
func validateTask(task *models.Task) error {
	if task.DeviceKeys == "" {
		return errors.New("device_keys is required")
	}

	if task.Body == "" {
		return errors.New("body is required")
	}

	if task.PushTime.IsZero() {
		return errors.New("push_time is required")
	}

	// 检查推送时间是否过于久远
	if task.PushTime.Before(time.Now().Add(-24 * time.Hour)) {
		return errors.New("push_time cannot be more than 24 hours in the past")
	}

	return nil
}

// GetTasks 获取所有任务列表
func GetTasks(c *gin.Context) {
	apiMetrics.TotalRequests++

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var tasks []models.Task
	err := db.ExecuteWithRetry(func() error {
		return db.DB.WithContext(ctx).Order("push_time desc").Find(&tasks).Error
	}, 3)

	if err != nil {
		apiMetrics.DatabaseErrors++
		if errors.Is(err, context.DeadlineExceeded) {
			respondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout", "Database query took too long")
		} else {
			respondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to retrieve tasks", err.Error())
		}
		return
	}

	respondWithSuccess(c, http.StatusOK, "", tasks)
}

// CreateTask 创建一个新任务
func CreateTask(c *gin.Context) {
	apiMetrics.TotalRequests++

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		apiMetrics.ValidationErrors++
		respondWithError(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// 验证任务数据
	if err := validateTask(&task); err != nil {
		apiMetrics.ValidationErrors++
		respondWithError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Task validation failed", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err := db.ExecuteWithRetry(func() error {
		return db.DB.WithContext(ctx).Create(&task).Error
	}, 3)

	if err != nil {
		apiMetrics.DatabaseErrors++
		if errors.Is(err, context.DeadlineExceeded) {
			respondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout", "Database operation took too long")
		} else {
			respondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to create task", err.Error())
		}
		return
	}

	log.Printf("Task created successfully: ID=%d, DeviceKeys=%s, PushTime=%s", task.ID, task.DeviceKeys, task.PushTime.Format(time.RFC3339))
	respondWithSuccess(c, http.StatusCreated, "Task created successfully", task)
}

// UpdateTask 更新一个任务
func UpdateTask(c *gin.Context) {
	apiMetrics.TotalRequests++

	// 验证任务ID
	taskID, err := validateTaskID(c.Param("id"))
	if err != nil {
		apiMetrics.ValidationErrors++
		respondWithError(c, http.StatusBadRequest, "INVALID_ID", "Invalid task ID", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// 检查任务是否存在
	var existingTask models.Task
	err = db.ExecuteWithRetry(func() error {
		return db.DB.WithContext(ctx).First(&existingTask, taskID).Error
	}, 3)

	if err != nil {
		apiMetrics.DatabaseErrors++
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondWithError(c, http.StatusNotFound, "NOT_FOUND", "Task not found", fmt.Sprintf("Task with ID %d does not exist", taskID))
		} else if errors.Is(err, context.DeadlineExceeded) {
			respondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout", "Database query took too long")
		} else {
			respondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to retrieve task", err.Error())
		}
		return
	}

	// 检查任务是否已推送
	if existingTask.IsPushed {
		respondWithError(c, http.StatusBadRequest, "TASK_PUSHED", "Cannot update pushed task", "Task has already been pushed and cannot be modified")
		return
	}

	var updatedTask models.Task
	if err := c.ShouldBindJSON(&updatedTask); err != nil {
		apiMetrics.ValidationErrors++
		respondWithError(c, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// 如果更新了关键字段，进行验证
	if updatedTask.DeviceKeys != "" || updatedTask.Body != "" || !updatedTask.PushTime.IsZero() {
		// 合并数据以进行验证
		testTask := existingTask
		if updatedTask.DeviceKeys != "" {
			testTask.DeviceKeys = updatedTask.DeviceKeys
		}
		if updatedTask.Body != "" {
			testTask.Body = updatedTask.Body
		}
		if !updatedTask.PushTime.IsZero() {
			testTask.PushTime = updatedTask.PushTime
		}

		if err := validateTask(&testTask); err != nil {
			apiMetrics.ValidationErrors++
			respondWithError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Task validation failed", err.Error())
			return
		}
	}

	err = db.ExecuteWithRetry(func() error {
		return db.DB.WithContext(ctx).Model(&existingTask).Updates(updatedTask).Error
	}, 3)

	if err != nil {
		apiMetrics.DatabaseErrors++
		if errors.Is(err, context.DeadlineExceeded) {
			respondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout", "Database operation took too long")
		} else {
			respondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to update task", err.Error())
		}
		return
	}

	log.Printf("Task updated successfully: ID=%d", taskID)
	respondWithSuccess(c, http.StatusOK, "Task updated successfully", existingTask)
}

// DeleteTask 删除一个任务
func DeleteTask(c *gin.Context) {
	apiMetrics.TotalRequests++

	// 验证任务ID
	taskID, err := validateTaskID(c.Param("id"))
	if err != nil {
		apiMetrics.ValidationErrors++
		respondWithError(c, http.StatusBadRequest, "INVALID_ID", "Invalid task ID", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// 检查任务是否存在
	var task models.Task
	err = db.ExecuteWithRetry(func() error {
		return db.DB.WithContext(ctx).First(&task, taskID).Error
	}, 3)

	if err != nil {
		apiMetrics.DatabaseErrors++
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondWithError(c, http.StatusNotFound, "NOT_FOUND", "Task not found", fmt.Sprintf("Task with ID %d does not exist", taskID))
		} else if errors.Is(err, context.DeadlineExceeded) {
			respondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout", "Database query took too long")
		} else {
			respondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to retrieve task", err.Error())
		}
		return
	}

	// 软删除任务
	err = db.ExecuteWithRetry(func() error {
		return db.DB.WithContext(ctx).Delete(&task).Error
	}, 3)

	if err != nil {
		apiMetrics.DatabaseErrors++
		if errors.Is(err, context.DeadlineExceeded) {
			respondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout", "Database operation took too long")
		} else {
			respondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to delete task", err.Error())
		}
		return
	}

	log.Printf("Task deleted successfully: ID=%d, DeviceKeys=%s", taskID, task.DeviceKeys)
	respondWithSuccess(c, http.StatusOK, "Task deleted successfully", gin.H{"deleted_task_id": taskID})
}
