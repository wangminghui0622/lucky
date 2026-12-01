-- ============================================================
-- M1 吉祥赏测试池：单池 10000 票、64 桶、3 个特别奖
-- 仅测试环境执行。
-- 执行：mysql -u root < test/sql/seed_m1_pool.sql
-- ============================================================

SET NAMES utf8mb4;
SET SESSION cte_max_recursion_depth = 100000;

USE `gacha_play`;

SET FOREIGN_KEY_CHECKS = 0;

DELETE FROM `gashapon_awards` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_records` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_participants` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_participations` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_orders` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_outbox_events` WHERE `tenant_id` = 1;
DELETE FROM `gashapon_sequences` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_buckets` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_prizes` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_prize_units` WHERE `tenant_id` = 1 AND `pool_id` = 1000001;
DELETE FROM `gashapon_pools` WHERE `tenant_id` = 1 AND `id` = 1000001;

INSERT INTO `gashapon_pools`
  (`tenant_id`, `id`, `name`, `status`, `total_tickets`, `price_fen`, `bucket_count`, `config_json`, `version`, `published_at`)
VALUES
  (1, 1000001, 'M1 1000 并发测试池', 1, 10000, 100, 64, '{}', 1, NOW());

INSERT INTO `gashapon_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`, `coupon_template_no`, `sku_id`, `special_kind`, `stage_order`, `target_value`)
VALUES
  (1, 1000001, 1, 'LAST 赏',  'SP', 0, 1, 1, 1, 1, 10000, 0, '', 0, 1, 1, ''),
  (1, 1000001, 2, 'LUCKY 赏', 'SP', 0, 1, 1, 1, 1, 5000,  0, '', 0, 2, 2, ''),
  (1, 1000001, 3, 'MVP 赏',   'SP', 0, 1, 1, 1, 1, 3000,  0, '', 0, 3, 3, '');

INSERT INTO `gashapon_prizes`
  (`tenant_id`, `pool_id`, `prize_index`, `name`, `grade`, `weight`, `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`, `coupon_template_no`, `sku_id`, `special_kind`, `stage_order`, `target_value`)
VALUES
  (1, 1000001, 11, 'A 赏', 'A', 100, 1,    1,    1, 1, 1000, 0, '', 0, 0, 0, ''),
  (1, 1000001, 12, 'B 赏', 'B', 200, 9,    9,    1, 1, 500,  0, '', 0, 0, 0, ''),
  (1, 1000001, 13, 'C 赏', 'C', 400, 90,   90,   1, 1, 200,  0, '', 0, 0, 0, ''),
  (1, 1000001, 14, 'D 赏', 'D', 800, 400,  400,  1, 1, 100,  0, '', 0, 0, 0, ''),
  (1, 1000001, 15, 'E 赏', 'E', 1500, 1000, 1000, 1, 1, 50,  0, '', 0, 0, 0, ''),
  (1, 1000001, 16, 'F 赏', 'F', 2500, 2500, 2500, 1, 2, 0, 100, '', 0, 0, 0, ''),
  (1, 1000001, 17, '谢谢参与', 'N', 4500, 6000, 6000, 0, 0, 0, 0, '', 0, 0, 0, '');

INSERT INTO `gashapon_prize_units` (`tenant_id`, `pool_id`, `prize_index`, `unit_no`, `request_id`, `status`, `created_at`, `updated_at`)
WITH RECURSIVE `seq` (`n`) AS (
  SELECT 1
  UNION ALL
  SELECT `n` + 1 FROM `seq` WHERE `n` < 2500
)
SELECT `p`.`tenant_id`, `p`.`pool_id`, `p`.`prize_index`, `seq`.`n`, '', 0, NOW(), NOW()
FROM `gashapon_prizes` `p`
JOIN `seq` ON `seq`.`n` <= `p`.`quantity`
WHERE `p`.`tenant_id` = 1 AND `p`.`pool_id` = 1000001
  AND `p`.`is_prize` = 1 AND `p`.`special_kind` = 0;

INSERT INTO `gashapon_sequences` (`tenant_id`, `pool_id`, `next_ticket`) VALUES (1, 1000001, 1);

INSERT INTO `gashapon_buckets` (`tenant_id`, `pool_id`, `bucket_no`, `remaining`, `total`, `ticket_start`, `ticket_next`)
WITH RECURSIVE `seq` (`n`) AS (
  SELECT 0
  UNION ALL
  SELECT `n` + 1 FROM `seq` WHERE `n` < 63
)
SELECT 1, 1000001, `n`, IF(`n` < 16, 157, 156), IF(`n` < 16, 157, 156),
       `n` * 156 + IF(`n` < 16, `n`, 16) + 1,
       `n` * 156 + IF(`n` < 16, `n`, 16) + 1
FROM `seq`;

SET FOREIGN_KEY_CHECKS = 1;
