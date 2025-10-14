package repository

import (
	"log"
	"vpc-server/db"
	"vpc-server/model"

	"gorm.io/gorm"
)

type SubnetRepository interface {
	CreateSubnet(subnet *model.Subnet) error
	GetSubnet(id string) (*model.Subnet, error)
	ListSubnets() ([]model.Subnet, error)
	UpdateSubnet(id string, subnet *model.Subnet) error
	DeleteSubnet(id string) error
	GetSubnetsByNetworkId(networkId string) ([]model.Subnet, error)
}

type subnetRepository struct {
	db *gorm.DB
}

var (
	SubnetRepoInstance SubnetRepository
)

func init() {
	dbInstance := db.DbInstance
	if dbInstance != nil {
		SubnetRepoInstance = &subnetRepository{db: dbInstance}
		log.Println("subnetRepository初始化完成")
	} else {
		log.Fatal("数据库连接未就绪，无法初始化subnetRepository")
	}
}

// CreateSubnet 创建子网
func (r *subnetRepository) CreateSubnet(subnet *model.Subnet) error {
	dbSubnet := model.Subnet{
		ID:          subnet.ID,
		Name:        subnet.Name,
		Description: subnet.Description,
		CIDR:        subnet.CIDR,
		Vni:         subnet.Vni,
		NetworkID:   subnet.NetworkID,
	}
	return r.db.Create(&dbSubnet).Error
}

func (r *subnetRepository) GetSubnet(id string) (*model.Subnet, error) {
	var dbSubnet model.Subnet
	if err := r.db.First(&dbSubnet, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &model.Subnet{
		ID:          dbSubnet.ID,
		Name:        dbSubnet.Name,
		Description: dbSubnet.Description,
		CIDR:        dbSubnet.CIDR,
		Vni:         dbSubnet.Vni,
		NetworkID:   dbSubnet.NetworkID,
	}, nil
}

func (r *subnetRepository) ListSubnets() ([]model.Subnet, error) {
	var dbSubnets []model.Subnet
	if err := r.db.Find(&dbSubnets).Error; err != nil {
		return nil, err
	}
	var subnets []model.Subnet
	for _, dbSubnet := range dbSubnets {
		subnets = append(subnets, model.Subnet{
			ID:          dbSubnet.ID,
			Name:        dbSubnet.Name,
			Description: dbSubnet.Description,
			CIDR:        dbSubnet.CIDR,
			Vni:         dbSubnet.Vni,
			NetworkID:   dbSubnet.NetworkID,
		})
	}
	return subnets, nil
}

func (r *subnetRepository) UpdateSubnet(id string, subnet *model.Subnet) error {
	dbSubnet := model.Subnet{
		ID:          id,
		Name:        subnet.Name,
		Description: subnet.Description,
		CIDR:        subnet.CIDR,
		Vni:         subnet.Vni,
		NetworkID:   subnet.NetworkID,
	}
	return r.db.Save(&dbSubnet).Error
}

func (r *subnetRepository) DeleteSubnet(id string) error {
	return r.db.Delete(&model.Subnet{}, "id =?", id).Error
}

func (r *subnetRepository) GetSubnetsByNetworkId(networkId string) ([]model.Subnet, error) {
	var dbSubnets []model.Subnet
	if err := r.db.Find(&dbSubnets, "network_id =?", networkId).Error; err != nil {
		return nil, err
	}
	var subnets []model.Subnet
	for _, dbSubnet := range dbSubnets {
		subnets = append(subnets, model.Subnet{
			ID:          dbSubnet.ID,
			Name:        dbSubnet.Name,
			Description: dbSubnet.Description,
			CIDR:        dbSubnet.CIDR,
			Vni:         dbSubnet.Vni,
			NetworkID:   dbSubnet.NetworkID,
		})
	}
	return subnets, nil
}
