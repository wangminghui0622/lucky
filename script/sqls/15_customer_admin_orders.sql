-- 客户后台订单/短信展示表
SET NAMES utf8mb4;
USE `gacha_ops`;

CREATE TABLE IF NOT EXISTS `admin_recharge_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `order_no` varchar(64) NOT NULL,
  `user_id` bigint NOT NULL,
  `amount_fen` bigint NOT NULL DEFAULT '0',
  `credited_fen` bigint NOT NULL DEFAULT '0',
  `discount_fen` bigint NOT NULL DEFAULT '0',
  `platform` varchar(32) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT '1',
  `recharge_type` varchar(32) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `completed_at` datetime DEFAULT NULL,
  `refunded_at` datetime DEFAULT NULL,
  `refund_amount_fen` bigint NOT NULL DEFAULT '0',
  `refund_order_no` varchar(64) NOT NULL DEFAULT '',
  `pay_platform_order_id` varchar(128) NOT NULL DEFAULT '',
  `pay_platform_openid` varchar(128) NOT NULL DEFAULT '',
  `error_message` varchar(255) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_order` (`tenant_id`,`order_no`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`),
  KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`),
  KEY `idx_tenant_created` (`tenant_id`,`created_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台充值订单视图';

CREATE TABLE IF NOT EXISTS `admin_refund_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `order_no` varchar(64) NOT NULL,
  `user_id` bigint NOT NULL,
  `real_name` varchar(64) NOT NULL DEFAULT '',
  `alipay_account` varchar(128) NOT NULL DEFAULT '',
  `amount_fen` bigint NOT NULL DEFAULT '0',
  `status` tinyint NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `completed_at` datetime DEFAULT NULL,
  `third_party_order_id` varchar(128) NOT NULL DEFAULT '',
  `refund_merchant_id` varchar(64) NOT NULL DEFAULT '',
  `auditor` varchar(64) NOT NULL DEFAULT '',
  `finance_auditor` varchar(64) NOT NULL DEFAULT '',
  `audit_remark` varchar(255) NOT NULL DEFAULT '',
  `error_message` varchar(255) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_order` (`tenant_id`,`order_no`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`),
  KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`),
  KEY `idx_tenant_created` (`tenant_id`,`created_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台退款订单';

CREATE TABLE IF NOT EXISTS `refund_auto_config` (
  `id` tinyint unsigned NOT NULL DEFAULT '1',
  `tenant_id` bigint NOT NULL,
  `remaining_amount_fen` bigint NOT NULL DEFAULT '0',
  `audit_limit_fen` bigint NOT NULL DEFAULT '0',
  `delay_seconds` bigint NOT NULL DEFAULT '0',
  `alternate_count` int unsigned NOT NULL DEFAULT '0',
  `alternate_amount_fen` bigint NOT NULL DEFAULT '0',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='退款自动审核配置';

CREATE TABLE IF NOT EXISTS `admin_shipment_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `order_no` varchar(64) NOT NULL,
  `user_id` bigint NOT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `paid_at` datetime DEFAULT NULL,
  `submitted_days` bigint NOT NULL DEFAULT '0',
  `shipped_at` datetime DEFAULT NULL,
  `completed_at` datetime DEFAULT NULL,
  `remark` varchar(255) NOT NULL DEFAULT '',
  `receiver_name` varchar(64) NOT NULL DEFAULT '',
  `receiver_phone` varchar(32) NOT NULL DEFAULT '',
  `receiver_address` varchar(255) NOT NULL DEFAULT '',
  `logistics_company` varchar(64) NOT NULL DEFAULT '',
  `tracking_no` varchar(128) NOT NULL DEFAULT '',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_order` (`tenant_id`,`order_no`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`),
  KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`),
  KEY `idx_tenant_created` (`tenant_id`,`created_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台发货订单';

CREATE TABLE IF NOT EXISTS `admin_shipment_items` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `order_id` bigint NOT NULL,
  `warehouse_item_id` bigint NOT NULL DEFAULT '0',
  `box_id` bigint NOT NULL DEFAULT '0',
  `item_name` varchar(128) NOT NULL DEFAULT '',
  `image_url` varchar(512) NOT NULL DEFAULT '',
  `quantity` int NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_order` (`tenant_id`,`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台发货订单商品';

CREATE TABLE IF NOT EXISTS `admin_sms_records` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `user_id` bigint NOT NULL DEFAULT '0',
  `phone` varchar(32) NOT NULL DEFAULT '',
  `scene` varchar(32) NOT NULL DEFAULT '',
  `content` varchar(512) NOT NULL DEFAULT '',
  `status` varchar(16) NOT NULL DEFAULT 'SUCCESS',
  `sent_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `error_message` varchar(255) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_created` (`tenant_id`,`created_at`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台短信记录';
