-- outbox 清理任务按 created_at 分批删除，补索引避免全表扫描。
ALTER TABLE gacha_play.gashapon_outbox_events
  ADD KEY `idx_created` (`created_at`);

ALTER TABLE gacha_play.infinite_outbox_events
  ADD KEY `idx_created` (`created_at`);

ALTER TABLE gacha_play.match_outbox_events
  ADD KEY `idx_created` (`created_at`);
