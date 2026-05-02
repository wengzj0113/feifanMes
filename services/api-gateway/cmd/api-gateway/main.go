package main

import (
		"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"feifanMES/services/api-gateway/internal/biz"
	"feifanMES/services/api-gateway/internal/conf"
	"feifanMES/services/api-gateway/internal/data"
	"feifanMES/services/api-gateway/internal/server"
	"feifanMES/services/api-gateway/internal/service"
	"feifanMES/services/api-gateway/pkg/middleware"

	kratos "github.com/go-kratos/kratos/v2"
)

func main() {
	// 1. Load configuration.
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := conf.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize data layer (MySQL + Redis).
	d, err := data.NewData(cfg.Data)
	if err != nil {
		log.Fatalf("Failed to initialize data layer: %v", err)
	}

	// 3. Create repositories.
	authRepo := data.NewAuthRepo(d)

	// 4. Create business use-case.
	authUC := biz.NewAuthUseCase(
		authRepo,
		cfg.JWT.Secret,
		time.Duration(cfg.JWT.AccessTokenTTL)*time.Second,
		time.Duration(cfg.JWT.RefreshTokenTTL)*time.Second,
	)

	// 5. Create HTTP service layer.
	authService := service.NewAuthService(authUC)

	// 6. Create rate limiter.
	rl := middleware.NewRateLimiter(
		cfg.RateLimit.RequestsPerSecond,
		cfg.RateLimit.Burst,
		d.RDB,
	)

	// 7. Create HTTP server (implements kratos.Server interface).
	httpSrv := server.NewHTTPServer(
		cfg.Server,
		authService,
		authUC,
		authRepo,
		rl,
	)

	// 8. Create Kratos application for lifecycle management.
	app := kratos.New(
		kratos.Name("api-gateway"),
		kratos.Version("1.0.0"),
		kratos.Server(httpSrv),
	)

	// 9. Start the application.
	go func() {
		if err := app.Run(); err != nil {
			log.Fatalf("Application error: %v", err)
		}
	}()
	log.Printf("API Gateway started on %s", cfg.Server.HTTP.Addr)

	// 10. Wait for shutdown signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal: %v. Shutting down...", sig)

	// 11. Graceful shutdown.
	if err := app.Stop(); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server exited gracefully")
}
