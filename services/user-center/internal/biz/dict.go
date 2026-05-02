package biz

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// DictExtra is a map of extensible attributes stored as JSON in the ext column.
type DictExtra map[string]interface{}

// Value implements driver.Valuer for MySQL JSON column.
func (e DictExtra) Value() (driver.Value, error) {
	if e == nil {
		return nil, nil
	}
	return json.Marshal(e)
}

// Scan implements sql.Scanner for reading from MySQL JSON column.
func (e *DictExtra) Scan(value interface{}) error {
	if value == nil {
		*e = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed for DictExtra")
	}
	return json.Unmarshal(bytes, e)
}

// Dictionary defines a code table within a tenant.
type Dictionary struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantId    int64          `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_dict" json:"tenant_id"`
	DictCode    string         `gorm:"column:dict_code;type:varchar(64);not null;uniqueIndex:idx_tenant_dict" json:"dict_code"`
	DictName    string         `gorm:"column:dict_name;type:varchar(200);not null" json:"dict_name"`
	Description string         `gorm:"column:description;type:varchar(500)" json:"description"`
	Status      int32          `gorm:"column:status;default:1" json:"status"`
	Version     int32          `gorm:"column:version;default:1" json:"version"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for Dictionary.
func (Dictionary) TableName() string {
	return "dictionary"
}

// DictionaryItem represents a single entry within a dictionary.
type DictionaryItem struct {
	ID         int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantId   int64          `gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_dict_item" json:"tenant_id"`
	DictCode   string         `gorm:"column:dict_code;type:varchar(64);not null;uniqueIndex:idx_tenant_dict_item" json:"dict_code"`
	ItemCode   string         `gorm:"column:item_code;type:varchar(64);not null;uniqueIndex:idx_tenant_dict_item" json:"item_code"`
	ItemName   string         `gorm:"column:item_name;type:varchar(200);not null" json:"item_name"`
	ItemValue  string         `gorm:"column:item_value;type:varchar(500)" json:"item_value"`
	SortOrder  int32          `gorm:"column:sort_order;default:0" json:"sort_order"`
	ParentCode string         `gorm:"column:parent_code;type:varchar(64)" json:"parent_code"`
	Status     int32          `gorm:"column:status;default:1" json:"status"`
	Ext        DictExtra      `gorm:"column:ext;type:json" json:"ext"`
	Version    int32          `gorm:"column:version;default:1" json:"version"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

// TableName specifies the table name for DictionaryItem.
func (DictionaryItem) TableName() string {
	return "dictionary_item"
}

// DictUseCase contains business logic for dictionary management.
type DictUseCase struct {
	repo DictRepo
}

// NewDictUseCase creates a new DictUseCase.
func NewDictUseCase(repo DictRepo) *DictUseCase {
	return &DictUseCase{repo: repo}
}

// CreateDict validates and creates a new dictionary definition.
func (uc *DictUseCase) CreateDict(ctx context.Context, d *Dictionary) error {
	if d.DictCode == "" {
		return ErrDictCodeReq
	}
	if d.DictName == "" {
		return ErrDictNameReq
	}
	if d.TenantId == 0 {
		return ErrTenantIDReq
	}
	existing, _ := uc.repo.FindDictByCode(ctx, d.TenantId, d.DictCode)
	if existing != nil {
		return ErrDictCodeExists
	}
	return uc.repo.CreateDict(ctx, d)
}

// UpdateDict validates and updates an existing dictionary definition.
func (uc *DictUseCase) UpdateDict(ctx context.Context, d *Dictionary) error {
	if d.ID == 0 {
		return ErrDictIDReq
	}
	return uc.repo.UpdateDict(ctx, d)
}

// GetDict retrieves a dictionary definition by tenant and code.
func (uc *DictUseCase) GetDict(ctx context.Context, tenantId int64, dictCode string) (*Dictionary, error) {
	if dictCode == "" {
		return nil, ErrDictCodeReq
	}
	return uc.repo.FindDictByCode(ctx, tenantId, dictCode)
}

// DeleteDict removes a dictionary definition and all its items.
func (uc *DictUseCase) DeleteDict(ctx context.Context, tenantId int64, dictCode string) error {
	if dictCode == "" {
		return ErrDictCodeReq
	}
	return uc.repo.DeleteDict(ctx, tenantId, dictCode)
}

// ListDicts retrieves all dictionary definitions for a tenant.
func (uc *DictUseCase) ListDicts(ctx context.Context, tenantId int64) ([]*Dictionary, error) {
	return uc.repo.ListDicts(ctx, tenantId)
}

// CreateItem validates and creates a new dictionary item.
func (uc *DictUseCase) CreateItem(ctx context.Context, item *DictionaryItem) error {
	if item.DictCode == "" {
		return ErrDictCodeReq
	}
	if item.ItemCode == "" {
		return ErrItemCodeReq
	}
	if item.ItemName == "" {
		return ErrItemNameReq
	}
	if item.TenantId == 0 {
		return ErrTenantIDReq
	}
	// Verify the dictionary exists
	_, err := uc.repo.FindDictByCode(ctx, item.TenantId, item.DictCode)
	if err != nil {
		return err
	}
	return uc.repo.CreateItem(ctx, item)
}

// UpdateItem validates and updates a dictionary item.
func (uc *DictUseCase) UpdateItem(ctx context.Context, item *DictionaryItem) error {
	if item.ID == 0 {
		return ErrItemIDReq
	}
	return uc.repo.UpdateItem(ctx, item)
}

// GetItem retrieves a dictionary item by ID.
func (uc *DictUseCase) GetItem(ctx context.Context, id int64) (*DictionaryItem, error) {
	if id <= 0 {
		return nil, ErrInvalidItemID
	}
	return uc.repo.FindItemById(ctx, id)
}

// DeleteItem removes a dictionary item.
func (uc *DictUseCase) DeleteItem(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidItemID
	}
	return uc.repo.DeleteItem(ctx, id)
}

// ListItems retrieves all items for a given dictionary code within a tenant.
func (uc *DictUseCase) ListItems(ctx context.Context, tenantId int64, dictCode string) ([]*DictionaryItem, error) {
	return uc.repo.ListItems(ctx, tenantId, dictCode)
}

// BatchGetItems retrieves items for multiple dictionary codes in a single call.
func (uc *DictUseCase) BatchGetItems(ctx context.Context, tenantId int64, dictCodes []string) (map[string][]*DictionaryItem, error) {
	return uc.repo.BatchGetItems(ctx, tenantId, dictCodes)
}
