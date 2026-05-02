package conf

// Bootstrap is the root configuration structure.
type Bootstrap struct {
	Server *Server `yaml:"server"`
	Data   *Data   `yaml:"data"`
}

// Server holds HTTP and gRPC server configuration.
type Server struct {
	HTTP *HTTP `yaml:"http"`
	GRPC *GRPC `yaml:"grpc"`
}

// HTTP server configuration.
type HTTP struct {
	Addr string `yaml:"addr"`
}

// GRPC server configuration.
type GRPC struct {
	Addr string `yaml:"addr"`
}

// Data holds database configuration.
type Data struct {
	Database *Database `yaml:"database"`
}

// Database connection configuration.
type Database struct {
	Driver string `yaml:"driver"`
	Source string `yaml:"source"`
}
