-- 200 抽会生成较大的中奖结果/事务消息 JSON；将相关字段从 TEXT 扩到 MEDIUMTEXT。
SET NAMES utf8mb4;
USE `gacha_play`;

ALTER TABLE `gashapon_outbox_events`
  MODIFY COLUMN `payload` mediumtext NOT NULL COMMENT '事件内容 JSON';

ALTER TABLE `infinite_outbox_events`
  MODIFY COLUMN `payload` mediumtext NOT NULL COMMENT '事件内容 JSON';

ALTER TABLE `match_outbox_events`
  MODIFY COLUMN `payload` mediumtext NOT NULL COMMENT '事件内容 JSON';

ALTER TABLE `gashapon_records`
  MODIFY COLUMN `entries_json` mediumtext NOT NULL COMMENT '本次抽奖结果 JSON';

ALTER TABLE `infinite_records`
  MODIFY COLUMN `entries_json` mediumtext NOT NULL COMMENT '本次抽奖结果 JSON';

SELECT TABLE_NAME, COLUMN_NAME, DATA_TYPE
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = 'gacha_play'
  AND ((TABLE_NAME IN ('gashapon_outbox_events','infinite_outbox_events','match_outbox_events') AND COLUMN_NAME = 'payload')
    OR (TABLE_NAME IN ('gashapon_records','infinite_records') AND COLUMN_NAME = 'entries_json'))
ORDER BY TABLE_NAME;
