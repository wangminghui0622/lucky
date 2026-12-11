-- 清理旧冠军模型和未使用索引。
SET NAMES utf8mb4;
USE `gacha_play`;

DROP TABLE IF EXISTS `match_champion_events`;
DROP TABLE IF EXISTS `match_champion_payouts`;
DROP TABLE IF EXISTS `match_champions`;

SET @exists := (
  SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='match_rounds' AND index_name='idx_tenant_state'
);
SET @sql := IF(@exists > 0,
  'ALTER TABLE `match_rounds` DROP INDEX `idx_tenant_state`',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
