package conf

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Bootstrap struct {
	Server   *Server   `yaml:"server"`
	Database *Database `yaml:"database"`
	Redis    *Redis    `yaml:"redis"`
	Push     *Push     `yaml:"push"`
}

type Server struct {
	HTTP *HTTP `yaml:"http"`
	GRPC *GRPC `yaml:"grpc"`
}

type HTTP struct {
	Addr string `yaml:"addr"`
}

type GRPC struct {
	Addr string `yaml:"addr"`
}

type Database struct {
	Driver string `yaml:"driver"`
	Source string `yaml:"source"`
}

type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type Push struct {
	WeCom    *WebHookConfig `yaml:"wecom"`
	DingTalk *WebHookConfig `yaml:"dingtalk"`
	Feishu   *WebHookConfig `yaml:"feishu"`
}

type WebHookConfig struct {
	WebhookURL string `yaml:"webhook_url"`
}

func LoadConfig(path string) (*Bootstrap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Bootstrap
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
