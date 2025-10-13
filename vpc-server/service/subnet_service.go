package service

import (
	"log"
	"vpc-server/model"
	"vpc-server/repository"

	"github.com/google/uuid"
)

type SubnetService interface {
	CreateSubnet(subnet *model.CreateSubnetRequest) (*model.Subnet, error)
	GetSubnet(id string) (*model.Subnet, error)
	ListSubnets() ([]model.Subnet, error)
	UpdateSubnet(id string, subnet *model.UpdateSubnetRequest) error
	DeleteSubnet(id string) error
}

type subnetService struct {
	repo repository.SubnetRepository
}

var (
	SubnetServiceInstance SubnetService
)

func init() {
	repo := repository.SubnetRepoInstance
	if repo != nil {
		SubnetServiceInstance = &subnetService{repo: repo}
		log.Println("SubnetService初始化完成")
	} else {
		log.Fatal("SubnetRepository未就绪，无法初始化SubnetService")
	}
}

func (s *subnetService) CreateSubnet(subnet *model.CreateSubnetRequest) (*model.Subnet, error) {
	network, err := NetworkServiceInstance.GetNetwork(subnet.NetworkID)
	if err != nil {
		return nil, err
	}
	vni := network.Vni
	dbSubnet := &model.Subnet{
		ID:          uuid.New().String(),
		Name:        subnet.Name,
		Description: subnet.Description,
		CIDR:        subnet.CIDR,
		NetworkID:   subnet.NetworkID,
		Vni:         vni,
	}
	return dbSubnet, s.repo.CreateSubnet(dbSubnet)
}

func (s *subnetService) GetSubnet(id string) (*model.Subnet, error) {
	return s.repo.GetSubnet(id)
}

func (s *subnetService) ListSubnets() ([]model.Subnet, error) {
	return s.repo.ListSubnets()
}

func (s *subnetService) UpdateSubnet(id string, subnet *model.UpdateSubnetRequest) error {
	dbSubnet := &model.Subnet{
		Name:        subnet.Name,
		Description: subnet.Description,
		CIDR:        subnet.CIDR,
		NetworkID:   subnet.NetworkID,
	}
	return s.repo.UpdateSubnet(id, dbSubnet)
}

func (s *subnetService) DeleteSubnet(id string) error {
	return s.repo.DeleteSubnet(id)
}
