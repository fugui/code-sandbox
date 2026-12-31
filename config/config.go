package config

import (
	"fmt"
	"os"
	"strings"

	commonModels "code-common/backend/models"
	"gopkg.in/yaml.v3"
)

// ServerConfig 描述仿真 Git / GitLab v4 / 外部通知接收器运行配置。
type ServerConfig struct {
	ListenAddr     string   `yaml:"listen_addr"`
	PublicBaseURL  string   `yaml:"public_base_url"`
	DataDir        string   `yaml:"data_dir"`
	APIToken       string   `yaml:"api_token"`
	WebhookTargets []string `yaml:"webhook_targets"`
}

// Config 为 code-sandbox 全局配置结构。
type Config struct {
	Server   ServerConfig                `yaml:"server"`
	Database commonModels.DatabaseConfig `yaml:"database"`
}

// DefaultConfig 返回可直接零配置启动的本地开发默认值。
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			ListenAddr:    ":9085",
			PublicBaseURL: "http://127.0.0.1:9085",
			DataDir:       "./data",
			APIToken:      "sandbox-local-token",
		},
		Database: commonModels.DatabaseConfig{
			Host:         "127.0.0.1",
			Port:         5432,
			User:         "postgres",
			DBName:       "code_shield",
			SSLMode:      "disable",
			MaxOpenConns: 10,
			MaxIdleConns: 2,
		},
	}
}

// Load 从 YAML 文件（可选）与环境变量加载配置并填充默认值。
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()
	trimmed := strings.TrimSpace(path)
	if trimmed != "" {
		raw, err := os.ReadFile(trimmed)
		if err != nil {
			return nil, fmt.Errorf("读取配置文件 %q 失败: %w", trimmed, err)
		}
		if err := yaml.Unmarshal(raw, cfg); err != nil {
			return nil, fmt.Errorf("解析配置文件 %q 失败: %w", trimmed, err)
		}
	}

	if v := strings.TrimSpace(os.Getenv("SANDBOX_LISTEN_ADDR")); v != "" {
		cfg.Server.ListenAddr = v
	}
	if v := strings.TrimSpace(os.Getenv("SANDBOX_PUBLIC_BASE_URL")); v != "" {
		cfg.Server.PublicBaseURL = v
	}
	if v := strings.TrimSpace(os.Getenv("SANDBOX_DATA_DIR")); v != "" {
		cfg.Server.DataDir = v
	}
	if v := strings.TrimSpace(os.Getenv("SANDBOX_API_TOKEN")); v != "" {
		cfg.Server.APIToken = v
	}

	cfg.Normalize()
	return cfg, nil
}

// Normalize 规范化默认值与尾缀斜杠。
func (c *Config) Normalize() {
	if strings.TrimSpace(c.Server.ListenAddr) == "" {
		c.Server.ListenAddr = ":9085"
	}
	c.Server.PublicBaseURL = strings.TrimRight(strings.TrimSpace(c.Server.PublicBaseURL), "/")
	if c.Server.PublicBaseURL == "" {
		c.Server.PublicBaseURL = "http://127.0.0.1:9085"
	}
	if strings.TrimSpace(c.Server.DataDir) == "" {
		c.Server.DataDir = "./data"
	}
	if strings.TrimSpace(c.Server.APIToken) == "" {
		c.Server.APIToken = "sandbox-local-token"
	}
	cleaned := make([]string, 0, len(c.Server.WebhookTargets))
	for _, t := range c.Server.WebhookTargets {
		if tt := strings.TrimSpace(t); tt != "" {
			cleaned = append(cleaned, tt)
		}
	}
	c.Server.WebhookTargets = cleaned
}
