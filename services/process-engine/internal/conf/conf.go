package conf

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Bootstrap holds all configuration for the process-engine service.
type Bootstrap struct {
	Server  *Server  `yaml:"server"`
	DB      *DB      `yaml:"database"`
	Redis   *Redis   `yaml:"redis"`
	Service *Service `yaml:"service"`
}

// Server holds HTTP and gRPC server configuration.
type Server struct {
	HTTP *HTTP `yaml:"http"`
	GRPC *GRPC `yaml:"grpc"`
}

// HTTP holds HTTP server configuration.
type HTTP struct {
	Addr string `yaml:"addr"`
}

// GRPC holds gRPC server configuration.
type GRPC struct {
	Addr string `yaml:"addr"`
}

// DB holds database connection configuration.
type DB struct {
	Driver string `yaml:"driver"`
	Source string `yaml:"source"`
}

// Redis holds Redis connection configuration.
type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// Service holds downstream service URLs.
type Service struct {
	OrderCenterURL        string `yaml:"order_center_url"`
	DataCenterURL         string `yaml:"data_center_url"`
	NotificationCenterURL string `yaml:"notification_center_url"`
}

// LoadConfig reads and parses the YAML configuration file.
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
