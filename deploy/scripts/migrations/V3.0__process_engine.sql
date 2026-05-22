-- Process Engine: route / process / sn_status / process_log
-- Run against the feifan_mes database.

-- 1. route — manufacturing route definition (local cache of order-center's routes)
CREATE TABLE IF NOT EXISTS `process_route` (
  `id`          BIGINT       NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `tenant_id`   BIGINT       NOT NULL COMMENT '租户ID',
  `name`        VARCHAR(128) NOT NULL COMMENT '工艺路线名称',
  `version`     INT          NOT NULL DEFAULT 1 COMMENT '版本号',
  `is_active`   TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '是否启用',
  `remark`      VARCHAR(500) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at`  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_route_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工艺路线定义（工序引擎缓存）';

-- 2. process — process step definitions within a route
CREATE TABLE IF NOT EXISTS `process_step` (
  `id`           BIGINT       NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `tenant_id`    BIGINT       NOT NULL COMMENT '租户ID',
  `route_id`     BIGINT       NOT NULL COMMENT '所属路线ID',
  `seq_order`    INT          NOT NULL COMMENT '工序顺序号',
  `process_code` VARCHAR(64)  NOT NULL COMMENT '工序编码',
  `process_name` VARCHAR(200) NOT NULL COMMENT '工序名称',
  `device_type`  VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '所需设备类型',
  `timeout_sec`  INT          NOT NULL DEFAULT 0 COMMENT '工序超时秒数(0=不限)',
  `remark`       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_step_route` (`route_id`),
  KEY `idx_step_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工序步骤定义';

-- 3. sn_status — current SN status (core, high-traffic)
CREATE TABLE IF NOT EXISTS `sn_status` (
  `id`                 BIGINT       NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `tenant_id`          BIGINT       NOT NULL COMMENT '租户ID',
  `sn`                 VARCHAR(128) NOT NULL COMMENT '序列号',
  `route_id`           BIGINT       NOT NULL COMMENT '当前路线ID',
  `current_process_id` BIGINT       NOT NULL COMMENT '当前工序ID',
  `current_seq_order`  INT          NOT NULL DEFAULT 0 COMMENT '当前工序序号',
  `status`             TINYINT      NOT NULL DEFAULT 0 COMMENT '状态:0=READY 1=RUNNING 2=DONE 3=NG 4=REWORK',
  `ng_reason`          VARCHAR(500) NOT NULL DEFAULT '' COMMENT '不良原因',
  `rework_count`       INT          NOT NULL DEFAULT 0 COMMENT '返工次数',
  `started_at`         DATETIME(3)  DEFAULT NULL COMMENT '当前工序开始时间',
  `completed_at`       DATETIME(3)  DEFAULT NULL COMMENT '当前工序完成时间',
  `operator_id`        BIGINT       NOT NULL DEFAULT 0 COMMENT '操作员ID',
  `version`            INT          NOT NULL DEFAULT 0 COMMENT '乐观锁',
  `created_at`         DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`         DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_sn` (`sn`),
  KEY `idx_sn_status` (`status`),
  KEY `idx_sn_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='SN当前工序状态（核心表）';

-- 4. process_log — full audit trail (large data volume)
CREATE TABLE IF NOT EXISTS `process_log` (
  `id`              BIGINT       NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `tenant_id`       BIGINT       NOT NULL COMMENT '租户ID',
  `sn`              VARCHAR(128) NOT NULL COMMENT '序列号',
  `route_id`        BIGINT       NOT NULL COMMENT '路线ID',
  `process_id`      BIGINT       NOT NULL COMMENT '工序ID',
  `process_name`    VARCHAR(200) NOT NULL DEFAULT '' COMMENT '工序名称',
  `from_status`     TINYINT      NOT NULL COMMENT '前状态',
  `to_status`       TINYINT      NOT NULL COMMENT '后状态',
  `action`          VARCHAR(32)  NOT NULL COMMENT '动作:checkin/start/complete/ng/rework',
  `operator_id`     BIGINT       NOT NULL DEFAULT 0 COMMENT '操作员ID',
  `eqp_data`        JSON         DEFAULT NULL COMMENT '设备采集数据快照',
  `remark`          VARCHAR(500) NOT NULL DEFAULT '' COMMENT '备注',
  `idempotency_key` VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '幂等键',
  `created_at`      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_log_sn` (`sn`),
  KEY `idx_log_process` (`process_id`),
  KEY `idx_log_created` (`created_at`),
  KEY `idx_log_idempotency` (`idempotency_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工序流转日志';
