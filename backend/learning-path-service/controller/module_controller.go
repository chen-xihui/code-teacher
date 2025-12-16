package controller

import (
	"net/http"
	"strconv"

	"code-teacher/backend/learning-path-service/model"
	"code-teacher/backend/learning-path-service/service"

	"github.com/gin-gonic/gin"
)

// ModuleController 模块控制器
type ModuleController struct {
	moduleService service.ModuleService
}

// NewModuleController 创建模块控制器实例
func NewModuleController(moduleService service.ModuleService) *ModuleController {
	return &ModuleController{
		moduleService: moduleService,
	}
}

// CreateModule 创建模块
// @Summary 创建模块
// @Description 创建新的模块
// @Tags 模块
// @Accept json
// @Produce json
// @Param module body model.Module true "模块信息"
// @Success 201 {object} model.Module
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /modules [post]
func (c *ModuleController) CreateModule(ctx *gin.Context) {
	var module model.Module
	if err := ctx.ShouldBindJSON(&module); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.moduleService.CreateModule(&module); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, module)
}

// GetAllModules 获取所有模块
// @Summary 获取所有模块
// @Description 获取系统中所有的模块
// @Tags 模块
// @Produce json
// @Success 200 {array} model.Module
// @Failure 500 {object} map[string]string
// @Router /modules [get]
func (c *ModuleController) GetAllModules(ctx *gin.Context) {
	modules, err := c.moduleService.GetAllModules()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, modules)
}

// GetModuleByID 根据ID获取模块
// @Summary 根据ID获取模块
// @Description 根据ID获取特定的模块
// @Tags 模块
// @Produce json
// @Param id path int true "模块ID"
// @Success 200 {object} model.Module
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /modules/{id} [get]
func (c *ModuleController) GetModuleByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid module ID"})
		return
	}

	module, err := c.moduleService.GetModuleByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "module not found"})
		return
	}

	ctx.JSON(http.StatusOK, module)
}

// UpdateModule 更新模块
// @Summary 更新模块
// @Description 更新现有的模块
// @Tags 模块
// @Accept json
// @Produce json
// @Param id path int true "模块ID"
// @Param module body model.Module true "模块信息"
// @Success 200 {object} model.Module
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /modules/{id} [put]
func (c *ModuleController) UpdateModule(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid module ID"})
		return
	}

	var module model.Module
	if err := ctx.ShouldBindJSON(&module); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	module.ID = uint(id)
	if err := c.moduleService.UpdateModule(&module); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, module)
}

// DeleteModule 删除模块
// @Summary 删除模块
// @Description 删除现有的模块
// @Tags 模块
// @Param id path int true "模块ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /modules/{id} [delete]
func (c *ModuleController) DeleteModule(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid module ID"})
		return
	}

	if err := c.moduleService.DeleteModule(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
