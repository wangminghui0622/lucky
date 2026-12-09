-- 吉王状态按赏池维护，不随赏池版本重置；版本仅用于任期记录审计。
SET NAMES utf8mb4;
USE gacha_play;

-- 同一赏池只保留最新版本的状态行。
DELETE s FROM match_king_states s
JOIN match_king_states k
  ON k.tenant_id = s.tenant_id AND k.pool_id = s.pool_id AND k.pool_version > s.pool_version;

SET @pk_has_version := (
  SELECT COUNT(*) FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = 'gacha_play' AND TABLE_NAME = 'match_king_states'
    AND INDEX_NAME = 'PRIMARY' AND COLUMN_NAME = 'pool_version'
);
SET @ddl := IF(@pk_has_version > 0,
  'ALTER TABLE `match_king_states` DROP PRIMARY KEY, ADD PRIMARY KEY (`tenant_id`,`pool_id`)',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SELECT COUNT(*) AS primary_key_columns
FROM information_schema.STATISTICS
WHERE TABLE_SCHEMA = 'gacha_play' AND TABLE_NAME = 'match_king_states' AND INDEX_NAME = 'PRIMARY';
