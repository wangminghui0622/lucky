-- 补齐对账/报表/后台查询缺少的索引，并修正参与者唯一键的租户维度。
SET NAMES utf8mb4;
USE `gacha_play`;

-- 吉祥赏实时报表：tenant_id + status + created_at
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='gashapon_records' AND index_name='idx_tenant_status_created');
SET @sql := IF(@exists=0,
  'ALTER TABLE `gashapon_records` ADD KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 无限赏实时报表：tenant_id + status + created_at
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='infinite_records' AND index_name='idx_tenant_status_created');
SET @sql := IF(@exists=0,
  'ALTER TABLE `infinite_records` ADD KEY `idx_tenant_status_created` (`tenant_id`,`status`,`created_at`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 对对碰实时报表：tenant_id + created_at
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='match_records' AND index_name='idx_tenant_created');
SET @sql := IF(@exists=0,
  'ALTER TABLE `match_records` ADD KEY `idx_tenant_created` (`tenant_id`,`created_at`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 对对碰用户记录：tenant_id + user_id + status + id
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='match_records' AND index_name='idx_tenant_user_status_id');
SET @sql := IF(@exists=0,
  'ALTER TABLE `match_records` ADD KEY `idx_tenant_user_status_id` (`tenant_id`,`user_id`,`status`,`id`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 对对碰赏池记录统计：tenant_id + pool_id + status
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='match_records' AND index_name='idx_tenant_pool_status');
SET @sql := IF(@exists=0,
  'ALTER TABLE `match_records` ADD KEY `idx_tenant_pool_status` (`tenant_id`,`pool_id`,`status`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 吉王 active reign：tenant_id + pool_id + status + id
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='match_king_reigns' AND index_name='idx_match_king_reign_pool_status');
SET @sql := IF(@exists=0,
  'ALTER TABLE `match_king_reigns` ADD KEY `idx_match_king_reign_pool_status` (`tenant_id`,`pool_id`,`status`,`id`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 参与者唯一键补上 tenant_id，避免多租户下 pool_id 语义不一致
SET @exists := (SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play' AND table_name='gashapon_participants' AND index_name='uk_tenant_pool_user');
SET @sql := IF(@exists=0,
  'ALTER TABLE `gashapon_participants` DROP INDEX `uk_pool_user`, ADD UNIQUE KEY `uk_tenant_pool_user` (`tenant_id`,`pool_id`,`user_id`)',
  'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
