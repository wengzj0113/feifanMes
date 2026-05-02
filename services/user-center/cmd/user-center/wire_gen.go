//go:build !wireinject

package main

import (
	"feifanMES/services/user-center/internal/biz"
	"feifanMES/services/user-center/internal/conf"
	"feifanMES/services/user-center/internal/data"
	"feifanMES/services/user-center/internal/server"
	"feifanMES/services/user-center/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// wireApp initializes the application by wiring all dependencies.
func wireApp(bc *conf.Bootstrap, logger log.Logger) (*kratos.App, func(), error) {
	// Initialize data layer (database connection + repos)
	d, cleanup, err := data.NewData(bc.Data, logger)
	if err != nil {
		return nil, nil, err
	}

	tenantRepo := data.NewTenantRepo(d, logger)
	userRepo := data.NewUserRepo(d, logger)
	roleRepo := data.NewRoleRepo(d, logger)
	deptRepo := data.NewDeptRepo(d, logger)
	skillRepo := data.NewSkillRepo(d, logger)
	dictRepo := data.NewDictRepo(d, logger)
	materialRepo := data.NewMaterialRepo(d, logger)

	// Initialize biz layer (use cases)
	tenantUseCase := biz.NewTenantUseCase(tenantRepo)
	userUseCase := biz.NewUserUseCase(userRepo)
	roleUseCase := biz.NewRoleUseCase(roleRepo)
	deptUseCase := biz.NewDeptUseCase(deptRepo)
	skillUseCase := biz.NewSkillUseCase(skillRepo)
	dictUseCase := biz.NewDictUseCase(dictRepo)
	materialUseCase := biz.NewMaterialUseCase(materialRepo)

	// Initialize service layer
	tenantService := service.NewTenantService(tenantUseCase)
	userService := service.NewUserService(userUseCase)
	roleService := service.NewRoleService(roleUseCase)
	deptService := service.NewDeptService(deptUseCase)
	skillService := service.NewSkillService(skillUseCase)
	dictService := service.NewDictService(dictUseCase)
	materialService := service.NewMaterialService(materialUseCase)

	settingsService := service.NewSettingsService(userUseCase, tenantUseCase)

	// Initialize servers
	httpServer := server.NewHTTPServer(bc.Server, tenantService, userService, roleService, deptService, skillService, dictService, materialService, settingsService, logger)
	grpcServer := server.NewGRPCServer(bc.Server, logger)

	// Create Kratos application
	app := newApp(httpServer, grpcServer, logger)

	return app, cleanup, nil
}

// newApp creates a new Kratos application with the given servers and options.
func newApp(hs *http.Server, gs *grpc.Server, logger log.Logger) *kratos.App {
	return kratos.New(
		kratos.Server(hs, gs),
		kratos.Logger(logger),
	)
}
