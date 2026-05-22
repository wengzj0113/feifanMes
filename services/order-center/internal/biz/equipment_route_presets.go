package biz

import "strings"

// OrderTypeProcess is 工序工单 (PS); aligns with schema comment and PC ORDER_TYPES.
const OrderTypeProcess int8 = 1

// RouteStepPreset is a blueprint for product_route_step rows before dept_id is bound at apply time.
type RouteStepPreset struct {
	SeqOrder          int
	StepName          string
	OrderType         int8
	PlanQty           int
	PerUnit           bool
	RequireInspection bool
	ApprovedHours     float64
	Remark            string
}

// equipmentRoutePresets maps EQUIPMENT_TYPE dictionary item_code → standard steps (appendix in product plan).
var equipmentRoutePresets = map[string][]RouteStepPreset{
	"SOFT_POUCH_FC_CAP": {
		{10, "上料与条码绑定（软包托盘/夹具就位）", OrderTypeProcess, 1, true, false, 0, ""},
		{20, "化成配方/工步下发与通道自检", OrderTypeProcess, 1, true, false, 0, ""},
		{30, "化成运行监控（温升/负压/告警响应）", OrderTypeProcess, 1, true, false, 0, ""},
		{40, "化成首件/巡检与数据抽检", OrderTypeProcess, 1, true, true, 0, ""},
		{50, "分容配方下发与节拍/库位确认", OrderTypeProcess, 1, true, false, 0, ""},
		{60, "分容执行与容量/内阻数据收口", OrderTypeProcess, 1, true, false, 0, ""},
		{70, "OCV/IR 复检（按工艺卡点）", OrderTypeProcess, 1, true, true, 0, ""},
		{80, "下料与状态标识、交接下一站", OrderTypeProcess, 1, true, false, 0, ""},
	},
	"CYLINDER_FC_CAP": {
		{10, "上料整形/扫码入库位", OrderTypeProcess, 1, true, false, 0, ""},
		{20, "化成夹具闭合与电气连接检查", OrderTypeProcess, 1, true, true, 0, ""},
		{30, "化成过程监控与安全联锁确认", OrderTypeProcess, 1, true, false, 0, ""},
		{40, "化成数据审核与放行", OrderTypeProcess, 1, true, true, 0, ""},
		{50, "分容执行与节拍确认", OrderTypeProcess, 1, true, false, 0, ""},
		{60, "容量分选参数加载与阈值确认", OrderTypeProcess, 1, true, true, 0, ""},
		{70, "出站外观/极性抽检", OrderTypeProcess, 1, true, true, 0, ""},
		{80, "下料装盘与交接", OrderTypeProcess, 1, true, false, 0, ""},
	},
	"PRISMATIC_FC_CAP": {
		{10, "上料工装定位与盖板/防爆阀方向确认", OrderTypeProcess, 1, true, true, 0, ""},
		{20, "化成注液后排气与静置窗口确认", OrderTypeProcess, 1, true, true, 0, ""},
		{30, "化成工步执行与温控/气压监控", OrderTypeProcess, 1, true, false, 0, ""},
		{40, "化成数据追溯与放行", OrderTypeProcess, 1, true, true, 0, ""},
		{50, "分容工步执行", OrderTypeProcess, 1, true, false, 0, ""},
		{60, "容量与 K 值/IR 等指标收口判定", OrderTypeProcess, 1, true, true, 0, ""},
		{70, "OCV/SOC 符合性抽检", OrderTypeProcess, 1, true, true, 0, ""},
		{80, "下线标识与半成品入库交接", OrderTypeProcess, 1, true, false, 0, ""},
	},
	"OCV_EQUIPMENT": {
		{10, "来料条码核对与静置时间窗口确认", OrderTypeProcess, 1, true, true, 0, ""},
		{20, "探针压力/通道标定自检", OrderTypeProcess, 1, true, true, 0, ""},
		{30, "OCV 批量测试执行", OrderTypeProcess, 1, true, false, 0, ""},
		{40, "OCV 数据上传与阈值比对", OrderTypeProcess, 1, true, false, 0, ""},
		{50, "NG 隔离与复测判定", OrderTypeProcess, 1, true, true, 0, ""},
		{60, "OK 放行与交接分选或入库", OrderTypeProcess, 1, true, true, 0, ""},
	},
	"SORTING_EQUIPMENT": {
		{10, "分选工单与档位模型/阈值版本确认", OrderTypeProcess, 1, false, true, 0, ""},
		{20, "来料条码与工单绑定", OrderTypeProcess, 1, true, false, 0, ""},
		{30, "机械分选执行与堵料巡检", OrderTypeProcess, 1, true, false, 0, ""},
		{40, "分选结果复盘与抽样复核", OrderTypeProcess, 1, true, true, 0, ""},
		{50, "NG 工单处理与结案", OrderTypeProcess, 1, true, true, 0, ""},
		{60, "OK 出库交接", OrderTypeProcess, 1, true, false, 0, ""},
	},
}

// StepsForEquipmentType returns a defensive copy of presets for the given EQUIPMENT_TYPE item_code, or nil if unknown.
func StepsForEquipmentType(equipmentTypeCode string) []RouteStepPreset {
	code := strings.TrimSpace(equipmentTypeCode)
	p := equipmentRoutePresets[code]
	if len(p) == 0 {
		return nil
	}
	out := make([]RouteStepPreset, len(p))
	copy(out, p)
	return out
}

// BuildProductRouteStepsFromPresets materializes repo-ready steps with RouteID left zero (ReplaceSteps ignores IDs on create path).
func BuildProductRouteStepsFromPresets(defaultDeptID int64, presets []RouteStepPreset) []*ProductRouteStep {
	steps := make([]*ProductRouteStep, 0, len(presets))
	for _, pr := range presets {
		pq := pr.PlanQty
		if pq <= 0 {
			pq = 1
		}
		ot := pr.OrderType
		if ot == 0 {
			ot = OrderTypeProcess
		}
		steps = append(steps, &ProductRouteStep{
			SeqOrder:          pr.SeqOrder,
			StepName:          pr.StepName,
			DeptID:            defaultDeptID,
			OrderType:         ot,
			PlanQty:           pq,
			PerUnit:           pr.PerUnit,
			RequireInspection: pr.RequireInspection,
			ApprovedHours:     pr.ApprovedHours,
			Remark:            pr.Remark,
		})
	}
	return steps
}
