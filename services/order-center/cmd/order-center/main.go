package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"feifanMES/services/order-center/internal/biz"
	"feifanMES/services/order-center/internal/conf"
	"feifanMES/services/order-center/internal/data"
	"feifanMES/services/order-center/internal/server"
	svc "feifanMES/services/order-center/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/redis/go-redis/v9"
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

	orderRepo := data.NewWorkOrderRepo(d)
	statusLogRepo := data.NewStatusLogRepo(d)
	outboxRepo := data.NewOutboxRepo(d)
	grabRecordRepo := data.NewGrabRecordRepo(d)
	inspectionRepo := data.NewInspectionRepo(d)
	hoursRepo := data.NewHoursRepo(d)

	stateMachine := biz.NewStateMachine(orderRepo, statusLogRepo, outboxRepo)

	workOrderSvc := biz.NewWorkOrderService(orderRepo, stateMachine)
	grabSvc := biz.NewGrabUsecase(orderRepo, grabRecordRepo, stateMachine)
	poolSvc := biz.NewPoolUsecase(orderRepo, grabRecordRepo)
	reportSvc := biz.NewReportUsecase(orderRepo, stateMachine)
	hoursUsecase := biz.NewHoursUsecase(hoursRepo, orderRepo)
	inspectionSvc := biz.NewInspectionUsecase(inspectionRepo, orderRepo, stateMachine, hoursUsecase)
	hoursSvc := biz.NewHoursUsecase(hoursRepo, orderRepo)

	orderHTTPService := svc.NewWorkOrderService(workOrderSvc, grabSvc, poolSvc, reportSvc, hoursUsecase)
	inspectionHTTPService := svc.NewInspectionService(inspectionSvc)
	hoursHTTPService := svc.NewHoursService(hoursSvc)

	scanUsecase := biz.NewScanUsecase(orderRepo, grabSvc, stateMachine)
	scanHTTPService := svc.NewScanService(scanUsecase)

	httpSrv := server.NewHTTPServer(cfg.Server, orderHTTPService, inspectionHTTPService, hoursHTTPService, scanHTTPService)

	app := kratos.New(
		kratos.Name("order-center"),
		kratos.Server(httpSrv),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	outboxWorker := biz.NewOutboxWorker(
		outboxRepo,
		&redisEventBus{rdb: d.Redis()},
		time.Duration(cfg.Outbox.PollIntervalSec)*time.Second,
		cfg.Outbox.BatchSize,
		cfg.Outbox.StreamName,
	)
	go outboxWorker.Start(ctx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("shutting down order-center...")
		cancel()
		if err := app.Stop(); err != nil {
			log.Printf("failed to stop app: %v", err)
		}
	}()

	log.Println("order-center service starting on :8002...")
	if err := app.Run(); err != nil {
		log.Fatalf("failed to run app: %v", err)
	}
}

type redisEventBus struct {
	rdb *redis.Client
}

func (b *redisEventBus) Publish(stream string, payload []byte) error {
	ctx := context.Background()
	_, err := b.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		Values: map[string]interface{}{"payload": string(payload), "ts": time.Now().Unix()},
	}).Result()
	if err != nil {
		log.Printf("[eventbus] failed to publish stream=%s: %v", stream, err)
		return err
	}
	log.Printf("[eventbus] published stream=%s len=%d", stream, len(payload))
	return nil
}

func init() {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		time.Local = loc
	}
}