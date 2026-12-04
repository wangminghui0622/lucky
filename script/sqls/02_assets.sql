-- ============================================================
-- gacha_assets - 资产与支付域
-- assets-rpc 唯一写入方；金额统一整数分；所有表按 tenant_id 隔离。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_assets`;

SET FOREIGN_KEY_CHECKS = 0;


CREATE TABLE IF NOT EXISTS `wallet_accounts` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `wallet_kind` tinyint NOT NULL DEFAULT '1' COMMENT '钱包类型：1 CASH 2 BONUS 3 POINTS',
  `currency` varchar(8) NOT NULL DEFAULT 'CNY' COMMENT '币种',
  `available` bigint NOT NULL DEFAULT '0' COMMENT '可用金额（分）',
  `held` bigint NOT NULL DEFAULT '0' COMMENT '冻结金额（分）',
  `version` bigint NOT NULL DEFAULT '0' COMMENT '乐观锁版本',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_user_kind` (`tenant_id`,`user_id`,`wallet_kind`),
  CONSTRAINT `chk_wallet_available` CHECK (`available` >= 0),
  CONSTRAINT `chk_wallet_held` CHECK (`held` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='钱包账户';


CREATE TABLE IF NOT EXISTS `wallet_holds` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `wallet_kind` tinyint NOT NULL DEFAULT '1' COMMENT '钱包类型',
  `amount_fen` bigint NOT NULL COMMENT '冻结金额（分）',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 HELD 2 CAPTURED 3 RELEASED 4 EXPIRED',
  `biz_type` varchar(32) NOT NULL DEFAULT '' COMMENT '业务类型',
  `biz_id` varchar(64) NOT NULL DEFAULT '' COMMENT '业务单号',
  `expires_at` datetime DEFAULT NULL COMMENT '过期时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_status` (`tenant_id`,`user_id`,`status`),
  KEY `idx_tenant_status_expires` (`tenant_id`,`status`,`expires_at`),
  CONSTRAINT `chk_hold_amount` CHECK (`amount_fen` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='钱包冻结';


CREATE TABLE IF NOT EXISTS `wallet_ledgers` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `ledger_no` varchar(64) NOT NULL COMMENT '流水号',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `wallet_kind` tinyint NOT NULL DEFAULT '1' COMMENT '钱包类型',
  `amount_fen` bigint NOT NULL COMMENT '变动金额（分，正负号表示方向）',
  `direction` tinyint NOT NULL COMMENT '方向：1 CREDIT 2 DEBIT 3 HOLD 4 RELEASE 5 CAPTURE',
  `balance_after` bigint NOT NULL DEFAULT '0' COMMENT '变动后可用余额（分）',
  `biz_type` varchar(32) NOT NULL DEFAULT '' COMMENT '业务类型',
  `biz_id` varchar(64) NOT NULL DEFAULT '' COMMENT '业务单号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_ledger_no` (`tenant_id`,`ledger_no`),
  KEY `idx_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='钱包流水';


CREATE TABLE IF NOT EXISTS `payment_orders` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `amount_fen` bigint NOT NULL COMMENT '支付金额（分）',
  `method` tinyint NOT NULL COMMENT '支付方式：1 WALLET 2 ALIPAY 3 WECHAT 4 BANK_CARD',
  `provider` varchar(32) NOT NULL DEFAULT '' COMMENT '渠道标识',
  `provider_order_id` varchar(128) NOT NULL DEFAULT '' COMMENT '渠道订单号',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 CREATED 1 PAYING 2 PAID 3 FAILED 4 CLOSED 5 REFUNDING 6 REFUNDED',
  `pay_url` varchar(1024) NOT NULL DEFAULT '' COMMENT '支付跳转/二维码参数',
  `metadata_json` text NOT NULL COMMENT '业务扩展信息 JSON（如对碰报价/券/积分/外观）',
  `pay_params_json` text NOT NULL COMMENT '渠道支付参数 JSON（微信小程序 wx.requestPayment 等）',
  `expire_at` datetime NOT NULL COMMENT '支付过期时间',
  `paid_at` datetime DEFAULT NULL COMMENT '支付完成时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_provider_order` (`tenant_id`,`provider`,`provider_order_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_status_expire` (`tenant_id`,`status`,`expire_at`),
  CONSTRAINT `chk_payment_amount` CHECK (`amount_fen` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付单';


CREATE TABLE IF NOT EXISTS `payment_callbacks` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `payment_id` varchar(64) NOT NULL COMMENT '支付单号',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `provider` varchar(32) NOT NULL COMMENT '渠道标识',
  `provider_event_id` varchar(128) DEFAULT NULL COMMENT '渠道事件ID',
  `payload` text NOT NULL COMMENT '原始回调内容',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 RECEIVED 1 PROCESSED 2 IGNORED 3 REJECTED',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_payment_request` (`tenant_id`,`payment_id`,`request_id`),
  KEY `idx_tenant_provider_event` (`tenant_id`,`provider`,`provider_event_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付回调幂等记录';


CREATE TABLE IF NOT EXISTS `refunds` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '退款请求ID（幂等键）',
  `payment_id` varchar(64) NOT NULL COMMENT '原支付单号',
  `amount_fen` bigint NOT NULL COMMENT '退款金额（分）',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 CREATED 1 PROCESSING 2 SUCCEEDED 3 FAILED',
  `reason` varchar(255) NOT NULL DEFAULT '' COMMENT '退款原因',
  `provider_refund_id` varchar(128) DEFAULT NULL COMMENT '渠道退款号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_payment` (`tenant_id`,`payment_id`),
  CONSTRAINT `chk_refund_amount` CHECK (`amount_fen` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='退款单';


CREATE TABLE IF NOT EXISTS `outbox_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `event_key` varchar(128) NOT NULL COMMENT '事件幂等键',
  `aggregate_id` varchar(64) NOT NULL DEFAULT '' COMMENT '聚合ID',
  `event_type` varchar(64) NOT NULL COMMENT '事件类型',
  `payload` text NOT NULL COMMENT '事件内容 JSON',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 PENDING 1 PROCESSING 2 DONE 3 FAILED',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '已重试次数',
  `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数',
  `next_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '下次执行时间',
  `last_error` varchar(512) NOT NULL DEFAULT '' COMMENT '最后一次错误',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_event_key` (`tenant_id`,`event_key`),
  KEY `idx_tenant_status_next` (`tenant_id`,`status`,`next_at`),
  KEY `idx_status_next` (`status`,`next_at`),
  KEY `idx_tenant_aggregate` (`tenant_id`,`aggregate_id`),
  CONSTRAINT `chk_outbox_attempts` CHECK (`attempts` >= 0),
  CONSTRAINT `chk_assets_outbox_publish_attempts` CHECK (`publish_attempts` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='事务发件箱';

SET FOREIGN_KEY_CHECKS = 1;
