-- ============================================================
-- gacha_play - 玩法域
-- 每种玩法独立一批表；所有表按 tenant_id 隔离。
--   gashapon_*  吉祥赏：固定票数 / 分桶 / 票号 / Last-Lucky-MVP
--   infinite_*  无限赏：无桶无票号 / 权重直接抽
--   match_*     对对碰：记忆配对 / 回合 / 结算 / 擂主
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

SET FOREIGN_KEY_CHECKS = 0;


-- ============================================================
-- 吉祥赏
-- ============================================================

CREATE TABLE IF NOT EXISTS `gashapon_pools` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '赏池ID（1000001 起）',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `name` varchar(64) NOT NULL COMMENT '赏池名称',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 DRAFT 1 LIVE 2 SOLD_OUT 3 SETTLED 4 VOID',
  `total_tickets` int NOT NULL COMMENT '总票数',
  `price_fen` bigint NOT NULL COMMENT '单票价格（分）',
  `bucket_count` int NOT NULL DEFAULT '10' COMMENT '库存桶数量（固定 10）',
  `ticket_next` bigint NOT NULL DEFAULT '1' COMMENT '下一个全局票号',
  `config_json` text NOT NULL COMMENT '阶段/特别奖/展示配置 JSON',
  `version` int NOT NULL DEFAULT '1' COMMENT '配置版本',
  `published_at` datetime DEFAULT NULL COMMENT '发布时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_status` (`tenant_id`,`status`),
  CONSTRAINT `chk_gashapon_total` CHECK (`total_tickets` > 0),
  CONSTRAINT `chk_gashapon_price` CHECK (`price_fen` > 0),
  CONSTRAINT `chk_gashapon_buckets` CHECK (`bucket_count` >= 1 AND `bucket_count` <= 256)
) ENGINE=InnoDB AUTO_INCREMENT=1000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏池';


CREATE TABLE IF NOT EXISTS `gashapon_prizes` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `prize_index` int NOT NULL COMMENT '奖池内序号',
  `name` varchar(128) NOT NULL COMMENT '奖品名称',
  `grade` varchar(32) NOT NULL DEFAULT '' COMMENT '奖品等级',
  `weight` int NOT NULL DEFAULT '1' COMMENT '抽取权重',
  `quantity` int NOT NULL DEFAULT '0' COMMENT '总数量',
  `remaining` int NOT NULL DEFAULT '0' COMMENT '剩余数量（特别奖使用；普通奖以 gashapon_prize_counters 汇总为准）',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '0 NONE 1 CASH 2 POINTS 3 COUPON 4 GOODS 5 BOX',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金金额（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分数量',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU ID',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '商品图片',
  `special_kind` tinyint NOT NULL DEFAULT '0' COMMENT '特别奖：0 NONE 1 LAST 2 LUCKY 3 MVP',
  `stage_order` int NOT NULL DEFAULT '0' COMMENT '阶段顺序',
  `target_value` varchar(64) NOT NULL DEFAULT '' COMMENT '特别奖目标值（LUCKY 票号）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_pool_prize` (`pool_id`,`prize_index`),
  KEY `idx_tenant_pool_remaining` (`tenant_id`,`pool_id`,`remaining`),
  KEY `idx_pool_special` (`pool_id`,`special_kind`),
  CONSTRAINT `chk_gashapon_weight` CHECK (`weight` >= 0),
  CONSTRAINT `chk_gashapon_quantity` CHECK (`quantity` >= 0),
  CONSTRAINT `chk_gashapon_remaining` CHECK (`remaining` >= 0 AND `remaining` <= `quantity`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏奖品';


CREATE TABLE IF NOT EXISTS `gashapon_lucky_assignments` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `prize_index` int NOT NULL COMMENT 'LUCKY 奖品序号',
  `user_id` bigint NOT NULL COMMENT '指派用户ID',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`pool_id`,`prize_index`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏 LUCKY 指派用户';


CREATE TABLE IF NOT EXISTS `gashapon_prize_counters` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID / tenant ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID / gacha pool ID',
  `prize_index` int NOT NULL COMMENT '奖品序号 / prize index in pool',
  `shard_no` tinyint NOT NULL COMMENT '分片号 / shard number (0..9)',
  `remaining` int NOT NULL COMMENT '分片剩余数量 / remaining in shard',
  `total` int NOT NULL COMMENT '分片总数量 / total in shard',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间 / updated at',
  PRIMARY KEY (`tenant_id`,`pool_id`,`prize_index`,`shard_no`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`),
  CONSTRAINT `chk_gashapon_prize_counter_remaining` CHECK (`remaining` >= 0 AND `remaining` <= `total`),
  CONSTRAINT `chk_gashapon_prize_counter_total` CHECK (`total` >= 0),
  CONSTRAINT `chk_gashapon_prize_counter_shard` CHECK (`shard_no` >= 0 AND `shard_no` < 10)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏普通奖库存分片计数器 / prize counter shards';

CREATE TABLE IF NOT EXISTS `gashapon_buckets` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `bucket_no` int NOT NULL COMMENT '桶号（0..9）',
  `remaining` int NOT NULL COMMENT '桶内剩余票数',
  `total` int NOT NULL COMMENT '桶内总票数',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  UNIQUE KEY `uk_pool_bucket` (`pool_id`,`bucket_no`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`),
  CONSTRAINT `chk_gashapon_bucket_remaining` CHECK (`remaining` >= 0 AND `remaining` <= `total`),
  CONSTRAINT `chk_gashapon_bucket_total` CHECK (`total` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏分桶库存';


CREATE TABLE IF NOT EXISTS `gashapon_order_buckets` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `order_id` bigint NOT NULL COMMENT '订单ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `bucket_no` int NOT NULL COMMENT '被占用的桶号',
  `count` int NOT NULL COMMENT '该桶占用票数',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`tenant_id`,`order_id`,`bucket_no`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`),
  CONSTRAINT `chk_gashapon_order_bucket_count` CHECK (`count` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏订单跨桶预占明细';


CREATE TABLE IF NOT EXISTS `gashapon_orders` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `request_hash` varchar(64) NOT NULL DEFAULT '' COMMENT '请求参数摘要',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买票数',
  `amount_fen` bigint NOT NULL COMMENT '订单金额（分）',
  `payment_method` tinyint NOT NULL DEFAULT '1' COMMENT '1 WALLET 2 ALIPAY 3 WECHAT 4 BANK_CARD',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 CREATED 1 RESERVED 2 PAYING 3 PAID 4 DRAWN 5 GRANTED 6 CLOSED 7 EXPIRED 8 REFUNDED 9 FAILED',
  `ticket_start` bigint NOT NULL DEFAULT '0' COMMENT '起始票号',
  `ticket_end` bigint NOT NULL DEFAULT '0' COMMENT '结束票号',
  `bucket_no` int NOT NULL DEFAULT '-1' COMMENT '预占桶号（跨桶拆单时为首个桶号）',
  `payment_id` varchar(64) NOT NULL DEFAULT '' COMMENT '支付单号',
  `engine_seed` varchar(64) NOT NULL COMMENT '抽奖引擎种子（64 位十六进制）',
  `expire_at` datetime DEFAULT NULL COMMENT '预占过期时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_pool_status` (`tenant_id`,`pool_id`,`status`),
  KEY `idx_tenant_status_expire` (`tenant_id`,`status`,`expire_at`),
  CONSTRAINT `chk_gashapon_order_count` CHECK (`count` >= 1 AND `count` <= 200),
  CONSTRAINT `chk_gashapon_order_amount` CHECK (`amount_fen` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏订单';


CREATE TABLE IF NOT EXISTS `gashapon_participations` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买票数',
  `ticket_start` bigint NOT NULL COMMENT '起始票号',
  `ticket_end` bigint NOT NULL COMMENT '结束票号',
  `bucket_no` int NOT NULL COMMENT '主库存桶号（跨桶时为首个桶）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_pool_ticket` (`tenant_id`,`pool_id`,`ticket_start`,`ticket_end`),
  KEY `idx_tenant_pool_user` (`tenant_id`,`pool_id`,`user_id`),
  CONSTRAINT `chk_gashapon_participation_count` CHECK (`count` >= 1 AND `count` <= 200),
  CONSTRAINT `chk_gashapon_participation_ticket` CHECK (`ticket_start` > 0 AND `ticket_end` >= `ticket_start`),
  CONSTRAINT `chk_gashapon_participation_range` CHECK (`ticket_end` - `ticket_start` + 1 = `count`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏参与记录';


CREATE TABLE IF NOT EXISTS `gashapon_participants` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL DEFAULT '0' COMMENT '累计购买票数',
  `first_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '首次参与时间',
  `last_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '最近参与时间',
  UNIQUE KEY `uk_pool_user` (`pool_id`,`user_id`),
  KEY `idx_tenant_pool_count` (`tenant_id`,`pool_id`,`count`),
  CONSTRAINT `chk_gashapon_participant_count` CHECK (`count` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏参与者累计';


CREATE TABLE IF NOT EXISTS `gashapon_records` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买票数',
  `entries_json` mediumtext NOT NULL COMMENT '本次抽奖结果 JSON',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 DRAWN',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_pool_user_created` (`tenant_id`,`pool_id`,`user_id`,`created_at`),
  CONSTRAINT `chk_gashapon_record_count` CHECK (`count` >= 1 AND `count` <= 200)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏抽奖记录';


CREATE TABLE IF NOT EXISTS `gashapon_awards` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `prize_index` int NOT NULL COMMENT '奖品序号',
  `unit` int NOT NULL COMMENT '批次内序号',
  `special_kind` tinyint NOT NULL DEFAULT '0' COMMENT '0 NONE 1 LAST 2 LUCKY 3 MVP',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU',
  `grant_status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PENDING 1 GRANTED 2 FAILED',
  `granted_at` datetime DEFAULT NULL COMMENT '发奖完成时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request_unit` (`tenant_id`,`request_id`,`unit`),
  KEY `idx_tenant_pool_prize` (`tenant_id`,`pool_id`,`prize_index`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_grant_status` (`tenant_id`,`grant_status`,`id`),
  CONSTRAINT `chk_gashapon_award_unit` CHECK (`unit` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏中奖明细';


CREATE TABLE IF NOT EXISTS `gashapon_outbox_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `event_key` varchar(128) NOT NULL COMMENT '事件幂等键',
  `aggregate_id` varchar(64) NOT NULL DEFAULT '' COMMENT '聚合ID',
  `event_type` varchar(64) NOT NULL COMMENT '事件类型',
  `payload` mediumtext NOT NULL COMMENT '事件内容 JSON',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PENDING 1 PROCESSING 2 DONE 3 FAILED',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '已重试次数',
  `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数',
  `next_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '下次执行时间',
  `last_error` varchar(512) NOT NULL DEFAULT '' COMMENT '最后一次错误',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_event_key` (`tenant_id`,`event_key`),
  KEY `idx_tenant_status_next` (`tenant_id`,`status`,`next_at`),
  KEY `idx_status_next_tenant` (`status`,`next_at`,`tenant_id`),
  KEY `idx_tenant_type_status_next` (`tenant_id`,`event_type`,`status`,`next_at`),
  KEY `idx_type_status_next` (`event_type`,`status`,`next_at`),
  KEY `idx_tenant_aggregate` (`tenant_id`,`aggregate_id`),
  KEY `idx_created` (`created_at`),
  CONSTRAINT `chk_gashapon_outbox_attempts` CHECK (`attempts` >= 0),
  CONSTRAINT `chk_gashapon_outbox_publish_attempts` CHECK (`publish_attempts` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏事务发件箱';


-- ============================================================
-- 无限赏
-- ============================================================

CREATE TABLE IF NOT EXISTS `infinite_pools` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '赏池ID（2000001 起）',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `name` varchar(64) NOT NULL COMMENT '赏池名称',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 DRAFT 1 LIVE 2 OFFLINE 3 VOID',
  `price_fen` bigint NOT NULL COMMENT '单次价格（分）',
  `config_json` text NOT NULL COMMENT '保底/展示/概率配置 JSON',
  `version` int NOT NULL DEFAULT '1' COMMENT '配置版本',
  `published_at` datetime DEFAULT NULL COMMENT '发布时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_status` (`tenant_id`,`status`),
  CONSTRAINT `chk_infinite_price` CHECK (`price_fen` > 0)
) ENGINE=InnoDB AUTO_INCREMENT=2000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏池';


CREATE TABLE IF NOT EXISTS `infinite_prize_groups` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键 / primary key',
  `tenant_id` bigint NOT NULL COMMENT '租户ID / tenant ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID / pool ID',
  `group_code` varchar(64) NOT NULL COMMENT '档位编码 / prize group code',
  `name` varchar(64) NOT NULL COMMENT '档位名称 / prize group name',
  `weight` int NOT NULL DEFAULT '1' COMMENT '档位权重 / group weight',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序 / sort order',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间 / created at',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间 / updated at',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_pool_group` (`pool_id`,`group_code`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`),
  CONSTRAINT `chk_infinite_group_weight` CHECK (`weight` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏档位 / infinite prize groups';

CREATE TABLE IF NOT EXISTS `infinite_prizes` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `prize_index` int NOT NULL COMMENT '奖池内序号',
  `name` varchar(128) NOT NULL COMMENT '奖品名称',
  `grade` varchar(32) NOT NULL DEFAULT '' COMMENT '奖品等级',
  `weight` int NOT NULL DEFAULT '1' COMMENT 'FIXED_WEIGHT 策略下的抽取权重',
  `stock_mode` tinyint NOT NULL DEFAULT '1' COMMENT '库存模式：1 FINITE',
  `quantity` int NOT NULL DEFAULT '1' COMMENT '总数量（必须 > 0）',
  `remaining` int NOT NULL DEFAULT '1' COMMENT '剩余数量',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '0 NONE 1 CASH 2 POINTS 3 COUPON 4 GOODS 5 BOX',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '奖品图片 URL',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU',
  `box_template_id` bigint NOT NULL DEFAULT '0' COMMENT '宝箱模板ID / box template ID',
  `group_code` varchar(64) NOT NULL DEFAULT '' COMMENT '档位编码 / prize group code',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_pool_prize` (`pool_id`,`prize_index`),
  KEY `idx_tenant_pool_remaining` (`tenant_id`,`pool_id`,`remaining`),
  KEY `idx_tenant_pool_group` (`tenant_id`,`pool_id`,`group_code`),
  CONSTRAINT `chk_infinite_weight` CHECK (`weight` >= 0),
  CONSTRAINT `chk_infinite_stock` CHECK (
    `stock_mode` = 1 AND `quantity` >= 1 AND `remaining` >= 0 AND `remaining` <= `quantity`
  )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏奖品';


CREATE TABLE IF NOT EXISTS `infinite_orders` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID（幂等键）',
  `request_hash` varchar(64) NOT NULL DEFAULT '' COMMENT '请求参数摘要',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买次数',
  `amount_fen` bigint NOT NULL COMMENT '订单金额（分）',
  `payment_method` tinyint NOT NULL DEFAULT '1' COMMENT '1 WALLET 2 ALIPAY 3 WECHAT 4 BANK_CARD',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 CREATED 1 RESERVED 2 PAYING 3 PAID 4 DRAWN 5 GRANTED 6 CLOSED 7 EXPIRED 8 REFUNDED 9 FAILED',
  `payment_id` varchar(64) NOT NULL DEFAULT '' COMMENT '支付单号',
  `engine_seed` varchar(64) NOT NULL COMMENT '抽奖引擎种子（64 位十六进制）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_pool_status` (`tenant_id`,`pool_id`,`status`),
  CONSTRAINT `chk_infinite_order_count` CHECK (`count` >= 1 AND `count` <= 200),
  CONSTRAINT `chk_infinite_order_amount` CHECK (`amount_fen` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏订单';


CREATE TABLE IF NOT EXISTS `infinite_records` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `count` int NOT NULL COMMENT '购买次数',
  `entries_json` mediumtext NOT NULL COMMENT '本次抽奖结果 JSON',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 DRAWN',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_pool_user_created` (`tenant_id`,`pool_id`,`user_id`,`created_at`),
  CONSTRAINT `chk_infinite_record_count` CHECK (`count` >= 1 AND `count` <= 200)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏抽奖记录';


CREATE TABLE IF NOT EXISTS `infinite_awards` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `prize_index` int NOT NULL COMMENT '奖品序号',
  `unit` int NOT NULL COMMENT '批次内序号',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU',
  `box_template_id` bigint NOT NULL DEFAULT '0' COMMENT '宝箱模板ID / box template ID',
  `grant_status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PENDING 1 GRANTED 2 FAILED',
  `granted_at` datetime DEFAULT NULL COMMENT '发奖完成时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request_unit` (`tenant_id`,`request_id`,`unit`),
  KEY `idx_tenant_pool_prize` (`tenant_id`,`pool_id`,`prize_index`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_tenant_grant_status` (`tenant_id`,`grant_status`,`id`),
  CONSTRAINT `chk_infinite_award_unit` CHECK (`unit` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏中奖明细';


CREATE TABLE IF NOT EXISTS `infinite_outbox_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `event_key` varchar(128) NOT NULL COMMENT '事件幂等键',
  `aggregate_id` varchar(64) NOT NULL DEFAULT '' COMMENT '聚合ID',
  `event_type` varchar(64) NOT NULL COMMENT '事件类型',
  `payload` mediumtext NOT NULL COMMENT '事件内容 JSON',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PENDING 1 PROCESSING 2 DONE 3 FAILED',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '已重试次数',
  `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数',
  `next_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '下次执行时间',
  `last_error` varchar(512) NOT NULL DEFAULT '' COMMENT '最后一次错误',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_event_key` (`tenant_id`,`event_key`),
  KEY `idx_tenant_status_next` (`tenant_id`,`status`,`next_at`),
  KEY `idx_status_next_tenant` (`status`,`next_at`,`tenant_id`),
  KEY `idx_tenant_type_status_next` (`tenant_id`,`event_type`,`status`,`next_at`),
  KEY `idx_type_status_next` (`event_type`,`status`,`next_at`),
  KEY `idx_tenant_aggregate` (`tenant_id`,`aggregate_id`),
  KEY `idx_created` (`created_at`),
  CONSTRAINT `chk_infinite_outbox_attempts` CHECK (`attempts` >= 0),
  CONSTRAINT `chk_infinite_outbox_publish_attempts` CHECK (`publish_attempts` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='无限赏事务发件箱';


-- ============================================================
-- 对对碰（记忆配对）
-- ============================================================

CREATE TABLE IF NOT EXISTS `box_templates` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '宝箱模板ID / box template ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID / tenant ID',
  `name` varchar(128) NOT NULL COMMENT '宝箱名称 / box name',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '宝箱说明 / description',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '宝箱图片 / image URL',
  `expires_days` int NOT NULL DEFAULT '0' COMMENT '有效天数，0=不过期 / validity days, 0=never',
  `daily_open_limit` int NOT NULL DEFAULT '0' COMMENT '单用户每日开箱上限，0=不限 / daily open limit, 0=unlimited',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 启用，0 停用 / status: 1 active, 0 disabled',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间 / created at',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间 / updated at',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_name` (`tenant_id`,`name`),
  KEY `idx_tenant_status` (`tenant_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='宝箱模板 / box templates';

CREATE TABLE IF NOT EXISTS `box_drop_items` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键 / primary key',
  `tenant_id` bigint NOT NULL COMMENT '租户ID / tenant ID',
  `template_id` bigint NOT NULL COMMENT '宝箱模板ID / box template ID',
  `item_no` int NOT NULL COMMENT '箱内序号 / item number inside box',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU / product SKU',
  `name` varchar(128) NOT NULL COMMENT '物品名称 / item name',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '物品图片 / image URL',
  `weight` int NOT NULL DEFAULT '1' COMMENT '抽取权重 / draw weight',
  `quantity` int NOT NULL DEFAULT '-1' COMMENT '数量，-1=不限 / quantity, -1=unlimited',
  `remaining` int NOT NULL DEFAULT '-1' COMMENT '剩余数量，-1=不限 / remaining, -1=unlimited',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间 / created at',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间 / updated at',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_template_item` (`template_id`,`item_no`),
  KEY `idx_tenant_template` (`tenant_id`,`template_id`),
  CONSTRAINT `chk_box_drop_weight` CHECK (`weight` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='宝箱掉落列表 / box drop items';

CREATE TABLE IF NOT EXISTS `user_warehouse_items` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '吉仓物品ID / warehouse item ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID / tenant ID',
  `user_id` bigint NOT NULL COMMENT '用户ID / user ID',
  `item_type` tinyint NOT NULL COMMENT '类型：1 商品，2 宝箱 / type: 1 goods, 2 box',
  `source_type` varchar(32) NOT NULL DEFAULT '' COMMENT '来源玩法 / source gameplay',
  `source_request_id` varchar(64) NOT NULL DEFAULT '' COMMENT '来源请求ID / source request ID',
  `source_key` varchar(160) NOT NULL COMMENT '来源幂等键 / source idempotency key',
  `pool_id` bigint NOT NULL DEFAULT '0' COMMENT '来源赏池ID / source pool ID',
  `prize_index` int NOT NULL DEFAULT '0' COMMENT '来源奖品序号 / source prize index',
  `box_template_id` bigint NOT NULL DEFAULT '0' COMMENT '宝箱模板ID / box template ID',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU / product SKU',
  `name` varchar(128) NOT NULL COMMENT '物品名称 / item name',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '物品图片 / image URL',
  `quantity` int NOT NULL DEFAULT '1' COMMENT '数量 / quantity',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 在吉仓，2 已开箱，3 已过期，4 已发货 / status',
  `expires_at` datetime DEFAULT NULL COMMENT '过期时间 / expires at',
  `opened_at` datetime DEFAULT NULL COMMENT '开箱时间 / opened at',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间 / created at',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间 / updated at',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_source` (`tenant_id`,`source_key`),
  KEY `idx_tenant_user_status_created` (`tenant_id`,`user_id`,`status`,`created_at`),
  KEY `idx_tenant_user_type_status` (`tenant_id`,`user_id`,`item_type`,`status`),
  CONSTRAINT `chk_warehouse_item_type` CHECK (`item_type` IN (1,2)),
  CONSTRAINT `chk_warehouse_quantity` CHECK (`quantity` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户吉仓 / user warehouse items';

CREATE TABLE IF NOT EXISTS `box_open_records` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键 / primary key',
  `tenant_id` bigint NOT NULL COMMENT '租户ID / tenant ID',
  `user_id` bigint NOT NULL COMMENT '用户ID / user ID',
  `box_item_id` bigint NOT NULL COMMENT '宝箱吉仓ID / warehouse box item ID',
  `request_id` varchar(64) NOT NULL COMMENT '开箱请求ID / open request ID',
  `result_item_id` bigint NOT NULL DEFAULT '0' COMMENT '开出的吉仓物品ID / result warehouse item ID',
  `item_no` int NOT NULL COMMENT '箱内序号 / dropped item number',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU / product SKU',
  `name` varchar(128) NOT NULL COMMENT '开出的物品名称 / dropped item name',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开箱时间 / opened at',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_box` (`tenant_id`,`box_item_id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='宝箱开箱记录 / box open records';

CREATE TABLE IF NOT EXISTS `match_pools` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '赏池ID（3000001 起）',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `name` varchar(64) NOT NULL COMMENT '玩法名称',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 DRAFT 1 LIVE 2 OFFLINE 3 VOID',
  `price_fen` bigint NOT NULL COMMENT '每次购买价格（分）',
  `rounds_per_purchase` int NOT NULL DEFAULT '1' COMMENT '每次购买回合数',
  `max_pair_count` int NOT NULL DEFAULT '2' COMMENT '每回合配对上限（1..27）',
  `config_json` text NOT NULL COMMENT '命定/牌堆/外观/擂主配置 JSON',
  `version` int NOT NULL DEFAULT '1' COMMENT '配置版本',
  `published_at` datetime DEFAULT NULL COMMENT '发布时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_status` (`tenant_id`,`status`),
  CONSTRAINT `chk_match_price` CHECK (`price_fen` > 0),
  CONSTRAINT `chk_match_rounds` CHECK (`rounds_per_purchase` >= 1 AND `rounds_per_purchase` <= 100),
  CONSTRAINT `chk_match_max_pairs` CHECK (`max_pair_count` >= 1 AND `max_pair_count` <= 27)
) ENGINE=InnoDB AUTO_INCREMENT=3000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰池';


CREATE TABLE IF NOT EXISTS `match_prizes` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `prize_index` int NOT NULL COMMENT '奖池内序号',
  `total_pair_count` int NOT NULL COMMENT '总配对数档位',
  `quantity` int NOT NULL DEFAULT '1' COMMENT '总库存',
  `remaining` int NOT NULL DEFAULT '1' COMMENT '剩余库存',
  `name` varchar(128) NOT NULL COMMENT '奖品名称',
  `grade` varchar(32) NOT NULL DEFAULT '' COMMENT '奖品等级',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '0 NONE 1 CASH 2 POINTS 3 COUPON 4 GOODS 5 BOX',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '商品图片',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_pool_prize` (`pool_id`,`prize_index`),
  UNIQUE KEY `uk_pool_pair` (`pool_id`,`total_pair_count`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`),
  CONSTRAINT `chk_match_pair_count` CHECK (`total_pair_count` >= 0),
  CONSTRAINT `chk_match_stock` CHECK (`quantity` >= 1 AND `remaining` >= 0 AND `remaining` <= `quantity`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰奖品档位';


CREATE TABLE IF NOT EXISTS `match_champions` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `pool_version` int NOT NULL COMMENT '赏池版本',
  `user_id` bigint NOT NULL COMMENT '当前冠军用户ID',
  `session_id` bigint NOT NULL COMMENT '当前冠军会话ID',
  `total_pair_count` int NOT NULL COMMENT '冠军总碰数',
  `pending_income_fen` bigint NOT NULL DEFAULT '0' COMMENT '待发放冠军收益（分）',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '版本号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`pool_id`,`pool_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰旧冠军模型（历史兼容，吉王已替代）';

CREATE TABLE IF NOT EXISTS `match_champion_events` (
  `session_id` bigint NOT NULL COMMENT '会话ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰旧冠军结算去重（历史兼容）';

CREATE TABLE IF NOT EXISTS `match_champion_payouts` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `pool_version` int NOT NULL COMMENT '赏池版本',
  `user_id` bigint NOT NULL COMMENT '收款用户ID',
  `displaced_session_id` bigint NOT NULL COMMENT '被替换的冠军会话ID',
  `amount_fen` bigint NOT NULL COMMENT '冠军收益（分）',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 待发放 1 已发放 2 发放失败',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_match_champion_payout_session` (`displaced_session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰旧冠军收益发放（历史兼容）';


CREATE TABLE IF NOT EXISTS `match_sessions` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `pool_version` int NOT NULL COMMENT '赏池版本',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `state` tinyint NOT NULL DEFAULT '0' COMMENT '0 AWAITING_DESTINY 1 PLAYING 2 SETTLING 3 COMPLETED 4 EXPIRED 5 AWAITING_SECOND_DESTINY',
  `current_round_no` int NOT NULL DEFAULT '1' COMMENT '当前回合号',
  `total_pair_count` int NOT NULL DEFAULT '0' COMMENT '累计配对数',
  `destiny_pattern` int NOT NULL DEFAULT '0' COMMENT '命定图案 1..9',
  `second_destiny_pattern` int NOT NULL DEFAULT '0' COMMENT '第二命定图案 0=未启用',
  `buff_offered` tinyint NOT NULL DEFAULT '0' COMMENT '是否出现超吉BUFF互动：1=是',
  `buff_active` tinyint NOT NULL DEFAULT '0' COMMENT '超吉BUFF是否激活：1=是',
  `buff_choice` tinyint NOT NULL DEFAULT '0' COMMENT '超吉BUFF选择的图案 0=未选择',
  `engine_seed` binary(32) NOT NULL COMMENT '发牌种子',
  `purchased_rounds` int NOT NULL COMMENT '购买回合数',
  `max_pair_count` int NOT NULL DEFAULT '2' COMMENT '每回合配对上限',
  `price_fen` bigint NOT NULL COMMENT '购买价格（分）',
  `rules_json` text NOT NULL COMMENT '规则快照',
  `appearance_json` text NOT NULL COMMENT '外观快照',
  `payment_id` varchar(64) DEFAULT NULL COMMENT '支付单号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  UNIQUE KEY `uk_tenant_payment` (`tenant_id`,`payment_id`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`,`id`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`,`purchased_rounds`),
  CONSTRAINT `chk_match_session_rounds` CHECK (`purchased_rounds` >= 1 AND `purchased_rounds` <= 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰会话';


CREATE TABLE IF NOT EXISTS `match_rounds` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `session_id` bigint NOT NULL COMMENT '会话ID',
  `round_no` int NOT NULL COMMENT '回合号',
  `state` tinyint NOT NULL DEFAULT '0' COMMENT '0 READY 1 PLAYING 2 RESOLVED 3 SKIPPED',
  `state_json` text COMMENT '回合状态快照 JSON',
  `pair_count` int NOT NULL DEFAULT '0' COMMENT '本回合配对数',
  `result_json` text COMMENT '回合结果 JSON',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '乐观锁版本',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_session_round` (`session_id`,`round_no`),
  KEY `idx_tenant_state` (`tenant_id`,`state`,`updated_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰回合';


CREATE TABLE IF NOT EXISTS `match_settlements` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `session_id` bigint NOT NULL COMMENT '会话ID',
  `total_pair_count` int NOT NULL DEFAULT '0' COMMENT '总配对数',
  `result_hash` binary(32) NOT NULL COMMENT '结算结果哈希',
  `reward_json` text NOT NULL COMMENT '发奖结果 JSON',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 CREATED 1 GRANTED 2 FAILED',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '乐观锁版本',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`session_id`),
  KEY `idx_tenant_status` (`tenant_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰结算';


CREATE TABLE IF NOT EXISTS `match_records` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `purchased_rounds` int NOT NULL COMMENT '购买回合数',
  `total_pair_count` int NOT NULL DEFAULT '0' COMMENT '总配对数',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PLAYING 1 COMPLETED 2 EXPIRED',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request` (`tenant_id`,`request_id`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰参与记录';


CREATE TABLE IF NOT EXISTS `match_awards` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `prize_index` int NOT NULL COMMENT '奖品序号',
  `unit` int NOT NULL COMMENT '批次内序号',
  `prize_kind` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板号',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT '商品SKU',
  `grant_status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PENDING 1 GRANTED 2 FAILED',
  `granted_at` datetime DEFAULT NULL COMMENT '发奖完成时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_request_unit` (`tenant_id`,`request_id`,`unit`),
  KEY `idx_tenant_pool_prize` (`tenant_id`,`pool_id`,`prize_index`),
  KEY `idx_tenant_user_created` (`tenant_id`,`user_id`,`created_at`),
  CONSTRAINT `chk_match_award_unit` CHECK (`unit` > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰中奖明细';


CREATE TABLE IF NOT EXISTS `match_user_appearances` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `pool_version` int NOT NULL COMMENT '赏池版本',
  `face_preset_id` bigint NOT NULL COMMENT '正面预设ID',
  `back_preset_id` bigint NOT NULL COMMENT '背面预设ID',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '乐观锁版本',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`user_id`,`pool_id`,`pool_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰外观选择';


CREATE TABLE IF NOT EXISTS `match_outbox_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `event_key` varchar(128) NOT NULL COMMENT '事件幂等键',
  `aggregate_id` varchar(64) NOT NULL DEFAULT '' COMMENT '聚合ID',
  `event_type` varchar(64) NOT NULL COMMENT '事件类型',
  `payload` mediumtext NOT NULL COMMENT '事件内容 JSON',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 PENDING 1 PROCESSING 2 DONE 3 FAILED',
  `attempts` int NOT NULL DEFAULT '0' COMMENT '已重试次数',
  `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数',
  `next_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '下次执行时间',
  `last_error` varchar(512) NOT NULL DEFAULT '' COMMENT '最后一次错误',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_event_key` (`tenant_id`,`event_key`),
  KEY `idx_tenant_status_next` (`tenant_id`,`status`,`next_at`),
  KEY `idx_status_next_tenant` (`status`,`next_at`,`tenant_id`),
  KEY `idx_tenant_type_status_next` (`tenant_id`,`event_type`,`status`,`next_at`),
  KEY `idx_type_status_next` (`event_type`,`status`,`next_at`),
  KEY `idx_tenant_aggregate` (`tenant_id`,`aggregate_id`),
  KEY `idx_created` (`created_at`),
  CONSTRAINT `chk_match_outbox_attempts` CHECK (`attempts` >= 0),
  CONSTRAINT `chk_match_outbox_publish_attempts` CHECK (`publish_attempts` >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰事务发件箱';

SET FOREIGN_KEY_CHECKS = 1;
