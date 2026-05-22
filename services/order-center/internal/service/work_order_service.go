package service

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"feifanMES/services/order-center/internal/biz"
)

// WorkOrderService handles HTTP requests for work order operations.
type WorkOrderService struct {
	orderSvc  *biz.WorkOrderService
	grabSvc   *biz.GrabUsecase
	poolSvc   *biz.PoolUsecase
	reportSvc *biz.ReportUsecase
	hoursSvc  *biz.HoursUsecase
}

// NewWorkOrderService creates a new HTTP WorkOrderService.
func NewWorkOrderService(orderSvc *biz.WorkOrderService, grabSvc *biz.GrabUsecase, poolSvc *biz.PoolUsecase, reportSvc *biz.ReportUsecase, hoursSvc *biz.HoursUsecase) *WorkOrderService {
	return &WorkOrderService{
		orderSvc:  orderSvc,
		grabSvc:   grabSvc,
		poolSvc:   poolSvc,
		reportSvc: reportSvc,
		hoursSvc:  hoursSvc,
	}
}

// HandleCreate handles POST /api/v1/order/orders
func (s *WorkOrderService) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TenantID          int64   `json:"tenant_id"`
		OrderType         int8    `json:"order_type"`
		Title             string  `json:"title"`
		Description       string  `json:"description"`
		Priority          int8    `json:"priority"`
		ApprovedHours     float64 `json:"approved_hours"`
		PlanStart         string  `json:"plan_start"`
		PlanEnd           string  `json:"plan_end"`
		PlanQty           int     `json:"plan_qty"`
		ProductID         int64   `json:"product_id"`
		ComponentID       int64   `json:"component_id"`
		CustomerID        int64   `json:"customer_id"`
		DeptID            int64   `json:"dept_id"`
		RequireInspection bool    `json:"require_inspection"`
		CreatedBy         int64   `json:"created_by"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	order := &biz.WorkOrder{
		TenantID:          req.TenantID,
		OrderType:         req.OrderType,
		Title:             req.Title,
		Description:       req.Description,
		Priority:          req.Priority,
		ApprovedHours:     req.ApprovedHours,
		PlanStart:         req.PlanStart,
		PlanEnd:           req.PlanEnd,
		PlanQty:           req.PlanQty,
		ProductID:         req.ProductID,
		ComponentID:       req.ComponentID,
		CustomerID:        req.CustomerID,
		DeptID:            req.DeptID,
		RequireInspection: req.RequireInspection,
		CreatedBy:         req.CreatedBy,
	}

	if err := s.orderSvc.Create(r.Context(), order); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "created",
		"data":    order,
	})
}

// API path constants.
const (
	orderPathPrefix = "/api/v1/order/orders/"
)

// HandleUpdate handles PUT /api/v1/order/orders/{id}
func (s *WorkOrderService) HandleUpdate(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		Title             string  `json:"title"`
		Description       string  `json:"description"`
		Priority          int8    `json:"priority"`
		ApprovedHours     float64 `json:"approved_hours"`
		PlanStart         string  `json:"plan_start"`
		PlanEnd           string  `json:"plan_end"`
		PlanQty           int     `json:"plan_qty"`
		DeptID            int64   `json:"dept_id"`
		RequireInspection bool    `json:"require_inspection"`
		ProductID         int64   `json:"product_id"`
		ComponentID       int64   `json:"component_id"`
		CustomerID        int64   `json:"customer_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	order := &biz.WorkOrder{
		ID:                id,
		Title:             req.Title,
		Description:       req.Description,
		Priority:          req.Priority,
		ApprovedHours:     req.ApprovedHours,
		PlanStart:         req.PlanStart,
		PlanEnd:           req.PlanEnd,
		PlanQty:           req.PlanQty,
		DeptID:            req.DeptID,
		RequireInspection: req.RequireInspection,
		ProductID:         req.ProductID,
		ComponentID:       req.ComponentID,
		CustomerID:        req.CustomerID,
	}

	if err := s.orderSvc.Update(r.Context(), order); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// HandleGet handles GET /api/v1/order/orders/{id}
func (s *WorkOrderService) HandleGet(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	order, err := s.orderSvc.Get(r.Context(), id)
	if err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound {
			code = http.StatusNotFound
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": order})
}

// HandleList handles GET /api/v1/order/orders
func (s *WorkOrderService) HandleList(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)

	var filter biz.OrderFilter
	if s := r.URL.Query().Get("status"); s != "" {
		st, _ := strconv.ParseInt(s, 10, 8)
		stVal := biz.OrderStatus(st)
		filter.Status = &stVal
	}
	if t := r.URL.Query().Get("order_type"); t != "" {
		ot, _ := strconv.ParseInt(t, 10, 8)
		otVal := int8(ot)
		filter.OrderType = &otVal
	}
	if d := r.URL.Query().Get("dept_id"); d != "" {
		did, _ := strconv.ParseInt(d, 10, 64)
		filter.DeptID = &did
	}
	if a := r.URL.Query().Get("assignee_id"); a != "" {
		aid, _ := strconv.ParseInt(a, 10, 64)
		filter.AssigneeID = &aid
	}
	filter.Keyword = r.URL.Query().Get("keyword")
	filter.DateFrom = r.URL.Query().Get("date_from")
	filter.DateTo = r.URL.Query().Get("date_to")

	orders, total, err := s.orderSvc.List(r.Context(), tenantID, filter, int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeResult(w, 0, map[string]interface{}{
		"data":  orders,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// HandleTransition handles POST /api/v1/order/orders/{id}/transition
func (s *WorkOrderService) HandleTransition(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	path = strings.TrimSuffix(path, "/transition")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		OperatorID   int64  `json:"operator_id"`
		TenantID     int64  `json:"tenant_id"`
		TargetStatus int8   `json:"target_status"`
		Remark       string `json:"remark"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.orderSvc.Transition(r.Context(), orderID, req.OperatorID, req.TenantID, biz.OrderStatus(req.TargetStatus), req.Remark); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrConditionNotMet || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "transition completed"})
}

// HandlePool handles GET /api/v1/order/orders/pool
func (s *WorkOrderService) HandlePool(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)

	orders, total, err := s.poolSvc.GetPoolOrders(r.Context(), tenantID, nil, int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  orders,
		"total": total,
	})
}

// HandleGrab handles POST /api/v1/order/orders/{id}/grab
func (s *WorkOrderService) HandleGrab(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	path = strings.TrimSuffix(path, "/grab")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		EmployeeID int64 `json:"employee_id"`
		TenantID   int64 `json:"tenant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.grabSvc.Grab(r.Context(), orderID, req.EmployeeID, req.TenantID); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotInPool || err == biz.ErrGrabConflict || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "grabbed"})
}

// HandleReport handles POST /api/v1/order/orders/{id}/report
func (s *WorkOrderService) HandleReport(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	path = strings.TrimSuffix(path, "/report")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		OperatorID   int64 `json:"operator_id"`
		TenantID     int64 `json:"tenant_id"`
		CompletedQty int   `json:"completed_qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.reportSvc.ReportComplete(r.Context(), orderID, req.OperatorID, req.TenantID, req.CompletedQty); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound || err == biz.ErrInvalidTransition || err == biz.ErrInvalidInput {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "completed"})
}

// HandleMyOrders handles GET /api/v1/order/orders/my (H5) and GET /api/v1/order/orders/my-orders (PC)
func (s *WorkOrderService) HandleMyOrders(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	assigneeID, _ := strconv.ParseInt(r.URL.Query().Get("assignee_id"), 10, 64)

	if assigneeID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "assignee_id is required"})
		return
	}

	filter := biz.OrderFilter{
		AssigneeID: &assigneeID,
	}

	if s := r.URL.Query().Get("status"); s != "" {
		st, _ := strconv.ParseInt(s, 10, 8)
		stVal := biz.OrderStatus(st)
		filter.Status = &stVal
	}

	orders, total, err := s.orderSvc.List(r.Context(), tenantID, filter, int32(page), int32(pageSize))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  orders,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// HandleStart handles POST /api/v1/order/orders/{id}/start (H5: Claimed -> InProgress)
func (s *WorkOrderService) HandleStart(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	path = strings.TrimSuffix(path, "/start")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		OperatorID int64 `json:"operator_id"`
		TenantID   int64 `json:"tenant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.orderSvc.Transition(r.Context(), orderID, req.OperatorID, req.TenantID, biz.StatusInProgress, "start"); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "started"})
}

// HandleRework handles POST /api/v1/order/orders/{id}/rework (H5: Rework -> InProgress)
func (s *WorkOrderService) HandleRework(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	path = strings.TrimSuffix(path, "/rework")
	orderID, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	var req struct {
		OperatorID int64 `json:"operator_id"`
		TenantID   int64 `json:"tenant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.orderSvc.Transition(r.Context(), orderID, req.OperatorID, req.TenantID, biz.StatusInProgress, "rework_start"); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrInvalidTransition || err == biz.ErrOrderNotFound {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "rework started"})
}

// HandleSimpleReport handles POST /api/v1/order/orders/report with orderId in body
func (s *WorkOrderService) HandleSimpleReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderID      int64 `json:"order_id"`
		OperatorID   int64 `json:"operator_id"`
		TenantID     int64 `json:"tenant_id"`
		CompletedQty int   `json:"completed_qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := s.reportSvc.ReportComplete(r.Context(), req.OrderID, req.OperatorID, req.TenantID, req.CompletedQty); err != nil {
		code := http.StatusInternalServerError
		if err == biz.ErrOrderNotFound || err == biz.ErrInvalidTransition || err == biz.ErrInvalidInput {
			code = http.StatusBadRequest
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "completed"})
}

// HandleDelete handles DELETE /api/v1/order/orders/{id} — soft-cancel via state machine.
func (s *WorkOrderService) HandleDelete(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	id, err := strconv.ParseInt(strings.TrimSuffix(idStr, "/"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	order, err := s.orderSvc.Get(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}

	if err := s.orderSvc.Transition(r.Context(), id, 0, order.TenantID, biz.StatusCancelled, "admin delete"); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// HandleBatchReport handles POST /api/v1/order/orders/report/batch — record hours for multiple items.
func (s *WorkOrderService) HandleBatchReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderID    int64 `json:"order_id"`
		OperatorID int64 `json:"operator_id"`
		TenantID   int64 `json:"tenant_id"`
		Items      []struct {
			Date   string  `json:"date"`
			Hours  float64 `json:"hours"`
			Remark string  `json:"remark"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.OrderID == 0 || req.OperatorID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "order_id and operator_id are required"})
		return
	}

	var recorded int
	for _, item := range req.Items {
		if item.Hours <= 0 {
			continue
		}
		h := &biz.WorkHours{
			EmployeeID:  req.OperatorID,
			WorkOrderID: req.OrderID,
			ActualHours: item.Hours,
			Remark:      item.Remark,
			Source:      "batch_report",
		}
		if len(item.Date) >= 7 {
			h.YearMonth = item.Date[:7]
		}
		if err := s.hoursSvc.Record(r.Context(), h); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		recorded++
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "batch recorded",
		"recorded": recorded,
	})
}

// HandleStatusLogs handles GET /api/v1/order/orders/{id}/status-logs
func (s *WorkOrderService) HandleStatusLogs(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, orderPathPrefix)
	path = strings.TrimSuffix(path, "/status-logs")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
		return
	}

	logs, err := s.orderSvc.GetStatusLogs(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": logs})
}
