package model

import (
	"time"

	"gorm.io/gorm"
)

// AllocatedVNI 已分配 VNI 表模型（数据库映射）
type AllocatedVNI struct {
	VNI         int            `gorm:"primaryKey;column:vni" json:"vni"`
	AllocatedAt time.Time      `gorm:"column:allocated_at" json:"allocated_at"`
	Owner       string         `gorm:"column:owner;size:64" json:"owner"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"` // 软删除
}

// TableName 指定表名
func (AllocatedVNI) TableName() string {
	return "allocated_vnis"
}
