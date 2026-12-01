-- ============================================================
-- 奖品履约测试池：1 个现金奖（500 分）+ 9 个谢谢参与
-- 仅测试环境执行
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

DELETE FROM `gashapon_awards` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_outbox_events` WHERE `tenant_id` = 1 AND `aggregate_id` IN (
  SELECT `request_id` FROM `gashapon_orders` WHERE `tenant_id` = 1 AND `pool_id` = 1000002
);
DELETE FROM `gashapon_records` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_participants` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_participations` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_orders` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_prize_units` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_buckets` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_prizes` WHERE `tenant_id` = 1 AND `pool_id` = 1000002;
DELETE FROM `gashapon_pools` WHERE `tenant_id` = 1 AND `id` = 1000002;

INSERT INTO `gashapon_pools`
  (`tenant_id`, `id`, `name`, `status`, `total_tickets`, `price_fen`, `bucket_count`, `config_json`, `version`, `published_at`)
VALUES
  (1, 1000002, 'CASH grant test pool', 1, 10, 100, 1, '{}', 1, NOW());

INSERT INTO `gashapon_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`, `coupon_template_no`, `sku_id`, `special_kind`, `stage_order`, `target_value`)
VALUES
  (1, 1000002, 1, 'CASH 5 CNY', 'A', 1, 1, 1, 1, 1, 500, 0, '', 0, 0, 0, ''),
  (1, 1000002, 2, 'NONE', 'N', 0, 9, 9, 0, 0, 0, 0, '', 0, 0, 0, '');

INSERT INTO `gashapon_prize_units`
  (`tenant_id`, `pool_id`, `prize_index`, `unit_no`, `request_id`, `status`, `created_at`, `updated_at`)
VALUES
  (1, 1000002, 1, 1, '', 0, NOW(), NOW());

INSERT INTO `gashapon_buckets`
  (`tenant_id`, `pool_id`, `bucket_no`, `remaining`, `total`, `ticket_start`, `ticket_next`, `updated_at`)
VALUES
  (1, 1000002, 0, 10, 10, 1, 1, NOW());
