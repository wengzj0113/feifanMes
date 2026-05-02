package biz

import "github.com/google/wire"

// ProviderSet is a Wire dependency injection provider set for the biz layer.
var ProviderSet = wire.NewSet(
	NewTenantUseCase,
	NewUserUseCase,
	NewRoleUseCase,
	NewDeptUseCase,
	NewSkillUseCase,
	NewDictUseCase,
	NewMaterialUseCase,
)
