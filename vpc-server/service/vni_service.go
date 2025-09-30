package service

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
	"vpc-server/repository"
)

// VNI 范围常量
const (
	MinVNI     = 1
	MaxVNI     = 10000
	bitmapSize = (MaxVNI - MinVNI + 1 + 7) / 8 // 10000 bits = 1250 bytes
)

// VNIService VNI业务逻辑接口
type VNIService interface {
	Init(ctx context.Context) error // 初始化（加载已分配 VNI 到 bitmap）
	AllocateVNI() (uint32, error)
	ReleaseVNI(vni uint32) error
	ListAllocatedVNIs() ([]interface{}, error)
}

// vniService 实现
type vniService struct {
	repo   repository.VNIRepository
	bitmap []byte // 内存 bitmap（1:已分配，0:未分配）
	mu     sync.Mutex
}

var VniServiceInstance VNIService

// init 初始化VNIService
func init() {
	repo := repository.GetVNIRepository()
	if repo != nil {
		vniServiceInstance := &vniService{
			repo:   repo,
			bitmap: make([]byte, bitmapSize),
		}
		ctx := context.Background()
		vniServiceInstance.Init(ctx)
		VniServiceInstance = vniServiceInstance
		log.Println("VNIService初始化完成")
	} else {
		log.Fatal("VNIRepository未就绪，无法初始化VNIService")
	}
}

// Init 从数据库加载已分配 VNI 到 bitmap
func (s *vniService) Init(ctx context.Context) error {
	vnis, err := s.repo.ListAllocatedVNIs(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// 初始化 bitmap
	for _, vni := range vnis {
		if err := s.setAllocated(vni); err != nil {
			return err
		}
	}
	return nil
}

// AllocateVNI 分配VNI
func (s *vniService) AllocateVNI() (uint32, error) {
	ctx := context.Background()
	s.mu.Lock()
	defer s.mu.Unlock()

	// 扫描 VNI 范围
	for vni := MinVNI; vni <= MaxVNI; vni++ {
		// 检查是否已分配（bitmap）
		if allocated, err := s.isAllocated(vni); err != nil || allocated {
			continue
		}

		// 检查是否被锁定（数据库）
		locked, err := s.repo.IsLocked(ctx, vni)
		if err != nil || locked {
			continue
		}

		// 临时锁定（10秒过期，防止死锁）
		if err := s.repo.Lock(ctx, vni, "allocating", 10*time.Second); err != nil {
			return 0, err
		}

		// 标记为已分配（更新 bitmap）
		if err := s.setAllocated(vni); err != nil {
			s.repo.Unlock(ctx, vni) // 回滚锁定
			return 0, err
		}

		// 写入已分配表
		if err := s.repo.CreateAllocated(ctx, vni, "system"); err != nil {
			s.clearAllocated(vni)   // 回滚 bitmap
			s.repo.Unlock(ctx, vni) // 回滚锁定
			return 0, err
		}

		// 分配成功，解锁
		s.repo.Unlock(ctx, vni)
		return uint32(vni), nil
	}

	return 0, errors.New("no available VNI")
}

// ReleaseVNI 释放VNI
func (s *vniService) ReleaseVNI(vni uint32) error {
	ctx := context.Background()
	s.mu.Lock()
	defer s.mu.Unlock()

	vniInt := int(vni)

	// 检查是否在合法范围
	if vniInt < MinVNI || vniInt > MaxVNI {
		return errors.New("invalid VNI")
	}

	// 检查是否已分配
	if allocated, err := s.isAllocated(vniInt); err != nil || !allocated {
		return errors.New("VNI not allocated")
	}

	// 从数据库删除
	if err := s.repo.DeleteAllocated(ctx, vniInt); err != nil {
		return err
	}

	// 清除 bitmap 标记
	return s.clearAllocated(vniInt)
}

// ListAllocatedVNIs 获取已分配的VNI列表
func (s *vniService) ListAllocatedVNIs() ([]interface{}, error) {
	ctx := context.Background()
	vnis, err := s.repo.ListAllocatedVNIs(ctx)
	if err != nil {
		return nil, err
	}

	// 转换为interface{}切片
	result := make([]interface{}, len(vnis))
	for i, vni := range vnis {
		result[i] = vni
	}
	return result, nil
}

// bitmap 辅助方法
func (s *vniService) isAllocated(vni int) (bool, error) {
	idx := vni - MinVNI
	if idx < 0 || idx >= (MaxVNI-MinVNI+1) {
		return false, errors.New("VNI out of range")
	}
	byteIdx := idx / 8
	bitPos := idx % 8
	return (s.bitmap[byteIdx] & (1 << bitPos)) != 0, nil
}

func (s *vniService) setAllocated(vni int) error {
	idx := vni - MinVNI
	if idx < 0 || idx >= (MaxVNI-MinVNI+1) {
		return errors.New("VNI out of range")
	}
	byteIdx := idx / 8
	bitPos := idx % 8
	s.bitmap[byteIdx] |= (1 << bitPos)
	return nil
}

func (s *vniService) clearAllocated(vni int) error {
	idx := vni - MinVNI
	if idx < 0 || idx >= (MaxVNI-MinVNI+1) {
		return errors.New("VNI out of range")
	}
	byteIdx := idx / 8
	bitPos := idx % 8
	s.bitmap[byteIdx] &^= (1 << bitPos)
	return nil
}
