package service

import (
	"fmt"
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// MaterialService handles HTTP requests for material master data management.
type MaterialService struct {
	uc *biz.MaterialUseCase
}

// NewMaterialService creates a new MaterialService.
func NewMaterialService(uc *biz.MaterialUseCase) *MaterialService {
	return &MaterialService{uc: uc}
}

// CreateMaterialRequest is the request body for creating a material.
type CreateMaterialRequest struct {
	TenantId        int64                  `json:"tenant_id"`
	MaterialCode    string                 `json:"material_code"`
	MaterialName    string                 `json:"material_name"`
	Category        string                 `json:"category"`
	MaterialType    int32                  `json:"material_type"`
	CategoryPath    string                 `json:"category_path"`
	Unit            string                 `json:"unit"`
	UnitWeight      float64                `json:"unit_weight"`
	WeightUnit      string                 `json:"weight_unit"`
	Specification   string                 `json:"specification"`
	SpecJSON        map[string]interface{} `json:"spec_json"`
	SupplierId      int64                  `json:"supplier_id"`
	LeadTimeDays    int32                  `json:"lead_time_days"`
	MinStockQty     float64                `json:"min_stock_qty"`
	MaxStockQty     float64                `json:"max_stock_qty"`
	SafetyStockQty  float64                `json:"safety_stock_qty"`
	IsBatchManaged  bool                   `json:"is_batch_managed"`
	ImageURL        string                 `json:"image_url"`
}

// Create handles POST /api/v1/materials
func (s *MaterialService) Create(ctx http.Context) error {
	req := new(CreateMaterialRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	m := &biz.Material{
		TenantId:       req.TenantId,
		MaterialCode:   req.MaterialCode,
		MaterialName:   req.MaterialName,
		Category:       req.Category,
		MaterialType:   req.MaterialType,
		CategoryPath:   req.CategoryPath,
		Unit:           req.Unit,
		UnitWeight:     req.UnitWeight,
		WeightUnit:     req.WeightUnit,
		Specification:  req.Specification,
		SpecJSON:       biz.MaterialSpecJSON(req.SpecJSON),
		SupplierId:     req.SupplierId,
		LeadTimeDays:   req.LeadTimeDays,
		MinStockQty:    req.MinStockQty,
		MaxStockQty:    req.MaxStockQty,
		SafetyStockQty: req.SafetyStockQty,
		IsBatchManaged: req.IsBatchManaged,
		ImageURL:       req.ImageURL,
		Status:         1,
	}

	if err := s.uc.Create(ctx, m); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, m)
}

// UpdateMaterialRequest is the request body for updating a material.
type UpdateMaterialRequest struct {
	MaterialName    string                 `json:"material_name"`
	Category        string                 `json:"category"`
	MaterialType    int32                  `json:"material_type"`
	CategoryPath    string                 `json:"category_path"`
	Unit            string                 `json:"unit"`
	UnitWeight      float64                `json:"unit_weight"`
	WeightUnit      string                 `json:"weight_unit"`
	Specification   string                 `json:"specification"`
	SpecJSON        map[string]interface{} `json:"spec_json"`
	SupplierId      int64                  `json:"supplier_id"`
	LeadTimeDays    int32                  `json:"lead_time_days"`
	MinStockQty     float64                `json:"min_stock_qty"`
	MaxStockQty     float64                `json:"max_stock_qty"`
	SafetyStockQty  float64                `json:"safety_stock_qty"`
	IsBatchManaged  bool                   `json:"is_batch_managed"`
	ImageURL        string                 `json:"image_url"`
	Status          int32                  `json:"status"`
}

// Update handles PUT /api/v1/materials/:id
func (s *MaterialService) Update(ctx http.Context) error {
	req := new(UpdateMaterialRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	m := &biz.Material{
		ID:             id,
		MaterialName:   req.MaterialName,
		Category:       req.Category,
		MaterialType:   req.MaterialType,
		CategoryPath:   req.CategoryPath,
		Unit:           req.Unit,
		UnitWeight:     req.UnitWeight,
		WeightUnit:     req.WeightUnit,
		Specification:  req.Specification,
		SpecJSON:       biz.MaterialSpecJSON(req.SpecJSON),
		SupplierId:     req.SupplierId,
		LeadTimeDays:   req.LeadTimeDays,
		MinStockQty:    req.MinStockQty,
		MaxStockQty:    req.MaxStockQty,
		SafetyStockQty: req.SafetyStockQty,
		IsBatchManaged: req.IsBatchManaged,
		ImageURL:       req.ImageURL,
		Status:         req.Status,
	}

	if err := s.uc.Update(ctx, m); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "material updated successfully",
	})
}

// Get handles GET /api/v1/materials/:id
func (s *MaterialService) Get(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	m, err := s.uc.Get(ctx, id)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, m)
}

// GetByCode handles GET /api/v1/materials/code/:tenantId/:code
func (s *MaterialService) GetByCode(ctx http.Context) error {
	tenantIdStr := ctx.Vars()["tenantId"]
	code := ctx.Vars()["code"]

	if len(tenantIdStr) == 0 {
		return fmt.Errorf("missing tenantId")
	}
	tenantId, err := strconv.ParseInt(tenantIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	if len(code) == 0 {
		return fmt.Errorf("missing code")
	}

	m, err := s.uc.GetByCode(ctx, tenantId, code[0])
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, m)
}

// Delete handles DELETE /api/v1/materials/:id
func (s *MaterialService) Delete(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	if err := s.uc.Delete(ctx, id); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "material deleted successfully",
	})
}

// List handles GET /api/v1/materials
func (s *MaterialService) List(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	keyword := ctx.Query().Get("keyword")
	category := ctx.Query().Get("category")
	pageStr := ctx.Query().Get("page")
	pageSizeStr := ctx.Query().Get("page_size")

	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)
	page := int32(1)
	pageSize := int32(20)

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = int32(p)
	}
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
		pageSize = int32(ps)
	}

	materials, total, err := s.uc.List(ctx, tenantId, keyword, category, page, pageSize)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"data":      materials,
	})
}
