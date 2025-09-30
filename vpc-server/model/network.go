package model

// Network 网络模型
type Network struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CIDR        string `json:"cidr"`
	Status      string `json:"status"`
	Vni         uint32 `json:"vni"`
}

// CreateNetworkRequest 创建网络请求
type CreateNetworkRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	CIDR        string `json:"cidr" binding:"required"`
}

// UpdateNetworkRequest 更新网络请求
type UpdateNetworkRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	CIDR        string `json:"cidr"`
}

// NetworkResponse 网络响应
type NetworkResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CIDR        string `json:"cidr"`
	Status      string `json:"status"`
	Vni         uint32 `json:"vni"`
}
