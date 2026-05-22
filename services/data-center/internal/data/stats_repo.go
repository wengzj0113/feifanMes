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
	ID          int64  `gorm:"column:id;primaryKey"`
	TenantId    int64  `gorm:"column:tenant_id"`
	OrderNo     string `gorm:"column:order_no"`
	Status      int32  `gorm:"column:status"`
	OrderType   int32  `gorm:"column:order_type"`
	PlanQty     int    `gorm:"column:plan_qty"`
	CompletedQty int   `gorm:"column:completed_qty"`
	CreatedAt   string `gorm:"column:created_at"`
	UpdatedAt   string `gorm:"column:updated_at"`
	CycleEnd    string `gorm:"column:cycle_end"`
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

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND DATE(created_at) = CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.TodayOrders).Error; err != nil {
		return nil, fmt.Errorf("dashboard today orders: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 4", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.InProgressOrders).Error; err != nil {
		return nil, fmt.Errorf("dashboard in-progress orders: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 7 AND DATE(updated_at) = CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.TodayCompleted).Error; err != nil {
		return nil, fmt.Errorf("dashboard today completed: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).
		Table("quality_inspection").
		Where("tenant_id = ? AND status = 1", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.PendingQC).Error; err != nil {
		return nil, fmt.Errorf("dashboard pending QC: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 5", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.PendingReport).Error; err != nil {
		return nil, fmt.Errorf("dashboard pending report: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 2", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.PoolCount).Error; err != nil {
		return nil, fmt.Errorf("dashboard pool count: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status NOT IN (7,8) AND cycle_end IS NOT NULL AND cycle_end < CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&summary.OverdueCount).Error; err != nil {
		return nil, fmt.Errorf("dashboard overdue count: %w", err)
	}

	type statusCount struct {
		Status int32
		Count  int32
	}
	var rows []statusCount
	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("dashboard status distribution: %w", err)
	}
	for _, row := range rows {
		switch row.Status {
		case 1:
			summary.Status1 = row.Count
		case 2:
			summary.Status2 = row.Count
		case 3:
			summary.Status3 = row.Count
		case 4:
			summary.Status4 = row.Count
		case 5:
			summary.Status5 = row.Count
		case 6:
			summary.Status6 = row.Count
		case 7:
			summary.Status7 = row.Count
		case 8:
			summary.Status8 = row.Count
		case 9:
			summary.Status9 = row.Count
		case 10:
			summary.Status10 = row.Count
		}
	}

	return &summary, nil
}

func (r *statsRepo) GetTodayStats(ctx context.Context, tenantId int64) (*biz.TodayStats, error) {
	var stats biz.TodayStats

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND DATE(created_at) = CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.NewOrders).Error; err != nil {
		return nil, fmt.Errorf("today stats new orders: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 7 AND DATE(updated_at) = CURDATE()", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.CompletedOrders).Error; err != nil {
		return nil, fmt.Errorf("today stats completed: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&hoursModel{}).
		Where("tenant_id = ? AND work_date = CURDATE()", tenantId).
		Select("COALESCE(SUM(hours), 0) as total_hours").
		Scan(&stats.TotalHours).Error; err != nil {
		return nil, fmt.Errorf("today stats hours: %w", err)
	}

	type qcCount struct {
		PassCount int32
		FailCount int32
	}
	var qc qcCount
	if err := r.data.DB.WithContext(ctx).
		Table("quality_inspection").
		Where("tenant_id = ? AND DATE(created_at) = CURDATE()", tenantId).
		Select("COALESCE(SUM(CASE WHEN result = 1 THEN 1 ELSE 0 END), 0) as pass_count, COALESCE(SUM(CASE WHEN result = 2 THEN 1 ELSE 0 END), 0) as fail_count").
		Scan(&qc).Error; err != nil {
		return nil, fmt.Errorf("today stats QC: %w", err)
	}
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

	if err := query.Select("COUNT(*) as count").Scan(&stats.Total).Error; err != nil {
		return nil, fmt.Errorf("order stats total: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 7", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.Completed).Error; err != nil {
		return nil, fmt.Errorf("order stats completed: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 8", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.Cancelled).Error; err != nil {
		return nil, fmt.Errorf("order stats cancelled: %w", err)
	}

	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ? AND status = 6", tenantId).
		Select("COUNT(*) as count").
		Scan(&stats.Rework).Error; err != nil {
		return nil, fmt.Errorf("order stats rework: %w", err)
	}

	type statusCount struct {
		Status int32
		Count  int32
	}
	var statusRows []statusCount
	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&statusRows).Error; err != nil {
		return nil, fmt.Errorf("order stats by status: %w", err)
	}
	for _, row := range statusRows {
		stats.ByStatus[row.Status] = row.Count
	}

	type typeCount struct {
		OrderType int32
		Count     int32
	}
	var typeRows []typeCount
	if err := r.data.DB.WithContext(ctx).Model(&orderModel{}).
		Where("tenant_id = ?", tenantId).
		Select("order_type, COUNT(*) as count").
		Group("order_type").
		Scan(&typeRows).Error; err != nil {
		return nil, fmt.Errorf("order stats by type: %w", err)
	}
	for _, row := range typeRows {
		stats.ByType[row.OrderType] = row.Count
	}

	return stats, nil
}

func (r *statsRepo) GetOrderTrend(ctx context.Context, tenantId int64, days int32) ([]*biz.TrendPoint, []*biz.TrendPoint, error) {
	var createdTrend []*biz.TrendPoint
	if err := r.data.DB.WithContext(ctx).
		Raw(`SELECT DATE(created_at) as date, COUNT(*) as count
			 FROM work_order
			 WHERE tenant_id = ? AND created_at >= DATE_SUB(CURDATE(), INTERVAL ? DAY)
			 GROUP BY DATE(created_at)
			 ORDER BY date ASC`, tenantId, days).
		Scan(&createdTrend).Error; err != nil {
		return nil, nil, fmt.Errorf("order trend created: %w", err)
	}

	var completedTrend []*biz.TrendPoint
	if err := r.data.DB.WithContext(ctx).
		Raw(`SELECT DATE(updated_at) as date, COUNT(*) as count
			 FROM work_order
			 WHERE tenant_id = ? AND status = 7 AND updated_at >= DATE_SUB(CURDATE(), INTERVAL ? DAY)
			 GROUP BY DATE(updated_at)
			 ORDER BY date ASC`, tenantId, days).
		Scan(&completedTrend).Error; err != nil {
		return nil, nil, fmt.Errorf("order trend completed: %w", err)
	}

	return createdTrend, completedTrend, nil
}

func (r *statsRepo) GetProductionStats(ctx context.Context, tenantId int64, month string) (*biz.ProductionStats, error) {
	stats := &biz.ProductionStats{}

	if err := r.data.DB.WithContext(ctx).
		Raw(`SELECT
				COALESCE(SUM(o.plan_qty), 0) as total_planned,
				COALESCE(SUM(o.completed_qty), 0) as total_actual,
				COUNT(*) as total_orders,
				SUM(CASE WHEN o.status = 7 THEN 1 ELSE 0 END) as completed_orders
			 FROM work_order o
			 WHERE o.tenant_id = ? AND DATE_FORMAT(o.created_at, '%Y-%m') = ?`, tenantId, month).
		Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("production stats: %w", err)
	}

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

	if err := r.data.DB.WithContext(ctx).Raw(query, args...).Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("dept production: %w", err)
	}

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
	if err := r.data.DB.WithContext(ctx).Raw(countQuery, countArgs...).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("employee performance count: %w", err)
	}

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
	if err := r.data.DB.WithContext(ctx).Raw(query, args...).Scan(&results).Error; err != nil {
		return nil, 0, fmt.Errorf("employee performance data: %w", err)
	}

	return results, int32(total), nil
}

func (r *statsRepo) GetDeptPerformance(ctx context.Context, tenantId int64, month string) ([]*biz.DeptPerformance, error) {
	var results []*biz.DeptPerformance

	if err := r.data.DB.WithContext(ctx).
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
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("dept performance: %w", err)
	}

	return results, nil
}

func (r *statsRepo) GetHoursSummary(ctx context.Context, tenantId int64, month string) (*biz.HoursSummary, error) {
	summary := &biz.HoursSummary{}

	if err := r.data.DB.WithContext(ctx).
		Raw(`SELECT
				COALESCE(SUM(ht.hours), 0) as total_hours,
				COUNT(DISTINCT ht.employee_id) as total_workers,
				COALESCE(SUM(ht.hours) / NULLIF(COUNT(DISTINCT ht.employee_id), 0), 0) as avg_hours_per_worker,
				COALESCE(SUM(CASE WHEN ht.hours > 8 THEN ht.hours - 8 ELSE 0 END), 0) as overtime_hours
			 FROM hours_transaction ht
			 WHERE ht.tenant_id = ? AND DATE_FORMAT(ht.work_date, '%Y-%m') = ?`, tenantId, month).
		Scan(&summary).Error; err != nil {
		return nil, fmt.Errorf("hours summary: %w", err)
	}

	return summary, nil
}

func (r *statsRepo) GetMonthlyHours(ctx context.Context, tenantId int64, month string) ([]*biz.MonthlyHours, error) {
	var results []*biz.MonthlyHours

	if err := r.data.DB.WithContext(ctx).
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
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("monthly hours: %w", err)
	}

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
	csv := "Order ID,Order No,Status,Order Type,Plan Qty,Completed Qty,Created At\n"
	for _, o := range orders {
		csv += fmt.Sprintf("%d,%s,%d,%d,%d,%d,%s\n",
			o.ID, o.OrderNo, o.Status, o.OrderType, o.PlanQty, o.CompletedQty, o.CreatedAt)
	}

	return csv, nil
}
