package service

import (
	"context"
	"fmt"

	"code-teacher/backend/practice-environment-service/config"
	"code-teacher/backend/practice-environment-service/docker"
	"code-teacher/backend/practice-environment-service/model"

	gorm "gorm.io/gorm"
)

// PracticeEnvironmentService 实践环境服务接口
type PracticeEnvironmentService interface {
	CreateEnvironment(ctx context.Context, env *model.PracticeEnvironment) error
	GetEnvironmentByID(ctx context.Context, id uint) (*model.PracticeEnvironment, error)
	GetAllEnvironments(ctx context.Context) ([]model.PracticeEnvironment, error)
	GetEnvironmentsByUserID(ctx context.Context, userID uint) ([]model.PracticeEnvironment, error)
	DeleteEnvironment(ctx context.Context, id uint) error
	StartEnvironment(ctx context.Context, id uint) error
	StopEnvironment(ctx context.Context, id uint) error
	GetEnvironmentStatus(ctx context.Context, id uint) (string, error)
}

// PracticeEnvironmentServiceImpl 实践环境服务实现
type PracticeEnvironmentServiceImpl struct {
	db     *gorm.DB
	cfg    *config.Config
	docker docker.DockerClient
}

// NewPracticeEnvironmentService 创建实践环境服务实例
func NewPracticeEnvironmentService(db *gorm.DB, cfg *config.Config, docker docker.DockerClient) PracticeEnvironmentService {
	return &PracticeEnvironmentServiceImpl{
		db:     db,
		cfg:    cfg,
		docker: docker,
	}
}

// CreateEnvironment 创建实践环境
func (s *PracticeEnvironmentServiceImpl) CreateEnvironment(ctx context.Context, env *model.PracticeEnvironment) error {
	// 从数据库中获取模板
	var template model.PracticeTemplate
	err := s.db.Where("template_id = ?", env.TemplateID).First(&template).Error
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	// 设置环境描述
	env.Description = template.Description

	// 创建环境
	err = s.db.Create(env).Error
	if err != nil {
		return fmt.Errorf("failed to create environment: %w", err)
	}

	// 创建容器
	containerName := fmt.Sprintf("env_%d_container", env.ID)
	containerID, err := s.docker.CreateContainer(ctx, template.DockerImage, containerName, []string{"8080:80/tcp"})
	if err != nil {
		// 更新环境状态为失败
		s.db.Model(env).Update("status", "failed")
		return fmt.Errorf("failed to create container: %w", err)
	}

	// 创建容器记录
	container := &model.Container{
		Name:          containerName,
		ContainerID:   containerID,
		Image:         template.DockerImage,
		Status:        "created",
		EnvironmentID: env.ID,
	}

	err = s.db.Create(container).Error
	if err != nil {
		// 更新环境状态为失败
		s.db.Model(env).Update("status", "failed")
		return fmt.Errorf("failed to save container record: %w", err)
	}

	// 添加端口映射
	port := &model.ContainerPort{
		ContainerID:   container.ID,
		HostPort:      8080,
		ContainerPort: 80,
		Protocol:      "tcp",
	}

	err = s.db.Create(port).Error
	if err != nil {
		// 更新环境状态为失败
		s.db.Model(env).Update("status", "failed")
		return fmt.Errorf("failed to save port mapping: %w", err)
	}

	// 更新环境状态为就绪
	env.Status = "ready"
	err = s.db.Save(env).Error
	if err != nil {
		return fmt.Errorf("failed to update environment status: %w", err)
	}

	return nil
}

// GetEnvironmentByID 根据ID获取实践环境
func (s *PracticeEnvironmentServiceImpl) GetEnvironmentByID(ctx context.Context, id uint) (*model.PracticeEnvironment, error) {
	var env model.PracticeEnvironment
	err := s.db.Preload("Containers").Preload("Containers.Ports").First(&env, id).Error
	if err != nil {
		return nil, fmt.Errorf("environment not found: %w", err)
	}

	return &env, nil
}

// GetAllEnvironments 获取所有实践环境
func (s *PracticeEnvironmentServiceImpl) GetAllEnvironments(ctx context.Context) ([]model.PracticeEnvironment, error) {
	var envs []model.PracticeEnvironment
	err := s.db.Preload("Containers").Preload("Containers.Ports").Find(&envs).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get environments: %w", err)
	}

	return envs, nil
}

// GetEnvironmentsByUserID 根据用户ID获取实践环境
func (s *PracticeEnvironmentServiceImpl) GetEnvironmentsByUserID(ctx context.Context, userID uint) ([]model.PracticeEnvironment, error) {
	var envs []model.PracticeEnvironment
	err := s.db.Preload("Containers").Preload("Containers.Ports").Where("user_id = ?", userID).Find(&envs).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get environments: %w", err)
	}

	return envs, nil
}

// DeleteEnvironment 删除实践环境
func (s *PracticeEnvironmentServiceImpl) DeleteEnvironment(ctx context.Context, id uint) error {
	// 获取环境
	env, err := s.GetEnvironmentByID(ctx, id)
	if err != nil {
		return err
	}

	// 停止并删除所有容器
	for _, container := range env.Containers {
		// 停止容器
		containerErr := s.docker.StopContainer(ctx, container.ContainerID)
		if containerErr != nil {
			// 记录错误但继续执行
			fmt.Printf("failed to stop container %s: %v\n", container.ContainerID, containerErr)
		}

		// 删除容器
		containerErr = s.docker.RemoveContainer(ctx, container.ContainerID)
		if containerErr != nil {
			// 记录错误但继续执行
			fmt.Printf("failed to remove container %s: %v\n", container.ContainerID, containerErr)
		}

		// 删除端口映射
		containerErr = s.db.Where("container_id = ?", container.ID).Delete(&model.ContainerPort{}).Error
		if containerErr != nil {
			fmt.Printf("failed to delete port mappings for container %d: %v\n", container.ID, containerErr)
		}

		// 删除容器记录
		containerErr = s.db.Delete(&container).Error
		if containerErr != nil {
			fmt.Printf("failed to delete container record %d: %v\n", container.ID, containerErr)
		}
	}

	// 删除环境
	err = s.db.Delete(&model.PracticeEnvironment{}, id).Error
	if err != nil {
		return fmt.Errorf("failed to delete environment: %w", err)
	}

	return nil
}

// StartEnvironment 启动实践环境
func (s *PracticeEnvironmentServiceImpl) StartEnvironment(ctx context.Context, id uint) error {
	// 获取环境
	env, err := s.GetEnvironmentByID(ctx, id)
	if err != nil {
		return err
	}

	// 更新环境状态为启动中
	env.Status = "starting"
	err = s.db.Save(env).Error
	if err != nil {
		return fmt.Errorf("failed to update environment status: %w", err)
	}

	// 启动所有容器
	for _, container := range env.Containers {
		containerErr := s.docker.StartContainer(ctx, container.ContainerID)
		if containerErr != nil {
			// 更新环境状态为失败
			s.db.Model(env).Update("status", "failed")
			return fmt.Errorf("failed to start container %s: %w", container.ContainerID, containerErr)
		}

		// 更新容器状态
		container.Status = "running"
		containerErr = s.db.Save(&container).Error
		if containerErr != nil {
			// 记录错误但继续执行
			fmt.Printf("failed to update container status: %v\n", containerErr)
		}
	}

	// 更新环境状态为运行中
	env.Status = "running"
	err = s.db.Save(env).Error
	if err != nil {
		return fmt.Errorf("failed to update environment status: %w", err)
	}

	return nil
}

// StopEnvironment 停止实践环境
func (s *PracticeEnvironmentServiceImpl) StopEnvironment(ctx context.Context, id uint) error {
	// 获取环境
	env, err := s.GetEnvironmentByID(ctx, id)
	if err != nil {
		return err
	}

	// 更新环境状态为停止中
	env.Status = "stopping"
	err = s.db.Save(env).Error
	if err != nil {
		return fmt.Errorf("failed to update environment status: %w", err)
	}

	// 停止所有容器
	for _, container := range env.Containers {
		containerErr := s.docker.StopContainer(ctx, container.ContainerID)
		if containerErr != nil {
			// 记录错误但继续执行
			fmt.Printf("failed to stop container %s: %v\n", container.ContainerID, containerErr)
		}

		// 更新容器状态
		container.Status = "stopped"
		containerErr = s.db.Save(&container).Error
		if containerErr != nil {
			// 记录错误但继续执行
			fmt.Printf("failed to update container status: %v\n", containerErr)
		}
	}

	// 更新环境状态为已停止
	env.Status = "stopped"
	err = s.db.Save(env).Error
	if err != nil {
		return fmt.Errorf("failed to update environment status: %w", err)
	}

	return nil
}

// GetEnvironmentStatus 获取实践环境状态
func (s *PracticeEnvironmentServiceImpl) GetEnvironmentStatus(ctx context.Context, id uint) (string, error) {
	// 获取环境
	env, err := s.GetEnvironmentByID(ctx, id)
	if err != nil {
		return "", err
	}

	// 如果环境不是运行状态，直接返回
	if env.Status != "running" {
		return env.Status, nil
	}

	// 检查所有容器状态
	allRunning := true
	for _, container := range env.Containers {
		status, containerErr := s.docker.GetContainerStatus(ctx, container.ContainerID)
		if containerErr != nil {
			// 容器可能已经被删除
			allRunning = false
			break
		}

		if status != "running" {
			allRunning = false
			break
		}
	}

	// 更新环境状态
	if !allRunning {
		env.Status = "stopped"
		err = s.db.Save(env).Error
		if err != nil {
			// 记录错误但返回当前状态
			fmt.Printf("failed to update environment status: %v\n", err)
		}
		return "stopped", nil
	}

	return "running", nil
}
