package api

import (
	"bark-pusher/db"
	"bark-pusher/models"
	"bark-pusher/utils"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 使用utils包中的响应结构体，这里可以删除重复定义
// type ErrorResponse = utils.ErrorResponse
// type SuccessResponse = utils.SuccessResponse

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

// respondWithError 统一错误响应（包装utils函数并添加指标）
func respondWithError(c *gin.Context, httpCode int, errorCode, message, details string) {
	apiMetrics.FailedReqs++
	log.Printf("API Error: %s - %s (details: %s)", errorCode, message, details)
	utils.RespondWithError(c, httpCode, errorCode, message, details)
}

// respondWithSuccess 统一成功响应（包装utils函数并添加指标）
func respondWithSuccess(c *gin.Context, httpCode int, message string, data interface{}) {
	apiMetrics.SuccessfulReqs++
	utils.RespondWithSuccess(c, httpCode, message, data)
}

// validateTaskID 验证任务ID（使用utils包的验证器）
func validateTaskID(idStr string) (uint, error) {
	return utils.ValidateID(idStr, "task_id")
}

// validateTask 验证任务数据（使用utils包的验证器）
func validateTask(task *models.Task) error {
	validator := utils.NewValidator()

	validator.DeviceKeys(task.DeviceKeys, "device_keys")
	validator.Required(task.Body, "body")

	_, validator = validator.Time(task.PushTime.Format(time.RFC3339), "push_time")

	// 检查推送时间是否过于久远
	if !task.PushTime.IsZero() {
		if err := utils.ValidateFutureTime(task.PushTime, "push_time", 24*time.Hour); err != nil {
			errors := validator.GetErrors()
			errors.Add("push_time", err.Error())
		}
	}

	if validator.HasErrors() {
		return validator.GetError()
	}

	return nil
}

// GetTasks 获取所有任务列表
func GetTasks(c *gin.Context) {
	apiMetrics.TotalRequests++

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var tasks []models.Task
	err := utils.RetryDatabaseOperation(func() error {
		return db.DB.WithContext(ctx).Order("push_time desc").Find(&tasks).Error
	})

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

	err := utils.RetryDatabaseOperation(func() error {
		return db.DB.WithContext(ctx).Create(&task).Error
	})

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
	err = utils.RetryDatabaseOperation(func() error {
		return db.DB.WithContext(ctx).First(&existingTask, taskID).Error
	})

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

	err = utils.RetryDatabaseOperation(func() error {
		return db.DB.WithContext(ctx).Model(&existingTask).Updates(updatedTask).Error
	})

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
	err = utils.RetryDatabaseOperation(func() error {
		return db.DB.WithContext(ctx).First(&task, taskID).Error
	})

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
	err = utils.RetryDatabaseOperation(func() error {
		return db.DB.WithContext(ctx).Delete(&task).Error
	})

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
