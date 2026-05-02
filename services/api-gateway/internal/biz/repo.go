package biz

import (
	"context"
	"time"
)

// AuthRepo defines the data-access contract for authentication.
type AuthRepo interface {
	FindUserByUsername(ctx context.Context, tenantCode, username string) (*User, error)
	FindUserByID(ctx context.Context, tenantID, userID int64) (*User, error)
	SaveRefreshToken(ctx context.Context, userID int64, token string, ttl time.Duration) error
	ConsumeRefreshToken(ctx context.Context, token string) (int64, error)
	AddToBlacklist(ctx context.Context, token string, ttl time.Duration) error
	IsBlacklisted(ctx context.Context, token string) bool
	FindTenantByCode(ctx context.Context, code string) (*Tenant, error)
	FindUserRoles(ctx context.Context, tenantID, userID int64) ([]string, error)
	FindUserPermissions(ctx context.Context, tenantID, userID int64) ([]string, error)
}

// User represents a user record in the system.
type User struct {
	ID       int64
	Username string
	Password string
	Nickname string
	TenantID int64
	DeptID   int64
}

// Tenant represents a tenant (organization) record.
type Tenant struct {
	ID         int64
	TenantCode string
	TenantName string
	Status     int32
}
