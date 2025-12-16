package migrations

import (
	"code-teacher/backend/learning-path-service/model"

	gorm "gorm.io/gorm"
)

// RunMigrations 运行数据库迁移
func RunMigrations(db *gorm.DB) error {
	// 自动迁移模型
	if err := db.AutoMigrate(
		&model.LearningPath{},
		&model.Module{},
		&model.Progress{},
		&model.UserLearningPath{},
	); err != nil {
		return err
	}

	return nil
}
