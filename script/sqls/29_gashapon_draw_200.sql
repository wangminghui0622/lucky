-- 火模式单笔最多 200 抽；同步放宽交易/吉祥赏/无限赏的数量约束。
SET NAMES utf8mb4;

USE `gacha_trade`;
ALTER TABLE `orders`
  DROP CHECK `chk_order_count`,
  ADD CONSTRAINT `chk_order_count` CHECK (`count` >= 1 AND `count` <= 200);

USE `gacha_play`;
ALTER TABLE `gashapon_orders`
  DROP CHECK `chk_gashapon_order_count`,
  ADD CONSTRAINT `chk_gashapon_order_count` CHECK (`count` >= 1 AND `count` <= 200);

ALTER TABLE `gashapon_participations`
  DROP CHECK `chk_gashapon_participation_count`,
  ADD CONSTRAINT `chk_gashapon_participation_count` CHECK (`count` >= 1 AND `count` <= 200);

ALTER TABLE `gashapon_records`
  DROP CHECK `chk_gashapon_record_count`,
  ADD CONSTRAINT `chk_gashapon_record_count` CHECK (`count` >= 1 AND `count` <= 200);

ALTER TABLE `infinite_orders`
  DROP CHECK `chk_infinite_order_count`,
  ADD CONSTRAINT `chk_infinite_order_count` CHECK (`count` >= 1 AND `count` <= 200);

ALTER TABLE `infinite_records`
  DROP CHECK `chk_infinite_record_count`,
  ADD CONSTRAINT `chk_infinite_record_count` CHECK (`count` >= 1 AND `count` <= 200);

SELECT 'trade.orders' AS section, CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = 'gacha_trade' AND CONSTRAINT_NAME = 'chk_order_count'
UNION ALL
SELECT 'gacha_play.gashapon_orders', CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = 'gacha_play' AND CONSTRAINT_NAME = 'chk_gashapon_order_count'
UNION ALL
SELECT 'gacha_play.gashapon_participations', CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = 'gacha_play' AND CONSTRAINT_NAME = 'chk_gashapon_participation_count'
UNION ALL
SELECT 'gacha_play.gashapon_records', CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = 'gacha_play' AND CONSTRAINT_NAME = 'chk_gashapon_record_count'
UNION ALL
SELECT 'gacha_play.infinite_orders', CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = 'gacha_play' AND CONSTRAINT_NAME = 'chk_infinite_order_count'
UNION ALL
SELECT 'gacha_play.infinite_records', CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = 'gacha_play' AND CONSTRAINT_NAME = 'chk_infinite_record_count';
