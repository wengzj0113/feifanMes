package service

import (
	"fmt"
	"strconv"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// SkillService handles HTTP requests for skill management.
type SkillService struct {
	uc *biz.SkillUseCase
}

// NewSkillService creates a new SkillService.
func NewSkillService(uc *biz.SkillUseCase) *SkillService {
	return &SkillService{uc: uc}
}

// CreateSkillRequest is the request body for creating a skill.
type CreateSkillRequest struct {
	SkillCode string `json:"skill_code"`
	SkillName string `json:"skill_name"`
	Category  string `json:"category"`
	TenantId  int64  `json:"tenant_id"`
}

// Create handles POST /api/v1/skills
func (s *SkillService) Create(ctx http.Context) error {
	req := new(CreateSkillRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	skill := &biz.Skill{
		SkillCode: req.SkillCode,
		SkillName: req.SkillName,
		Category:  req.Category,
		TenantId:  req.TenantId,
		Status:    1,
	}

	if err := s.uc.Create(ctx, skill); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, skill)
}

// UpdateSkillRequest is the request body for updating a skill.
type UpdateSkillRequest struct {
	SkillName string `json:"skill_name"`
	Category  string `json:"category"`
	Status    int32  `json:"status"`
}

// Update handles PUT /api/v1/skills/:id
func (s *SkillService) Update(ctx http.Context) error {
	req := new(UpdateSkillRequest)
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

	skill := &biz.Skill{
		ID:        id,
		SkillName: req.SkillName,
		Category:  req.Category,
		Status:    req.Status,
	}

	if err := s.uc.Update(ctx, skill); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "skill updated successfully",
	})
}

// Get handles GET /api/v1/skills/:tenantId/:skillCode
func (s *SkillService) Get(ctx http.Context) error {
	tenantIdStr := ctx.Vars()["tenantId"]
	skillCode := ctx.Vars()["skillCode"]

	if len(tenantIdStr) == 0 {
		return fmt.Errorf("missing tenantId")
	}
	tenantId, err := strconv.ParseInt(tenantIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	if len(skillCode) == 0 {
		return fmt.Errorf("missing skillCode")
	}
	skill, err := s.uc.Get(ctx, tenantId, skillCode[0])
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, skill)
}

// List handles GET /api/v1/skills
func (s *SkillService) List(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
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

	skills, total, err := s.uc.List(ctx, tenantId, category, page, pageSize)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"total":  total,
		"page":   page,
		"limit":  pageSize,
		"skills": skills,
	})
}

// AssignSkillRequest is the request body for assigning a skill to an employee.
type AssignSkillRequest struct {
	EmployeeId int64  `json:"employee_id"`
	SkillCode  string `json:"skill_code"`
	TenantId   int64  `json:"tenant_id"`
	Level      string `json:"level"`
}

// AssignSkill handles POST /api/v1/skills/assign
func (s *SkillService) AssignSkill(ctx http.Context) error {
	req := new(AssignSkillRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	if err := s.uc.AssignSkill(ctx, req.EmployeeId, req.SkillCode, req.TenantId, req.Level); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "skill assigned successfully",
	})
}

// GetEmployeeSkills handles GET /api/v1/skills/employee/:employeeId
func (s *SkillService) GetEmployeeSkills(ctx http.Context) error {
	employeeIdStr := ctx.Vars()["employeeId"]
	if len(employeeIdStr) == 0 {
		return fmt.Errorf("missing employeeId")
	}
	employeeId, err := strconv.ParseInt(employeeIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	skills, err := s.uc.FindEmployeeSkills(ctx, employeeId)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"employee_id": employeeId,
		"skills":      skills,
	})
}
