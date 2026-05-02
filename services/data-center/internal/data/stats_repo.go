package data

import (
	"context"
	"fmt"

	"feifanMES/services/data-center/internal/biz"

	)

// statsRepo implements biz.StatsRepo.
type statsRepo struct {
	data *Data
}

// NewStatsRepo creates a new StatsRepo.
func NewStatsRepo(data *Data) biz.StatsRepo {
	return &statsRepo{data: data}
}

// orderModel represents a work order in the database.
type orderModel struct {
	ID         int64   `gorm:"column:id;primaryKey"`
	TenantId   int64   `gorm:"column:tenant_id"`
	OrderNo    string  `gorm:"column:order_no"`
	Status     int32   `gorm:"column:status"`
	OrderType  int32   `gorm:"column:order_type"`
	PlanQty    float64 `gorm:"column:plan_qty"`
	ActualQty  float64 `gorm:"column:actual_qty"`
	CreatedAt  string  `gorm:"column:created_at"`
	UpdatedAt  string  `gorm:"column:updated_at"`
	DeadlineAt string  `gorm:"column:deadline_at"`
}

func (orderModel) TableName() string {
	return "work_order"
}

// hoursModel represents a hours_transaction record.
type hoursModel struct {
	ID           int64   `gorm:"column:id;primaryKey"`
	TenantId     int64   `gorm:"column:tenant_id"`
	WorkOrderId  int64   `gorm:"column:work_order_id"`
	EmployeeId   int64   `gorm:"column:employee_id"`
	Hours        float64 `gorm:"column:hours"`
	WorkDate     string  `gorm:"column:work_date"`
}

func (hoursModel) TableName() string {
	return "hours_transaction"
}

// departmentModel represents a department.
type departmentModel struct {
	ID       int64  `gorm:"column:id;primaryKey"`
	TenantId int64  `gorm:"column:tenant_id"`
	DeptName string `gorm:"column:dept_name"`
}

func (departmentModel) TableName() string {
	return "department"
}

// employeeModel represents an employee (user table).
type employeeModel struct {
	ID       int64  `gorm:"column:id;primaryKey"`
	TenantId int64  `gorm:"column:tenant_id"`
	DeptId   int64  `gorm:"column:dept_id"`
	Name     string `gorm:"column:nickname"`
}

func (employeeModel) TableName() string {
	return "user"
}

func (r *statsRepo) GetDashboardSummary(ctx context.Context, tenantId int64) (*biz.DashboardSummary, error) {
	var summary biz.DashboardSummary

	// Total orders
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.TotalOrders)

	// Draft orders (status = 1)
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 1", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.PendingOrders)

	// In-progress orders (status = 4)
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 4", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.InProgressOrders)

	// Today completed
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 7 AND DATE(created_at) = CURDATE()", tenantId). // Closed = 7
		Select("COUNT(*) as count").
		Scan(&summary.TodayCompleted)

	// Pool count - orders in the grab pool (status = 2 = Published)
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 2", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.PoolCount)

	// Overdue count
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status NOT IN (7,8) AND deadline_at IS NOT NULL AND deadline_at < NOW()", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.OverdueCount)

	// Monthly hours
	r.data.DB.WithContext(ctx).Model(&hoursModel{}).
		Where("tenant_id = ? AND DATE_FORMAT(work_date, '%Y-%m') = DATE_FORMAT(NOW(), '%Y-%m')", tenantId).
		Select("COALESCE(SUM(hours), 0) as total_hours").
		Scan(&summary.MonthlyHours)

	return &summary, nil
}

func (r *statsRepo) GetTodayStats(ctx context.Context, tenantId int64) (*biz.TodayStats, error) {
	var stats biz.TodayStats

	// New orders today
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND DATE(created_at) = CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.NewOrders)

	// Completed today
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 7 AND DATE(updated_at) = CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.CompletedOrders)

	// Today's production hours
	r.data.DB.WithContext(ctx).Model(&hoursModel{}).
		Where("tenant_id = ? AND work_date = CURDATE()", tenantId).
		Select("COALESCE(SUM(hours), 0) as total_hours").
		Scan(&stats.TotalHours)

	// QC stats from quality_inspection
	type qcCount struct {
		PassCount int32
		FailCount int32
	}
	var qc qcCount
	r.data.DB.WithContext(ctx).
		Table("quality_inspection").
		Where("tenant_id = ? AND DATE(created_at) = CURDATE()", tenantId).
		Select("COALESCE(SUM(CASE WHEN result = 1 THEN 1 ELSE 0 END), 0) as pass_count, COALESCE(SUM(CASE WHEN result = 2 THEN 1 ELSE 0 END), 0) as fail_count").
		Scan(&qc)
	stats.QCPassCount = qc.PassCount
	stats.QCFailCount = qc.FailCount

	return &stats, nil
}

func (r *statsRepo) GetOrderStats(ctx context.Context, tenantId int64, dateFrom, dateTo string) (*biz.OrderStats, error) {
	stats := &biz.OrderStats{
		ByStatus: make(map[int32]int32),
		ByType:   make(map[int32]int32),
	}

	query := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId)

	if dateFrom != "" && dateTo != "" {
		query = query.Where("created_at BETWEEN ? AND ?", dateFrom, dateTo)
	}

	// Total
	query.Select("COUNT(*) as count").Scan(&stats.Total)

	// Completed (status = 7 = Closed)
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 7", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.Completed)

	// Cancelled (status = 8)
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 8", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.Cancelled)

	// Rework (status = 6)
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 6", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.Rework)

	// By status
	type statusCount struct {
		Status int32
		Count  int32
	}
	var statusRows []statusCount
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&statusRows)
	for _, row := range statusRows {
		stats.ByStatus[row.Status] = row.Count
	}

	// By type
	type typeCount struct {
		OrderType int32
		Count     int32
	}
	var typeRows []typeCount
	r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId).
		Select("order_type, COUNT(*) as count").
		Group("order_type").
		Scan(&typeRows)
	for _, row := range typeRows {
		stats.ByType[row.OrderType] = row.Count
	}

	return stats, nil
}

func (r *statsRepo) GetOrderTrend(ctx context.Context, tenantId int64, days int32) ([]*biz.TrendPoint, []*biz.TrendPoint, error) {
	// Created order trend
	var createdTrend []*biz.TrendPoint
	r.data.DB.WithContext(ctx).
		Raw(`SELECT DATE(created_at) as date, COUNT(*) as count
			 FROM work_order
			 WHERE tenant_id = ? AND created_at >= DATE_SUB(CURDATE(), INTERVAL ? DAY)
			 GROUP BY DATE(created_at)
			 ORDER BY date ASC`, tenantId, days).
		Scan(&createdTrend)

	// Completed order trend
	var completedTrend []*biz.TrendPoint
	r.data.DB.WithContext(ctx).
		Raw(`SELECT DATE(updated_at) as date, COUNT(*) as count
			 FROM work_order
			 WHERE tenant_id = ? AND status = 7 AND updated_at >= DATE_SUB(CURDATE(), INTERVAL ? DAY)
			 GROUP BY DATE(updated_at)
			 ORDER BY date ASC`, tenantId, days).
		Scan(&completedTrend)

	return createdTrend, completedTrend, nil
}

func (r *statsRepo) GetProductionStats(ctx context.Context, tenantId int64, month string) (*biz.ProductionStats, error) {
	stats := &biz.ProductionStats{}

	r.data.DB.WithContext(ctx).
		Raw(`SELECT
				COALESCE(SUM(o.plan_qty), 0) as total_planned,
				COALESCE(SUM(o.actual_qty), 0) as total_actual,
				COUNT(*) as total_orders,
				SUM(CASE WHEN o.status = 7 THEN 1 ELSE 0 END) as completed_orders
			 FROM work_order o
			 WHERE o.tenant_id = ? AND DATE_FORMAT(o.created_at, '%Y-%m') = ?`, tenantId, month).
		Scan(&stats)

	if stats.TotalPlanned > 0 {
		stats.CompletionRate = stats.TotalActual / stats.TotalPlanned * 100
	}

	return stats, nil
}

func (r *statsRepo) GetDeptProduction(ctx context.Context, tenantId int64, month string, deptId int64) ([]*biz.DeptProduction, error) {
	var results []*biz.DeptProduction

	query := `SELECT
				d.dept_name,
				COUNT(DISTINCT o.id) as order_count,
				COALESCE(SUM(ht.hours), 0) as total_hours,
				COALESCE(SUM(CASE WHEN o.status = 7 THEN 1 ELSE 0 END) * 100.0 / NULLIF(COUNT(*), 0), 0) as completion_rate
			  FROM department d
			  LEFT JOIN hours_transaction ht ON ht.employee_id IN (SELECT u.id FROM user u WHERE u.dept_id = d.id) AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?
			  LEFT JOIN work_order o ON o.id = ht.work_order_id
			  WHERE d.tenant_id = ?`

	args := []interface{}{month, tenantId}

	if deptId > 0 {
		query += " AND d.id = ?"
		args = append(args, deptId)
	}

	query += " GROUP BY d.id, d.dept_name ORDER BY total_hours DESC"

	r.data.DB.WithContext(ctx).Raw(query, args...).Scan(&results)

	return results, nil
}

func (r *statsRepo) GetEmployeePerformance(ctx context.Context, tenantId int64, month string, deptId int64, page, pageSize int32) ([]*biz.EmployeePerformance, int32, error) {
	var total int64

	// Count total
	countQuery := `SELECT COUNT(DISTINCT u.id)
				   FROM user u
				   JOIN hours_transaction ht ON ht.employee_id = u.id AND ht.tenant_id = u.tenant_id
				   WHERE u.tenant_id = ? AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?`
	countArgs := []interface{}{tenantId, month}

	if deptId > 0 {
		countQuery += " AND u.dept_id = ?"
		countArgs = append(countArgs, deptId)
	}
	r.data.DB.WithContext(ctx).Raw(countQuery, countArgs...).Scan(&total)

	// Fetch performance data
	offset := int((page - 1) * pageSize)
	query := `SELECT
				u.id as employee_id,
				u.nickname as employee_name,
				d.dept_name,
				COUNT(DISTINCT ht.work_order_id) as completed_orders,
				COALESCE(SUM(ht.hours), 0) as total_hours,
				COALESCE(SUM(ht.hours) / NULLIF(COUNT(DISTINCT ht.work_order_id), 0), 0) as avg_hours_per_order,
				0 as qc_pass_rate,
				0 as performance_score
			  FROM user u
			  JOIN department d ON d.id = u.dept_id AND d.tenant_id = u.tenant_id
			  JOIN hours_transaction ht ON ht.employee_id = u.id AND ht.tenant_id = u.tenant_id
			  WHERE u.tenant_id = ? AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?`

	args := []interface{}{tenantId, month}

	if deptId > 0 {
		query += " AND u.dept_id = ?"
		args = append(args, deptId)
	}

	query += " GROUP BY u.id, u.nickname, d.dept_name ORDER BY completed_orders DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	var results []*biz.EmployeePerformance
	r.data.DB.WithContext(ctx).Raw(query, args...).Scan(&results)

	return results, int32(total), nil
}

func (r *statsRepo) GetDeptPerformance(ctx context.Context, tenantId int64, month string) ([]*biz.DeptPerformance, error) {
	var results []*biz.DeptPerformance

	r.data.DB.WithContext(ctx).
		Raw(`SELECT
				d.dept_name,
				COUNT(DISTINCT o.id) as order_count,
				CASE WHEN COUNT(DISTINCT o.id) > 0
					 THEN SUM(CASE WHEN o.status = 7 THEN 1 ELSE 0 END) * 100.0 / COUNT(DISTINCT o.id)
					 ELSE 0
				END as completion_rate,
				COALESCE(AVG(ht.hours), 0) as avg_duration_hours
			 FROM department d
			 LEFT JOIN hours_transaction ht ON ht.employee_id IN (SELECT u.id FROM user u WHERE u.dept_id = d.id) AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?
			 LEFT JOIN work_order o ON o.id = ht.work_order_id
			 WHERE d.tenant_id = ?
			 GROUP BY d.id, d.dept_name
			 ORDER BY completion_rate DESC`, month, tenantId).
		Scan(&results)

	return results, nil
}

func (r *statsRepo) GetHoursSummary(ctx context.Context, tenantId int64, month string) (*biz.HoursSummary, error) {
	summary := &biz.HoursSummary{}

	r.data.DB.WithContext(ctx).
		Raw(`SELECT
				COALESCE(SUM(ht.hours), 0) as total_hours,
				COUNT(DISTINCT ht.employee_id) as total_workers,
				COALESCE(SUM(ht.hours) / NULLIF(COUNT(DISTINCT ht.employee_id), 0), 0) as avg_hours_per_worker,
				COALESCE(SUM(CASE WHEN ht.hours > 8 THEN ht.hours - 8 ELSE 0 END), 0) as overtime_hours
			 FROM hours_transaction ht
			 WHERE ht.tenant_id = ? AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?`, tenantId, month).
		Scan(&summary)

	return summary, nil
}

func (r *statsRepo) GetMonthlyHours(ctx context.Context, tenantId int64, month string) ([]*biz.MonthlyHours, error) {
	var results []*biz.MonthlyHours

	r.data.DB.WithContext(ctx).
		Raw(`SELECT
				d.dept_name,
				COALESCE(SUM(ht.hours), 0) as total_hours,
				COUNT(DISTINCT ht.employee_id) as worker_count,
				COALESCE(SUM(ht.hours) / NULLIF(COUNT(DISTINCT ht.employee_id), 0), 0) as avg_hours
			 FROM department d
			 LEFT JOIN hours_transaction ht ON ht.employee_id IN (SELECT u.id FROM user u WHERE u.dept_id = d.id) AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?
			 WHERE d.tenant_id = ?
			 GROUP BY d.id, d.dept_name
			 ORDER BY total_hours DESC`, month, tenantId).
		Scan(&results)

	return results, nil
}

func (r *statsRepo) ExportOrderReport(ctx context.Context, tenantId int64, dateFrom, dateTo string, status int32) (string, error) {
	var orders []orderModel
	query := r.data.DB.WithContext(ctx).
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantId, dateFrom, dateTo)

	if status > 0 {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&orders).Error; err != nil {
		return "", fmt.Errorf("export order report: %w", err)
	}

	// Generate CSV content
	csv := "Order ID,Order No,Status,Order Type,Plan Qty,Actual Qty,Created At\n"
	for _, o := range orders {
		csv += fmt.Sprintf("%d,%s,%d,%d,%.2f,%.2f,%s\n",
			o.ID, o.OrderNo, o.Status, o.OrderType, o.PlanQty, o.ActualQty, o.CreatedAt)
	}

	return csv, nil
}
