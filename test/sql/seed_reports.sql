-- 报表中心展示数据（幂等，tenant_id=1）
-- 依赖：01_identity/02_assets/04_gacha/11_report 已建库建表。

SET NAMES utf8mb4;

-- ── 经营日报 30 天 ──
INSERT INTO gacha_report.business_daily
  (report_date, registrations, active_users, paying_users, refundable_fen, balance_fen, inventory_value_fen,
   draw_count, draw_amount_fen, prize_amount_fen, gross_profit_fen, total_received_fen, total_recharge_fen,
   total_refund_fen, alipay_recharge_fen, huifu_recharge_fen, alipay_refund_fen, huifu_refund_fen,
   recharge_original_refund_fen, user_refund_fen, recharge_minus_refund_fen, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29)
SELECT
  DATE_SUB(CURDATE(), INTERVAL n DAY),
  12 + (n * 7) % 23,
  160 + (n * 13) % 120,
  24 + (n * 5) % 31,
  120000 + n * 3000,
  800000 + n * 9000,
  2500000 + n * 12000,
  320 + (n * 29) % 400,
  (320 + (n * 29) % 400) * 990,
  (320 + (n * 29) % 400) * 990 * 62 / 100,
  (320 + (n * 29) % 400) * 990 * 38 / 100,
  180000 + (n * 17000) % 200000,
  150000 + (n * 17000) % 180000,
  (5000 + (n * 400) % 7000) + (2000 + (n * 300) % 5000),
  (150000 + (n * 17000) % 180000) * 60 / 100,
  (150000 + (n * 17000) % 180000) - (150000 + (n * 17000) % 180000) * 60 / 100,
  (5000 + (n * 400) % 7000) / 2,
  (5000 + (n * 400) % 7000) - (5000 + (n * 400) % 7000) / 2,
  5000 + (n * 400) % 7000,
  2000 + (n * 300) % 5000,
  (150000 + (n * 17000) % 180000) - ((5000 + (n * 400) % 7000) + (2000 + (n * 300) % 5000)),
  1
FROM d
ON DUPLICATE KEY UPDATE
  registrations = VALUES(registrations), active_users = VALUES(active_users), paying_users = VALUES(paying_users),
  draw_count = VALUES(draw_count), draw_amount_fen = VALUES(draw_amount_fen), prize_amount_fen = VALUES(prize_amount_fen),
  total_recharge_fen = VALUES(total_recharge_fen), total_refund_fen = VALUES(total_refund_fen), updated_at = NOW(3);

INSERT IGNORE INTO gacha_report.business_daily_payer (report_date, user_id, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY), u.id, 1
FROM d
JOIN gacha_identity.user_users u ON u.id IN (1000002, 1000003, 1000011, 1000012);

-- ── 营收报表 30 天 ──
INSERT INTO gacha_report.revenue_daily
  (report_date, registrations, active_users, new_active_users, old_active_users,
   active_users_7d, active_users_15d, churn_1d_bps, churn_3d_bps,
   pay_amount_fen, new_pay_amount_fen, old_pay_amount_fen, refund_amount_fen, refund_users,
   paying_users, new_paying_users, old_paying_users, net_revenue_fen,
   wechat_pay_fen, alipay_pay_fen, huifu_pay_fen, wechat_gift_fen, alipay_gift_fen, huifu_gift_fen,
   wechat_refund_fen, alipay_refund_fen, huifu_refund_fen,
   wechat_gift_refund_fen, alipay_gift_refund_fen, huifu_gift_refund_fen,
   tax_fen, new_tax_fen, old_tax_fen, wallet_balance_fen, bonus_balance_fen,
   redeem_point_balance, loyalty_point_balance, platform_currency_pay_fen, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29)
SELECT
  DATE_SUB(CURDATE(), INTERVAL n DAY),
  12 + (n * 7) % 23,
  160 + (n * 13) % 120,
  12 + (n * 7) % 23,
  (160 + (n * 13) % 120) - (12 + (n * 7) % 23),
  200 + (n * 11) % 80,
  250 + (n * 9) % 90,
  1500 + (n * 37) % 1500,
  2500 + (n * 53) % 2000,
  (320 + (n * 29) % 400) * 990,
  (320 + (n * 29) % 400) * 990 * 35 / 100,
  (320 + (n * 29) % 400) * 990 - (320 + (n * 29) % 400) * 990 * 35 / 100,
  6000 + (n * 700) % 9000,
  2 + n % 5,
  28 + (n * 5) % 40,
  (28 + (n * 5) % 40) * 40 / 100,
  (28 + (n * 5) % 40) - (28 + (n * 5) % 40) * 40 / 100,
  (320 + (n * 29) % 400) * 990 - (6000 + (n * 700) % 9000),
  (320 + (n * 29) % 400) * 990 * 25 / 100,
  (320 + (n * 29) % 400) * 990 * 45 / 100,
  (320 + (n * 29) % 400) * 990 - (320 + (n * 29) % 400) * 990 * 25 / 100 - (320 + (n * 29) % 400) * 990 * 45 / 100,
  2000 + n * 100,
  3000 + n * 200,
  1000 + n * 150,
  (6000 + (n * 700) % 9000) * 20 / 100,
  (6000 + (n * 700) % 9000) * 50 / 100,
  (6000 + (n * 700) % 9000) - (6000 + (n * 700) % 9000) * 20 / 100 - (6000 + (n * 700) % 9000) * 50 / 100,
  0, 0, 0,
  (320 + (n * 29) % 400) * 990 * 38 / 100,
  (320 + (n * 29) % 400) * 990 * 38 / 100 * 35 / 100,
  (320 + (n * 29) % 400) * 990 * 38 / 100 - (320 + (n * 29) % 400) * 990 * 38 / 100 * 35 / 100,
  800000 + n * 9000,
  120000 + n * 3000,
  50000 + n * 800,
  30000 + n * 500,
  (320 + (n * 29) % 400) * 990 * 10 / 100,
  1
FROM d
ON DUPLICATE KEY UPDATE
  active_users = VALUES(active_users), pay_amount_fen = VALUES(pay_amount_fen),
  net_revenue_fen = VALUES(net_revenue_fen), updated_at = NOW(3);

-- ── 留存报表（5 张表，近 14 个 cohort）──
INSERT INTO gacha_report.retention_new
  (cohort_date, day_no, total_users, retained_users, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29),
k AS (SELECT 0 AS day_no UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 14)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY), day_no,
  40 + n * 2,
  CASE WHEN day_no = 0 THEN 40 + n * 2 ELSE GREATEST(40 + n * 2 - day_no * 2 - (n % 4), 0) END,
  1
FROM d, k
ON DUPLICATE KEY UPDATE total_users = VALUES(total_users), retained_users = VALUES(retained_users);

INSERT INTO gacha_report.retention_active
  (cohort_date, day_no, total_users, retained_users, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29),
k AS (SELECT 0 AS day_no UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 14)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY), day_no,
  80 + n * 3,
  CASE WHEN day_no = 0 THEN 80 + n * 3 ELSE GREATEST(80 + n * 3 - day_no * 3 - (n % 5), 0) END,
  1
FROM d, k
ON DUPLICATE KEY UPDATE total_users = VALUES(total_users), retained_users = VALUES(retained_users);

INSERT INTO gacha_report.retention_new_pay
  (cohort_date, day_no, total_users, retained_users, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29),
k AS (SELECT 0 AS day_no UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 14)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY), day_no,
  20 + n,
  CASE WHEN day_no = 0 THEN 20 + n ELSE GREATEST(20 + n - day_no - (n % 3), 0) END,
  1
FROM d, k
ON DUPLICATE KEY UPDATE total_users = VALUES(total_users), retained_users = VALUES(retained_users);

INSERT INTO gacha_report.retention_join
  (cohort_date, day_no, total_users, retained_users, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29),
k AS (SELECT 0 AS day_no UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 14)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY), day_no,
  60 + n * 2,
  CASE WHEN day_no = 0 THEN 60 + n * 2 ELSE GREATEST(60 + n * 2 - day_no * 2 - (n % 4), 0) END,
  1
FROM d, k
ON DUPLICATE KEY UPDATE total_users = VALUES(total_users), retained_users = VALUES(retained_users);

INSERT INTO gacha_report.retention_pay
  (cohort_date, day_no, total_users, retained_users, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29),
k AS (SELECT 0 AS day_no UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 14)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY), day_no,
  30 + n,
  CASE WHEN day_no = 0 THEN 30 + n ELSE GREATEST(30 + n - day_no - (n % 3), 0) END,
  1
FROM d, k
ON DUPLICATE KEY UPDATE total_users = VALUES(total_users), retained_users = VALUES(retained_users);

-- ── 市场报表 30 天 ──
INSERT INTO gacha_report.market_daily
  (report_date, participants, new_orders, amount_total_fen, amount_normal_fen, amount_sample_fen, tenant_id)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY),
  8 + n % 12,
  3 + n % 9,
  (3 + n % 9) * 990,
  (3 + n % 9) * 990 * 8 / 10,
  (3 + n % 9) * 990 - (3 + n % 9) * 990 * 8 / 10,
  1
FROM d
ON DUPLICATE KEY UPDATE participants = VALUES(participants), new_orders = VALUES(new_orders),
  amount_total_fen = VALUES(amount_total_fen), updated_at = NOW(3);

-- ── 订单报表：近 30 天订单（4 个用户）──
INSERT INTO gacha_trade.orders
  (tenant_id, request_id, request_hash, user_id, pool_id, mode, count, amount_fen,
   payment_method, payment_status, order_status, payment_id, expire_at, created_at)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 29),
u AS (SELECT 1000002 AS id UNION ALL SELECT 1000003 UNION ALL SELECT 1000011 UNION ALL SELECT 1000012)
SELECT 1,
  CONCAT('seed-order-', n, '-', u.id),
  '',
  u.id,
  1000001,
  1,
  1 + n % 3,
  (1 + n % 3) * 990,
  1,
  2,
  5,
  '',
  DATE_ADD(TIMESTAMP(DATE_SUB(CURDATE(), INTERVAL n DAY), '04:30:00'), INTERVAL 30 MINUTE),
  TIMESTAMP(DATE_SUB(CURDATE(), INTERVAL n DAY), '04:00:00')
FROM d, u
ON DUPLICATE KEY UPDATE amount_fen = VALUES(amount_fen), payment_status = VALUES(payment_status),
  order_status = VALUES(order_status), created_at = VALUES(created_at);

-- ── 实时报表：今日参与记录与充值 ──
INSERT IGNORE INTO gacha_play.gashapon_records
  (tenant_id, request_id, pool_id, user_id, count, entries_json, status, created_at)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 1),
u AS (SELECT 1000002 AS id UNION ALL SELECT 1000003 UNION ALL SELECT 1000011 UNION ALL SELECT 1000012)
SELECT 1, CONCAT('seed-rt-gasha-', n, '-', u.id), 1000001, u.id, 1, '[]', 1,
  DATE_ADD(TIMESTAMP(CURDATE(), '00:00:00'), INTERVAL (600 + (u.id % 4) * 1800) SECOND)
FROM d, u;

INSERT IGNORE INTO gacha_play.infinite_records
  (tenant_id, request_id, pool_id, user_id, count, entries_json, status, created_at)
SELECT 1, 'seed-rt-infinite-1', 2000001, 1000012, 3, '[]', 1, TIMESTAMP(CURDATE(), '01:00:00')
UNION ALL SELECT 1, 'seed-rt-infinite-2', 2000001, 1000011, 1, '[]', 1, TIMESTAMP(CURDATE(), '01:30:00');

INSERT IGNORE INTO gacha_play.match_records
  (tenant_id, request_id, pool_id, user_id, purchased_rounds, total_pair_count, status, created_at)
SELECT 1, 'seed-rt-match-1', 3000001, 1000002, 2, 5, 1, TIMESTAMP(CURDATE(), '01:10:00')
UNION ALL SELECT 1, 'seed-rt-match-2', 3000001, 1000012, 1, 3, 1, TIMESTAMP(CURDATE(), '01:40:00');

INSERT IGNORE INTO gacha_assets.payment_orders
  (tenant_id, request_id, user_id, amount_fen, method, provider, provider_order_id, status, pay_url, expire_at, paid_at, created_at)
SELECT 1, 'seed-recharge-1', 1000002, 9900, 2, 'seed', 'seed-pay-1', 2, '', DATE_ADD(NOW(), INTERVAL 1 DAY), TIMESTAMP(CURDATE(), '00:20:00'), TIMESTAMP(CURDATE(), '00:20:00')
UNION ALL SELECT 1, 'seed-recharge-2', 1000003, 19900, 3, 'seed', 'seed-pay-2', 2, '', DATE_ADD(NOW(), INTERVAL 1 DAY), TIMESTAMP(CURDATE(), '00:50:00'), TIMESTAMP(CURDATE(), '00:50:00')
UNION ALL SELECT 1, 'seed-recharge-3', 1000011, 29900, 4, 'seed', 'seed-pay-3', 2, '', DATE_ADD(NOW(), INTERVAL 1 DAY), TIMESTAMP(CURDATE(), '01:20:00'), TIMESTAMP(CURDATE(), '01:20:00')
UNION ALL SELECT 1, 'seed-recharge-4', 1000012, 49900, 2, 'seed', 'seed-pay-4', 2, '', DATE_ADD(NOW(), INTERVAL 1 DAY), TIMESTAMP(CURDATE(), '01:50:00'), TIMESTAMP(CURDATE(), '01:50:00');

INSERT IGNORE INTO gacha_assets.refunds
  (tenant_id, request_id, payment_id, amount_fen, status, reason, provider_refund_id, created_at, updated_at)
SELECT 1, 'seed-refund-1', 'seed-pay-1', 1500, 2, '体验退款', 'seed-refund-provider-1', TIMESTAMP(CURDATE(), '02:00:00'), TIMESTAMP(CURDATE(), '02:05:00')
UNION ALL SELECT 1, 'seed-refund-2', 'seed-pay-2', 800, 2, '体验退款', 'seed-refund-provider-2', TIMESTAMP(CURDATE(), '02:10:00'), TIMESTAMP(CURDATE(), '02:15:00');

