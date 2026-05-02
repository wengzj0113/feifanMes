package biz

import (
	"errors"
)

// Domain-specific errors for business logic validation.
var (
	ErrTenantCodeExists  = errors.New("tenant code already exists")
	ErrTenantNameReq     = errors.New("tenant name is required")
	ErrTenantCodeReq     = errors.New("tenant code is required")
	ErrTenantIDReq       = errors.New("tenant id is required")
	ErrInvalidTenantID   = errors.New("invalid tenant id")
	ErrUsernameReq       = errors.New("username is required")
	ErrPasswordReq       = errors.New("password is required")
	ErrUserIDReq         = errors.New("user id is required")
	ErrInvalidUserID     = errors.New("invalid user id")
	ErrUsernameExists    = errors.New("username already exists in this tenant")
	ErrRoleCodeExists    = errors.New("role code already exists in this tenant")
	ErrRoleCodeReq       = errors.New("role code is required")
	ErrRoleNameReq       = errors.New("role name is required")
	ErrRoleIDReq         = errors.New("role id is required")
	ErrDeptNameReq       = errors.New("dept name is required")
	ErrDeptIDReq         = errors.New("dept id is required")
	ErrInvalidDeptID     = errors.New("invalid dept id")
	ErrDeptHasChildren   = errors.New("cannot delete department with child departments")
	ErrSkillCodeExists   = errors.New("skill code already exists in this tenant")
	ErrSkillCodeReq      = errors.New("skill code is required")
	ErrSkillNameReq      = errors.New("skill name is required")
	ErrSkillIDReq        = errors.New("skill id is required")
	ErrInvalidEmployeeID = errors.New("invalid employee id")
	ErrNotFound          = errors.New("resource not found")
	// Dictionary errors
	ErrDictCodeExists = errors.New("dict code already exists in this tenant")
	ErrDictCodeReq    = errors.New("dict code is required")
	ErrDictNameReq    = errors.New("dict name is required")
	ErrDictIDReq      = errors.New("dict id is required")
	ErrItemCodeReq    = errors.New("item code is required")
	ErrItemNameReq    = errors.New("item name is required")
	ErrItemIDReq      = errors.New("item id is required")
	ErrInvalidItemID  = errors.New("invalid item id")
	// Material errors
	ErrMaterialCodeExists = errors.New("material code already exists in this tenant")
	ErrMaterialCodeReq    = errors.New("material code is required")
	ErrMaterialNameReq    = errors.New("material name is required")
	ErrMaterialIDReq      = errors.New("material id is required")
	ErrInvalidMaterialID  = errors.New("invalid material id")
	ErrInvalidPassword    = errors.New("invalid password")
)
