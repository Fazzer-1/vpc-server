package repository

import (
	"context"
	"log"
	"sync"
	"time"
	"vpc-server/db"
	"vpc-server/model"

	"gorm.io/gorm"
)

// VNIRepository VNI数据访问接口
type VNIRepository interface {
	// 已分配表操作
	ListAllocatedVNIs(ctx context.Context) ([]int, error)
	CreateAllocated(ctx context.Context, vni int, owner string) error
	DeleteAllocated(ctx context.Context, vni int) error

	// 锁定表操作
	IsLocked(ctx context.Context, vni int) (bool, error)
	Lock(ctx context.Context, vni int, reason string, ttl time.Duration) error
	Unlock(ctx context.Context, vni int) error
}

// vniRepository 实现
type vniRepository struct {
	db *gorm.DB
}

var (
	vniRepoInstance VNIRepository
	vniOnce         sync.Once
)

// GetVNIRepository 获取VNIRepository实例（延迟初始化）
func GetVNIRepository() VNIRepository {
	vniOnce.Do(func() {
		dbInstance := db.GetDB()
		if dbInstance != nil {
			vniRepoInstance = &vniRepository{db: dbInstance}
			log.Println("VNIRepository初始化完成")
		} else {
			log.Fatal("数据库连接未就绪，无法初始化VNIRepository")
		}
	})
	return vniRepoInstance
}

// ListAllocatedVNIs 获取所有已分配的 VNI
func (r *vniRepository) ListAllocatedVNIs(ctx context.Context) ([]int, error) {
	var allocated []model.AllocatedVNI
	if err := r.db.WithContext(ctx).Find(&allocated).Error; err != nil {
		return nil, err
	}
	vnis := make([]int, len(allocated))
	for i, item := range allocated {
		vnis[i] = item.VNI
	}
	return vnis, nil
}

// CreateAllocated 记录已分配的 VNI
func (r *vniRepository) CreateAllocated(ctx context.Context, vni int, owner string) error {
	return r.db.WithContext(ctx).Create(&model.AllocatedVNI{
		VNI:         vni,
		AllocatedAt: time.Now(),
		Owner:       owner,
	}).Error
}

// DeleteAllocated 释放已分配的 VNI
func (r *vniRepository) DeleteAllocated(ctx context.Context, vni int) error {
	return r.db.WithContext(ctx).Delete(&model.AllocatedVNI{}, "vni = ?", vni).Error
}

// IsLocked 检查 VNI 是否被锁定（未过期）
func (r *vniRepository) IsLocked(ctx context.Context, vni int) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.LockedVNI{}).
		Where("vni = ? AND expires_at > ?", vni, time.Now()).
		Count(&count).Error
	return count > 0, err
}

// Lock 锁定 VNI（带过期时间）
func (r *vniRepository) Lock(ctx context.Context, vni int, reason string, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)
	return r.db.WithContext(ctx).Create(&model.LockedVNI{
		VNI:       vni,
		LockedAt:  time.Now(),
		Reason:    reason,
		ExpiresAt: expiresAt,
	}).Error
}

// Unlock 解锁 VNI
func (r *vniRepository) Unlock(ctx context.Context, vni int) error {
	return r.db.WithContext(ctx).Delete(&model.LockedVNI{}, "vni = ?", vni).Error
}
