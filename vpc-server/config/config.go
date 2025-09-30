package config

// Config 应用配置结构
type Config struct {
	ServerAddress string
	DBPath        string
}

var appConfig *Config

// init 初始化默认配置
func init() {
	appConfig = &Config{
		ServerAddress: ":8080",
		DBPath:        "neutron.db",
	}
}

// GetConfig 获取配置实例（延迟初始化）
func GetConfig() *Config {
	return appConfig
}
