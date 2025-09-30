package model

import (
	"time"

	"gorm.io/gorm"
)

// LockedVNI VNI 锁定表模型（数据库映射）
type LockedVNI struct {
	VNI       int            `gorm:"primaryKey;column:vni" json:"vni"`
	LockedAt  time.Time      `gorm:"column:locked_at" json:"locked_at"`
	Reason    string         `gorm:"column:reason;size:128" json:"reason"`
	ExpiresAt time.Time      `gorm:"column:expires_at" json:"expires_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (LockedVNI) TableName() string {
	return "locked_vnis"
}
