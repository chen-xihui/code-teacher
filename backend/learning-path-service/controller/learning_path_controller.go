package controller

import (
	"net/http"
	"strconv"

	"code-teacher/backend/learning-path-service/model"
	"code-teacher/backend/learning-path-service/service"

	"github.com/gin-gonic/gin"
)

// LearningPathController 学习路径控制器
type LearningPathController struct {
	learningPathService service.LearningPathService
}

// NewLearningPathController 创建学习路径控制器实例
func NewLearningPathController(learningPathService service.LearningPathService) *LearningPathController {
	return &LearningPathController{
		learningPathService: learningPathService,
	}
}

// CreatePath 创建学习路径
// @Summary 创建学习路径
// @Description 创建新的学习路径
// @Tags 学习路径
// @Accept json
// @Produce json
// @Param path body model.LearningPath true "学习路径信息"
// @Success 201 {object} model.LearningPath
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /paths [post]
func (c *LearningPathController) CreatePath(ctx *gin.Context) {
	var path model.LearningPath
	if err := ctx.ShouldBindJSON(&path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.learningPathService.CreatePath(&path); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, path)
}

// GetAllPaths 获取所有学习路径
// @Summary 获取所有学习路径
// @Description 获取系统中所有的学习路径
// @Tags 学习路径
// @Produce json
// @Success 200 {array} model.LearningPath
// @Failure 500 {object} map[string]string
// @Router /paths [get]
func (c *LearningPathController) GetAllPaths(ctx *gin.Context) {
	paths, err := c.learningPathService.GetAllPaths()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, paths)
}

// GetPathByID 根据ID获取学习路径
// @Summary 根据ID获取学习路径
// @Description 根据ID获取特定的学习路径
// @Tags 学习路径
// @Produce json
// @Param id path int true "学习路径ID"
// @Success 200 {object} model.LearningPath
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /paths/{id} [get]
func (c *LearningPathController) GetPathByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid path ID"})
		return
	}

	path, err := c.learningPathService.GetPathByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "path not found"})
		return
	}

	ctx.JSON(http.StatusOK, path)
}

// UpdatePath 更新学习路径
// @Summary 更新学习路径
// @Description 更新现有的学习路径
// @Tags 学习路径
// @Accept json
// @Produce json
// @Param id path int true "学习路径ID"
// @Param path body model.LearningPath true "学习路径信息"
// @Success 200 {object} model.LearningPath
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /paths/{id} [put]
func (c *LearningPathController) UpdatePath(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid path ID"})
		return
	}

	var path model.LearningPath
	if err := ctx.ShouldBindJSON(&path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	path.ID = uint(id)
	if err := c.learningPathService.UpdatePath(&path); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, path)
}

// DeletePath 删除学习路径
// @Summary 删除学习路径
// @Description 删除现有的学习路径
// @Tags 学习路径
// @Param id path int true "学习路径ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /paths/{id} [delete]
func (c *LearningPathController) DeletePath(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid path ID"})
		return
	}

	if err := c.learningPathService.DeletePath(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
