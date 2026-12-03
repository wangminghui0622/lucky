-- 开发库清理：删除吉祥赏分桶票号字段和历史票号序列表。
-- 兼容旧库中仍存在 chk_gashapon_bucket_ticket 的情况。
SET @drop_check = (
  SELECT IF(COUNT(*) > 0,
    'ALTER TABLE gacha_play.gashapon_buckets DROP CHECK `chk_gashapon_bucket_ticket`',
    'SELECT 1')
  FROM information_schema.table_constraints
  WHERE table_schema = 'gacha_play'
    AND table_name = 'gashapon_buckets'
    AND constraint_name = 'chk_gashapon_bucket_ticket'
);
PREPARE stmt FROM @drop_check;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

ALTER TABLE gacha_play.gashapon_buckets
  DROP COLUMN `ticket_start`,
  DROP COLUMN `ticket_next`;

DROP TABLE IF EXISTS gacha_play.gashapon_sequences;
