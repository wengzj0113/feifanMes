-- V1.3__add_dict_tables.sql
-- Dictionary engine: unified code table management
-- Supports multi-tenant dictionaries with versioned, soft-deletable entries.

CREATE TABLE `dictionary` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `tenant_id` BIGINT NOT NULL COMMENT '租户ID',
    `dict_code` VARCHAR(64) NOT NULL COMMENT '字典编码（唯一标识，如 ORDER_TYPE, DEFECT_CATEGORY）',
    `dict_name` VARCHAR(200) NOT NULL COMMENT '字典名称',
    `description` VARCHAR(500) DEFAULT '' COMMENT '字典描述',
    `status` TINYINT DEFAULT 1 COMMENT '状态：1-启用 0-禁用',
    `version` INT DEFAULT 1 COMMENT '乐观锁版本号',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` DATETIME DEFAULT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_tenant_dict` (`tenant_id`, `dict_code`, `deleted_at`),
    KEY `idx_dict_code` (`dict_code`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='字典定义表';

CREATE TABLE `dictionary_item` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `tenant_id` BIGINT NOT NULL COMMENT '租户ID',
    `dict_code` VARCHAR(64) NOT NULL COMMENT '所属字典编码',
    `item_code` VARCHAR(64) NOT NULL COMMENT '条目编码',
    `item_name` VARCHAR(200) NOT NULL COMMENT '条目名称',
    `item_value` VARCHAR(500) DEFAULT '' COMMENT '条目值（可选）',
    `sort_order` INT DEFAULT 0 COMMENT '排序号',
    `parent_code` VARCHAR(64) DEFAULT NULL COMMENT '父级编码（支持层级字典）',
    `status` TINYINT DEFAULT 1 COMMENT '状态：1-启用 0-禁用',
    `ext` JSON DEFAULT NULL COMMENT '扩展属性',
    `version` INT DEFAULT 1 COMMENT '乐观锁版本号',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` DATETIME DEFAULT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_tenant_dict_item` (`tenant_id`, `dict_code`, `item_code`, `deleted_at`),
    KEY `idx_dict_item_code` (`dict_code`, `item_code`),
    KEY `idx_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_dict_item_dict` FOREIGN KEY (`tenant_id`, `dict_code`) REFERENCES `dictionary` (`tenant_id`, `dict_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='字典条目表';
