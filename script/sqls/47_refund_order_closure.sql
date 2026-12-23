-- 退款单闭环字段：来源、自动审核、钱包扣回状态、业务类型
SET NAMES utf8mb4;
USE `gacha_ops`;

SET @has_business_type := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='business_type'
);
SET @ddl := IF(@has_business_type=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `business_type` varchar(32) NOT NULL DEFAULT '''' AFTER `order_no`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_source := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='source'
);
SET @ddl := IF(@has_source=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `source` varchar(16) NOT NULL DEFAULT '''' AFTER `business_type`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_auto_approved := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='auto_approved'
);
SET @ddl := IF(@has_auto_approved=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `auto_approved` tinyint(1) NOT NULL DEFAULT ''0'' AFTER `source`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_auto_approved_at := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='auto_approved_at'
);
SET @ddl := IF(@has_auto_approved_at=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `auto_approved_at` datetime DEFAULT NULL AFTER `auto_approved`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_auto_approve_at := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='auto_approve_at'
);
SET @ddl := IF(@has_auto_approve_at=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `auto_approve_at` datetime DEFAULT NULL AFTER `auto_approved_at`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_auto_mode := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='auto_mode'
);
SET @ddl := IF(@has_auto_mode=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `auto_mode` varchar(16) NOT NULL DEFAULT '''' AFTER `auto_approve_at`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_wallet_clawback := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='wallet_clawback'
);
SET @ddl := IF(@has_wallet_clawback=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `wallet_clawback` tinyint(1) NOT NULL DEFAULT ''0'' AFTER `apply_reason`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_wallet_state := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='wallet_state'
);
SET @ddl := IF(@has_wallet_state=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `wallet_state` tinyint NOT NULL DEFAULT ''0'' AFTER `wallet_clawback`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_attempt_no := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='attempt_no'
);
SET @ddl := IF(@has_attempt_no=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `attempt_no` int NOT NULL DEFAULT ''1'' AFTER `wallet_state`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_updated_at := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA='gacha_ops' AND TABLE_NAME='admin_refund_orders' AND COLUMN_NAME='updated_at'
);
SET @ddl := IF(@has_updated_at=0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP AFTER `completed_at`',
  'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;

UPDATE `admin_refund_orders` SET `source`='user' WHERE `source`='';
