package data

import (
	"context"
	"errors"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type dictRepo struct {
	data *Data
	log  *log.Helper
}

// NewDictRepo creates a new biz.DictRepo implementation.
func NewDictRepo(data *Data, logger log.Logger) biz.DictRepo {
	return &dictRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// ---------- Dictionary CRUD ----------

func (r *dictRepo) CreateDict(ctx context.Context, d *biz.Dictionary) error {
	return wrapDuplicateError(
		r.data.DB.WithContext(ctx).Create(d).Error,
		biz.ErrDictCodeExists,
	)
}

func (r *dictRepo) UpdateDict(ctx context.Context, d *biz.Dictionary) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.Dictionary{}).
		Where("id = ? AND version = ?", d.ID, d.Version).
		Updates(map[string]interface{}{
			"dict_name":   d.DictName,
			"description": d.Description,
			"status":      d.Status,
			"version":     d.Version + 1,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUpdateConflict
	}
	d.Version++
	return nil
}

func (r *dictRepo) DeleteDict(ctx context.Context, tenantId int64, dictCode string) error {
	tx := r.data.DB.WithContext(ctx).Begin()

	// Delete all items under this dictionary
	if err := tx.Where("tenant_id = ? AND dict_code = ?", tenantId, dictCode).
		Delete(&biz.DictionaryItem{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Delete the dictionary itself
	result := tx.Where("tenant_id = ? AND dict_code = ?", tenantId, dictCode).
		Delete(&biz.Dictionary{})
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	if result.RowsAffected == 0 {
		tx.Rollback()
		return ErrNotFound
	}

	return tx.Commit().Error
}

func (r *dictRepo) FindDictByCode(ctx context.Context, tenantId int64, dictCode string) (*biz.Dictionary, error) {
	var d biz.Dictionary
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND dict_code = ?", tenantId, dictCode).
		First(&d).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *dictRepo) ListDicts(ctx context.Context, tenantId int64) ([]*biz.Dictionary, error) {
	var dicts []*biz.Dictionary
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ?", tenantId).
		Order("id ASC").
		Find(&dicts).Error
	if err != nil {
		return nil, err
	}
	return dicts, nil
}

// ---------- Dictionary Item CRUD ----------

func (r *dictRepo) CreateItem(ctx context.Context, item *biz.DictionaryItem) error {
	return r.data.DB.WithContext(ctx).Create(item).Error
}

func (r *dictRepo) UpdateItem(ctx context.Context, item *biz.DictionaryItem) error {
	result := r.data.DB.WithContext(ctx).Model(&biz.DictionaryItem{}).
		Where("id = ? AND version = ?", item.ID, item.Version).
		Updates(map[string]interface{}{
			"item_name":   item.ItemName,
			"item_value":  item.ItemValue,
			"sort_order":  item.SortOrder,
			"parent_code": item.ParentCode,
			"status":      item.Status,
			"ext":         item.Ext,
			"version":     item.Version + 1,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUpdateConflict
	}
	item.Version++
	return nil
}

func (r *dictRepo) DeleteItem(ctx context.Context, id int64) error {
	result := r.data.DB.WithContext(ctx).Delete(&biz.DictionaryItem{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *dictRepo) FindItemById(ctx context.Context, id int64) (*biz.DictionaryItem, error) {
	var item biz.DictionaryItem
	err := r.data.DB.WithContext(ctx).
		Where("id = ?", id).
		First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *dictRepo) ListItems(ctx context.Context, tenantId int64, dictCode string) ([]*biz.DictionaryItem, error) {
	var items []*biz.DictionaryItem
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND dict_code = ?", tenantId, dictCode).
		Order("sort_order ASC, id ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *dictRepo) BatchGetItems(ctx context.Context, tenantId int64, dictCodes []string) (map[string][]*biz.DictionaryItem, error) {
	var items []*biz.DictionaryItem
	err := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND dict_code IN ?", tenantId, dictCodes).
		Order("sort_order ASC, id ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}

	result := make(map[string][]*biz.DictionaryItem, len(dictCodes))
	for _, item := range items {
		result[item.DictCode] = append(result[item.DictCode], item)
	}
	return result, nil
}
