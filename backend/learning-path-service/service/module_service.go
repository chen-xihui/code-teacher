package service

import (
	"sync"

	"code-teacher/backend/learning-path-service/config"
	"code-teacher/backend/learning-path-service/model"

	gorm "gorm.io/gorm"
)

// ModuleService 模块服务接口
type ModuleService interface {
	CreateModule(module *model.Module) error
	GetAllModules() ([]model.Module, error)
	GetModuleByID(id uint) (*model.Module, error)
	GetModulesByPathID(pathID uint) ([]model.Module, error)
	UpdateModule(module *model.Module) error
	DeleteModule(id uint) error
}

// ModuleServiceImpl 模块服务实现
type ModuleServiceImpl struct {
	db      *gorm.DB
	cfg     *config.Config
	Modules map[uint]model.Module
	Mutex   sync.Mutex
	NextID  uint
}

// NewModuleService 创建模块服务实例
func NewModuleService(db *gorm.DB, cfg *config.Config) ModuleService {
	return &ModuleServiceImpl{
		db:      db,
		cfg:     cfg,
		Modules: make(map[uint]model.Module),
		Mutex:   sync.Mutex{},
		NextID:  1,
	}
}

// CreateModule 创建模块
func (s *ModuleServiceImpl) CreateModule(module *model.Module) error {
	if s.db != nil {
		return s.db.Create(module).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	module.ID = s.NextID
	s.Modules[module.ID] = *module
	s.NextID++

	return nil
}

// GetAllModules 获取所有模块
func (s *ModuleServiceImpl) GetAllModules() ([]model.Module, error) {
	if s.db != nil {
		var modules []model.Module
		err := s.db.Find(&modules).Error
		return modules, err
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	var modules []model.Module
	for _, module := range s.Modules {
		modules = append(modules, module)
	}

	return modules, nil
}

// GetModuleByID 根据ID获取模块
func (s *ModuleServiceImpl) GetModuleByID(id uint) (*model.Module, error) {
	if s.db != nil {
		var module model.Module
		err := s.db.First(&module, id).Error
		return &module, err
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	module, exists := s.Modules[id]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}

	return &module, nil
}

// GetModulesByPathID 根据路径ID获取模块
func (s *ModuleServiceImpl) GetModulesByPathID(pathID uint) ([]model.Module, error) {
	if s.db != nil {
		var modules []model.Module
		err := s.db.Where("path_id = ?", pathID).Order("order").Find(&modules).Error
		return modules, err
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	var modules []model.Module
	for _, module := range s.Modules {
		if module.PathID == pathID {
			modules = append(modules, module)
		}
	}

	return modules, nil
}

// UpdateModule 更新模块
func (s *ModuleServiceImpl) UpdateModule(module *model.Module) error {
	if s.db != nil {
		return s.db.Save(module).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	_, exists := s.Modules[module.ID]
	if !exists {
		return gorm.ErrRecordNotFound
	}

	s.Modules[module.ID] = *module
	return nil
}

// DeleteModule 删除模块
func (s *ModuleServiceImpl) DeleteModule(id uint) error {
	if s.db != nil {
		return s.db.Delete(&model.Module{}, id).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	_, exists := s.Modules[id]
	if !exists {
		return gorm.ErrRecordNotFound
	}

	// 从内存中删除模块
	delete(s.Modules, id)
	return nil
}
