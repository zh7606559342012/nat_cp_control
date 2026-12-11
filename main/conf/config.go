// Package conf 负责 Control 的 YAML 配置加载与日志初始化
// （框架仿 nat_cp main/conf）。
package conf

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 是 Control 的全部运行配置。
type Config struct {
	Listen   string `yaml:"listen"`   // HTTP 监听地址，如 0.0.0.0:10002
	LogLevel string `yaml:"logLevel"` // debug / info / warn / error
	LogPath  string `yaml:"logPath"`  // 程序日志文件，默认 /var/log/fagw-control/control.log；为空则只写 stderr
}

// Load 读 YAML 配置文件并补默认值。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	cfg.applyDefaults()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Listen == "" {
		c.Listen = "0.0.0.0:10002"
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	if c.LogPath == "" {
		c.LogPath = "/var/log/fagw-control/control.log"
	}
}
