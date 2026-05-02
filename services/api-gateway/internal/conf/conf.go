package conf

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the top-level application configuration.
type Config struct {
	Server    *Server    `yaml:"server"`
	Data      *Data      `yaml:"data"`
	JWT       *JWT       `yaml:"jwt"`
	RateLimit *RateLimit `yaml:"rate_limit"`
}

// Server holds HTTP and gRPC server configurations.
type Server struct {
	HTTP *ServerConfig `yaml:"http"`
	GRPC *ServerConfig `yaml:"grpc"`
}

// ServerConfig holds address and timeout settings for a single server.
type ServerConfig struct {
	Addr    string `yaml:"addr"`
	Timeout int64  `yaml:"timeout"`
}

// Data holds database and Redis configurations.
type Data struct {
	Database *Database `yaml:"database"`
	Redis    *Redis    `yaml:"redis"`
}

// Database holds MySQL connection settings.
type Database struct {
	Driver string `yaml:"driver"`
	Source string `yaml:"source"`
}

// Redis holds connection settings.
type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// JWT holds signing and TTL settings.
type JWT struct {
	Secret          string `yaml:"secret"`
	AccessTokenTTL  int64  `yaml:"access_token_ttl"`
	RefreshTokenTTL int64  `yaml:"refresh_token_ttl"`
}

// RateLimit holds rate limiter parameters.
type RateLimit struct {
	RequestsPerSecond int `yaml:"requests_per_second"`
	Burst             int `yaml:"burst"`
}

// Load parses a YAML config file and returns a Config.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
