-- ============================================================
-- gacha_trade - 交易域
-- trade-rpc 唯一写入方；所有表按 tenant_id 隔离。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_trade`;

SET FOREIGN_KEY_CHECKS = 0;


CREATE TABLE IF NOT EXISTS `orders` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `idempotency_key` varchar(64) NOT NULL DEFAULT '' COMMENT '幂等键',
  `request_hash` varchar(64) NOT NULL DEFAULT '' COMMENT '请求参数摘要',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `mode` tinyint NOT NULL DEFAULT '1' COMMENT '玩法：1 GASHAPON 2 INFINITE 3 MATCH',
  `count` int NOT NULL COMMENT '购买数量',
  `amount_fen` bigint NOT NULL COMMENT '订单应付金额（分）',
  `quote_token` varchar(64) NOT NULL DEFAULT '' COMMENT '营销报价令牌',
  `gross_fen` bigint NOT NULL DEFAULT '0' COMMENT '优惠前金额（分）',
  `user_coupon_id` bigint NOT NULL DEFAULT '0' COMMENT '使用的用户券ID，0=未使用',
  `coupon_no` varchar(64) NOT NULL DEFAULT '' COMMENT '使用的券号',
  `coupon_discount_fen` bigint NOT NULL DEFAULT '0' COMMENT '优惠券抵扣（分）',
  `use_loyalty_offset` tinyint NOT NULL DEFAULT '0' COMMENT '是否使用积分抵扣：1 是 0 否',
  `loyalty_points_debit` bigint NOT NULL DEFAULT '0' COMMENT '实际扣除积分',
  `loyalty_fen` bigint NOT NULL DEFAULT '0' COMMENT '积分抵扣金额（分）',
  `payable_fen` bigint NOT NULL DEFAULT '0' COMMENT '应付合计（分）= 现金 + 积分抵扣',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金支付金额（分）',
  `eligibility_facts_json` text NOT NULL COMMENT '资格事实快照（JSON）',
  `risk_input_json` text NOT NULL COMMENT '风控输入快照（JSON）',
  `payment_method` tinyint NOT NULL COMMENT '支付方式：1 WALLET 2 ALIPAY 3 WECHAT 4 BANK_CARD',
  `payment_status` tinyint NOT NULL DEFAULT '0' COMMENT '支付状态：0 UNPAID 1 PAYING 2 PAID 3 REFUNDING 4 REFUNDED 5 CLOSED',
  `order_status` tinyint NOT NULL DEFAULT '0' COMMENT '订单状态：0 CREATED 1 RESERVED 2 PAYING 3 PAID 4 DRAWN 5 GRANTED 6 CLOSED 7 EXPIRED 8 REFUNDED 9 FAILED',
  `payment_id` varchar(64) NOT NULL DEFAULT '' COMMENT '支付单号',
  `engine_seed` varchar(64) NOT NULL COMMENT '抽奖引擎种子（64 位十六进制）',
  `expire_at` datetime NOT NULL COMMENT '订单过期时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_status_expire` (`tenant_id`,`order_status`,`expire_at`),
  KEY `idx_tenant_pool_status` (`tenant_id`,`pool_id`,`order_status`),
  KEY `idx_status_updated` (`order_status`,`updated_at`),
  KEY `idx_report_pool` (`tenant_id`,`mode`,`payment_status`,`order_status`,`pool_id`,`amount_fen`),
  CONSTRAINT `chk_order_count` CHECK (`count` >= 1 AND `count` <= 100),
  CONSTRAINT `chk_order_amount` CHECK (`amount_fen` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='交易订单';


CREATE TABLE IF NOT EXISTS `order_state_logs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `from_status` tinyint NOT NULL COMMENT '原订单状态',
  `to_status` tinyint NOT NULL COMMENT '新订单状态',
  `reason` varchar(255) NOT NULL DEFAULT '' COMMENT '变更原因',
  `operator` varchar(64) NOT NULL DEFAULT '' COMMENT '操作者',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_request_created` (`tenant_id`,`request_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='订单状态流水';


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
  CONSTRAINT `chk_trade_outbox_publish_attempts` CHECK (`publish_attempts` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='事务发件箱';

SET FOREIGN_KEY_CHECKS = 1;
