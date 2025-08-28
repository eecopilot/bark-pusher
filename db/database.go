package db

import (
	"bark-pusher/config"
	"bark-pusher/models"
	"log"

	// "gorm.io/driver/sqlite"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// DB 是全局的数据库连接实例
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() {
	var err error
	// 连接到 SQLite 数据库，使用配置中的路径
	DB, err = gorm.Open(sqlite.Open(config.Cfg.DatabasePath), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 自动迁移模式，会根据 models.Task 结构体自动创建或更新表结构
	err = DB.AutoMigrate(&models.Task{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}
