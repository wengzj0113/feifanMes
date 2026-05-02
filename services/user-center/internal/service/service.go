package service

import "github.com/google/wire"

// ProviderSet is a Wire dependency injection provider set for the service layer.
var ProviderSet = wire.NewSet(
	NewTenantService,
	NewUserService,
	NewRoleService,
	NewDeptService,
	NewSkillService,
	NewDictService,
	NewMaterialService,
	NewSettingsService,
)
