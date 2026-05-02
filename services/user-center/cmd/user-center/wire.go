//go:build wireinject

package main

import (
	"feifanMES/services/user-center/internal/biz"
	"feifanMES/services/user-center/internal/conf"
	"feifanMES/services/user-center/internal/data"
	"feifanMES/services/user-center/internal/server"
	"feifanMES/services/user-center/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp initializes the application using Wire dependency injection.
func wireApp(bc *conf.Bootstrap, logger log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		service.ProviderSet,
		biz.ProviderSet,
		data.ProviderSet,
		newApp,
	))
}
