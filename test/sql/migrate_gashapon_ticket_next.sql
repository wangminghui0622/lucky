-- 吉祥赏票号改为与 server_v2 一致的全局连续票号。
ALTER TABLE gacha_play.gashapon_pools
  ADD COLUMN `ticket_next` bigint NOT NULL DEFAULT '1' COMMENT '下一个全局票号' AFTER `bucket_count`;

UPDATE gacha_play.gashapon_pools p
SET ticket_next = COALESCE((
  SELECT MAX(o.ticket_end) FROM gacha_play.gashapon_orders o
  WHERE o.tenant_id = p.tenant_id AND o.pool_id = p.id AND o.status IN (4, 5)
), 0) + 1;
