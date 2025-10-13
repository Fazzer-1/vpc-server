package handler

// ResourceConfig 资源配置结构体
type ResourceConfig struct {
	Name    string      `yaml:"name"`    // 资源名称
	Model   ModelConfig `yaml:"model"`   // 模型配置
	Service string      `yaml:"service"` // 服务实例变量名
	Routes  RouteConfig `yaml:"routes"`  // 路由配置
}

// ModelConfig 模型配置
type ModelConfig struct {
	CreateRequest string `yaml:"createRequest"` // 创建请求结构体
	UpdateRequest string `yaml:"updateRequest"` // 更新请求结构体
	Response      string `yaml:"response"`      // 响应结构体
}

// RouteConfig 路由配置
type RouteConfig struct {
	Create RouteDetail `yaml:"create"` // 创建路由
	Update RouteDetail `yaml:"update"` // 更新路由
	Get    RouteDetail `yaml:"get"`    // 获取详情路由
	List   RouteDetail `yaml:"list"`   // 获取列表路由
	Delete RouteDetail `yaml:"delete"` // 删除路由
}

// RouteDetail 路由详情
type RouteDetail struct {
	Path   string `yaml:"path"`   // 路径
	Method string `yaml:"method"` // HTTP方法
}

// 全局资源配置列表
var resourceConfigs []ResourceConfig
