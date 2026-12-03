-- quote_locks 增加“是否使用积分抵扣”标记，用于同一 request_id 重试时的参数一致性校验。
ALTER TABLE gacha_marketing.quote_locks
  ADD COLUMN `use_loyalty_offset` tinyint NOT NULL DEFAULT '0' COMMENT '是否使用积分抵扣：1 是 0 否' AFTER `entitlement_no`;

UPDATE gacha_marketing.quote_locks
SET use_loyalty_offset = 1
WHERE loyalty_points_debit > 0 OR loyalty_fen > 0;
