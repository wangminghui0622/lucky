-- ============================================================
-- gacha_trade - 交易域
-- trade-rpc 唯一写入方；订单状态机 + 支付编排。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_trade`;

SET FOREIGN_KEY_CHECKS = 0;


CREATE TABLE IF NOT EXISTS `orders` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `request_hash` varchar(64) NOT NULL DEFAULT '' COMMENT '请求参数摘要，用于幂等冲突检测',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `count` int NOT NULL COMMENT '购买票数',
  `amount_fen` bigint NOT NULL COMMENT '订单金额（分）',
  `payment_method` tinyint NOT NULL COMMENT '支付方式：1 WALLET 2 ALIPAY 3 WECHAT 4 BANK_CARD',
  `payment_status` tinyint NOT NULL DEFAULT '0' COMMENT '支付状态：0 UNPAID 1 PAYING 2 PAID 3 REFUNDING 4 REFUNDED 5 CLOSED',
  `order_status` tinyint NOT NULL DEFAULT '0' COMMENT '订单状态：0 CREATED 1 RESERVED 2 PAYING 3 PAID 4 DRAWN 5 GRANTED 6 CLOSED 7 EXPIRED 8 REFUNDED 9 FAILED',
  `payment_id` varchar(64) NOT NULL DEFAULT '' COMMENT '支付单号',
  `expire_at` datetime NOT NULL COMMENT '订单过期时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_id` (`request_id`),
  KEY `idx_user_created` (`user_id`,`created_at`),
  KEY `idx_status_expire` (`order_status`,`expire_at`),
  KEY `idx_pool_status` (`pool_id`,`order_status`),
  CONSTRAINT `chk_order_count` CHECK (`count` >= 1 AND `count` <= 100),
  CONSTRAINT `chk_order_amount` CHECK (`amount_fen` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='交易订单';


CREATE TABLE IF NOT EXISTS `order_state_logs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `from_status` tinyint NOT NULL COMMENT '原订单状态',
  `to_status` tinyint NOT NULL COMMENT '新订单状态',
  `reason` varchar(255) NOT NULL DEFAULT '' COMMENT '变更原因',
  `operator` varchar(64) NOT NULL DEFAULT '' COMMENT '操作者',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_request_created` (`request_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='订单状态流水';


CREATE TABLE IF NOT EXISTS `outbox_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `event_key` varchar(128) NOT NULL COMMENT '事件幂等键',
  `aggregate_id` varchar(64) NOT NULL DEFAULT '' COMMENT '聚合ID',
  `event_type` varchar(64) NOT NULL COMMENT '事件类型',
  `payload` text NOT NULL COMMENT '事件内容 JSON',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 PENDING 1 PROCESSING 2 DONE 3 FAILED',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '已重试次数',
  `next_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '下次执行时间',
  `last_error` varchar(512) NOT NULL DEFAULT '' COMMENT '最后一次错误',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_event_key` (`event_key`),
  KEY `idx_status_next` (`status`,`next_at`),
  KEY `idx_aggregate` (`aggregate_id`),
  CONSTRAINT `chk_outbox_attempts` CHECK (`attempts` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='事务发件箱';

SET FOREIGN_KEY_CHECKS = 1;
