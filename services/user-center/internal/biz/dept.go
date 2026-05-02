package biz

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Dept represents a department within a tenant, forming a tree structure.
type Dept struct {
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	DeptName     string         `gorm:"column:dept_name;type:varchar(100);not null" json:"dept_name"`
	DeptCode     string         `gorm:"column:dept_code;type:varchar(32)" json:"dept_code"`
	ParentId     int64          `gorm:"column:parent_id;default:0;index" json:"parent_id"`
	DeptLevel    int32          `gorm:"column:dept_level;default:1" json:"dept_level"`
	DeptType     int32          `gorm:"column:dept_type;default:0" json:"dept_type"`
	SortOrder    int32          `gorm:"column:sort_order;default:0" json:"sort_order"`
	Status       int32          `gorm:"column:status;default:1" json:"status"`
	HeadUserId   int64          `gorm:"column:head_user_id;default:0" json:"head_user_id"`
	ContactPhone string         `gorm:"column:contact_phone;type:varchar(20)" json:"contact_phone"`
	Location     string         `gorm:"column:location;type:varchar(200)" json:"location"`
	TenantId     int64          `gorm:"column:tenant_id;not null;index" json:"tenant_id"`
	Version      int32          `gorm:"column:version;default:1" json:"version"`
	CreatedAt    time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
	Children     []*Dept        `gorm:"-" json:"children,omitempty"`
}

// TableName specifies the table name for Dept.
func (Dept) TableName() string {
	return "department"
}

// DeptUseCase contains business logic for department management.
type DeptUseCase struct {
	repo DeptRepo
}

// NewDeptUseCase creates a new DeptUseCase.
func NewDeptUseCase(repo DeptRepo) *DeptUseCase {
	return &DeptUseCase{repo: repo}
}

// Create validates and creates a new department.
func (uc *DeptUseCase) Create(ctx context.Context, d *Dept) error {
	if d.DeptName == "" {
		return ErrDeptNameReq
	}
	if d.TenantId == 0 {
		return ErrTenantIDReq
	}
	return uc.repo.Create(ctx, d)
}

// Update validates and updates an existing department.
func (uc *DeptUseCase) Update(ctx context.Context, d *Dept) error {
	if d.ID == 0 {
		return ErrDeptIDReq
	}
	return uc.repo.Update(ctx, d)
}

// Delete removes a department after checking it has no children.
func (uc *DeptUseCase) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidDeptID
	}
	children, err := uc.repo.FindChildren(ctx, id)
	if err != nil {
		return err
	}
	if len(children) > 0 {
		return ErrDeptHasChildren
	}
	return uc.repo.Delete(ctx, id)
}

// Get retrieves a department by ID.
func (uc *DeptUseCase) Get(ctx context.Context, id int64) (*Dept, error) {
	if id <= 0 {
		return nil, ErrInvalidDeptID
	}
	return uc.repo.FindById(ctx, id)
}

// List retrieves a flat list of departments for a tenant.
func (uc *DeptUseCase) List(ctx context.Context, tenantId int64) ([]*Dept, error) {
	return uc.repo.List(ctx, tenantId)
}

// Tree retrieves departments for a tenant and builds a hierarchical tree.
func (uc *DeptUseCase) Tree(ctx context.Context, tenantId int64) ([]*Dept, error) {
	depts, err := uc.repo.List(ctx, tenantId)
	if err != nil {
		return nil, err
	}
	return BuildDeptTree(depts), nil
}

// FindChildren retrieves direct children of a department.
func (uc *DeptUseCase) FindChildren(ctx context.Context, parentId int64) ([]*Dept, error) {
	if parentId <= 0 {
		return nil, ErrInvalidDeptID
	}
	return uc.repo.FindChildren(ctx, parentId)
}

// BuildDeptTree constructs a hierarchical tree from a flat department list.
func BuildDeptTree(depts []*Dept) []*Dept {
	if len(depts) == 0 {
		return depts
	}

	nodeMap := make(map[int64]*Dept, len(depts))
	for i := range depts {
		nodeMap[depts[i].ID] = depts[i]
	}

	var roots []*Dept
	for _, d := range depts {
		if d.ParentId == 0 {
			roots = append(roots, d)
		} else {
			parent, ok := nodeMap[d.ParentId]
			if ok {
				parent.Children = append(parent.Children, d)
			} else {
				// Orphan node with non-existent parent, treat as root.
				roots = append(roots, d)
			}
		}
	}

	// If no root found but there are depts, treat all as roots.
	if len(roots) == 0 && len(depts) > 0 {
		roots = depts
	}

	return roots
}
