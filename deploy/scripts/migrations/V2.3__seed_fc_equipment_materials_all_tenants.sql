-- V2.3 Idempotent lithium formation + grading-capacity equipment materials (锂电化成分容设备物料).
-- Seeds EVERY active tenant so JWT tenant mismatch does not leave the list empty.
-- Distinct codes (MAT-FC-*) versus V2.1 (MAT-FG-*, MAT-RM-*...).

INSERT IGNORE INTO `material` (
    `tenant_id`, `material_code`, `material_name`, `category`, `material_type`, `category_path`,
    `unit`, `specification`, `status`
)
SELECT nt.`id`, v.`material_code`, v.`material_name`, v.`category`, v.`material_type`, v.`category_path`,
       v.`unit`, v.`specification`, v.`status`
FROM `tenant` AS nt
CROSS JOIN (
    SELECT 'MAT-FC-CAB-CHG01' AS `material_code`, '锂电池化成电源柜整机' AS `material_name`, '成品' AS `category`,
           CAST(3 AS SIGNED) AS `material_type`, '成品/化成分容设备' AS `category_path`, '套' AS `unit`,
           '多通道 DC 模块化 水冷/风冷可选' AS `specification`, CAST(1 AS SIGNED) AS `status`
    UNION ALL SELECT 'MAT-FC-CAB-GR01', '锂电池分容测试柜整机', '成品', 3, '成品/化成分容设备', '套',
                       '恒流恒压 温控通道 并联可配', 1
    UNION ALL SELECT 'MAT-FC-JIG-VAC01', '负压化成针床组件', '成品', 3, '成品/针床工装', '套',
                       '-75~-90kPa 软包/圆柱夹具适配', 1
    UNION ALL SELECT 'MAT-FC-THERM-CH01', '化成分容通道温控夹具', '成品', 3, '成品/温控工装', '套',
                       '-20~120℃ PID 闭环', 1
    UNION ALL SELECT 'MAT-FC-STACK-MOD01', '化成功率堆栈模块总成', '成品', 3, '成品/电源系统', '套',
                       '三相整流+PFC+隔离 DC', 1
    UNION ALL SELECT 'MAT-FC-AFE-CH32', '高边模拟前端通道板（AFE）', '半成品', 2, '电子/采样', '块',
                       '32ch 高精度电压采样', 1
    UNION ALL SELECT 'MAT-FC-PWR-STG01', '恒流功率级子板模块', '半成品', 2, '电子/功率', '块',
                       '5–100A 并联扩展', 1
    UNION ALL SELECT 'MAT-FC-CTRL-PLC01', 'PLC+运动与安全联锁控制单元', '半成品', 2, '电气/控制', '套',
                       'STO / 急停冗余', 1
    UNION ALL SELECT 'MAT-FC-GW-ENET01', '工业以太网关（MES/EAP）', '半成品', 2, '电气/网络', '台',
                       'OPC-UA / MQTT', 1
    UNION ALL SELECT 'MAT-FC-SNS-TEMP01', '多路温度采集板', '半成品', 2, '电子/测温', '块',
                       '热电偶采集 绝缘耐压', 1
    UNION ALL SELECT 'MAT-FC-RELAY-HVDC', '高压直流继电器与采样组件', '半成品', 2, '电气/保护', '套',
                       '预充继电器 电弧抑制', 1
    UNION ALL SELECT 'MAT-FC-CHG-CBL-HV', '化成主回路高压线缆束', '半成品', 2, '电气/线缆', '批',
                       '耐高温 双层屏蔽 EMC', 1
    UNION ALL SELECT 'MAT-FC-CU-RAIL01', '镀镍铜排导轨套件', '原材料', 1, '原材料/铜排', '套',
                       '低感母排', 1
    UNION ALL SELECT 'MAT-FC-AL-PLT01', '控制柜钣金舱体板材包', '原材料', 1, '原材料/钣金', '套',
                       '防静电喷涂 SECC', 1
    UNION ALL SELECT 'MAT-FC-IGBT-MOD02', 'IGBT/SiC 功率模块总成', '原材料', 1, '原材料/功率器件', '件',
                       '高压大电流并联', 1
    UNION ALL SELECT 'MAT-FC-CNCT-SPRNG', '分容化成弹簧探针耗材', '辅料', 4, '耗材/探针', '盒',
                       '铍铜镀金弹簧针', 1
    UNION ALL SELECT 'MAT-FC-O-RNG-KIT01', '柜体门框密封硅胶条套件', '辅料', 4, '耗材/密封', '套', 'IP54', 1
    UNION ALL SELECT 'MAT-FC-WIRE-LAB01', '弱电控线标签扎带套件', '辅料', 4, '耗材/线材辅料', '套',
                       '耐油可追溯标签', 1
    UNION ALL SELECT 'MAT-FC-COOL-CH01', '机柜温控冷水模块（换热+水泵）', '半成品', 2, '冷却/温控', '套',
                       'ΔT额定≥25kW 变频兼容', 1
    UNION ALL SELECT 'MAT-FC-FAN-CAB01', '电控柜冗余轴流风扇组', '半成品', 2, '冷却/风道', '套',
                       'AC220V IP54', 1
    UNION ALL SELECT 'MAT-FC-AUXPWR-4824', '控制回路辅助电源套件', '半成品', 2, '电气/低压电源', '套',
                       'AC→48V 隔离 DC/DC', 1
    UNION ALL SELECT 'MAT-FC-UPS-MINI01', '工控 UPS（在线）', '半成品', 2, '电气/后备电源', '台',
                       '≤3kVA', 1
    UNION ALL SELECT 'MAT-FC-HMI-IPC01', '工业触控一体机（EAP/HMI）', '成品', 3, '整机/HMI', '台',
                       '宽温冗余网口', 1
    UNION ALL SELECT 'MAT-FC-SW-GI01', '机柜千兆工业交换机', '半成品', 2, '电气/网络', '台',
                       'DC 冗余供电', 1
    UNION ALL SELECT 'MAT-FC-ISOCOMM01', 'RS485/CAN 隔离收发套件', '半成品', 2, '电气/通信', '套',
                       '端口浪涌防护', 1
    UNION ALL SELECT 'MAT-FC-EMI-FLT01', '三相 EMI 滤波器组件', '原材料', 1, '电气/滤波', '套',
                       '泄漏电流受限', 1
    UNION ALL SELECT 'MAT-FC-SPD-PDU01', 'PDU+SPD 套件', '半成品', 2, '电气/配电', '套',
                       '分项计量选配', 1
    UNION ALL SELECT 'MAT-FC-EQ-GND01', '等电位接地铜辫套件', '原材料', 1, '原材料/接地', '套',
                       '测量点预留', 1
    UNION ALL SELECT 'MAT-FC-SHUNT-KIT01', '精密分流与校准工装套件', '半成品', 2, '计量/校准', '套',
                       '温补低 可追溯', 1
    UNION ALL SELECT 'MAT-FC-DC-FUSEKIT', '高压直流熔断器座套件', '原材料', 1, '电气/保护', '套',
                       '并联监测', 1
    UNION ALL SELECT 'MAT-FC-VAC-PUMP01', '负压化成真空泵组', '半成品', 2, '气动负压', '套',
                       '负压稳定旁路', 1
    UNION ALL SELECT 'MAT-FC-VLV-PROP01', '真空比例阀与压力套件', '半成品', 2, '气动负压', '套',
                       '闭环-85kPa', 1
    UNION ALL SELECT 'MAT-FC-PNEUM-KIT01', '气动三联件与气缸套件', '半成品', 2, '气动', '套',
                       'ISO 管路', 1
    UNION ALL SELECT 'MAT-FC-THERM-GEL01', '导热凝胶/导热垫套件', '辅料', 4, '耗材/导热', '套',
                       '大功率模块选配', 1
    UNION ALL SELECT 'MAT-FC-TRAY-SP01', '软包加压托盘工装选配', '成品', 3, '工装/选配', '套',
                       '压力均匀性±3%FS', 1
    UNION ALL SELECT 'MAT-FC-SMOKE-SN01', '电控柜烟雾探头选配', '辅料', 4, '选配/安防', '套',
                       '干接点联锁', 1
) AS v
WHERE nt.`deleted_at` IS NULL
  AND nt.`status` = 1;
