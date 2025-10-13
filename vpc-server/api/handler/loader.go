package handler

import (
	"fmt"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

var (
	loaderOnce sync.Once
)

// LoadResources 加载资源配置并注册路由
func LoadResources(router *gin.RouterGroup, configPath string) error {
	var err error
	loaderOnce.Do(func() {
		err = loadAndRegister(router, configPath)
	})
	return err
}

// 加载配置并注册所有资源的Handler和路由
func loadAndRegister(router *gin.RouterGroup, configPath string) error {
	// 1. 读取YAML配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 2. 解析配置
	var config struct {
		Resources []ResourceConfig `yaml:"resources"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("解析配置文件失败: %v", err)
	}
	resourceConfigs = config.Resources

	// 3. 为每个资源创建通用Handler并注册路由
	for _, resCfg := range config.Resources {
		handler, err := NewUniversalHandler(resCfg)
		if err != nil {
			return fmt.Errorf("初始化[%s]Handler失败: %v", resCfg.Name, err)
		}

		// 注册路由到路由组
		if resCfg.Routes.Create.Path != "" {
			router.Handle(resCfg.Routes.Create.Method, resCfg.Routes.Create.Path, handler.Create)
		}
		if resCfg.Routes.Update.Path != "" {
			router.Handle(resCfg.Routes.Update.Method, resCfg.Routes.Update.Path, handler.Update)
		}
		if resCfg.Routes.Get.Path != "" {
			router.Handle(resCfg.Routes.Get.Method, resCfg.Routes.Get.Path, handler.Get)
		}
		if resCfg.Routes.List.Path != "" {
			router.Handle(resCfg.Routes.List.Method, resCfg.Routes.List.Path, handler.List)
		}
		if resCfg.Routes.Delete.Path != "" {
			router.Handle(resCfg.Routes.Delete.Method, resCfg.Routes.Delete.Path, handler.Delete)
		}
	}

	return nil
}
