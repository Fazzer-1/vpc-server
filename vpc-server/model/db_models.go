package model

import "gorm.io/gorm"

// NetworkDB 数据库实体
type NetworkDB struct {
	ID          string `gorm:"primaryKey"`
	Name        string
	Description string
	CIDR        string
	Status      string
	VNI         uint32 `gorm:"uniqueIndex"`
}

// AllocatedVNIDB 已分配VNI数据库实体
type AllocatedVNIDB struct {
	gorm.Model
	VNI uint32 `gorm:"uniqueIndex"`
}

// LockedVNIDB 锁定VNI数据库实体
type LockedVNIDB struct {
	gorm.Model
	VNI uint32 `gorm:"uniqueIndex"`
}
