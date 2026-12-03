-- ============================================================
-- 无限赏 KUJI 单层权重测试池：宝箱赏 1.5% / 超神款 1.5% / 欧皇款 97%
-- 档位只做展示分组，实际概率由 infinite_prizes.weight 决定
-- 依赖 test/sql/seed_box.sql 中的 box_template 9001
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

DELETE FROM `infinite_outbox_events` WHERE `tenant_id` = 1
  AND `aggregate_id` IN (SELECT `request_id` FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000003);
DELETE FROM `infinite_awards` WHERE `tenant_id` = 1 AND `pool_id` = 2000003;
DELETE FROM `infinite_records` WHERE `tenant_id` = 1 AND `pool_id` = 2000003;
DELETE FROM `infinite_orders` WHERE `tenant_id` = 1 AND `pool_id` = 2000003;
DELETE FROM `infinite_prizes` WHERE `tenant_id` = 1 AND `pool_id` = 2000003;
DELETE FROM `infinite_prize_groups` WHERE `tenant_id` = 1 AND `pool_id` = 2000003;
DELETE FROM `infinite_pools` WHERE `tenant_id` = 1 AND `id` = 2000003;

INSERT INTO `infinite_pools`
  (`id`, `tenant_id`, `name`, `status`, `price_fen`, `config_json`, `version`, `published_at`)
VALUES
  (2000003, 1, '无限赏档位测试池', 1, 100, '{}', 1, NOW());

INSERT INTO `infinite_prize_groups`
  (`tenant_id`, `pool_id`, `group_code`, `name`, `weight`, `sort_order`, `created_at`, `updated_at`)
VALUES
  (1, 2000003, 'BOX', '宝箱赏', 150, 1, NOW(), NOW()),
  (1, 2000003, 'SUPER', '超神款', 150, 2, NOW(), NOW()),
  (1, 2000003, 'COMMON', '欧皇款', 9700, 3, NOW(), NOW());

INSERT INTO `infinite_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `stock_mode`,
   `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`,
   `coupon_template_no`, `sku_id`, `box_template_id`, `group_code`, `created_at`, `updated_at`)
VALUES
  (1, 2000003, 101, '宝箱 A', '宝箱赏', 50, 2, -1, -1, 1, 5, 0, 0, '', 0, 9001, 'BOX', NOW(), NOW()),
  (1, 2000003, 102, '宝箱 B', '宝箱赏', 50, 2, -1, -1, 1, 5, 0, 0, '', 0, 9001, 'BOX', NOW(), NOW()),
  (1, 2000003, 103, '宝箱 C', '宝箱赏', 50, 2, -1, -1, 1, 5, 0, 0, '', 0, 9001, 'BOX', NOW(), NOW()),
  (1, 2000003, 201, '超神款', '超神款', 150, 2, -1, -1, 1, 2, 0, 500, '', 0, 0, 'SUPER', NOW(), NOW()),
  (1, 2000003, 301, '欧皇款', '欧皇款', 9700, 2, -1, -1, 1, 2, 0, 50, '', 0, 0, 'COMMON', NOW(), NOW());
