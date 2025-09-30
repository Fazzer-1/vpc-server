package handler

import (
	"log"
	"net/http"
	"sync"
	"vpc-server/model"
	"vpc-server/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NetworkHandler API处理器
type NetworkHandler struct {
	networkService service.NetworkService
}

var (
	networkHandlerInstance *NetworkHandler
	handlerOnce            sync.Once
)

// GetNetworkHandler 获取NetworkHandler实例（延迟初始化）
func GetNetworkHandler() *NetworkHandler {
	handlerOnce.Do(func() {
		networkService := service.NetworkServiceInstance
		if networkService != nil {
			networkHandlerInstance = &NetworkHandler{networkService: networkService}
			log.Println("NetworkHandler初始化完成")
		} else {
			log.Fatal("NetworkService未就绪，无法初始化NetworkHandler")
		}
	})
	return networkHandlerInstance
}

// CreateNetwork 创建网络
func (h *NetworkHandler) CreateNetwork(c *gin.Context) {
	var req model.CreateNetworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	network, err := h.networkService.CreateNetwork(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := model.NetworkResponse{
		ID:          network.ID,
		Name:        network.Name,
		Description: network.Description,
		CIDR:        network.CIDR,
		Status:      network.Status,
		Vni:         network.Vni,
	}

	c.JSON(http.StatusCreated, response)
}

// GetNetwork 获取网络详情
func (h *NetworkHandler) GetNetwork(c *gin.Context) {
	id := c.Param("id")

	network, err := h.networkService.GetNetwork(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "网络不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := model.NetworkResponse{
		ID:          network.ID,
		Name:        network.Name,
		Description: network.Description,
		CIDR:        network.CIDR,
		Status:      network.Status,
	}

	c.JSON(http.StatusOK, response)
}

// ListNetworks 获取网络列表
func (h *NetworkHandler) ListNetworks(c *gin.Context) {
	networks, err := h.networkService.ListNetworks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]model.NetworkResponse, len(networks))
	for i, network := range networks {
		responses[i] = model.NetworkResponse{
			ID:          network.ID,
			Name:        network.Name,
			Description: network.Description,
			CIDR:        network.CIDR,
			Status:      network.Status,
		}
	}

	c.JSON(http.StatusOK, responses)
}

// DeleteNetwork 删除网络
func (h *NetworkHandler) DeleteNetwork(c *gin.Context) {
	id := c.Param("id")

	if err := h.networkService.DeleteNetwork(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
