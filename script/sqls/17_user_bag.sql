-- 用户背包后台查询
SET NAMES utf8mb4;
USE `gacha_ops`;

CREATE TABLE IF NOT EXISTS `admin_user_bag_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `item_name` varchar(128) NOT NULL DEFAULT '',
  `level` varchar(16) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT '1',
  `cover_url` varchar(512) NOT NULL DEFAULT '',
  `cost_fen` bigint NOT NULL DEFAULT '0',
  `channel` varchar(32) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台用户背包查询视图';
