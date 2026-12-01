-- ============================================================
-- gacha_play - 单池抽赏热路径
-- gacha-rpc 唯一写入方。
--
-- 库存：gacha_buckets 分桶原子扣减
-- 票号：gacha_sequences 在确认抽奖事务内分配
-- 结果：participations / participants / records / awards
-- 事件：outbox_events 本地事务写入
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

SET FOREIGN_KEY_CHECKS = 0;


CREATE TABLE IF NOT EXISTS `gacha_pools` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '赏池ID（从 1000001 开始）',
  `name` varchar(64) NOT NULL COMMENT '赏池名称',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 DRAFT 1 LIVE 2 SOLD_OUT 3 SETTLED 4 VOID',
  `total_tickets` int NOT NULL COMMENT '总票数',
  `price_fen` bigint NOT NULL COMMENT '单票价格（分）',
  `bucket_count` int NOT NULL DEFAULT '64' COMMENT '库存桶数量',
  `config_json` text NOT NULL COMMENT '阶段/特别奖/展示配置 JSON',
  `version` int NOT NULL DEFAULT '1' COMMENT '配置版本',
  `published_at` datetime DEFAULT NULL COMMENT '发布时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`),
  CONSTRAINT `chk_pool_total` CHECK (`total_tickets` > 0),
  CONSTRAINT `chk_pool_price` CHECK (`price_fen` > 0),
  CONSTRAINT `chk_pool_buckets` CHECK (`bucket_count` >= 1 AND `bucket_count` <= 256)
) ENGINE=InnoDB AUTO_INCREMENT=1000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='赏池';


CREATE TABLE IF NOT EXISTS `gacha_prizes` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `prize_index` int NOT NULL COMMENT '奖池内序号',
  `name` varchar(128) NOT NULL COMMENT '奖品名称',
  `grade` varchar(32) NOT NULL DEFAULT '' COMMENT '奖品等级',
  `weight` int NOT NULL DEFAULT '1' COMMENT '抽取权重',
  `quantity` int NOT NULL DEFAULT '0' COMMENT '总数量',
  `remaining` int NOT NULL DEFAULT '0' COMMENT '剩余数量',
  `is_prize` tinyint NOT NULL DEFAULT '1' COMMENT '是否中奖：1 是 0 谢谢参与',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型：0 NONE 1 CASH 2 POINTS 3 COUPON 4 GOODS',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金金额（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分数量',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU ID',
  `special_kind` tinyint NOT NULL DEFAULT '0' COMMENT '特别奖：0 NONE 1 LAST 2 LUCKY 3 MVP',
  `stage_order` int NOT NULL DEFAULT '0' COMMENT '阶段顺序',
  `target_value` varchar(64) NOT NULL DEFAULT '' COMMENT '特别奖目标值',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_pool_prize` (`pool_id`,`prize_index`),
  KEY `idx_pool_remaining` (`pool_id`,`remaining`),
  KEY `idx_pool_special` (`pool_id`,`special_kind`),
  CONSTRAINT `chk_prize_weight` CHECK (`weight` >= 0),
  CONSTRAINT `chk_prize_quantity` CHECK (`quantity` >= 0),
  CONSTRAINT `chk_prize_remaining` CHECK (`remaining` >= 0 AND `remaining` <= `quantity`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='赏池奖品';


CREATE TABLE IF NOT EXISTS `gacha_buckets` (
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `bucket_no` int NOT NULL COMMENT '桶号（0..bucket_count-1）',
  `remaining` int NOT NULL COMMENT '桶内剩余票数',
  `total` int NOT NULL COMMENT '桶内总票数',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  UNIQUE KEY `uk_pool_bucket` (`pool_id`,`bucket_no`),
  CONSTRAINT `chk_bucket_remaining` CHECK (`remaining` >= 0 AND `remaining` <= `total`),
  CONSTRAINT `chk_bucket_total` CHECK (`total` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='分桶库存';


CREATE TABLE IF NOT EXISTS `gacha_sequences` (
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `next_ticket` bigint NOT NULL DEFAULT '1' COMMENT '下一个可分配票号',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`pool_id`),
  CONSTRAINT `chk_sequence_next` CHECK (`next_ticket` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='票号序列';


CREATE TABLE IF NOT EXISTS `gacha_orders` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `request_hash` varchar(64) NOT NULL DEFAULT '' COMMENT '请求参数摘要，用于幂等冲突检测',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买票数',
  `amount_fen` bigint NOT NULL COMMENT '订单金额（分）',
  `payment_method` tinyint NOT NULL DEFAULT '1' COMMENT '支付方式：1 WALLET 2 ALIPAY 3 WECHAT 4 BANK_CARD',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 CREATED 1 RESERVED 2 PAYING 3 PAID 4 DRAWN 5 GRANTED 6 CLOSED 7 EXPIRED 8 REFUNDED 9 FAILED',
  `ticket_start` bigint NOT NULL DEFAULT '0' COMMENT '起始票号',
  `ticket_end` bigint NOT NULL DEFAULT '0' COMMENT '结束票号',
  `bucket_no` int NOT NULL DEFAULT '-1' COMMENT '预占桶号',
  `payment_id` varchar(64) NOT NULL DEFAULT '' COMMENT '支付单号',
  `expire_at` datetime DEFAULT NULL COMMENT '预占过期时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_id` (`request_id`),
  KEY `idx_user_created` (`user_id`,`created_at`),
  KEY `idx_pool_status` (`pool_id`,`status`),
  KEY `idx_status_expire` (`status`,`expire_at`),
  CONSTRAINT `chk_gacha_order_count` CHECK (`count` >= 1 AND `count` <= 100),
  CONSTRAINT `chk_gacha_order_amount` CHECK (`amount_fen` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='抽赏订单';


CREATE TABLE IF NOT EXISTS `gacha_participations` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买票数',
  `ticket_start` bigint NOT NULL COMMENT '起始票号',
  `ticket_end` bigint NOT NULL COMMENT '结束票号',
  `bucket_no` int NOT NULL COMMENT '库存桶号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_id` (`request_id`),
  KEY `idx_pool_ticket` (`pool_id`,`ticket_start`,`ticket_end`),
  KEY `idx_pool_user` (`pool_id`,`user_id`),
  CONSTRAINT `chk_participation_count` CHECK (`count` >= 1 AND `count` <= 100),
  CONSTRAINT `chk_participation_ticket` CHECK (`ticket_start` > 0 AND `ticket_end` >= `ticket_start`),
  CONSTRAINT `chk_participation_range` CHECK (`ticket_end` - `ticket_start` + 1 = `count`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='参与记录（票号区间）';


CREATE TABLE IF NOT EXISTS `gacha_participants` (
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL DEFAULT '0' COMMENT '累计购买票数',
  `first_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '首次参与时间',
  `last_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '最近参与时间',
  UNIQUE KEY `uk_pool_user` (`pool_id`,`user_id`),
  KEY `idx_pool_count` (`pool_id`,`count`),
  CONSTRAINT `chk_participant_count` CHECK (`count` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='参与者累计（MVP 统计）';


CREATE TABLE IF NOT EXISTS `gacha_records` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买票数',
  `entries_json` text NOT NULL COMMENT '本次抽奖结果 JSON',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 DRAWN',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_id` (`request_id`),
  KEY `idx_pool_user_created` (`pool_id`,`user_id`,`created_at`),
  CONSTRAINT `chk_record_count` CHECK (`count` >= 1 AND `count` <= 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='抽奖记录';


CREATE TABLE IF NOT EXISTS `gacha_awards` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `prize_index` int NOT NULL COMMENT '奖品序号',
  `unit` int NOT NULL COMMENT '本次抽奖内序号（1..count）',
  `special_kind` tinyint NOT NULL DEFAULT '0' COMMENT '特别奖：0 NONE 1 LAST 2 LUCKY 3 MVP',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金金额（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分数量',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU ID',
  `grant_status` tinyint NOT NULL DEFAULT '0' COMMENT '发奖状态：0 PENDING 1 GRANTED 2 FAILED',
  `granted_at` datetime DEFAULT NULL COMMENT '发奖完成时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_unit` (`request_id`,`unit`),
  KEY `idx_pool_prize` (`pool_id`,`prize_index`),
  KEY `idx_user_created` (`user_id`,`created_at`),
  KEY `idx_grant_status` (`grant_status`,`id`),
  CONSTRAINT `chk_award_unit` CHECK (`unit` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='中奖明细';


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
