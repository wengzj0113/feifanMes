package server

import (
	"net/http"

	"feifanMES/services/notification-center/internal/conf"
	"feifanMES/services/notification-center/internal/service"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewHTTPServer creates an HTTP server for the notification center.
func NewHTTPServer(c *conf.Server, templateSvc *service.TemplateService, messageSvc *service.MessageService, channelSvc *service.ChannelService) *khttp.Server {
	var opts = []khttp.ServerOption{
		khttp.Middleware(
			recovery.Recovery(),
		),
		khttp.Address(c.HTTP.Addr),
	}

	srv := khttp.NewServer(opts...)

	// Create a standard mux for route registration
	mux := http.NewServeMux()

	// Template routes
	mux.HandleFunc("/api/v1/notification/templates/create", templateSvc.HandleCreate)
	mux.HandleFunc("/api/v1/notification/templates/update", templateSvc.HandleUpdate)
	mux.HandleFunc("/api/v1/notification/templates/list", templateSvc.HandleList)

	// Message routes
	mux.HandleFunc("/api/v1/notification/messages/send", messageSvc.HandleSend)
	mux.HandleFunc("/api/v1/notification/messages/list", messageSvc.HandleList)
	mux.HandleFunc("/api/v1/notification/messages/read", messageSvc.HandleMarkRead)
	mux.HandleFunc("/api/v1/notification/messages/{id}/read", messageSvc.HandleMarkReadByID)
	mux.HandleFunc("/api/v1/notification/messages/read-all", messageSvc.HandleMarkAllRead)
	mux.HandleFunc("/api/v1/notification/messages/unread-count", messageSvc.HandleGetUnreadCount)

	// Channel routes
	mux.HandleFunc("/api/v1/notification/channels", channelSvc.HandleGetChannels)
	mux.HandleFunc("/api/v1/notification/channels/update", channelSvc.HandleUpdateChannel)
	mux.HandleFunc("/api/v1/notification/preferences", channelSvc.HandleGetPreferences)
	mux.HandleFunc("/api/v1/notification/preferences/update", channelSvc.HandleUpdatePreferences)

	srv.HandlePrefix("/", mux)

	return srv
}

// NewGRPCServer creates a gRPC server (placeholder for future protobuf-based services).
func NewGRPCServer(c *conf.Server) *kgrpc.Server {
	var opts = []kgrpc.ServerOption{
		kgrpc.Middleware(
			recovery.Recovery(),
		),
		kgrpc.Address(c.GRPC.Addr),
	}
	srv := kgrpc.NewServer(opts...)
	return srv
}
