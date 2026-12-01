-- ============================================================
-- M1 测试池：单池 10000 票、64 桶、3 个特别奖
-- 仅测试环境执行。
-- 执行：mysql -u root < test/sql/seed_m1_pool.sql
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

SET FOREIGN_KEY_CHECKS = 0;

DELETE FROM `gacha_awards` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_records` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_participants` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_participations` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_orders` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_sequences` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_buckets` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_prizes` WHERE `pool_id` = 1000001;
DELETE FROM `gacha_pools` WHERE `id` = 1000001;

INSERT INTO `gacha_pools`
  (`id`, `name`, `status`, `total_tickets`, `price_fen`, `bucket_count`, `config_json`, `version`, `published_at`)
VALUES
  (1000001, 'M1 1000 并发测试池', 1, 10000, 100, 64, '{}', 1, NOW());

-- 特别奖：LAST / LUCKY / MVP 各 1 件，不参与普通权重抽取。
INSERT INTO `gacha_prizes`
  (`pool_id`, `prize_index`, `name`, `grade`, `weight`, `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`, `coupon_template_no`, `sku_id`, `special_kind`, `stage_order`, `target_value`)
VALUES
  (1000001, 1, 'LAST 赏',  'SP', 0, 1, 1, 1, 1, 10000, 0, '', 0, 1, 1, ''),
  (1000001, 2, 'LUCKY 赏', 'SP', 0, 1, 1, 1, 1, 5000,  0, '', 0, 2, 2, ''),
  (1000001, 3, 'MVP 赏',   'SP', 0, 1, 1, 1, 1, 3000,  0, '', 0, 3, 3, '');

-- 普通奖：数量合计 10000，与总票数一致。
INSERT INTO `gacha_prizes`
  (`pool_id`, `prize_index`, `name`, `grade`, `weight`, `quantity`, `remaining`, `is_prize`, `prize_kind`, `cash_fen`, `points_amount`, `coupon_template_no`, `sku_id`, `special_kind`, `stage_order`, `target_value`)
VALUES
  (1000001, 11, 'A 赏', 'A', 100, 1,    1,    1, 1, 1000, 0, '', 0, 0, 0, ''),
  (1000001, 12, 'B 赏', 'B', 200, 9,    9,    1, 1, 500,  0, '', 0, 0, 0, ''),
  (1000001, 13, 'C 赏', 'C', 400, 90,   90,   1, 1, 200,  0, '', 0, 0, 0, ''),
  (1000001, 14, 'D 赏', 'D', 800, 400,  400,  1, 1, 100,  0, '', 0, 0, 0, ''),
  (1000001, 15, 'E 赏', 'E', 1500, 1000, 1000, 1, 1, 50,  0, '', 0, 0, 0, ''),
  (1000001, 16, 'F 赏', 'F', 2500, 2500, 2500, 1, 2, 0, 100, '', 0, 0, 0, ''),
  (1000001, 17, '谢谢参与', 'N', 4500, 6000, 6000, 0, 0, 0, 0, '', 0, 0, 0, '');

INSERT INTO `gacha_sequences` (`pool_id`, `next_ticket`) VALUES (1000001, 1);

-- 64 个桶：前 16 个每桶 157 票，后 48 个每桶 156 票，合计 10000。
INSERT INTO `gacha_buckets` (`pool_id`, `bucket_no`, `remaining`, `total`)
WITH RECURSIVE `seq` (`n`) AS (
  SELECT 0
  UNION ALL
  SELECT `n` + 1 FROM `seq` WHERE `n` < 63
)
SELECT 1000001, `n`, IF(`n` < 16, 157, 156), IF(`n` < 16, 157, 156)
FROM `seq`;

SET FOREIGN_KEY_CHECKS = 1;
