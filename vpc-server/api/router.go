package api

import (
	"log"
	"path/filepath"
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
			// 加载资源配置并自动注册路由
			configPath := filepath.Join("resources.yaml")
			if err := handler.LoadResources(v1, configPath); err != nil {
				log.Fatalf("加载资源配置失败: %v", err)
			}
		}

		routerInstance = r
		log.Println("路由初始化完成")
	})
	return routerInstance
}
