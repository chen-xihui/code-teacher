package service

import (
	"sync"
	"time"

	"code-teacher/backend/learning-path-service/config"
	"code-teacher/backend/learning-path-service/model"

	gorm "gorm.io/gorm"
)

// ProgressService 进度服务接口
type ProgressService interface {
	UpdateProgress(progress *model.Progress) error
	GetUserProgress(userID uint) ([]model.Progress, error)
	GetUserPathProgress(userID, pathID uint) ([]model.Progress, error)
	GetModuleProgress(userID, moduleID uint) (*model.Progress, error)
	MarkModuleAsCompleted(userID, moduleID uint) error
	MarkModuleAsStarted(userID, moduleID uint) error
}

// ProgressServiceImpl 进度服务实现
type ProgressServiceImpl struct {
	db       *gorm.DB
	cfg      *config.Config
	Progress map[uint]model.Progress
	Mutex    sync.Mutex
	NextID   uint
}

// NewProgressService 创建进度服务实例
func NewProgressService(db *gorm.DB, cfg *config.Config) ProgressService {
	return &ProgressServiceImpl{
		db:       db,
		cfg:      cfg,
		Progress: make(map[uint]model.Progress),
		Mutex:    sync.Mutex{},
		NextID:   1,
	}
}

// UpdateProgress 更新学习进度
func (s *ProgressServiceImpl) UpdateProgress(progress *model.Progress) error {
	if s.db != nil {
		// 检查是否已存在进度记录
		var existingProgress model.Progress
		result := s.db.Where("user_id = ? AND module_id = ?", progress.UserID, progress.ModuleID).First(&existingProgress)

		if result.Error != nil {
			// 记录不存在，创建新记录
			progress.StartedAt = time.Now()
			return s.db.Create(progress).Error
		}

		// 记录存在，更新记录
		progress.ID = existingProgress.ID
		progress.StartedAt = existingProgress.StartedAt

		// 如果标记为完成，设置完成时间
		if progress.Completed && !existingProgress.Completed {
			now := time.Now()
			progress.CompletedAt = &now
		}

		return s.db.Save(progress).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// 检查是否已存在进度记录
	var existingProgress *model.Progress
	for _, p := range s.Progress {
		if p.UserID == progress.UserID && p.ModuleID == progress.ModuleID {
			existingProgress = &p
			break
		}
	}

	if existingProgress != nil {
		// 更新现有记录
		progress.ID = existingProgress.ID
		s.Progress[progress.ID] = *progress
	} else {
		// 创建新记录
		progress.ID = s.NextID
		s.Progress[progress.ID] = *progress
		s.NextID++
	}

	return nil
}

// GetUserProgress 获取用户所有学习进度
func (s *ProgressServiceImpl) GetUserProgress(userID uint) ([]model.Progress, error) {
	var progresses []model.Progress
	err := s.db.Where("user_id = ?", userID).Find(&progresses).Error
	return progresses, err
}

// GetUserPathProgress 获取用户在特定路径上的学习进度
func (s *ProgressServiceImpl) GetUserPathProgress(userID, pathID uint) ([]model.Progress, error) {
	var progresses []model.Progress
	err := s.db.Joins("JOIN modules ON modules.id = progress.module_id").Where("progress.user_id = ? AND modules.path_id = ?", userID, pathID).Find(&progresses).Error
	return progresses, err
}

// GetModuleProgress 获取用户在特定模块上的学习进度
func (s *ProgressServiceImpl) GetModuleProgress(userID, moduleID uint) (*model.Progress, error) {
	if s.db != nil {
		var progress model.Progress
		err := s.db.Where("user_id = ? AND module_id = ?", userID, moduleID).First(&progress).Error
		return &progress, err
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	for _, p := range s.Progress {
		if p.UserID == userID && p.ModuleID == moduleID {
			return &p, nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

// MarkModuleAsCompleted 将模块标记为已完成
func (s *ProgressServiceImpl) MarkModuleAsCompleted(userID, moduleID uint) error {
	if s.db != nil {
		var progress model.Progress
		result := s.db.Where("user_id = ? AND module_id = ?", userID, moduleID).First(&progress)

		now := time.Now()
		if result.Error != nil {
			// 创建新的完成记录
			progress = model.Progress{
				UserID:      userID,
				ModuleID:    moduleID,
				Completed:   true,
				Percentage:  100,
				StartedAt:   now,
				CompletedAt: &now,
			}
			return s.db.Create(&progress).Error
		}

		// 更新现有记录
		progress.Completed = true
		progress.Percentage = 100
		progress.CompletedAt = &now
		return s.db.Save(&progress).Error
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// 检查是否已存在进度记录
	var existingProgress *model.Progress
	for _, p := range s.Progress {
		if p.UserID == userID && p.ModuleID == moduleID {
			existingProgress = &p
			break
		}
	}

	now := time.Now()
	progress := model.Progress{
		UserID:      userID,
		ModuleID:    moduleID,
		Completed:   true,
		Percentage:  100,
		StartedAt:   now,
		CompletedAt: &now,
	}

	if existingProgress != nil {
		// 更新现有记录
		progress.ID = existingProgress.ID
		s.Progress[progress.ID] = progress
	} else {
		// 创建新记录
		progress.ID = s.NextID
		s.Progress[progress.ID] = progress
		s.NextID++
	}

	return nil
}

// MarkModuleAsStarted 将模块标记为已开始
func (s *ProgressServiceImpl) MarkModuleAsStarted(userID, moduleID uint) error {
	if s.db != nil {
		var progress model.Progress
		result := s.db.Where("user_id = ? AND module_id = ?", userID, moduleID).First(&progress)

		now := time.Now()
		if result.Error != nil {
			// 创建新的开始记录
			progress = model.Progress{
				UserID:     userID,
				ModuleID:   moduleID,
				Completed:  false,
				Percentage: 0,
				StartedAt:  now,
			}
			return s.db.Create(&progress).Error
		}

		return nil
	}

	// 使用内存存储
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	// 检查是否已存在进度记录
	var existingProgress *model.Progress
	for _, p := range s.Progress {
		if p.UserID == userID && p.ModuleID == moduleID {
			existingProgress = &p
			break
		}
	}

	now := time.Now()
	progress := model.Progress{
		UserID:     userID,
		ModuleID:   moduleID,
		Completed:  false,
		Percentage: 0,
		StartedAt:  now,
	}

	if existingProgress != nil {
		// 更新现有记录
		progress.ID = existingProgress.ID
		s.Progress[progress.ID] = progress
	} else {
		// 创建新记录
		progress.ID = s.NextID
		s.Progress[progress.ID] = progress
		s.NextID++
	}

	return nil
}
