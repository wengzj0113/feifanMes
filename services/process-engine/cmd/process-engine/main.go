package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"feifanMES/services/process-engine/internal/biz"
	"feifanMES/services/process-engine/internal/conf"
	"feifanMES/services/process-engine/internal/data"
	"feifanMES/services/process-engine/internal/server"
	svc "feifanMES/services/process-engine/internal/service"

	"github.com/go-kratos/kratos/v2"
)

func main() {
	cfg, err := conf.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	d, err := data.NewData(cfg)
	if err != nil {
		log.Fatalf("failed to init data: %v", err)
	}

	routeRepo := data.NewRouteRepo(d)
	processRepo := data.NewProcessRepo(d)
	snStatusRepo := data.NewSNStatusRepo(d)
	processLogRepo := data.NewProcessLogRepo(d)

	processUsecase := biz.NewProcessUsecase(
		routeRepo, processRepo, snStatusRepo, processLogRepo,
		d.Redis(), cfg.Service,
	)

	processHTTPService := svc.NewProcessService(processUsecase)

	httpSrv := server.NewHTTPServer(cfg.Server, processHTTPService)

	app := kratos.New(
		kratos.Name("process-engine"),
		kratos.Server(httpSrv),
	)

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("shutting down process-engine...")
		cancel()
		if err := app.Stop(); err != nil {
			log.Printf("failed to stop app: %v", err)
		}
	}()

	log.Println("process-engine service starting on :8005...")
	if err := app.Run(); err != nil {
		log.Fatalf("failed to run app: %v", err)
	}
}

func init() {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		time.Local = loc
	}
}
