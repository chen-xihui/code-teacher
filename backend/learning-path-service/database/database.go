package database

import (
	"fmt"
	"log"

	"code-teacher/backend/learning-path-service/config"

	_ "github.com/mattn/go-sqlite3"
	"gorm.io/driver/postgres"
	_ "gorm.io/driver/postgres"
	sqlite "gorm.io/driver/sqlite"
	gorm "gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB 创建数据库连接
func NewDB(cfg *config.Config) (*gorm.DB, error) {
	var dsn string
	var err error
	var db *gorm.DB

	switch cfg.DatabaseConfig.Driver {
	case "postgres":
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			cfg.DatabaseConfig.Host,
			cfg.DatabaseConfig.Port,
			cfg.DatabaseConfig.User,
			cfg.DatabaseConfig.Password,
			cfg.DatabaseConfig.DBName,
		)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})

	case "sqlite":
		dsn = cfg.DatabaseConfig.DBName
		db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})

	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.DatabaseConfig.Driver)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get DB instance: %v", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(300)

	log.Println("Database connected successfully")
	return db, nil
}
