package biz

import (
	"context"
	"errors"
	"testing"
)

type presetStubRepo struct {
	getRoute *ProductRoute
	gotSteps []*ProductRouteStep
}

func (s *presetStubRepo) Create(ctx context.Context, r *ProductRoute) error { return nil }
func (s *presetStubRepo) Update(ctx context.Context, r *ProductRoute) error { return nil }
func (s *presetStubRepo) Get(ctx context.Context, id int64, tenantID int64) (*ProductRoute, error) {
	return s.getRoute, nil
}
func (s *presetStubRepo) List(ctx context.Context, tenantID int64, materialID *int64, equipmentTypeCode string, activeOnly bool) ([]*ProductRoute, error) {
	return nil, nil
}
func (s *presetStubRepo) NextVersion(ctx context.Context, tenantID, materialID int64) (int32, error) {
	return 1, nil
}
func (s *presetStubRepo) ReplaceSteps(ctx context.Context, routeID int64, steps []*ProductRouteStep) error {
	s.gotSteps = steps
	return nil
}
func (s *presetStubRepo) ListSteps(ctx context.Context, routeID int64) ([]*ProductRouteStep, error) {
	return nil, nil
}

var _ ProductRouteRepo = (*presetStubRepo)(nil)

func TestStepsForEquipmentType_knownCodes(t *testing.T) {
	t.Parallel()
	if n := len(StepsForEquipmentType("SOFT_POUCH_FC_CAP")); n != 8 {
		t.Fatalf("SOFT_POUCH_FC_CAP: want 8 steps, got %d", n)
	}
	if n := len(StepsForEquipmentType("SORTING_EQUIPMENT")); n != 6 {
		t.Fatalf("SORTING_EQUIPMENT: want 6 steps, got %d", n)
	}
	if StepsForEquipmentType("UNKNOWN_TYPE") != nil {
		t.Fatal("unknown code should return nil slice")
	}
}

func TestBuildProductRouteStepsFromPresets_deptAndOrderType(t *testing.T) {
	t.Parallel()
	p := StepsForEquipmentType("OCV_EQUIPMENT")
	steps := BuildProductRouteStepsFromPresets(99, p)
	if len(steps) != 6 {
		t.Fatalf("len=%d", len(steps))
	}
	for _, st := range steps {
		if st.DeptID != 99 {
			t.Fatalf("dept %d", st.DeptID)
		}
		if st.OrderType != OrderTypeProcess {
			t.Fatalf("order_type %d", st.OrderType)
		}
		if st.PlanQty < 1 {
			t.Fatal(st.PlanQty)
		}
	}
}

func TestManufacturingUsecase_ApplyEquipmentPresetSteps_success(t *testing.T) {
	t.Parallel()
	repo := &presetStubRepo{
		getRoute: &ProductRoute{
			ID: 5, TenantID: 1, MaterialID: 2,
			EquipmentTypeCode: "OCV_EQUIPMENT",
		},
	}
	uc := NewManufacturingUsecase(repo, nil, nil)
	if err := uc.ApplyEquipmentPresetSteps(context.Background(), 5, 1, 42); err != nil {
		t.Fatal(err)
	}
	if len(repo.gotSteps) != 6 {
		t.Fatalf("replace steps len=%d", len(repo.gotSteps))
	}
	for _, st := range repo.gotSteps {
		if st.DeptID != 42 {
			t.Fatal(st.DeptID)
		}
	}
}

func TestManufacturingUsecase_ApplyEquipmentPresetSteps_noPreset(t *testing.T) {
	t.Parallel()
	repo := &presetStubRepo{
		getRoute: &ProductRoute{
			ID: 5, TenantID: 1,
			EquipmentTypeCode: "CUSTOM_UNKNOWN_EQ",
		},
	}
	uc := NewManufacturingUsecase(repo, nil, nil)
	err := uc.ApplyEquipmentPresetSteps(context.Background(), 5, 1, 42)
	if !errors.Is(err, ErrEquipmentPresetNotFound) {
		t.Fatalf("want ErrEquipmentPresetNotFound, got %v", err)
	}
}

func TestManufacturingUsecase_ApplyEquipmentPresetSteps_universalRoute(t *testing.T) {
	t.Parallel()
	repo := &presetStubRepo{
		getRoute: &ProductRoute{
			ID: 5, TenantID: 1,
			EquipmentTypeCode: "",
		},
	}
	uc := NewManufacturingUsecase(repo, nil, nil)
	err := uc.ApplyEquipmentPresetSteps(context.Background(), 5, 1, 42)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("want ErrInvalidInput, got %v", err)
	}
}

func TestManufacturingUsecase_ApplyEquipmentPresetSteps_badArgs(t *testing.T) {
	t.Parallel()
	repo := &presetStubRepo{getRoute: &ProductRoute{EquipmentTypeCode: "OCV_EQUIPMENT"}}
	uc := NewManufacturingUsecase(repo, nil, nil)
	if err := uc.ApplyEquipmentPresetSteps(context.Background(), 0, 1, 42); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("got %v", err)
	}
	if err := uc.ApplyEquipmentPresetSteps(context.Background(), 5, 1, 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("got %v", err)
	}
}

func TestManufacturingUsecase_ApplyEquipmentPresetSteps_routeMissing(t *testing.T) {
	t.Parallel()
	repo := &presetStubRepo{getRoute: nil}
	uc := NewManufacturingUsecase(repo, nil, nil)
	err := uc.ApplyEquipmentPresetSteps(context.Background(), 99, 1, 10)
	if !errors.Is(err, ErrProductRouteNotFound) {
		t.Fatalf("got %v", err)
	}
}
