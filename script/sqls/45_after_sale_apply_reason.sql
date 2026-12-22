-- 用户售后申请原因与后台审核备注分离
SET NAMES utf8mb4;
USE `gacha_ops`;

SET @has_apply_reason := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = 'gacha_ops' AND TABLE_NAME = 'admin_refund_orders' AND COLUMN_NAME = 'apply_reason'
);
SET @ddl := IF(@has_apply_reason = 0,
  'ALTER TABLE `admin_refund_orders` ADD COLUMN `apply_reason` varchar(255) NOT NULL DEFAULT '''' COMMENT ''用户申请原因'' AFTER `audit_remark`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
