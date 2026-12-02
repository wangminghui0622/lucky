-- 储值退款订单
SET NAMES utf8mb4;
USE `gacha_assets`;

CREATE TABLE IF NOT EXISTS `stored_value_refunds` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '订单ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `order_no` varchar(64) NOT NULL COMMENT '退款单号',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `amount_fen` bigint NOT NULL DEFAULT '0' COMMENT '退款金额（分）',
  `account_type` varchar(32) NOT NULL DEFAULT 'EXTERNAL' COMMENT '账号类型',
  `account_no` varchar(128) NOT NULL DEFAULT '' COMMENT '退款账号',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '1 初始化 2 处理中 3 已完成 4 失败',
  `refunded_at` datetime DEFAULT NULL COMMENT '退款完成时间',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_order` (`tenant_id`,`order_no`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`),
  KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='储值退款订单';
