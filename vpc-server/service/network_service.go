package service

import (
	"log"
	"vpc-server/model"
	"vpc-server/repository"

	"github.com/google/uuid"
)

// NetworkService 业务逻辑接口
type NetworkService interface {
	CreateNetwork(req model.CreateNetworkRequest) (*model.Network, error)
	GetNetwork(id string) (*model.Network, error)
	ListNetworks() ([]model.Network, error)
	UpdateNetwork(id string, req model.UpdateNetworkRequest) error
	DeleteNetwork(id string) error
}

// networkService 实现
type networkService struct {
	repo repository.NetworkRepository
}

var (
	NetworkServiceInstance NetworkService
)

// GetNetworkService 获取NetworkService实例（延迟初始化）
func init() {
	repo := repository.NetworkRepoInstance
	if repo != nil {
		NetworkServiceInstance = &networkService{repo: repo}
		log.Println("NetworkService初始化完成")
	} else {
		log.Fatal("NetworkRepository未就绪，无法初始化NetworkService")
	}
}

// CreateNetwork 创建网络
func (s *networkService) CreateNetwork(req model.CreateNetworkRequest) (*model.Network, error) {
	vni, err := VniServiceInstance.AllocateVNI()
	if err != nil {
		return nil, err
	}
	network := &model.Network{
		Name:        req.Name,
		Description: req.Description,
		ID:          uuid.New().String(),
		Status:      "ACTIVE",
		Vni:         vni,
	}

	if err := s.repo.CreateNetwork(network); err != nil {
		return nil, err
	}

	return network, nil
}

// GetNetwork 获取网络详情
func (s *networkService) GetNetwork(id string) (*model.Network, error) {
	return s.repo.GetNetwork(id)
}

// ListNetworks 获取网络列表
func (s *networkService) ListNetworks() ([]model.Network, error) {
	return s.repo.ListNetworks()
}

// UpdateNetwork 更新网络
func (s *networkService) UpdateNetwork(id string, req model.UpdateNetworkRequest) error {
	network := &model.Network{
		Name:        req.Name,
		Description: req.Description,
	}
	return s.repo.UpdateNetwork(id, network)
}

// DeleteNetwork 删除网络
func (s *networkService) DeleteNetwork(id string) error {
	return s.repo.DeleteNetwork(id)
}
