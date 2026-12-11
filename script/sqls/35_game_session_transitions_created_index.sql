-- 为迁移历史清理增加 created_at 索引（幂等）。
SET NAMES utf8mb4;
USE `gacha_play`;

SET @exists := (
  SELECT COUNT(*) FROM information_schema.statistics
  WHERE table_schema='gacha_play'
    AND table_name='game_session_transitions'
    AND index_name='idx_game_session_transition_created'
);
SET @sql := IF(@exists=0,
  'ALTER TABLE `game_session_transitions` ADD KEY `idx_game_session_transition_created` (`created_at`)',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
