package api

import (
	"sync"
	"vpc-server/api/handler"
	"vpc-server/service"

	"github.com/gin-gonic/gin"
)

var (
	routerInstance *gin.Engine
	routerOnce     sync.Once
)

// GetRouter 初始化路由（单例模式）
func GetRouter() *gin.Engine {
	routerOnce.Do(func() {
		// 1. 初始化 Gin 引擎
		r := gin.Default()

		// 2. 初始化依赖（日志、服务实例）
		networkService := service.NetworkServiceInstance // 网络服务（仓库已有）
		subnetService := service.SubnetServiceInstance   // 子网服务（仓库已有）

		// 3. 初始化资源 Handler
		networkHandler := handler.NewNetworkHandler(networkService)
		subnetHandler := handler.NewSubnetHandler(subnetService)

		// 4. 注册 API 路由（v1 版本）
		v1 := r.Group("/api/v1")
		{
			// 网络资源路由
			networks := v1.Group("/networks")
			{
				networks.POST("", networkHandler.Create)       // 创建网络
				networks.GET("/:id", networkHandler.Get)       // 查询网络
				networks.PUT("/:id", networkHandler.Update)    // 更新网络
				networks.DELETE("/:id", networkHandler.Delete) // 删除网络
				networks.GET("", networkHandler.List)          // 网络列表
			}

			// 子网资源路由
			subnets := v1.Group("/subnets")
			{
				subnets.POST("", subnetHandler.Create)
				subnets.GET("/:id", subnetHandler.Get)
				subnets.PUT("/:id", subnetHandler.Update)
				subnets.DELETE("/:id", subnetHandler.Delete)
				subnets.GET("", subnetHandler.List)
			}
		}

		routerInstance = r
	})
	return routerInstance
}
