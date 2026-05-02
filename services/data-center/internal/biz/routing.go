package biz

import "time"

// Routing represents manufacturing routing/process route.
type Routing struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	TenantID    int64     `json:"tenant_id"`
	ProductID   int64     `json:"product_id"`
	RoutingNo   string    `json:"routing_no"`
	Version     string    `json:"version"`
	Status      int8      `json:"status"`
	EffectiveAt time.Time `json:"effective_at"`
	ExpiredAt   *time.Time `json:"expired_at"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RoutingStep represents a step in the routing.
type RoutingStep struct {
	ID          int64   `json:"id" gorm:"primaryKey"`
	RoutingID   int64   `json:"routing_id"`
	StepNo      int32   `json:"step_no"`
	ProcessID   int64   `json:"process_id"`
	WorkCenterID int64  `json:"work_center_id"`
	StandardHours float64 `json:"standard_hours"`
	SetupHours   float64 `json:"setup_hours"`
	SortOrder    int32   `json:"sort_order"`
	Remark       string  `json:"remark"`
}

// TableName for GORM.
func (Routing) TableName() string      { return "routing" }
func (RoutingStep) TableName() string  { return "routing_step" }
