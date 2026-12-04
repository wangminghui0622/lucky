-- ============================================================
-- Assets / Trade Kafka Outbox 迁移
--
-- 在已有库上执行一次；全新库由 02_assets.sql / 03_trade.sql 直接建列。
-- 需要当前连接有 gacha_assets / gacha_trade 的 ALTER 权限。
-- ============================================================

ALTER TABLE `gacha_assets`.`outbox_events`
  ADD COLUMN `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数' AFTER `attempts`,
  ADD CONSTRAINT `chk_assets_outbox_publish_attempts` CHECK (`publish_attempts` >= 0),
  ADD KEY `idx_status_next` (`status`,`next_at`);

ALTER TABLE `gacha_trade`.`outbox_events`
  ADD COLUMN `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数' AFTER `attempts`,
  ADD CONSTRAINT `chk_trade_outbox_publish_attempts` CHECK (`publish_attempts` >= 0),
  ADD KEY `idx_status_next` (`status`,`next_at`);
