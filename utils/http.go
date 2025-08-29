package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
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

// RespondWithError 统一错误响应函数
func RespondWithError(c *gin.Context, httpCode int, errorCode, message, details string) {
	c.JSON(httpCode, ErrorResponse{
		Error:   message,
		Code:    errorCode,
		Details: details,
	})
}

// RespondWithSuccess 统一成功响应函数
func RespondWithSuccess(c *gin.Context, httpCode int, message string, data interface{}) {
	if message == "" && data != nil {
		c.JSON(httpCode, data)
	} else {
		c.JSON(httpCode, SuccessResponse{
			Message: message,
			Data:    data,
		})
	}
}

// RespondWithJSON 通用JSON响应函数
func RespondWithJSON(c *gin.Context, httpCode int, data interface{}) {
	c.JSON(httpCode, data)
}

// RespondWithNoContent 无内容响应
func RespondWithNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// RespondWithCreated 创建成功响应
func RespondWithCreated(c *gin.Context, data interface{}) {
	RespondWithSuccess(c, http.StatusCreated, "Resource created successfully", data)
}

// RespondWithUpdated 更新成功响应
func RespondWithUpdated(c *gin.Context, data interface{}) {
	RespondWithSuccess(c, http.StatusOK, "Resource updated successfully", data)
}

// RespondWithDeleted 删除成功响应
func RespondWithDeleted(c *gin.Context, id interface{}) {
	RespondWithSuccess(c, http.StatusOK, "Resource deleted successfully", gin.H{"deleted_id": id})
}

// RespondWithBadRequest 400错误响应
func RespondWithBadRequest(c *gin.Context, message string) {
	RespondWithError(c, http.StatusBadRequest, "BAD_REQUEST", message, "")
}

// RespondWithUnauthorized 401错误响应
func RespondWithUnauthorized(c *gin.Context, message string) {
	RespondWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", message, "")
}

// RespondWithForbidden 403错误响应
func RespondWithForbidden(c *gin.Context, message string) {
	RespondWithError(c, http.StatusForbidden, "FORBIDDEN", message, "")
}

// RespondWithNotFound 404错误响应
func RespondWithNotFound(c *gin.Context, message string) {
	RespondWithError(c, http.StatusNotFound, "NOT_FOUND", message, "")
}

// RespondWithInternalServerError 500错误响应
func RespondWithInternalServerError(c *gin.Context, message string) {
	RespondWithError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, "")
}

// RespondWithValidationError 验证错误响应
func RespondWithValidationError(c *gin.Context, message, details string) {
	RespondWithError(c, http.StatusBadRequest, "VALIDATION_ERROR", message, details)
}

// RespondWithDatabaseError 数据库错误响应
func RespondWithDatabaseError(c *gin.Context, message, details string) {
	RespondWithError(c, http.StatusInternalServerError, "DATABASE_ERROR", message, details)
}

// RespondWithTimeout 超时错误响应
func RespondWithTimeout(c *gin.Context, message string) {
	RespondWithError(c, http.StatusGatewayTimeout, "TIMEOUT", message, "")
}
