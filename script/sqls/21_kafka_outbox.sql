-- ============================================================
-- Kafka Outbox 迁移
--
-- 三张履约 outbox 表增加 publish_attempts：
--   attempts          业务消费失败次数（消费者失败才增加）
--   publish_attempts  Kafka 投递失败次数（broker 不可用时增加，投递成功后清零）
--
-- 只在已有库上执行一次；全新库由 04_gacha.sql 直接建列。
-- ============================================================

ALTER TABLE `gashapon_outbox_events`
  ADD COLUMN `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数' AFTER `attempts`,
  ADD CONSTRAINT `chk_gashapon_outbox_publish_attempts` CHECK (`publish_attempts` >= 0),
  ADD KEY `idx_tenant_type_status_next` (`tenant_id`,`event_type`,`status`,`next_at`),
  ADD KEY `idx_type_status_next` (`event_type`,`status`,`next_at`);

ALTER TABLE `infinite_outbox_events`
  ADD COLUMN `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数' AFTER `attempts`,
  ADD CONSTRAINT `chk_infinite_outbox_publish_attempts` CHECK (`publish_attempts` >= 0),
  ADD KEY `idx_tenant_type_status_next` (`tenant_id`,`event_type`,`status`,`next_at`),
  ADD KEY `idx_type_status_next` (`event_type`,`status`,`next_at`);

ALTER TABLE `match_outbox_events`
  ADD COLUMN `publish_attempts` int NOT NULL DEFAULT '0' COMMENT 'Kafka 投递重试次数' AFTER `attempts`,
  ADD CONSTRAINT `chk_match_outbox_publish_attempts` CHECK (`publish_attempts` >= 0),
  ADD KEY `idx_tenant_type_status_next` (`tenant_id`,`event_type`,`status`,`next_at`),
  ADD KEY `idx_type_status_next` (`event_type`,`status`,`next_at`);
