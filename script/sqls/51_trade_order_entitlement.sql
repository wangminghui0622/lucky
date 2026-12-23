-- trade orders support campaign box entitlement full-discount quotes.
SET NAMES utf8mb4;
USE `gacha_trade`;

SET @has_entitlement_no := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = 'gacha_trade' AND TABLE_NAME = 'orders' AND COLUMN_NAME = 'entitlement_no'
);
SET @ddl := IF(@has_entitlement_no = 0,
  'ALTER TABLE `orders` ADD COLUMN `entitlement_no` varchar(64) NOT NULL DEFAULT '''' COMMENT ''活动盲盒资格单号'' AFTER `coupon_discount_fen`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
