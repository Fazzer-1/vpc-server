package handler

import (
	"net/http"
	"vpc-server/model"
	"vpc-server/service"

	"github.com/gin-gonic/gin"
)

// NetworkHandler 网络资源 Handler，嵌入 BaseHandler 继承通用逻辑
type NetworkHandler struct {
	*BaseHandler                          // 嵌入基础 Handler
	networkService service.NetworkService // 网络服务实例（依赖注入）
}

// NewNetworkHandler 初始化 NetworkHandler
func NewNetworkHandler(svc service.NetworkService) *NetworkHandler {
	return &NetworkHandler{
		BaseHandler:    NewBaseHandler(), // 初始化基础 Handler
		networkService: svc,              // 注入网络服务
	}
}

// Create 处理创建网络请求（对应 model/network.go 的 CreateNetworkRequest）
func (h *NetworkHandler) Create(c *gin.Context) {
	// 1. 绑定网络专属请求参数（复用仓库 model 定义）
	var req model.CreateNetworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 2. 调用网络服务的创建方法（复用仓库 service 实现）
	network, err := h.networkService.CreateNetwork(req)
	if h.HandleError(c, err) { // 复用基础 Handler 的错误处理
		return
	}

	// 3. 转换为响应模型（复用仓库 model 的 NetworkResponse）
	resp := model.NetworkResponse{
		ID:          network.ID,
		Name:        network.Name,
		Description: network.Description,
		Status:      network.Status,
		Vni:         network.Vni,
	}
	h.Created(c, resp) // 复用基础 Handler 的创建成功响应
}

// Get 处理查询网络详情请求
func (h *NetworkHandler) Get(c *gin.Context) {
	// 1. 获取路径参数（网络 ID）
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "网络 ID 不能为空"})
		return
	}

	// 2. 调用网络服务的查询方法
	network, err := h.networkService.GetNetwork(id)
	if h.HandleError(c, err) {
		return
	}

	// 3. 转换为响应模型
	resp := model.NetworkResponse{
		ID:          network.ID,
		Name:        network.Name,
		Description: network.Description,
		Status:      network.Status,
		Vni:         network.Vni,
	}
	h.Success(c, resp) // 复用基础 Handler 的成功响应
}

// Update 处理更新网络请求
func (h *NetworkHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "网络 ID 不能为空"})
		return
	}

	// 绑定更新请求参数（复用 model.UpdateNetworkRequest）
	var req model.UpdateNetworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	// 调用服务更新方法
	err := h.networkService.UpdateNetwork(id, req)
	if h.HandleError(c, err) {
		return
	}

	h.Success(c, nil)
}

// Delete 处理删除网络请求
func (h *NetworkHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "网络 ID 不能为空"})
		return
	}

	// 调用服务删除方法
	if err := h.networkService.DeleteNetwork(id); err != nil {
		h.HandleError(c, err)
		return
	}

	// 删除成功无响应体（204 No Content）
	c.Status(http.StatusNoContent)
}

// List 处理查询网络列表请求
func (h *NetworkHandler) List(c *gin.Context) {
	// 调用服务列表方法
	networks, err := h.networkService.ListNetworks()
	if h.HandleError(c, err) {
		return
	}

	// 转换列表为响应模型
	respList := make([]model.NetworkResponse, len(networks))
	for i, network := range networks {
		respList[i] = model.NetworkResponse{
			ID:          network.ID,
			Name:        network.Name,
			Description: network.Description,
			Status:      network.Status,
			Vni:         network.Vni,
		}
	}
	h.Success(c, respList)
}
