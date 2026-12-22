-- ============================================================
-- 统一状态内核 + 通用 SAGA 编排表
-- 说明：保留 GORM 与现有业务表；kernel/saga 表可在各业务库按需创建。
-- 当前先覆盖 gacha_play / gacha_trade / gacha_assets，后续新服务复用同结构即可。
-- ============================================================

SET NAMES utf8mb4;

-- ---------- gacha_play ----------
USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `kernel_aggregates` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '聚合ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `aggregate_type` varchar(64) NOT NULL COMMENT '聚合类型',
  `aggregate_key` varchar(128) NOT NULL COMMENT '聚合业务键',
  `state` int NOT NULL DEFAULT '0' COMMENT '当前状态',
  `state_blob` mediumtext NOT NULL COMMENT '状态快照 JSON',
  `version` bigint NOT NULL DEFAULT '0' COMMENT '乐观锁版本',
  `last_error_code` varchar(64) NOT NULL DEFAULT '' COMMENT '最近错误码',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_kernel_aggregate` (`tenant_id`,`aggregate_type`,`aggregate_key`),
  KEY `idx_kernel_aggregate_state` (`tenant_id`,`aggregate_type`,`state`,`updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='统一内核聚合';

CREATE TABLE IF NOT EXISTS `kernel_aggregate_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '事件ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `aggregate_id` bigint NOT NULL COMMENT '聚合ID',
  `aggregate_type` varchar(64) NOT NULL COMMENT '聚合类型',
  `aggregate_key` varchar(128) NOT NULL COMMENT '聚合业务键',
  `aggregate_version` bigint NOT NULL COMMENT '聚合版本',
  `event_index` int NOT NULL DEFAULT '0' COMMENT '同版本内事件序号',
  `event_type` varchar(96) NOT NULL DEFAULT '' COMMENT '事件类型',
  `from_state` int NOT NULL DEFAULT '0' COMMENT '原状态',
  `to_state` int NOT NULL DEFAULT '0' COMMENT '新状态',
  `payload` mediumtext NOT NULL COMMENT '事件载荷 JSON',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_kernel_event_version` (`aggregate_id`,`aggregate_version`,`event_index`),
  KEY `idx_kernel_event_aggregate` (`tenant_id`,`aggregate_type`,`aggregate_key`,`aggregate_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='统一内核事件流';

CREATE TABLE IF NOT EXISTS `kernel_effects` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '副作用ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `aggregate_id` bigint NOT NULL COMMENT '聚合ID',
  `aggregate_type` varchar(64) NOT NULL COMMENT '聚合类型',
  `aggregate_key` varchar(128) NOT NULL COMMENT '聚合业务键',
  `aggregate_version` bigint NOT NULL COMMENT '聚合版本',
  `effect_index` int NOT NULL DEFAULT '0' COMMENT '同版本内副作用序号',
  `effect_type` varchar(96) NOT NULL DEFAULT '' COMMENT '副作用类型',
  `payload` mediumtext NOT NULL COMMENT '副作用载荷 JSON',
  `state` tinyint NOT NULL DEFAULT '1' COMMENT '1待处理 2处理中 3完成 4失败',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '已尝试次数',
  `available_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '下次可执行时间',
  `locked_until` datetime(3) NULL DEFAULT NULL COMMENT '租约到期时间',
  `last_error` varchar(1024) NOT NULL DEFAULT '' COMMENT '最近错误',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_kernel_effect_version` (`aggregate_id`,`aggregate_version`,`effect_index`),
  KEY `idx_kernel_effect_pending` (`state`,`available_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='统一内核异步副作用';

CREATE TABLE IF NOT EXISTS `saga_instances` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT 'SAGA实例ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `saga_type` varchar(64) NOT NULL COMMENT 'SAGA类型',
  `saga_key` varchar(128) NOT NULL COMMENT 'SAGA业务幂等键',
  `state` tinyint NOT NULL DEFAULT '1' COMMENT '1执行中 2已完成 3补偿中 4已补偿 5失败',
  `step_index` int NOT NULL DEFAULT '0' COMMENT '已完成的步骤数/下一个待执行步骤',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '当前步骤已重试次数',
  `max_attempts` int NOT NULL DEFAULT '5' COMMENT '最大重试次数',
  `payload` mediumtext NOT NULL COMMENT 'SAGA输入 JSON',
  `metadata` mediumtext NOT NULL COMMENT '步骤间共享上下文 JSON',
  `last_error` varchar(1024) NOT NULL DEFAULT '' COMMENT '最近错误',
  `next_run_at_unix_millis` bigint NOT NULL DEFAULT '0' COMMENT '下次调度时间(毫秒)',
  `locked_until_unix_millis` bigint NOT NULL DEFAULT '0' COMMENT '租约到期时间(毫秒)',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '乐观锁版本',
  `created_at_unix_millis` bigint NOT NULL DEFAULT '0',
  `updated_at_unix_millis` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_saga_key` (`tenant_id`,`saga_type`,`saga_key`),
  KEY `idx_saga_due` (`state`,`next_run_at_unix_millis`,`locked_until_unix_millis`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='通用SAGA实例';

-- ---------- gacha_trade ----------
USE `gacha_trade`;

CREATE TABLE IF NOT EXISTS `kernel_aggregates` LIKE `gacha_play`.`kernel_aggregates`;
CREATE TABLE IF NOT EXISTS `kernel_aggregate_events` LIKE `gacha_play`.`kernel_aggregate_events`;
CREATE TABLE IF NOT EXISTS `kernel_effects` LIKE `gacha_play`.`kernel_effects`;
CREATE TABLE IF NOT EXISTS `saga_instances` LIKE `gacha_play`.`saga_instances`;

-- ---------- gacha_assets ----------
USE `gacha_assets`;

CREATE TABLE IF NOT EXISTS `kernel_aggregates` LIKE `gacha_play`.`kernel_aggregates`;
CREATE TABLE IF NOT EXISTS `kernel_aggregate_events` LIKE `gacha_play`.`kernel_aggregate_events`;
CREATE TABLE IF NOT EXISTS `kernel_effects` LIKE `gacha_play`.`kernel_effects`;
CREATE TABLE IF NOT EXISTS `saga_instances` LIKE `gacha_play`.`saga_instances`;

-- ---------- gacha_marketing ----------
USE `gacha_marketing`;

CREATE TABLE IF NOT EXISTS `kernel_aggregates` LIKE `gacha_play`.`kernel_aggregates`;
CREATE TABLE IF NOT EXISTS `kernel_aggregate_events` LIKE `gacha_play`.`kernel_aggregate_events`;
CREATE TABLE IF NOT EXISTS `kernel_effects` LIKE `gacha_play`.`kernel_effects`;
CREATE TABLE IF NOT EXISTS `saga_instances` LIKE `gacha_play`.`saga_instances`;
