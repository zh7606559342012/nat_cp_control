// Package conf 负责 Control 的 YAML 配置加载与日志初始化
// （框架仿 nat_cp main/conf）。
package conf

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 是 Control 的全部运行配置。
type Config struct {
	Listen   string `yaml:"listen"`   // HTTP 监听地址，如 0.0.0.0:10002
	LogLevel string `yaml:"logLevel"` // debug / info / warn / error
	LogPath  string `yaml:"logPath"`  // 程序日志文件，默认 /var/log/fagw-control/control.log；为空则只写 stderr
	// BsAgentURL 是 bs_network agent 的 HTTP 地址（默认本机 20000 端口）。
	// 网页的基站数量/异常分数查询由 Control 转发到 agent 的
	// /monitor_agent/v1/gnb/count 与 /monitor_agent/v1/gnb/anomaly。
	BsAgentURL string `yaml:"bsAgentURL"`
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
	if c.BsAgentURL == "" {
		c.BsAgentURL = "http://127.0.0.1:20000"
	}
	c.BsAgentURL = strings.TrimRight(c.BsAgentURL, "/")
}
