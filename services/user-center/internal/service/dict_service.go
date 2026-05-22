package service

import (
	"fmt"
	"strconv"
	"strings"

	"feifanMES/services/user-center/internal/biz"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// DictService handles HTTP requests for dictionary management.
type DictService struct {
	uc *biz.DictUseCase
}

// NewDictService creates a new DictService.
func NewDictService(uc *biz.DictUseCase) *DictService {
	return &DictService{uc: uc}
}

// ---------- Dictionary Definition ----------

// CreateDictRequest is the request body for creating a dictionary.
type CreateDictRequest struct {
	DictCode    string `json:"dict_code"`
	DictName    string `json:"dict_name"`
	Description string `json:"description"`
	TenantId    int64  `json:"tenant_id"`
}

// CreateDict handles POST /api/v1/dicts
func (s *DictService) CreateDict(ctx http.Context) error {
	req := new(CreateDictRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	d := &biz.Dictionary{
		DictCode:    req.DictCode,
		DictName:    req.DictName,
		Description: req.Description,
		TenantId:    req.TenantId,
		Status:      1,
	}

	if err := s.uc.CreateDict(ctx, d); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, d)
}

// UpdateDictRequest is the request body for updating a dictionary.
type UpdateDictRequest struct {
	DictName    string `json:"dict_name"`
	Description string `json:"description"`
	Status      int32  `json:"status"`
}

// UpdateDict handles PUT /api/v1/dicts/:id
func (s *DictService) UpdateDict(ctx http.Context) error {
	req := new(UpdateDictRequest)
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

	d := &biz.Dictionary{
		ID:          id,
		DictName:    req.DictName,
		Description: req.Description,
		Status:      req.Status,
	}

	if err := s.uc.UpdateDict(ctx, d); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "dictionary updated successfully",
	})
}

// GetDict handles GET /api/v1/dicts/:tenantId/:dictCode
func (s *DictService) GetDict(ctx http.Context) error {
	tenantIdStr := ctx.Vars()["tenantId"]
	dictCode := ctx.Vars()["dictCode"]

	if len(tenantIdStr) == 0 {
		return fmt.Errorf("missing tenantId")
	}
	tenantId, err := strconv.ParseInt(tenantIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	if len(dictCode) == 0 {
		return fmt.Errorf("missing dictCode")
	}

	d, err := s.uc.GetDict(ctx, tenantId, dictCode[0])
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, d)
}

// DeleteDict handles DELETE /api/v1/dicts/:tenantId/:dictCode
func (s *DictService) DeleteDict(ctx http.Context) error {
	tenantIdStr := ctx.Vars()["tenantId"]
	dictCode := ctx.Vars()["dictCode"]

	if len(tenantIdStr) == 0 {
		return fmt.Errorf("missing tenantId")
	}
	tenantId, err := strconv.ParseInt(tenantIdStr[0], 10, 64)
	if err != nil {
		return err
	}

	if len(dictCode) == 0 {
		return fmt.Errorf("missing dictCode")
	}

	if err := s.uc.DeleteDict(ctx, tenantId, dictCode[0]); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "dictionary deleted successfully",
	})
}

// ListDicts handles GET /api/v1/dicts
func (s *DictService) ListDicts(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)

	dicts, err := s.uc.ListDicts(ctx, tenantId)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"data":  dicts,
		"total": len(dicts),
	})
}

// ---------- Dictionary Items ----------

// CreateItemRequest is the request body for creating a dictionary item.
type CreateItemRequest struct {
	TenantId   int64                  `json:"tenant_id"`
	DictCode   string                 `json:"dict_code"`
	ItemCode   string                 `json:"item_code"`
	ItemName   string                 `json:"item_name"`
	ItemValue  string                 `json:"item_value"`
	SortOrder  int32                  `json:"sort_order"`
	ParentCode string                 `json:"parent_code"`
	Ext        map[string]interface{} `json:"ext"`
}

// CreateItem handles POST /api/v1/dicts/items
func (s *DictService) CreateItem(ctx http.Context) error {
	req := new(CreateItemRequest)
	if err := ctx.Bind(req); err != nil {
		return err
	}

	item := &biz.DictionaryItem{
		TenantId:   req.TenantId,
		DictCode:   req.DictCode,
		ItemCode:   req.ItemCode,
		ItemName:   req.ItemName,
		ItemValue:  req.ItemValue,
		SortOrder:  req.SortOrder,
		ParentCode: req.ParentCode,
		Status:     1,
		Ext:        biz.DictExtra(req.Ext),
	}

	if err := s.uc.CreateItem(ctx, item); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, item)
}

// UpdateItemRequest is the request body for updating a dictionary item.
type UpdateItemRequest struct {
	ItemName   string                 `json:"item_name"`
	ItemValue  string                 `json:"item_value"`
	SortOrder  int32                  `json:"sort_order"`
	ParentCode string                 `json:"parent_code"`
	Status     int32                  `json:"status"`
	Ext        map[string]interface{} `json:"ext"`
}

// UpdateItem handles PUT /api/v1/dicts/items/:id
func (s *DictService) UpdateItem(ctx http.Context) error {
	req := new(UpdateItemRequest)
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

	item := &biz.DictionaryItem{
		ID:         id,
		ItemName:   req.ItemName,
		ItemValue:  req.ItemValue,
		SortOrder:  req.SortOrder,
		ParentCode: req.ParentCode,
		Status:     req.Status,
		Ext:        biz.DictExtra(req.Ext),
	}

	if err := s.uc.UpdateItem(ctx, item); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "dictionary item updated successfully",
	})
}

// GetItem handles GET /api/v1/dicts/items/:id
func (s *DictService) GetItem(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	item, err := s.uc.GetItem(ctx, id)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, item)
}

// DeleteItem handles DELETE /api/v1/dicts/items/:id
func (s *DictService) DeleteItem(ctx http.Context) error {
	idStr := ctx.Vars()["id"]
	if len(idStr) == 0 {
		return fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idStr[0], 10, 64)
	if err != nil {
		return err
	}

	if err := s.uc.DeleteItem(ctx, id); err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"success": true,
		"message": "dictionary item deleted successfully",
	})
}

// ListItems handles GET /api/v1/dicts/items
func (s *DictService) ListItems(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	dictCode := ctx.Query().Get("dict_code")

	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)

	items, err := s.uc.ListItems(ctx, tenantId, dictCode)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"data":     items,
		"total":    len(items),
		"dictCode": dictCode,
	})
}

// BatchGetItems handles GET /api/v1/dicts/items/batch?tenant_id=&codes=a,b,c
func (s *DictService) BatchGetItems(ctx http.Context) error {
	tenantIdStr := ctx.Query().Get("tenant_id")
	codesStr := ctx.Query().Get("codes")

	tenantId, _ := strconv.ParseInt(tenantIdStr, 10, 64)
	dictCodes := strings.Split(codesStr, ",")
	if len(dictCodes) == 0 || (len(dictCodes) == 1 && dictCodes[0] == "") {
		return ctx.Result(200, map[string]interface{}{
			"data": map[string][]*biz.DictionaryItem{},
		})
	}

	result, err := s.uc.BatchGetItems(ctx, tenantId, dictCodes)
	if err != nil {
		return toHTTPError(err)
	}

	return ctx.Result(200, map[string]interface{}{
		"data": result,
	})
}
