-- 物品流水查询
SET NAMES utf8mb4;
USE `gacha_ops`;

CREATE TABLE IF NOT EXISTS `admin_item_flows` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `project` varchar(32) NOT NULL,
  `project_name` varchar(128) NOT NULL DEFAULT '',
  `item_name` varchar(128) NOT NULL DEFAULT '',
  `quantity` bigint NOT NULL DEFAULT '1',
  `prize_type` varchar(32) NOT NULL DEFAULT '',
  `balance_delta_fen` bigint NOT NULL DEFAULT '0',
  `cost_fen` bigint NOT NULL DEFAULT '0',
  `channel` varchar(32) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_project_created` (`tenant_id`,`project`,`created_at`),
  KEY `idx_tenant_created` (`tenant_id`,`created_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台物品流水查询视图';
