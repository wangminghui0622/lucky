-- ============================================================
-- 无限赏宝箱测试池：抽中后进入吉仓
-- 依赖 test/sql/seed_box.sql 中的 box_template 9001
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

DELETE FROM `user_warehouse_items` WHERE `tenant_id` = 1 AND `source_type` = 'infinite'
  AND `source_request_id` IN (SELECT `request_id` FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000002);
DELETE FROM `infinite_outbox_events` WHERE `tenant_id` = 1
  AND `aggregate_id` IN (SELECT `request_id` FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000002);
DELETE FROM `infinite_awards` WHERE `tenant_id` = 1 AND `pool_id` = 2000002;
DELETE FROM `infinite_records` WHERE `tenant_id` = 1 AND `pool_id` = 2000002;
DELETE FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000002;
DELETE FROM `infinite_prizes` WHERE `tenant_id` = 1 AND `pool_id` = 2000002;
DELETE FROM `infinite_pools` WHERE `tenant_id` = 1 AND `id` = 2000002;

INSERT INTO `infinite_pools`
  (`id`, `tenant_id`, `name`, `status`, `price_fen`, `config_json`, `version`, `published_at`)
VALUES
  (2000002, 1, 'DIOR 无限赏测试池', 1, 100, '{}', 1, NOW());

INSERT INTO `infinite_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `stock_mode`,
   `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`,
   `coupon_template_no`, `sku_id`, `box_template_id`, `created_at`, `updated_at`)
VALUES
  (1, 2000002, 1, 'DIOR 宝箱', '宝箱赏', 1, 2, -1, -1, 1, 5, 0, 0, '', 0, 9001, NOW(), NOW());
