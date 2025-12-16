package model

import (
	"time"
)

// PracticeEnvironment 实践环境模型
type PracticeEnvironment struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:255;not null"`
	Description string    `json:"description" gorm:"type:text"`
	TemplateID  string    `json:"template_id" gorm:"size:255;not null"`
	Status      string    `json:"status" gorm:"size:50;default:'created'"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	UserID      uint      `json:"user_id" gorm:"not null"`
	Containers  []Container `json:"containers" gorm:"foreignKey:EnvironmentID"`
}

// Container 容器模型
type Container struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name" gorm:"size:255;not null"`
	ContainerID   string    `json:"container_id" gorm:"size:255"`
	Image         string    `json:"image" gorm:"size:255;not null"`
	Status        string    `json:"status" gorm:"size:50;default:'created'"`
	EnvironmentID uint      `json:"environment_id" gorm:"not null"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	Ports         []ContainerPort `json:"ports" gorm:"foreignKey:ContainerID"`
}

// ContainerPort 容器端口映射模型
type ContainerPort struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	ContainerID uint   `json:"container_id" gorm:"not null"`
	HostPort    int    `json:"host_port" gorm:"not null"`
	ContainerPort int    `json:"container_port" gorm:"not null"`
	Protocol    string `json:"protocol" gorm:"size:10;default:'tcp'"`
}

// PracticeTemplate 实践模板模型
type PracticeTemplate struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:255;not null"`
	Description string    `json:"description" gorm:"type:text"`
	TemplateID  string    `json:"template_id" gorm:"size:255;uniqueIndex;not null"`
	DockerImage string    `json:"docker_image" gorm:"size:255;not null"`
	Ports       string    `json:"ports" gorm:"type:text"` // JSON格式的端口映射
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// EnvironmentRequest 创建实践环境请求
type EnvironmentRequest struct {
	Name       string `json:"name" binding:"required"`
	TemplateID string `json:"template_id" binding:"required"`
	UserID     uint   `json:"user_id" binding:"required"`
}

// EnvironmentResponse 实践环境响应
type EnvironmentResponse struct {
	ID          uint        `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	TemplateID  string      `json:"template_id"`
	Status      string      `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	UserID      uint        `json:"user_id"`
	Containers  []Container `json:"containers"`
}