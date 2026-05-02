package conf

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Bootstrap holds all configuration for the order-center service.
type Bootstrap struct {
	Server  *Server  `yaml:"server"`
	DB      *DB      `yaml:"database"`
	Redis   *Redis   `yaml:"redis"`
	Outbox  *Outbox  `yaml:"outbox"`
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

// Outbox holds the outbox worker configuration.
type Outbox struct {
	PollIntervalSec int    `yaml:"poll_interval_sec"`
	BatchSize       int    `yaml:"batch_size"`
	StreamName      string `yaml:"stream_name"`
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
