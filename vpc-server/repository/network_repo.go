package repository

import (
	"log"
	"sync"
	"vpc-server/db"
	"vpc-server/model"

	"gorm.io/gorm"
)

// NetworkRepository 数据访问接口
type NetworkRepository interface {
	CreateNetwork(network *model.Network) error
	GetNetwork(id string) (*model.Network, error)
	ListNetworks() ([]model.Network, error)
	UpdateNetwork(id string, network *model.Network) error
	DeleteNetwork(id string) error
}

// networkRepository 实现
type networkRepository struct {
	db *gorm.DB
}

var (
	networkRepoInstance NetworkRepository
	repoOnce            sync.Once
)

// GetNetworkRepository 获取NetworkRepository实例（延迟初始化）
func GetNetworkRepository() NetworkRepository {
	repoOnce.Do(func() {
		dbInstance := db.GetDB()
		if dbInstance != nil {
			networkRepoInstance = &networkRepository{db: dbInstance}
			log.Println("NetworkRepository初始化完成")
		} else {
			log.Fatal("数据库连接未就绪，无法初始化NetworkRepository")
		}
	})
	return networkRepoInstance
}

// CreateNetwork 创建网络
func (r *networkRepository) CreateNetwork(network *model.Network) error {

	dbNetwork := model.NetworkDB{
		ID:          network.ID,
		Name:        network.Name,
		Description: network.Description,
		CIDR:        network.CIDR,
		Status:      network.Status,
		VNI:         network.Vni,
	}

	return r.db.Create(&dbNetwork).Error
}

// GetNetwork 按ID查询网络
func (r *networkRepository) GetNetwork(id string) (*model.Network, error) {
	var dbNetwork model.NetworkDB
	result := r.db.First(&dbNetwork, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &model.Network{
		ID:          dbNetwork.ID,
		Name:        dbNetwork.Name,
		Description: dbNetwork.Description,
		CIDR:        dbNetwork.CIDR,
		Status:      dbNetwork.Status,
		Vni:         dbNetwork.VNI,
	}, nil
}

// ListNetworks 查询所有网络
func (r *networkRepository) ListNetworks() ([]model.Network, error) {
	var dbNetworks []model.NetworkDB
	result := r.db.Find(&dbNetworks)
	if result.Error != nil {
		return nil, result.Error
	}

	networks := make([]model.Network, len(dbNetworks))
	for i, dbNetwork := range dbNetworks {
		networks[i] = model.Network{
			ID:          dbNetwork.ID,
			Name:        dbNetwork.Name,
			Description: dbNetwork.Description,
			CIDR:        dbNetwork.CIDR,
			Status:      dbNetwork.Status,
		}
	}

	return networks, nil
}

// UpdateNetwork 更新网络
func (r *networkRepository) UpdateNetwork(id string, network *model.Network) error {
	dbNetwork := model.NetworkDB{
		Name:        network.Name,
		Description: network.Description,
		CIDR:        network.CIDR,
		Status:      network.Status,
	}
	return r.db.Model(&model.NetworkDB{}).Where("id = ?", id).Updates(dbNetwork).Error
}

// DeleteNetwork 删除网络
func (r *networkRepository) DeleteNetwork(id string) error {
	return r.db.Delete(&model.NetworkDB{}, "id = ?", id).Error
}
