-- 钱包重置任务配置表
SET NAMES utf8mb4;
USE `gacha_ops`;

CREATE TABLE IF NOT EXISTS `wallet_reset_config` (
  `id` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '固定为 1',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `enabled` tinyint NOT NULL DEFAULT '0' COMMENT '是否启用',
  `reset_amount_fen` bigint NOT NULL DEFAULT '0' COMMENT '重置金额（分）',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='钱包重置任务配置';

CREATE TABLE IF NOT EXISTS `wallet_reset_user` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '加入时间',
  PRIMARY KEY (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='钱包重置任务用户';
