package main

import (
	"os"

	"feifanMES/services/user-center/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"gopkg.in/yaml.v3"
)

func main() {
	// Load configuration
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		panic("failed to read config.yaml: " + err.Error())
	}
	var bc conf.Bootstrap
	if err := yaml.Unmarshal(data, &bc); err != nil {
		panic("failed to parse config.yaml: " + err.Error())
	}

	// Create logger
	logger := log.With(log.NewStdLogger(os.Stdout),
		"service", "user-center",
	)

	// Initialize application via Wire
	app, cleanup, err := wireApp(&bc, logger)
	if err != nil {
		panic("failed to initialize app: " + err.Error())
	}
	defer cleanup()

	// Start the application
	if err := app.Run(); err != nil {
		panic("app exited with error: " + err.Error())
	}
}
