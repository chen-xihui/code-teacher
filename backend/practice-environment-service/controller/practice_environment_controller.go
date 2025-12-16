package controller

import (
	"net/http"
	"strconv"

	"code-teacher/backend/practice-environment-service/model"
	"code-teacher/backend/practice-environment-service/service"

	"github.com/gin-gonic/gin"
)

// PracticeEnvironmentController 实践环境控制器
type PracticeEnvironmentController struct {
	service service.PracticeEnvironmentService
}

// NewPracticeEnvironmentController 创建实践环境控制器
func NewPracticeEnvironmentController(service service.PracticeEnvironmentService) *PracticeEnvironmentController {
	return &PracticeEnvironmentController{
		service: service,
	}
}

// CreateEnvironment 创建实践环境
func (c *PracticeEnvironmentController) CreateEnvironment(ctx *gin.Context) {
	var req model.EnvironmentRequest

	// 绑定请求参数
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建环境
	env := &model.PracticeEnvironment{
		Name:       req.Name,
		TemplateID: req.TemplateID,
		UserID:     req.UserID,
		Status:     "created",
	}

	err := c.service.CreateEnvironment(ctx.Request.Context(), env)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, env)
}

// GetEnvironmentByID 根据ID获取实践环境
func (c *PracticeEnvironmentController) GetEnvironmentByID(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment ID"})
		return
	}

	// 获取环境
	env, err := c.service.GetEnvironmentByID(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, env)
}

// GetAllEnvironments 获取所有实践环境
func (c *PracticeEnvironmentController) GetAllEnvironments(ctx *gin.Context) {
	// 获取所有环境
	envs, err := c.service.GetAllEnvironments(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, envs)
}

// GetEnvironmentsByUserID 根据用户ID获取实践环境
func (c *PracticeEnvironmentController) GetEnvironmentsByUserID(ctx *gin.Context) {
	// 解析用户ID参数
	userIDStr := ctx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// 获取用户的所有环境
	envs, err := c.service.GetEnvironmentsByUserID(ctx.Request.Context(), uint(userID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, envs)
}

// DeleteEnvironment 删除实践环境
func (c *PracticeEnvironmentController) DeleteEnvironment(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment ID"})
		return
	}

	// 删除环境
	err = c.service.DeleteEnvironment(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "environment deleted successfully"})
}

// StartEnvironment 启动实践环境
func (c *PracticeEnvironmentController) StartEnvironment(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment ID"})
		return
	}

	// 启动环境
	err = c.service.StartEnvironment(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "environment started successfully"})
}

// StopEnvironment 停止实践环境
func (c *PracticeEnvironmentController) StopEnvironment(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment ID"})
		return
	}

	// 停止环境
	err = c.service.StopEnvironment(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "environment stopped successfully"})
}

// GetEnvironmentStatus 获取实践环境状态
func (c *PracticeEnvironmentController) GetEnvironmentStatus(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment ID"})
		return
	}

	// 获取环境状态
	status, err := c.service.GetEnvironmentStatus(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": status})
}