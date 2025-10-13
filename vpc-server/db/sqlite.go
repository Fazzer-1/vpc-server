package db

import (
	"log"
	"vpc-server/config"
	"vpc-server/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	DbInstance *gorm.DB
)

func init() {
	cfg := config.GetConfig()
	var err error
	DbInstance, err = gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	// 自动迁移数据表
	if err := DbInstance.AutoMigrate(
		&model.NetworkDB{},
		&model.AllocatedVNI{},
		&model.LockedVNI{},
		&model.Subnet{},
	); err != nil {
		log.Fatalf("数据表迁移失败: %v", err)
	}
	log.Println("数据库连接初始化完成")
}
