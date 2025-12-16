package service

import (
	"sync"

	"code-teacher/backend/learning-path-service/config"
	"code-teacher/backend/learning-path-service/model"

	gorm "gorm.io/gorm"
)

// LearningPathService 学习路径服务接口
type LearningPathService interface {
	CreatePath(path *model.LearningPath) error
	GetAllPaths() ([]model.LearningPath, error)
	GetPathByID(id uint) (*model.LearningPath, error)
	UpdatePath(path *model.LearningPath) error
	DeletePath(id uint) error
}

// LearningPathServiceImpl 学习路径服务实现
type LearningPathServiceImpl struct {
	db     *gorm.DB
	cfg    *config.Config
	Paths  map[uint]model.LearningPath
	Mutex  sync.Mutex
	NextID uint
}

// NewLearningPathService 创建学习路径服务实例
func NewLearningPathService(db *gorm.DB, cfg *config.Config) LearningPathService {
	return &LearningPathServiceImpl{
		db:     db,
		cfg:    cfg,
		Paths:  make(map[uint]model.LearningPath),
		Mutex:  sync.Mutex{},
		NextID: 1,
	}
}

// CreatePath 创建学习路径
func (s *LearningPathServiceImpl) CreatePath(path *model.LearningPath) error {
	if s.db != nil {
		return s.db.Create(path).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	path.ID = s.NextID
	s.Paths[path.ID] = *path
	s.NextID++

	return nil
}

// GetAllPaths 获取所有学习路径
func (s *LearningPathServiceImpl) GetAllPaths() ([]model.LearningPath, error) {
	if s.db != nil {
		var paths []model.LearningPath
		err := s.db.Preload("Modules").Find(&paths).Error
		return paths, err
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	var paths []model.LearningPath
	for _, path := range s.Paths {
		paths = append(paths, path)
	}

	return paths, nil
}

// GetPathByID 根据ID获取学习路径
func (s *LearningPathServiceImpl) GetPathByID(id uint) (*model.LearningPath, error) {
	if s.db != nil {
		var path model.LearningPath
		err := s.db.Preload("Modules").First(&path, id).Error
		return &path, err
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	path, exists := s.Paths[id]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}

	return &path, nil
}

// UpdatePath 更新学习路径
func (s *LearningPathServiceImpl) UpdatePath(path *model.LearningPath) error {
	if s.db != nil {
		return s.db.Save(path).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	_, exists := s.Paths[path.ID]
	if !exists {
		return gorm.ErrRecordNotFound
	}

	s.Paths[path.ID] = *path
	return nil
}

// DeletePath 删除学习路径
func (s *LearningPathServiceImpl) DeletePath(id uint) error {
	if s.db != nil {
		// 先删除相关模块
		if err := s.db.Where("path_id = ?", id).Delete(&model.Module{}).Error; err != nil {
			return err
		}
		// 再删除学习路径
		return s.db.Delete(&model.LearningPath{}, id).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	_, exists := s.Paths[id]
	if !exists {
		return gorm.ErrRecordNotFound
	}

	// 从内存中删除学习路径
	delete(s.Paths, id)
	return nil
}
