package model

type Subnet struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CIDR        string `json:"cidr"`
	Vni         uint32 `json:"vni"`
	NetworkID   string `json:"network_id"`
}

// CreateNetworkRequest 创建网络请求
type CreateSubnetRequest struct {
	NetworkID   string `json:"network_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	CIDR        string `json:"cidr" binding:"required"`
}

// UpdateNetworkRequest 更新网络请求
type UpdateSubnetRequest struct {
	ID          string `json:"id" binding:"required"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CIDR        string `json:"cidr"`
	NetworkID   string `json:"network_id"`
}

// NetworkResponse 网络响应
type SubnetResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CIDR        string `json:"cidr"`
	Status      string `json:"status"`
	Vni         uint32 `json:"vni"`
	NetworkID   string `json:"network_id"`
}
