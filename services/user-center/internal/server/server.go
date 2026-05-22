package server

import (
	httpnet "net/http"

	"feifanMES/services/user-center/internal/conf"
	"feifanMES/services/user-center/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/wire"
)

// ProviderSet is a Wire DI provider set for the server layer.
var ProviderSet = wire.NewSet(NewHTTPServer, NewGRPCServer)

// NewHTTPServer creates an HTTP server and registers all service routes.
func NewHTTPServer(
	c *conf.Server,
	ts *service.TenantService,
	us *service.UserService,
	rs *service.RoleService,
	ds *service.DeptService,
	ss *service.SkillService,
	dicts *service.DictService,
	ms *service.MaterialService,
	setSvc *service.SettingsService,
	logger log.Logger,
) *http.Server {
	srv := http.NewServer(
		http.Address(c.HTTP.Addr),
		http.Middleware(
			recovery.Recovery(),
		),
	)

	// Tenant routes - using Route().Handle(method, path, handler)
	r := srv.Route("/api/v1/tenants")
	r.Handle(httpnet.MethodGet, "/", ts.List)
	r.Handle(httpnet.MethodPost, "/", ts.Create)
	r.Handle(httpnet.MethodGet, "/{id}", ts.Get)
	r.Handle(httpnet.MethodPut, "/{id}", ts.Update)

	// User routes
	r = srv.Route("/api/v1/users")
	r.Handle(httpnet.MethodGet, "/", us.List)
	r.Handle(httpnet.MethodPost, "/", us.Create)
	r.Handle(httpnet.MethodGet, "/{id}", us.Get)
	r.Handle(httpnet.MethodPut, "/{id}", us.Update)
	r.Handle(httpnet.MethodPut, "/{id}/reset-password", us.ResetPassword)

	// Role routes
	r = srv.Route("/api/v1/roles")
	r.Handle(httpnet.MethodPost, "/assign", rs.AssignRole)
	r.Handle(httpnet.MethodPost, "/revoke", rs.RevokeRole)
	r.Handle(httpnet.MethodPost, "/dept-bind", rs.BindDeptRole)
	r.Handle(httpnet.MethodDelete, "/dept-bind", rs.UnbindDeptRole)
	r.Handle(httpnet.MethodGet, "/user/{userId}", rs.GetUserRoles)
	r.Handle(httpnet.MethodGet, "/dept/{deptId}", rs.ListDeptRoles)
	r.Handle(httpnet.MethodGet, "/{tenantId}/{roleCode}", rs.Get)
	r.Handle(httpnet.MethodGet, "/", rs.List)
	r.Handle(httpnet.MethodPost, "/", rs.Create)
	r.Handle(httpnet.MethodPut, "/{id}", rs.Update)
	r.Handle(httpnet.MethodDelete, "/{id}", rs.Delete)

	// Department routes
	r = srv.Route("/api/v1/depts")
	r.Handle(httpnet.MethodGet, "/tree", ds.Tree)
	r.Handle(httpnet.MethodGet, "/", ds.List)
	r.Handle(httpnet.MethodPost, "/", ds.Create)
	r.Handle(httpnet.MethodGet, "/{id:[0-9]+}", ds.Get)
	r.Handle(httpnet.MethodPut, "/{id:[0-9]+}", ds.Update)
	r.Handle(httpnet.MethodDelete, "/{id:[0-9]+}", ds.Delete)

	// Skill routes
	r = srv.Route("/api/v1/skills")
	r.Handle(httpnet.MethodPost, "/assign", ss.AssignSkill)
	r.Handle(httpnet.MethodGet, "/employee/{employeeId}", ss.GetEmployeeSkills)
	r.Handle(httpnet.MethodGet, "/{tenantId}/{skillCode}", ss.Get)
	r.Handle(httpnet.MethodGet, "/", ss.List)
	r.Handle(httpnet.MethodPost, "/", ss.Create)
	r.Handle(httpnet.MethodPut, "/{id}", ss.Update)

	// Dictionary routes
	r = srv.Route("/api/v1/dicts")
	r.Handle(httpnet.MethodGet, "/", dicts.ListDicts)
	r.Handle(httpnet.MethodPost, "/", dicts.CreateDict)
	r.Handle(httpnet.MethodGet, "/{tenantId}/{dictCode}", dicts.GetDict)
	r.Handle(httpnet.MethodPut, "/{id}", dicts.UpdateDict)
	r.Handle(httpnet.MethodDelete, "/{tenantId}/{dictCode}", dicts.DeleteDict)

	// Dictionary item routes
	r = srv.Route("/api/v1/dicts/items")
	r.Handle(httpnet.MethodGet, "/batch", dicts.BatchGetItems)
	r.Handle(httpnet.MethodGet, "/", dicts.ListItems)
	r.Handle(httpnet.MethodPost, "/", dicts.CreateItem)
	r.Handle(httpnet.MethodGet, "/{id}", dicts.GetItem)
	r.Handle(httpnet.MethodPut, "/{id}", dicts.UpdateItem)
	r.Handle(httpnet.MethodDelete, "/{id}", dicts.DeleteItem)

	// Material routes
	r = srv.Route("/api/v1/materials")
	r.Handle(httpnet.MethodGet, "/", ms.List)
	r.Handle(httpnet.MethodPost, "/", ms.Create)
	r.Handle(httpnet.MethodGet, "/code/{tenantId}/{code}", ms.GetByCode)
	r.Handle(httpnet.MethodGet, "/{id}", ms.Get)
	r.Handle(httpnet.MethodPut, "/{id}", ms.Update)
	r.Handle(httpnet.MethodDelete, "/{id}", ms.Delete)

	// Settings routes
	r = srv.Route("/api/v1/settings/tenant")
	r.Handle(httpnet.MethodGet, "/", setSvc.GetTenant)
	r.Handle(httpnet.MethodPut, "/", setSvc.UpdateTenant)

	r = srv.Route("/api/v1/settings/profile")
	r.Handle(httpnet.MethodPut, "/", setSvc.UpdateProfile)

	r = srv.Route("/api/v1/settings/change-password")
	r.Handle(httpnet.MethodPost, "/", setSvc.ChangePassword)

	return srv
}

// NewGRPCServer creates a gRPC server (no services registered without proto definitions).
func NewGRPCServer(c *conf.Server, logger log.Logger) *grpc.Server {
	srv := grpc.NewServer(
		grpc.Address(c.GRPC.Addr),
		grpc.Middleware(
			recovery.Recovery(),
		),
	)
	return srv
}
