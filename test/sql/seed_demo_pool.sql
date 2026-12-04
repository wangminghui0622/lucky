-- ============================================================
-- 吉祥赏演示池：5000 票 / 10 桶 / 6 LUCKY + 1 SP(300) + 1 C(4700)
-- 普通奖使用固定 10 个库存分片计数器，不再预生成 prize_units。
-- 仅用于开发/演示环境。
-- ============================================================

SET NAMES utf8mb4;
USE `gacha_play`;

DELETE FROM `gashapon_awards` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_records` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_participants` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_participations` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_outbox_events` WHERE `tenant_id` = 1 AND aggregate_id IN (
  SELECT `request_id` FROM `gashapon_orders` WHERE `tenant_id` = 1 AND `pool_id` = 1000001
);
DELETE FROM `gashapon_order_buckets` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_orders` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_buckets` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_prizes` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_prize_counters` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_pools` WHERE `tenant_id` = 1 AND `id` = 1000001;

INSERT INTO `gashapon_pools`
  (`id`, `tenant_id`, `name`, `status`, `total_tickets`, `price_fen`, `bucket_count`,
   `ticket_next`, `config_json`, `version`, `published_at`, `created_at`, `updated_at`)
VALUES
  (1000001, 1, '吉祥赏流程演示池', 1, 5000, 100, 10, 1,
   '{"tags":["演示","5000票","LUCKY","SP"],"description":"5段LUCKY + 终局LUCKY；SP 300，C 4700；10桶，每桶500；普通奖10个分片计数器。"}',
   1, NOW(), NOW(), NOW());

INSERT INTO `gashapon_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `quantity`, `remaining`,
   `is_prize`, `prize_kind`, `cash_fen`, `points_amount`, `coupon_template_no`, `sku_id`,
   `image_url`, `special_kind`, `stage_order`, `target_value`, `created_at`, `updated_at`)
VALUES
  (1, 1000001, 1, 'LUCKY赏·第1段', 'LUCKY', 0, 1, 1, 1, 4, 0, 0, '', 800000018,
   'http://192.168.197.128:9321/console/v2/api/uploads/bdab202f21d3a735e264aeb0ca6a873f.jpg', 2, 1, '1', NOW(), NOW()),
  (1, 1000001, 2, 'LUCKY赏·第2段', 'LUCKY', 0, 1, 1, 1, 4, 0, 0, '', 800000019,
   'http://192.168.197.128:9321/console/v2/api/uploads/36ce9b509ed2413af5884b98c2301424.jpg', 2, 2, '2', NOW(), NOW()),
  (1, 1000001, 3, 'LUCKY赏·第3段', 'LUCKY', 0, 1, 1, 1, 4, 0, 0, '', 800000020,
   'http://192.168.197.128:9321/console/v2/api/uploads/fb1d87f10ec61a985d4e32750c426fcd.jpg', 2, 3, '3', NOW(), NOW()),
  (1, 1000001, 4, 'LUCKY赏·第4段', 'LUCKY', 0, 1, 1, 1, 4, 0, 0, '', 800000021,
   'http://192.168.197.128:9321/console/v2/api/uploads/36ffa78c56e5a89ab9603b92e7ec7c96.jpg', 2, 4, '4', NOW(), NOW()),
  (1, 1000001, 5, 'LUCKY赏·第5段', 'LUCKY', 0, 1, 1, 1, 4, 0, 0, '', 800000022,
   'http://192.168.197.128:9321/console/v2/api/uploads/1ee9a84ba2e055a10f9ffc2c64f93698.jpg', 2, 5, '5', NOW(), NOW()),
  (1, 1000001, 6, 'LUCKY赏·终局', 'LUCKY', 0, 1, 1, 1, 4, 0, 0, '', 800000023,
   'http://192.168.197.128:9321/console/v2/api/uploads/b78c79af235172c9a15f8bb9d4738c53.png', 2, 0, '', NOW(), NOW()),
  (1, 1000001, 7, 'SP 赏', 'SP', 1, 300, 300, 1, 4, 0, 0, '', 800000016,
   'http://192.168.197.128:9321/console/v2/api/uploads/3a2d2d0af33602ed6465dd725a2b7028.png', 0, 0, '', NOW(), NOW()),
  (1, 1000001, 8, 'C 赏', 'C', 1, 4700, 4700, 1, 4, 0, 0, '', 800000017,
   'http://192.168.197.128:9321/console/v2/api/uploads/2de86f99e77041ee1c40d772e6e38831.png', 0, 0, '', NOW(), NOW());

INSERT INTO `gashapon_prize_counters`
  (`tenant_id`, `pool_id`, `prize_index`, `shard_no`, `remaining`, `total`, `updated_at`)
WITH RECURSIVE `seq` (`n`) AS (
  SELECT 0
  UNION ALL
  SELECT `n` + 1 FROM `seq` WHERE `n` < 9
)
SELECT 1, 1000001, 7, `n`, 30, 30, NOW() FROM `seq`;

INSERT INTO `gashapon_prize_counters`
  (`tenant_id`, `pool_id`, `prize_index`, `shard_no`, `remaining`, `total`, `updated_at`)
WITH RECURSIVE `seq` (`n`) AS (
  SELECT 0
  UNION ALL
  SELECT `n` + 1 FROM `seq` WHERE `n` < 9
)
SELECT 1, 1000001, 8, `n`, 470, 470, NOW() FROM `seq`;

INSERT INTO `gashapon_buckets`
  (`tenant_id`, `pool_id`, `bucket_no`, `remaining`, `total`, `updated_at`)
WITH RECURSIVE `seq` (`n`) AS (
  SELECT 0
  UNION ALL
  SELECT `n` + 1 FROM `seq` WHERE `n` < 9
)
SELECT 1, 1000001, `n`, 500, 500, NOW() FROM `seq`;
