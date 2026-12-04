-- ============================================================
-- 吉祥赏库存模型切换：
--   gashapon_prize_units（按票数预生成库存单元）
--   -> gashapon_prize_counters（每个普通奖固定 10 个分片计数器）
--   + gashapon_order_buckets（跨桶拆单的预占明细）
--
-- 仅用于开发/演示环境；执行后会删除旧的 prize_units 表。
-- 已有赏池请重置后重新创建/导入；本脚本不做库存单元到分片的迁移。
-- ============================================================

USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `gashapon_prize_counters` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `prize_index` int NOT NULL COMMENT '奖品序号',
  `shard_no` tinyint NOT NULL COMMENT '分片号（0..9）',
  `remaining` int NOT NULL COMMENT '分片剩余数量',
  `total` int NOT NULL COMMENT '分片总数量',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`pool_id`,`prize_index`,`shard_no`),
  KEY `idx_tenant_pool` (`tenant_id`,`pool_id`),
  CONSTRAINT `chk_gashapon_prize_counter_remaining` CHECK (`remaining` >= 0 AND `remaining` <= `total`),
  CONSTRAINT `chk_gashapon_prize_counter_total` CHECK (`total` >= 0),
  CONSTRAINT `chk_gashapon_prize_counter_shard` CHECK (`shard_no` >= 0 AND `shard_no` < 10)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥赏普通奖库存分片计数器';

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

ALTER TABLE `gashapon_pools`
  ALTER COLUMN `bucket_count` SET DEFAULT 10;

DROP TABLE IF EXISTS `gashapon_prize_units`;
