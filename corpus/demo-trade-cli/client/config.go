package client

// Config 描述终端客户端运行配置。
type Config struct {
	GatewayURL     string
	DefaultChannel string
	TimeoutSeconds int
}

// LoadDefaultConfig 返回默认本地联调配置。
func LoadDefaultConfig() Config {
	return Config{
		GatewayURL:     "http://127.0.0.1:9100",
		DefaultChannel: "alipay",
		TimeoutSeconds: 3,
	}
}
