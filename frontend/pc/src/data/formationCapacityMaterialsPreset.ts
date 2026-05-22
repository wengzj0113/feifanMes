/**
 * Default master data for lithium-battery formation + grading-capacity cabinet equipment manufacturing.
 * Import from 物料管理 using "导入锂电化成分容预设". Codes stay unique versus V2.1 seeds (MAT-FG-*).
 */
export interface FormationCapacityMaterialPreset {
  code: string;
  name: string;
  spec: string;
  unit: string;
  /** Aligns with material form categories */
  category: string;
}

export const FORMATION_CAPACITY_MATERIAL_PRESET: FormationCapacityMaterialPreset[] = [
  // 整机 / 套件（成品）
  { code: 'MAT-FC-CAB-CHG01', name: '锂电池化成电源柜整机', spec: '多通道 DC 模块化 水冷/风冷可选', unit: '套', category: '成品' },
  { code: 'MAT-FC-CAB-GR01', name: '锂电池分容（容量 grading）测试柜整机', spec: '恒流恒压 温控通道 并联能力可配', unit: '套', category: '成品' },
  { code: 'MAT-FC-JIG-VAC01', name: '负压化成针床组件', spec: '-75~-90kPa 软包/圆柱夹具适配', unit: '套', category: '成品' },
  { code: 'MAT-FC-THERM-CH01', name: '化成分容通道温控夹具', spec: '-20~120℃ PID 闭环 多通道绑定', unit: '套', category: '成品' },
  { code: 'MAT-FC-STACK-MOD01', name: '化成/分容功率堆栈模块总成', spec: '三相整流+PFC+DC/dc', unit: '套', category: '成品' },
  // 关键部件（半成品）
  { code: 'MAT-FC-AFE-CH32', name: '高边模拟前端通道板（AFE）', spec: '32ch 高精度电压采样 采样≥1ksps', unit: '块', category: '半成品' },
  { code: 'MAT-FC-PWR-STG01', name: '恒流功率级子板模块', spec: '5–100A 并联扩展 米勒钳位', unit: '块', category: '半成品' },
  { code: 'MAT-FC-CTRL-PLC01', name: 'PLC+运动与安全联锁控制单元', spec: '冗余急停 STO 与安全光幕接口', unit: '套', category: '半成品' },
  { code: 'MAT-FC-GW-ENET01', name: '工业以太网关（MES/EAP）', spec: 'OPC-UA / MQTT 设备心跳', unit: '台', category: '半成品' },
  { code: 'MAT-FC-SNS-TEMP01', name: '多路温度采集板', spec: 'K 型热电偶 8ch 绝缘耐压≥2.5kV', unit: '块', category: '半成品' },
  { code: 'MAT-FC-RELAY-HVDC', name: '高压直流继电器与采样组件', spec: '主接触器预充继电器 电弧抑制', unit: '套', category: '半成品' },
  { code: 'MAT-FC-CHG-CBL-HV', name: '化成主回路高压线缆束', spec: '耐温 105℃ EMC 双层屏蔽', unit: '批', category: '半成品' },
  // 电气与结构（原材料）
  { code: 'MAT-FC-CU-RAIL01', name: '镀镍铜排导轨套件', spec: '低感母排 表面处理雾锡', unit: '套', category: '原材料' },
  { code: 'MAT-FC-AL-PLT01', name: '控制柜钣金舱体板材包', spec: 'SECC 表面处理 防静电喷涂', unit: '套', category: '原材料' },
  { code: 'MAT-FC-IGBT-MOD02', name: 'IGBT/SiC 功率模块总成', spec: '1200V 等级 并联均流≤5%', unit: '件', category: '原材料' },
  // 耗材与辅料（辅料）
  { code: 'MAT-FC-CNCT-SPRNG', name: '分容化成弹簧测试探针耗材', spec: '铍铜镀金 万次寿命等级', unit: '盒', category: '辅料' },
  { code: 'MAT-FC-O-RNG-KIT01', name: '柜体门框密封硅胶条套件', spec: 'IP54 耐候', unit: '套', category: '辅料' },
  { code: 'MAT-FC-WIRE-LAB01', name: '弱电与控制线标签扎带套件', spec: '耐油标签 可追溯二维码', unit: '套', category: '辅料' },
  // --------- 增补：温控/环境与辅助电源 ---------
  { code: 'MAT-FC-COOL-CH01', name: '机柜温控冷水模块（板式换热+水泵）', spec: 'ΔT≥25kW@额定制冷 变频器兼容', unit: '套', category: '半成品' },
  { code: 'MAT-FC-FAN-CAB01', name: '电控柜冗余轴流风扇组', spec: 'AC220V/IP54 风量可调 告警触点', unit: '套', category: '半成品' },
  { code: 'MAT-FC-AUXPWR-4824', name: '控制回路辅助电源套件', spec: 'AC→48V DC 隔离 + 48→24V/12V DC/DC', unit: '套', category: '半成品' },
  { code: 'MAT-FC-UPS-MINI01', name: '工控与安全回路 UPS（在线式）', spec: '≤3kVA 锂/铅酸选配 导轨安装', unit: '台', category: '半成品' },
  // --------- 增补：人机/网络与安全电气 ---------
  { code: 'MAT-FC-HMI-IPC01', name: '工业触控一体机（EAP/HMI）', spec: '宽温屏 钢化玻璃 冗余网口≥2', unit: '台', category: '成品' },
  { code: 'MAT-FC-SW-GI01', name: '机柜千兆工业交换机', spec: '8口+SFP 冗余 DC 供电', unit: '台', category: '半成品' },
  { code: 'MAT-FC-ISOCOMM01', name: '现场总线隔离模块套件', spec: 'RS485/CAN 隔离收发 防雷浪涌端口', unit: '套', category: '半成品' },
  { code: 'MAT-FC-EMI-FLT01', name: '三相进线 EMI 滤波器组件', spec: '低泄漏电流 满足 CE/EMI Class A', unit: '套', category: '原材料' },
  { code: 'MAT-FC-SPD-PDU01', name: '机柜 PDU+浪涌保护套件', spec: 'C 级SPD 分项计量选配', unit: '套', category: '半成品' },
  { code: 'MAT-FC-EQ-GND01', name: '等电位接地铜辫与汇流排套件', spec: '机柜-大地 阻抗测量点预留', unit: '套', category: '原材料' },
  // --------- 增补：校准与测量基准 ---------
  { code: 'MAT-FC-SHUNT-KIT01', name: '精密分流器与校准工装适配套件', spec: '0.02级 温补系数低 可追溯证书位', unit: '套', category: '半成品' },
  { code: 'MAT-FC-DC-FUSEKIT', name: '高压直流熔断器座与熔芯套件', spec: 'gR/aR 快熔 Arc 熄灭 并联监测', unit: '套', category: '原材料' },
  // --------- 增补：负压/气动工装 ---------
  { code: 'MAT-FC-VAC-PUMP01', name: '负压化成工装真空泵组', spec: '无油/微油选配 负压稳定旁路', unit: '套', category: '半成品' },
  { code: 'MAT-FC-VLV-PROP01', name: '真空比例阀与压力传感器套件', spec: '闭环-85kPa 比例调节', unit: '套', category: '半成品' },
  { code: 'MAT-FC-PNEUM-KIT01', name: '气动三联件与安全阀气缸套件', spec: 'FRL+先导阀 ISO 管路', unit: '套', category: '半成品' },
  // --------- 增补：温控导热与选配耗材 ---------
  { code: 'MAT-FC-THERM-GEL01', name: 'IGBT/AFE 用导热凝胶/导热垫套件', spec: '导热系数可按 BOM 选配 耐高温', unit: '套', category: '辅料' },
  { code: 'MAT-FC-TRAY-SP01', name: '软包电芯加压托盘工装（选配）', spec: '压力均匀性±3%FS 可调', unit: '套', category: '成品' },
  { code: 'MAT-FC-SMOKE-SN01', name: '电控柜烟雾探测探头（选配）', spec: '继电器干接点 与控制联锁', unit: '套', category: '辅料' },
];
