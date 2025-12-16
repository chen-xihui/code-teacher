package model

import (
	"time"
)

// LearningPath 学习路径模型
type LearningPath struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description" gorm:"type:text"`
	Difficulty  string    `json:"difficulty" gorm:"not null"` // beginner, intermediate, advanced
	Duration    int       `json:"duration" gorm:"not null"`    // estimated duration in hours
	Modules     []Module  `json:"modules" gorm:"foreignKey:PathID"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Module 模块模型
type Module struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	PathID      uint      `json:"path_id" gorm:"not null"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description" gorm:"type:text"`
	Order       int       `json:"order" gorm:"not null"` // order in the learning path
	Content     string    `json:"content" gorm:"type:text"`
	Resources   string    `json:"resources" gorm:"type:text"` // JSON string of resources
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Progress 学习进度模型
type Progress struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	ModuleID   uint      `json:"module_id" gorm:"not null"`
	Completed  bool      `json:"completed" gorm:"not null"`
	Percentage int       `json:"percentage" gorm:"not null"` // 0-100
	StartedAt  time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// UserLearningPath 用户学习路径关联模型
type UserLearningPath struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	PathID     uint      `json:"path_id" gorm:"not null"`
	EnrolledAt time.Time `json:"enrolled_at"`
	Completed  bool      `json:"completed" gorm:"not null"`
	UpdatedAt  time.Time `json:"updated_at"`
}
