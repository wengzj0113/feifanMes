package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"feifanMES/services/data-center/internal/biz"
	"feifanMES/services/data-center/internal/conf"
	"feifanMES/services/data-center/internal/data"
	"feifanMES/services/data-center/internal/server"
	svc "feifanMES/services/data-center/internal/service"

	"github.com/go-kratos/kratos/v2"
)

func main() {
	cfg, err := conf.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	d, err := data.NewData(cfg.Database)
	if err != nil {
		log.Fatalf("failed to init data: %v", err)
	}

	statsRepo := data.NewStatsRepo(d)

	dashboardSvcBiz := biz.NewDashboardService(statsRepo)
	statsSvcBiz := biz.NewStatsService(statsRepo)
	reportSvcBiz := biz.NewReportService(statsRepo)

	dashboardService := svc.NewDashboardService(dashboardSvcBiz)
	statsService := svc.NewStatsService(statsSvcBiz)
	reportService := svc.NewReportService(reportSvcBiz)

	materialRepo := data.NewMaterialRepo(d)
	materialSvcBiz := biz.NewMaterialService(materialRepo)
	materialService := svc.NewMaterialService(materialSvcBiz)

	httpSrv := server.NewHTTPServer(cfg.Server, dashboardService, statsService, reportService, materialService)

	app := kratos.New(
		kratos.Name("data-center"),
		kratos.Server(httpSrv),
	)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("shutting down data-center...")
		if err := app.Stop(); err != nil {
			log.Printf("failed to stop app: %v", err)
		}
	}()

	log.Println("data-center starting on :8004...")
	if err := app.Run(); err != nil {
		log.Fatalf("failed to run app: %v", err)
	}
}