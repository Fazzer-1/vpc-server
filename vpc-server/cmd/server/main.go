package main

import (
	"log"
	"net/http"
	"vpc-server/api"
	"vpc-server/config"
)

func main() {
	// 获取配置实例
	cfg := config.GetConfig()

	// 获取路由实例（延迟初始化）
	router := api.GetRouter()
	if router == nil {
		log.Fatal("路由未初始化")
	}

	// 启动服务器
	log.Printf("服务器启动在 %s", cfg.ServerAddress)
	if err := http.ListenAndServe(cfg.ServerAddress, router); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
