-- ============================================================
-- 无限赏积分履约测试池：抽中即得 500 积分
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

DELETE FROM `infinite_outbox_events` WHERE `tenant_id` = 1
  AND `aggregate_id` IN (SELECT `request_id` FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000004);
DELETE FROM `infinite_awards` WHERE `tenant_id` = 1 AND `pool_id` = 2000004;
DELETE FROM `infinite_records` WHERE `tenant_id` = 1 AND `pool_id` = 2000004;
DELETE FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000004;
DELETE FROM `infinite_prizes` WHERE `tenant_id` = 1 AND `pool_id` = 2000004;
DELETE FROM `infinite_prize_groups` WHERE `tenant_id` = 1 AND `pool_id` = 2000004;
DELETE FROM `infinite_pools` WHERE `tenant_id` = 1 AND `id` = 2000004;

INSERT INTO `infinite_pools`
  (`id`, `tenant_id`, `name`, `status`, `price_fen`, `config_json`, `version`, `published_at`)
VALUES
  (2000004, 1, '无限赏积分测试池', 1, 100, '{}', 1, NOW());

INSERT INTO `infinite_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `stock_mode`,
   `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`,
   `coupon_template_no`, `sku_id`, `box_template_id`, `group_code`, `created_at`, `updated_at`)
VALUES
  (1, 2000004, 1, '500 积分', '欧皇款', 1, 2, -1, -1, 1, 2, 0, 500, '', 0, 0, '', NOW(), NOW());
