package handler

import (
	"net"
	"net/http"
	"vpc-server/model"
	"vpc-server/service"

	"github.com/gin-gonic/gin"
)

// SubnetHandler 子网资源 Handler，嵌入 BaseHandler
type SubnetHandler struct {
	*BaseHandler                        // 继承通用逻辑
	subnetService service.SubnetService // 子网服务实例
}

// NewSubnetHandler 初始化 SubnetHandler
func NewSubnetHandler(svc service.SubnetService) *SubnetHandler {
	return &SubnetHandler{
		BaseHandler:   NewBaseHandler(),
		subnetService: svc,
	}
}

// Create 处理创建子网请求（对应 model/CreateSubnetRequest）
func (h *SubnetHandler) Create(c *gin.Context) {
	var req model.CreateSubnetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}
	if !isValidIPv4CIDR(req.CIDR) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 IPv4 CIDR"})
		return
	}

	subnet, err := h.subnetService.CreateSubnet(&req)
	if h.HandleError(c, err) {
		return
	}

	resp := model.SubnetResponse{
		ID:        subnet.ID,
		Name:      subnet.Name,
		CIDR:      subnet.CIDR,
		Vni:       subnet.Vni,
		NetworkID: subnet.NetworkID,
	}
	h.Created(c, resp)
}

// Get 处理查询子网详情请求
func (h *SubnetHandler) Get(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "子网 ID 不能为空"})
		return
	}

	subnet, err := h.subnetService.GetSubnet(id)
	if h.HandleError(c, err) {
		return
	}

	resp := model.SubnetResponse{
		ID:        subnet.ID,
		Name:      subnet.Name,
		CIDR:      subnet.CIDR,
		NetworkID: subnet.NetworkID,
	}
	h.Success(c, resp)
}

// Update 处理更新子网请求
func (h *SubnetHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "子网 ID 不能为空"})
		return
	}

	var req model.UpdateSubnetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	err := h.subnetService.UpdateSubnet(id, &req)
	if h.HandleError(c, err) {
		return
	}
	h.Success(c, nil)
}

// Delete 处理删除子网请求
func (h *SubnetHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "子网 ID 不能为空"})
		return
	}

	if err := h.subnetService.DeleteSubnet(id); err != nil {
		h.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// List 处理查询子网列表请求
func (h *SubnetHandler) List(c *gin.Context) {
	subnets, err := h.subnetService.ListSubnets()
	if h.HandleError(c, err) {
		return
	}

	respList := make([]model.SubnetResponse, len(subnets))
	for i, subnet := range subnets {
		respList[i] = model.SubnetResponse{
			ID:        subnet.ID,
			Name:      subnet.Name,
			CIDR:      subnet.CIDR,
			NetworkID: subnet.NetworkID,
		}
	}
	h.Success(c, respList)
}

// 校验 IPv4 CIDR 是否合法
func isValidIPv4CIDR(cidr string) bool {
	// 使用 net.ParseCIDR 解析 CIDR
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return false
	}

	// 检查 IP 是否为 IPv4 类型
	if ip.To4() == nil {
		return false
	}

	// 检查网络地址是否与 CIDR 中的网络匹配（避免类似 192.168.1.1/24 这样的不规范写法）
	// 规范的 CIDR 应使用网络地址（如 192.168.1.0/24）
	return ip.Equal(ipNet.IP)
}
