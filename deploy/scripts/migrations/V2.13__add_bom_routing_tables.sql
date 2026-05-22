-- BOM and Routing tables for data-center service.
-- Run against the feifan_mes database.

CREATE TABLE IF NOT EXISTS `bom` (
  `id`           BIGINT       NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `tenant_id`    BIGINT       NOT NULL COMMENT '租户ID',
  `product_id`   BIGINT       NOT NULL COMMENT '产品ID',
  `bom_no`       VARCHAR(64)  NOT NULL COMMENT 'BOM编号',
  `version`      VARCHAR(32)  NOT NULL DEFAULT '1.0' COMMENT '版本号',
  `status`       TINYINT      NOT NULL DEFAULT 1 COMMENT '状态:1=启用 0=停用',
  `effective_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '生效时间',
  `expired_at`   DATETIME     DEFAULT NULL COMMENT '失效时间',
  `created_by`   BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人ID',
  `created_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`   DATETIME     DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_bom` (`tenant_id`, `bom_no`),
  KEY `idx_bom_product` (`tenant_id`, `product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='BOM表';

CREATE TABLE IF NOT EXISTS `bom_line` (
  `id`          BIGINT        NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `bom_id`      BIGINT        NOT NULL COMMENT 'BOM ID',
  `material_id` BIGINT        NOT NULL COMMENT '物料ID',
  `quantity`    DECIMAL(12,4) NOT NULL DEFAULT 0 COMMENT '用量',
  `unit`        VARCHAR(10)   NOT NULL DEFAULT '' COMMENT '单位',
  `sort_order`  INT           NOT NULL DEFAULT 0 COMMENT '排序',
  `remark`      VARCHAR(500)  NOT NULL DEFAULT '' COMMENT '备注',
  PRIMARY KEY (`id`),
  KEY `idx_bomline_bom` (`bom_id`),
  KEY `idx_bomline_material` (`material_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='BOM行项目表';

CREATE TABLE IF NOT EXISTS `routing` (
  `id`           BIGINT       NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `tenant_id`    BIGINT       NOT NULL COMMENT '租户ID',
  `product_id`   BIGINT       NOT NULL COMMENT '产品ID',
  `routing_no`   VARCHAR(64)  NOT NULL COMMENT '工艺路线编号',
  `version`      VARCHAR(32)  NOT NULL DEFAULT '1.0' COMMENT '版本号',
  `status`       TINYINT      NOT NULL DEFAULT 1 COMMENT '状态:1=启用 0=停用',
  `effective_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '生效时间',
  `expired_at`   DATETIME     DEFAULT NULL COMMENT '失效时间',
  `created_by`   BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人ID',
  `created_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`   DATETIME     DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_routing` (`tenant_id`, `routing_no`),
  KEY `idx_routing_product` (`tenant_id`, `product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工艺路线表';

CREATE TABLE IF NOT EXISTS `routing_step` (
  `id`             BIGINT        NOT NULL AUTO_INCREMENT COMMENT 'PK',
  `routing_id`     BIGINT        NOT NULL COMMENT '工艺路线ID',
  `step_no`        INT           NOT NULL COMMENT '工序序号',
  `process_id`     BIGINT        NOT NULL DEFAULT 0 COMMENT '工序ID',
  `work_center_id` BIGINT        NOT NULL DEFAULT 0 COMMENT '工作中心ID',
  `standard_hours` DECIMAL(6,2)  NOT NULL DEFAULT 0 COMMENT '标准工时',
  `setup_hours`    DECIMAL(6,2)  NOT NULL DEFAULT 0 COMMENT '准备工时',
  `sort_order`     INT           NOT NULL DEFAULT 0 COMMENT '排序',
  `remark`         VARCHAR(500)  NOT NULL DEFAULT '' COMMENT '备注',
  PRIMARY KEY (`id`),
  KEY `idx_routingstep_routing` (`routing_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工艺路线步骤表';
