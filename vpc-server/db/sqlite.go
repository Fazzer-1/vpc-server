package db

import (
	"log"
	"sync"
	"vpc-server/config"
	"vpc-server/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	dbInstance *gorm.DB
	once       sync.Once
)

// GetDB 获取数据库实例（延迟初始化）
func GetDB() *gorm.DB {
	once.Do(func() {
		cfg := config.GetConfig()

		var err error
		dbInstance, err = gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{})
		if err != nil {
			log.Fatalf("数据库连接失败: %v", err)
		}

		// 自动迁移数据表
		if err := dbInstance.AutoMigrate(
			&model.NetworkDB{},
			&model.AllocatedVNI{},
			&model.LockedVNI{},
		); err != nil {
			log.Fatalf("数据表迁移失败: %v", err)
		}

		log.Println("数据库连接初始化完成")
	})
	return dbInstance
}
