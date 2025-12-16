package service

import (
	"context"

	"code-teacher/backend/practice-environment-service/config"
	"code-teacher/backend/practice-environment-service/model"

	gorm "gorm.io/gorm"
)

// TemplateService 模板服务接口
type TemplateService interface {
	CreateTemplate(ctx context.Context, template *model.PracticeTemplate) error
	GetAllTemplates(ctx context.Context) ([]model.PracticeTemplate, error)
	GetTemplateByID(ctx context.Context, id uint) (*model.PracticeTemplate, error)
	GetTemplateByTemplateID(ctx context.Context, templateID string) (*model.PracticeTemplate, error)
	UpdateTemplate(ctx context.Context, template *model.PracticeTemplate) error
	DeleteTemplate(ctx context.Context, id uint) error
}

// TemplateServiceImpl 模板服务实现
type TemplateServiceImpl struct {
	db  *gorm.DB
	cfg *config.Config
}

// NewTemplateService 创建模板服务实例
func NewTemplateService(db *gorm.DB, cfg *config.Config) TemplateService {
	return &TemplateServiceImpl{
		db:  db,
		cfg: cfg,
	}
}

// CreateTemplate 创建模板
func (s *TemplateServiceImpl) CreateTemplate(ctx context.Context, template *model.PracticeTemplate) error {
	return s.db.Create(template).Error
}

// GetAllTemplates 获取所有模板
func (s *TemplateServiceImpl) GetAllTemplates(ctx context.Context) ([]model.PracticeTemplate, error) {
	var templates []model.PracticeTemplate
	err := s.db.Find(&templates).Error
	return templates, err
}

// GetTemplateByID 根据ID获取模板
func (s *TemplateServiceImpl) GetTemplateByID(ctx context.Context, id uint) (*model.PracticeTemplate, error) {
	var template model.PracticeTemplate
	err := s.db.First(&template, id).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// GetTemplateByTemplateID 根据TemplateID获取模板
func (s *TemplateServiceImpl) GetTemplateByTemplateID(ctx context.Context, templateID string) (*model.PracticeTemplate, error) {
	var template model.PracticeTemplate
	err := s.db.Where("template_id = ?", templateID).First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// UpdateTemplate 更新模板
func (s *TemplateServiceImpl) UpdateTemplate(ctx context.Context, template *model.PracticeTemplate) error {
	return s.db.Save(template).Error
}

// DeleteTemplate 删除模板
func (s *TemplateServiceImpl) DeleteTemplate(ctx context.Context, id uint) error {
	return s.db.Delete(&model.PracticeTemplate{}, id).Error
}