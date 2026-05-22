package service

import (
	"errors"
	"strings"

	"feifanMES/services/user-center/internal/biz"
	"feifanMES/services/user-center/internal/data"

	kerrors "github.com/go-kratos/kratos/v2/errors"
)

// toHTTPError converts domain errors from biz/data layers into Kratos-typed HTTP errors.
// Plain errors.New() values default to 500; this mapping ensures proper status codes.
func toHTTPError(err error) error {
	if err == nil {
		return nil
	}

	// Conflict (409) — duplicate resources
	if errors.Is(err, biz.ErrUsernameExists) ||
		errors.Is(err, biz.ErrRoleCodeExists) ||
		errors.Is(err, biz.ErrDictCodeExists) ||
		errors.Is(err, biz.ErrMaterialCodeExists) ||
		errors.Is(err, biz.ErrSkillCodeExists) ||
		errors.Is(err, biz.ErrTenantCodeExists) {
		return kerrors.Conflict("DUPLICATE", err.Error())
	}

	// Not Found (404)
	if errors.Is(err, data.ErrNotFound) ||
		errors.Is(err, biz.ErrNotFound) ||
		errors.Is(err, biz.ErrInvalidUserID) ||
		errors.Is(err, biz.ErrInvalidDeptID) ||
		errors.Is(err, biz.ErrInvalidMaterialID) ||
		errors.Is(err, biz.ErrInvalidEmployeeID) ||
		errors.Is(err, biz.ErrInvalidTenantID) ||
		errors.Is(err, biz.ErrInvalidItemID) {
		return kerrors.NotFound("NOT_FOUND", err.Error())
	}

	// Bad Request (400) — validation failures
	if errors.Is(err, biz.ErrUsernameReq) ||
		errors.Is(err, biz.ErrPasswordReq) ||
		errors.Is(err, biz.ErrTenantIDReq) ||
		errors.Is(err, biz.ErrUserIDReq) ||
		errors.Is(err, biz.ErrRoleCodeReq) ||
		errors.Is(err, biz.ErrRoleNameReq) ||
		errors.Is(err, biz.ErrRoleIDReq) ||
		errors.Is(err, biz.ErrDeptNameReq) ||
		errors.Is(err, biz.ErrDeptIDReq) ||
		errors.Is(err, biz.ErrDictCodeReq) ||
		errors.Is(err, biz.ErrDictNameReq) ||
		errors.Is(err, biz.ErrDictIDReq) ||
		errors.Is(err, biz.ErrItemCodeReq) ||
		errors.Is(err, biz.ErrItemNameReq) ||
		errors.Is(err, biz.ErrItemIDReq) ||
		errors.Is(err, biz.ErrMaterialCodeReq) ||
		errors.Is(err, biz.ErrMaterialNameReq) ||
		errors.Is(err, biz.ErrMaterialIDReq) ||
		errors.Is(err, biz.ErrSkillCodeReq) ||
		errors.Is(err, biz.ErrSkillNameReq) ||
		errors.Is(err, biz.ErrSkillIDReq) ||
		errors.Is(err, biz.ErrTenantNameReq) ||
		errors.Is(err, biz.ErrTenantCodeReq) {
		return kerrors.BadRequest("VALIDATION", err.Error())
	}

	// Conflict — structural constraints
	if errors.Is(err, biz.ErrDeptHasChildren) {
		return kerrors.Conflict("CONSTRAINT", err.Error())
	}

	// Invalid password
	if errors.Is(err, biz.ErrInvalidPassword) {
		return kerrors.BadRequest("INVALID_PASSWORD", err.Error())
	}

	// Optimistic locking conflict
	if errors.Is(err, data.ErrUpdateConflict) {
		return kerrors.Conflict("UPDATE_CONFLICT", err.Error())
	}

	// MySQL duplicate key (error 1062) — fallback for race conditions
	if isDuplicateKeyError(err) {
		return kerrors.Conflict("DUPLICATE", "resource already exists")
	}

	// Unknown error → 500 with generic message (don't leak internal details)
	return kerrors.InternalServer("UNKNOWN", "internal server error")
}

// isDuplicateKeyError checks if the error is a MySQL duplicate key violation (error 1062).
func isDuplicateKeyError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "Error 1062") || strings.Contains(msg, "Duplicate entry")
}
