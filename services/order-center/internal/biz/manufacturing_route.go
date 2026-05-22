package biz

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// ProductRoute is a reusable manufacturing template header (per tenant + material + version).
type ProductRoute struct {
	ID                  int64  `json:"id"`
	TenantID            int64  `json:"tenant_id"`
	MaterialID          int64  `json:"material_id"`
	EquipmentTypeCode   string `json:"equipment_type_code"` // dictionary EQUIPMENT_TYPE item_code
	Name                string `json:"name"`
	Version             int32  `json:"version"`
	IsActive            bool   `json:"is_active"`
	Remark              string `json:"remark"`
}

// ProductRouteStep is one ordered ops step in a route.
type ProductRouteStep struct {
	ID                int64   `json:"id"`
	RouteID           int64   `json:"route_id"`
	SeqOrder          int     `json:"seq_order"`
	StepName          string  `json:"step_name"`
	DeptID            int64   `json:"dept_id"`
	OrderType         int8    `json:"order_type"`
	PlanQty           int     `json:"plan_qty"`
	PerUnit           bool    `json:"per_unit"` // false = generated once per wizard call
	RequireInspection bool    `json:"require_inspection"`
	ApprovedHours     float64 `json:"approved_hours"`
	Remark            string  `json:"remark"`
}

// ProductRouteRepo persists route templates.
type ProductRouteRepo interface {
	Create(ctx context.Context, r *ProductRoute) error
	Update(ctx context.Context, r *ProductRoute) error
	Get(ctx context.Context, id int64, tenantID int64) (*ProductRoute, error)
	List(ctx context.Context, tenantID int64, materialID *int64, equipmentTypeCode string, activeOnly bool) ([]*ProductRoute, error)
	NextVersion(ctx context.Context, tenantID, materialID int64) (int32, error)
	ReplaceSteps(ctx context.Context, routeID int64, steps []*ProductRouteStep) error
	ListSteps(ctx context.Context, routeID int64) ([]*ProductRouteStep, error)
}

// GenerateFromRouteReq controls batch work order instantiation from a template.
type GenerateFromRouteReq struct {
	TenantID         int64
	RouteID          int64
	MaterialID       int64
	ContractLabel    string
	TotalUnits       int
	StartUnit        int
	EndUnit          int
	PlanStart        string
	PlanEnd          string
	Priority         int8
	CreatedBy        int64
	ClientBatchID    string
	ExtraDescription string
}

// ManufacturingUsecase exposes route authoring and generated work orders.
type ManufacturingUsecase struct {
	routes ProductRouteRepo
	orders OrderRepo
	wo     *WorkOrderService
}

// NewManufacturingUsecase constructs the use-case.
func NewManufacturingUsecase(routes ProductRouteRepo, orders OrderRepo, wo *WorkOrderService) *ManufacturingUsecase {
	return &ManufacturingUsecase{routes: routes, orders: orders, wo: wo}
}

// ListRoutes lists templates filtered by tenant and optional material / equipment_type_code.
func (u *ManufacturingUsecase) ListRoutes(ctx context.Context, tenantID int64, materialID *int64, equipmentTypeCode string, activeOnly bool) ([]*ProductRoute, error) {
	return u.routes.List(ctx, tenantID, materialID, strings.TrimSpace(equipmentTypeCode), activeOnly)
}

// GetRoute fetches one template header.
func (u *ManufacturingUsecase) GetRoute(ctx context.Context, id int64, tenantID int64) (*ProductRoute, error) {
	return u.routes.Get(ctx, id, tenantID)
}

// UpdateRoute updates metadata header only.
func (u *ManufacturingUsecase) UpdateRoute(ctx context.Context, route *ProductRoute) error {
	return u.routes.Update(ctx, route)
}

// Steps returns persisted steps sorted by seq.
func (u *ManufacturingUsecase) Steps(ctx context.Context, routeID int64) ([]*ProductRouteStep, error) {
	return u.routes.ListSteps(ctx, routeID)
}

// CreateRoute allocates the next material version.
// When equipmentTypeCode is empty the route is universal (all equipment types).
func (u *ManufacturingUsecase) CreateRoute(ctx context.Context, tenantID int64, materialID int64, equipmentTypeCode, name, remark string, isActive bool) (*ProductRoute, error) {
	eq := strings.TrimSpace(equipmentTypeCode)
	if tenantID <= 0 || materialID <= 0 || name == "" {
		return nil, fmt.Errorf("%w: tenant_id material_id name required", ErrInvalidInput)
	}
	v, err := u.routes.NextVersion(ctx, tenantID, materialID)
	if err != nil {
		return nil, err
	}
	pr := &ProductRoute{
		TenantID:          tenantID,
		MaterialID:        materialID,
		EquipmentTypeCode: eq,
		Name:              name,
		Version:           v,
		IsActive:          isActive,
		Remark:            remark,
	}
	if err := u.routes.Create(ctx, pr); err != nil {
		return nil, err
	}
	return pr, nil
}

// ReplaceSteps validates and persists ordered steps for a route.
func (u *ManufacturingUsecase) ReplaceSteps(ctx context.Context, routeID int64, tenantID int64, steps []*ProductRouteStep) error {
	route, err := u.routes.Get(ctx, routeID, tenantID)
	if err != nil {
		return err
	}
	if route == nil {
		return ErrProductRouteNotFound
	}
	seqSeen := map[int]struct{}{}
	for i := range steps {
		st := steps[i]
		if st == nil {
			return fmt.Errorf("%w: step %d is nil", ErrInvalidInput, i)
		}
		st.RouteID = routeID
		if st.SeqOrder <= 0 {
			return fmt.Errorf("%w: step %d seq_order must be positive", ErrInvalidInput, i)
		}
		if _, dup := seqSeen[st.SeqOrder]; dup {
			return fmt.Errorf("%w: duplicate seq_order %d", ErrInvalidInput, st.SeqOrder)
		}
		seqSeen[st.SeqOrder] = struct{}{}
		if st.StepName == "" {
			return fmt.Errorf("%w: step %d name required", ErrInvalidInput, i)
		}
		if st.DeptID <= 0 {
			return fmt.Errorf("%w: step %d dept_id required", ErrInvalidInput, i)
		}
		if st.OrderType == 0 {
			return fmt.Errorf("%w: step %d order_type required", ErrInvalidInput, i)
		}
		if st.PlanQty <= 0 {
			st.PlanQty = 1
		}
	}
	return u.routes.ReplaceSteps(ctx, routeID, steps)
}

// ApplyEquipmentPresetSteps replaces all steps with the standard sequence for the route's equipment_type_code.
// Requires a specific EQUIPMENT_TYPE code on the route (not universal); defaultDeptID is applied to every step.
func (u *ManufacturingUsecase) ApplyEquipmentPresetSteps(ctx context.Context, routeID, tenantID, defaultDeptID int64) error {
	if routeID <= 0 || tenantID <= 0 || defaultDeptID <= 0 {
		return fmt.Errorf("%w: route_id tenant_id default_dept_id required", ErrInvalidInput)
	}
	route, err := u.routes.Get(ctx, routeID, tenantID)
	if err != nil {
		return err
	}
	if route == nil {
		return ErrProductRouteNotFound
	}
	eq := strings.TrimSpace(route.EquipmentTypeCode)
	if eq == "" {
		return fmt.Errorf("%w: select equipment type on the template before applying standard steps", ErrInvalidInput)
	}
	presets := StepsForEquipmentType(eq)
	if len(presets) == 0 {
		return ErrEquipmentPresetNotFound
	}
	steps := BuildProductRouteStepsFromPresets(defaultDeptID, presets)
	return u.ReplaceSteps(ctx, routeID, tenantID, steps)
}

// GenerateWorkOrders creates draft work orders from route + wizard context.
func (u *ManufacturingUsecase) GenerateWorkOrders(ctx context.Context, req *GenerateFromRouteReq) ([]*WorkOrder, error) {
	if req == nil {
		return nil, fmt.Errorf("%w: request required", ErrInvalidInput)
	}
	if req.TenantID <= 0 || req.RouteID <= 0 || req.CreatedBy <= 0 {
		return nil, fmt.Errorf("%w: tenant_id route_id created_by required", ErrInvalidInput)
	}
	if req.TotalUnits <= 0 || req.StartUnit < 1 || req.EndUnit < req.StartUnit || req.EndUnit > req.TotalUnits {
		return nil, fmt.Errorf("%w: invalid unit range vs total_units", ErrInvalidInput)
	}
	if strings.TrimSpace(req.ContractLabel) == "" {
		return nil, fmt.Errorf("%w: contract_label required", ErrInvalidInput)
	}
	if req.PlanStart == "" || req.PlanEnd == "" {
		return nil, fmt.Errorf("%w: plan_start plan_end required (YYYY-MM-DD)", ErrInvalidInput)
	}

	batch := strings.TrimSpace(req.ClientBatchID)
	if batch == "" {
		batch = uuid.New().String()
	}
	existing, err := u.orders.ListByRouteBatch(ctx, req.TenantID, batch)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return existing, nil
	}

	route, err := u.routes.Get(ctx, req.RouteID, req.TenantID)
	if err != nil {
		return nil, err
	}
	if route == nil {
		return nil, ErrProductRouteNotFound
	}
	if req.MaterialID != route.MaterialID {
		return nil, fmt.Errorf("%w: material_id does not match route", ErrInvalidInput)
	}
	if req.MaterialID <= 0 {
		return nil, fmt.Errorf("%w: material_id required", ErrInvalidInput)
	}

	steps, err := u.routes.ListSteps(ctx, route.ID)
	if err != nil {
		return nil, err
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("%w: route has no steps", ErrInvalidInput)
	}

	if req.Priority <= 0 {
		req.Priority = 5
	}

	var created []*WorkOrder
	routeIDCopy := route.ID

	for _, st := range steps {
		stepSeqCopy := st.SeqOrder

		if !st.PerUnit {
			title := fmt.Sprintf("%s 合同级 - %s", req.ContractLabel, st.StepName)
			desc := buildStepDescription(req.ExtraDescription, st.Remark, route.ID, batch)
			wo := u.buildDraftWO(req, batch, title, desc, st, nil, routeIDCopy, stepSeqCopy)
			if err := u.wo.Create(ctx, wo); err != nil {
				return created, fmt.Errorf("create batch step %s: %w", st.StepName, err)
			}
			created = append(created, wo)
			continue
		}

		for ui := req.StartUnit; ui <= req.EndUnit; ui++ {
			idx := ui
			title := fmt.Sprintf("%s 第 %d/%d 套 - %s", req.ContractLabel, idx, req.TotalUnits, st.StepName)
			desc := buildStepDescription(req.ExtraDescription, st.Remark, route.ID, batch)
			wo := u.buildDraftWO(req, batch, title, desc, st, &idx, routeIDCopy, stepSeqCopy)
			if err := u.wo.Create(ctx, wo); err != nil {
				return created, fmt.Errorf("create unit %d step %s: %w", idx, st.StepName, err)
			}
			created = append(created, wo)
		}
	}

	return created, nil
}

func buildStepDescription(extraDesc, stepRemark string, routeID int64, batch string) string {
	var b strings.Builder
	if es := strings.TrimSpace(extraDesc); es != "" {
		b.WriteString(es)
	}
	if sr := strings.TrimSpace(stepRemark); sr != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString("[" + sr + "]")
	}
	h := fmt.Sprintf("路由#%d 批次:%s", routeID, batch)
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	b.WriteString(h)
	return b.String()
}

func (u *ManufacturingUsecase) buildDraftWO(
	req *GenerateFromRouteReq,
	batch, title, desc string,
	st *ProductRouteStep,
	machineUnit *int,
	routeID int64,
	routeStepSeq int,
) *WorkOrder {
	return &WorkOrder{
		TenantID:          req.TenantID,
		OrderType:         st.OrderType,
		Title:             title,
		Description:       desc,
		Priority:          req.Priority,
		ApprovedHours:     st.ApprovedHours,
		PlanStart:         req.PlanStart,
		PlanEnd:           req.PlanEnd,
		PlanQty:           st.PlanQty,
		ProductID:         req.MaterialID,
		DeptID:            st.DeptID,
		RequireInspection: st.RequireInspection,
		CreatedBy:         req.CreatedBy,
		RouteBatchID:      batch,
		RouteID:           routeID,
		RouteStepSeq:      routeStepSeq,
		MachineUnitIndex:  machineUnit,
	}
}
