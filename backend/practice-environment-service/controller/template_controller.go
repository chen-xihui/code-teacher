package controller

import (
	"net/http"
	"strconv"

	"code-teacher/backend/practice-environment-service/model"
	"code-teacher/backend/practice-environment-service/service"

	"github.com/gin-gonic/gin"
)

// TemplateController 模板控制器
type TemplateController struct {
	service service.TemplateService
}

// NewTemplateController 创建模板控制器
func NewTemplateController(service service.TemplateService) *TemplateController {
	return &TemplateController{
		service: service,
	}
}

// CreateTemplate 创建模板
func (c *TemplateController) CreateTemplate(ctx *gin.Context) {
	// 定义请求结构体
	type TemplateRequest struct {
		TemplateID  string `json:"template_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		DockerImage string `json:"docker_image" binding:"required"`
		Ports       string `json:"ports"`
	}

	var req TemplateRequest

	// 绑定请求参数
	if bindErr := ctx.ShouldBindJSON(&req); bindErr != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": bindErr.Error()})
		return
	}

	// 创建模板
	template := &model.PracticeTemplate{
		TemplateID:  req.TemplateID,
		Name:        req.Name,
		Description: req.Description,
		DockerImage: req.DockerImage,
		Ports:       req.Ports,
	}

	err := c.service.CreateTemplate(ctx.Request.Context(), template)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, template)
}

// GetAllTemplates 获取所有模板
func (c *TemplateController) GetAllTemplates(ctx *gin.Context) {
	// 获取所有模板
	templates, err := c.service.GetAllTemplates(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, templates)
}

// GetTemplateByID 根据ID获取模板
func (c *TemplateController) GetTemplateByID(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid template ID"})
		return
	}

	// 获取模板
	template, err := c.service.GetTemplateByID(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, template)
}

// GetTemplateByTemplateID 根据模板ID获取模板
func (c *TemplateController) GetTemplateByTemplateID(ctx *gin.Context) {
	// 解析模板ID参数
	templateID := ctx.Param("template_id")

	// 获取模板
	template, err := c.service.GetTemplateByTemplateID(ctx.Request.Context(), templateID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, template)
}

// UpdateTemplate 更新模板
func (c *TemplateController) UpdateTemplate(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid template ID"})
		return
	}

	// 定义请求结构体
	type TemplateRequest struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		DockerImage string `json:"docker_image"`
		Ports       string `json:"ports"`
	}

	var req TemplateRequest

	// 绑定请求参数
	if bindErr := ctx.ShouldBindJSON(&req); bindErr != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": bindErr.Error()})
		return
	}

	// 获取现有模板
	template, err := c.service.GetTemplateByID(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 更新模板字段
	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Description != "" {
		template.Description = req.Description
	}
	if req.DockerImage != "" {
		template.DockerImage = req.DockerImage
	}
	if req.Ports != "" {
		template.Ports = req.Ports
	}

	err = c.service.UpdateTemplate(ctx.Request.Context(), template)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, template)
}

// DeleteTemplate 删除模板
func (c *TemplateController) DeleteTemplate(ctx *gin.Context) {
	// 解析ID参数
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid template ID"})
		return
	}

	// 删除模板
	err = c.service.DeleteTemplate(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "template deleted successfully"})
}
