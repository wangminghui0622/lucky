-- 吉王记录需要展示用户头像；补齐身份表头像字段（可重复执行）。
SET NAMES utf8mb4;
USE gacha_identity;

SET @has_avatar := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = 'gacha_identity' AND TABLE_NAME = 'user_users' AND COLUMN_NAME = 'avatar_url'
);
SET @ddl := IF(@has_avatar = 0,
  'ALTER TABLE `user_users` ADD COLUMN `avatar_url` varchar(512) NOT NULL DEFAULT '''' COMMENT ''头像URL'' AFTER `nickname`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) AS avatar_column_count
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = 'gacha_identity' AND TABLE_NAME = 'user_users' AND COLUMN_NAME = 'avatar_url';
