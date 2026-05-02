package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"feifanMES/services/notification-center/internal/biz"
	"feifanMES/services/notification-center/internal/conf"
	"feifanMES/services/notification-center/internal/data"
	"feifanMES/services/notification-center/internal/server"
	svc "feifanMES/services/notification-center/internal/service"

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

	templateRepo := data.NewTemplateRepo(d)
	messageRepo := data.NewMessageRepo(d)
	channelRepo := data.NewPushChannelRepo(d)
	preferenceRepo := data.NewUserPreferenceRepo(d)

	internalSender := biz.NewInternalSender(messageRepo)
	wecomSender := biz.NewWeComSender(cfg.Push.WeCom.WebhookURL)
	dingtalkSender := biz.NewDingTalkSender(cfg.Push.DingTalk.WebhookURL)
	feishuSender := biz.NewFeishuSender(cfg.Push.Feishu.WebhookURL)

	senders := map[string]biz.Sender{
		"internal": internalSender,
		"wecom":    wecomSender,
		"dingtalk": dingtalkSender,
		"feishu":   feishuSender,
	}

	pushEngine := biz.NewPushEngine(templateRepo, messageRepo, channelRepo, preferenceRepo, senders)

	templateSvcBiz := biz.NewTemplateService(templateRepo)
	messageSvcBiz := biz.NewMessageService(messageRepo, pushEngine)
	channelSvcBiz := biz.NewChannelService(channelRepo, preferenceRepo)

	templateService := svc.NewTemplateService(templateSvcBiz)
	messageService := svc.NewMessageService(messageSvcBiz)
	channelService := svc.NewChannelService(channelSvcBiz)

	httpSrv := server.NewHTTPServer(cfg.Server, templateService, messageService, channelService)

	app := kratos.New(
		kratos.Name("notification-center"),
		kratos.Server(httpSrv),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go startRedisStreamConsumer(ctx, pushEngine)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("shutting down notification-center...")
		cancel()
		if err := app.Stop(); err != nil {
			log.Printf("failed to stop app: %v", err)
		}
	}()

	log.Println("notification-center starting on :8003...")
	if err := app.Run(); err != nil {
		log.Fatalf("failed to run app: %v", err)
	}
}

func startRedisStreamConsumer(ctx context.Context, pushEngine *biz.PushEngine) {
	log.Println("Redis stream consumer started (mock mode)")
	<-ctx.Done()
	log.Println("Redis stream consumer stopped")
}