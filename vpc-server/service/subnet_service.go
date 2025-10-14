package service

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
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
	if !s.isCidrAvailable(subnet.NetworkID, subnet.CIDR) {
		return nil, fmt.Errorf("CIDR %s 已被占用", subnet.CIDR)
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

func (s *subnetService) isCidrAvailable(networkId, cidr string) bool {
	subnets, err := s.repo.GetSubnetsByNetworkId(networkId)
	if err != nil {
		return false
	}
	start, end, err := cidrToInt32Range(cidr)
	if err != nil {
		return false
	}
	for _, subnet := range subnets {
		subnetStart, subnetEnd, _ := cidrToInt32Range(subnet.CIDR)
		if (start >= subnetStart && start <= subnetEnd) || (end >= subnetStart && end <= subnetEnd) {
			return false
		}
	}
	return true
}

// 将 IPv4 地址转换为 int32（主机字节序）
func ipToInt32(ip net.IP) int32 {
	// 确保是 IPv4 地址（4 字节）
	ipv4 := ip.To4()
	if ipv4 == nil {
		return 0
	}
	// 转换为 uint32（网络字节序 -> 主机字节序）
	return int32(binary.BigEndian.Uint32(ipv4))
}

// 将 CIDR 转换为 [start, end] 的 int32 数组
func cidrToInt32Range(cidr string) (start, end int32, err error) {
	// 解析 CIDR
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return 0, 0, fmt.Errorf("解析 CIDR 失败: %v", err)
	}

	// 检查是否为 IPv4
	if ip.To4() == nil {
		return 0, 0, fmt.Errorf("不是 IPv4 CIDR")
	}

	// 网络地址（CIDR 的起始地址）
	start = ipToInt32(ipNet.IP)

	// 计算广播地址（CIDR 的结束地址）
	// 子网掩码的反码（用于计算广播地址）
	mask := ipNet.Mask
	broadcastIP := net.IP(make([]byte, 4))
	for i := 0; i < 4; i++ {
		broadcastIP[i] = ipNet.IP[i] | ^mask[i]
	}
	end = ipToInt32(broadcastIP)

	return start, end, nil
}
