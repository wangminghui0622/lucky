-- 吉王记录需要展示用户头像；补齐身份表头像字段。
SET NAMES utf8mb4;
USE gacha_identity;

ALTER TABLE `user_users`
  ADD COLUMN `avatar_url` varchar(512) NOT NULL DEFAULT '' COMMENT '头像URL' AFTER `nickname`;

SELECT COUNT(*) AS avatar_column_count
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = 'gacha_identity' AND TABLE_NAME = 'user_users' AND COLUMN_NAME = 'avatar_url';
