package api

import (
	"log"
	"sync"
	"vpc-server/api/handler"
	"vpc-server/api/middleware"

	"github.com/gin-gonic/gin"
)

var (
	routerInstance *gin.Engine
	routerOnce     sync.Once
)

// GetRouter 获取路由实例（延迟初始化）
func GetRouter() *gin.Engine {
	routerOnce.Do(func() {
		// 创建Gin引擎
		r := gin.Default()

		// 全局中间件
		r.Use(middleware.Logger())
		r.Use(middleware.Recovery())

		// API路由组
		v1 := r.Group("/api/v1")
		{
			networks := v1.Group("/networks")
			{
				h := handler.GetNetworkHandler()
				if h != nil {
					networks.POST("", h.CreateNetwork)
					networks.GET("/:id", h.GetNetwork)
					networks.GET("", h.ListNetworks)
					networks.DELETE("/:id", h.DeleteNetwork)
					log.Println("网络路由注册完成")
				} else {
					log.Fatal("NetworkHandler未就绪，无法注册路由")
				}
			}
		}

		routerInstance = r
		log.Println("路由初始化完成")
	})
	return routerInstance
}
