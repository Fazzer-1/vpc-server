package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// BaseHandler 基础 Handler，所有资源 Handler 嵌入该结构体复用逻辑
type BaseHandler struct {
}

// NewBaseHandler 初始化基础 Handler
func NewBaseHandler() *BaseHandler {
	return &BaseHandler{}
}

// HandleError 通用错误处理：统一处理错误并返回响应
// 返回 true 表示错误已处理，false 表示无错误
func (b *BaseHandler) HandleError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}

	// 区分错误类型返回对应状态码
	switch err {
	case gorm.ErrRecordNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "资源不存在"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	return true
}

// Success 通用成功响应（200 OK）
func (b *BaseHandler) Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": data,
	})
}

// Created 通用创建成功响应（201 Created）
func (b *BaseHandler) Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{
		"code": 0,
		"msg":  "created",
		"data": data,
	})
}
