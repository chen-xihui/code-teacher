package controller

import (
	"net/http"
	"strconv"

	"code-teacher/backend/learning-path-service/model"
	"code-teacher/backend/learning-path-service/service"

	"github.com/gin-gonic/gin"
)

// ProgressController 进度控制器
type ProgressController struct {
	progressService service.ProgressService
}

// NewProgressController 创建进度控制器实例
func NewProgressController(progressService service.ProgressService) *ProgressController {
	return &ProgressController{
		progressService: progressService,
	}
}

// UpdateProgress 更新学习进度
// @Summary 更新学习进度
// @Description 更新用户的学习进度
// @Tags 进度
// @Accept json
// @Produce json
// @Param progress body model.Progress true "进度信息"
// @Success 200 {object} model.Progress
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /progress [post]
func (c *ProgressController) UpdateProgress(ctx *gin.Context) {
	var progress model.Progress
	if err := ctx.ShouldBindJSON(&progress); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.progressService.UpdateProgress(&progress); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, progress)
}

// GetUserProgress 获取用户学习进度
// @Summary 获取用户学习进度
// @Description 获取特定用户的所有学习进度
// @Tags 进度
// @Produce json
// @Param user_id path int true "用户ID"
// @Success 200 {array} model.Progress
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /progress/user/{user_id} [get]
func (c *ProgressController) GetUserProgress(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	progresses, err := c.progressService.GetUserProgress(uint(userID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, progresses)
}

// GetUserPathProgress 获取用户学习路径进度
// @Summary 获取用户学习路径进度
// @Description 获取特定用户在特定学习路径上的进度
// @Tags 进度
// @Produce json
// @Param user_id path int true "用户ID"
// @Param path_id path int true "学习路径ID"
// @Success 200 {array} model.Progress
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /progress/user/{user_id}/path/{path_id} [get]
func (c *ProgressController) GetUserPathProgress(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	pathIDStr := ctx.Param("path_id")

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	pathID, err := strconv.ParseUint(pathIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid path ID"})
		return
	}

	progresses, err := c.progressService.GetUserPathProgress(uint(userID), uint(pathID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, progresses)
}

// MarkModuleAsCompleted 将模块标记为已完成
// @Summary 将模块标记为已完成
// @Description 将特定模块标记为用户已完成
// @Tags 进度
// @Produce json
// @Param user_id path int true "用户ID"
// @Param module_id path int true "模块ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /progress/user/{user_id}/module/{module_id}/complete [post]
func (c *ProgressController) MarkModuleAsCompleted(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	moduleIDStr := ctx.Param("module_id")

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	moduleID, err := strconv.ParseUint(moduleIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid module ID"})
		return
	}

	if err := c.progressService.MarkModuleAsCompleted(uint(userID), uint(moduleID)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Module marked as completed successfully"})
}

// MarkModuleAsStarted 将模块标记为已开始
// @Summary 将模块标记为已开始
// @Description 将特定模块标记为用户已开始
// @Tags 进度
// @Produce json
// @Param user_id path int true "用户ID"
// @Param module_id path int true "模块ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /progress/user/{user_id}/module/{module_id}/start [post]
func (c *ProgressController) MarkModuleAsStarted(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	moduleIDStr := ctx.Param("module_id")

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	moduleID, err := strconv.ParseUint(moduleIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid module ID"})
		return
	}

	if err := c.progressService.MarkModuleAsStarted(uint(userID), uint(moduleID)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Module marked as started successfully"})
}
