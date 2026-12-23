-- 为历史退款任务补齐储值退款单，便于对账页完整闭环
SET NAMES utf8mb4;

INSERT INTO `gacha_assets`.`stored_value_refunds`
  (`tenant_id`, `order_no`, `user_id`, `amount_fen`, `account_type`, `account_no`,
   `status`, `refunded_at`, `remark`, `created_at`, `updated_at`)
SELECT r.`tenant_id`, r.`order_no`, r.`user_id`, r.`amount_fen`,
  CASE COALESCE(p.`method`, 0)
    WHEN 2 THEN 'ALIPAY'
    WHEN 3 THEN 'WECHAT'
    WHEN 4 THEN 'BANK_CARD'
    ELSE 'EXTERNAL'
  END,
  '',
  CASE r.`status` WHEN 1 THEN 1 WHEN 3 THEN 3 WHEN 4 THEN 4 ELSE 2 END,
  CASE WHEN r.`status` = 3 THEN COALESCE(r.`completed_at`, r.`updated_at`, NOW()) ELSE NULL END,
  LEFT(COALESCE(NULLIF(r.`audit_remark`, ''), NULLIF(r.`apply_reason`, ''), ''), 255),
  COALESCE(r.`created_at`, NOW()), NOW()
FROM `gacha_ops`.`admin_refund_orders` r
LEFT JOIN `gacha_assets`.`payment_orders` p
  ON p.`tenant_id` = r.`tenant_id` AND p.`request_id` = r.`order_no`
WHERE r.`order_no` <> ''
  AND NOT EXISTS (
    SELECT 1 FROM `gacha_assets`.`stored_value_refunds` s
    WHERE s.`tenant_id` = r.`tenant_id` AND s.`order_no` = r.`order_no`
  );
