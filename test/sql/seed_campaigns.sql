INSERT INTO gacha_marketing.campaigns
  (tenant_id, campaign_key, name, kind, config_json, start_at, end_at, status, published_version)
VALUES
  (1, 'daily-sign-in', '每日签到领积分', 1,
   '{"totalDays":7,"prizes":[{"kind":2,"points":10}]}',
   DATE_SUB(NOW(), INTERVAL 7 DAY), DATE_ADD(NOW(), INTERVAL 365 DAY), 1, 1),
  (1, 'welcome-code', '兑换码福利', 2,
   '{}',
   DATE_SUB(NOW(), INTERVAL 7 DAY), DATE_ADD(NOW(), INTERVAL 365 DAY), 1, 1)
ON DUPLICATE KEY UPDATE
  name=VALUES(name), kind=VALUES(kind), config_json=VALUES(config_json),
  start_at=VALUES(start_at), end_at=VALUES(end_at), status=VALUES(status),
  published_version=VALUES(published_version);

INSERT INTO gacha_marketing.campaign_versions
  (campaign_id, version, kind, name, state, config_json, start_at, end_at, tenant_id)
SELECT id, 1, 1, '每日签到领积分', 2,
  '{"totalDays":7,"prizes":[{"kind":2,"points":10}]}',
  DATE_SUB(NOW(), INTERVAL 7 DAY), DATE_ADD(NOW(), INTERVAL 365 DAY), 1
FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='daily-sign-in'
ON DUPLICATE KEY UPDATE name=VALUES(name), state=VALUES(state), config_json=VALUES(config_json);

INSERT INTO gacha_marketing.campaign_versions
  (campaign_id, version, kind, name, state, config_json, start_at, end_at, tenant_id)
SELECT id, 1, 2, '兑换码福利', 2, '{}',
  DATE_SUB(NOW(), INTERVAL 7 DAY), DATE_ADD(NOW(), INTERVAL 365 DAY), 1
FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='welcome-code'
ON DUPLICATE KEY UPDATE name=VALUES(name), state=VALUES(state), config_json=VALUES(config_json);

INSERT INTO gacha_marketing.campaign_redemption_codes
  (campaign_id, code, max_redemptions, redeemed_count, per_user_limit, prize_config, status, created_at, updated_at, tenant_id)
SELECT id, 'WELCOME2026', 1000, 0, 1,
  '[{"kind":2,"points":50}]', 1, NOW(), NOW(), 1
FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='welcome-code'
ON DUPLICATE KEY UPDATE max_redemptions=VALUES(max_redemptions), per_user_limit=VALUES(per_user_limit),
  prize_config=VALUES(prize_config), status=VALUES(status);

INSERT INTO gacha_marketing.campaigns
  (tenant_id, campaign_key, name, kind, config_json, start_at, end_at, status, published_version)
VALUES
  (1, 'lucky-wheel', '幸运转盘', 13, '{"spinDailyLimit":3}',
   DATE_SUB(NOW(), INTERVAL 7 DAY), DATE_ADD(NOW(), INTERVAL 365 DAY), 1, 1)
ON DUPLICATE KEY UPDATE
  name=VALUES(name), kind=VALUES(kind), config_json=VALUES(config_json), status=VALUES(status),
  published_version=VALUES(published_version);

INSERT INTO gacha_marketing.campaign_versions
  (campaign_id, version, kind, name, state, config_json, start_at, end_at, tenant_id)
SELECT id, 1, 13, '幸运转盘', 2, '{"spinDailyLimit":3}',
  DATE_SUB(NOW(), INTERVAL 7 DAY), DATE_ADD(NOW(), INTERVAL 365 DAY), 1
FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE name=VALUES(name), state=VALUES(state), config_json=VALUES(config_json);

INSERT INTO gacha_marketing.campaign_wheel_slots
  (campaign_id, slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, prize_config,
   daily_stock, remaining, daily_spent, created_at, updated_at, tenant_id)
SELECT id, 0, '谢谢参与', 30, 2, 0, 0, '', '{}', -1, -1, 0, NOW(), NOW(), 1 FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE label=VALUES(label), weight=VALUES(weight), prize_kind=VALUES(prize_kind), points_amount=VALUES(points_amount);
INSERT INTO gacha_marketing.campaign_wheel_slots
  (campaign_id, slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, prize_config,
   daily_stock, remaining, daily_spent, created_at, updated_at, tenant_id)
SELECT id, 1, '10 积分', 25, 2, 0, 10, '', '{}', -1, -1, 0, NOW(), NOW(), 1 FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE label=VALUES(label), weight=VALUES(weight), prize_kind=VALUES(prize_kind), points_amount=VALUES(points_amount);
INSERT INTO gacha_marketing.campaign_wheel_slots
  (campaign_id, slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, prize_config,
   daily_stock, remaining, daily_spent, created_at, updated_at, tenant_id)
SELECT id, 2, '50 积分', 20, 2, 0, 50, '', '{}', -1, -1, 0, NOW(), NOW(), 1 FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE label=VALUES(label), weight=VALUES(weight), prize_kind=VALUES(prize_kind), points_amount=VALUES(points_amount);
INSERT INTO gacha_marketing.campaign_wheel_slots
  (campaign_id, slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, prize_config,
   daily_stock, remaining, daily_spent, created_at, updated_at, tenant_id)
SELECT id, 3, '1 元现金', 15, 1, 100, 0, '', '{}', -1, -1, 0, NOW(), NOW(), 1 FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE label=VALUES(label), weight=VALUES(weight), prize_kind=VALUES(prize_kind), cash_fen=VALUES(cash_fen);
INSERT INTO gacha_marketing.campaign_wheel_slots
  (campaign_id, slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, prize_config,
   daily_stock, remaining, daily_spent, created_at, updated_at, tenant_id)
SELECT id, 4, '5 元现金', 8, 1, 500, 0, '', '{}', -1, -1, 0, NOW(), NOW(), 1 FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE label=VALUES(label), weight=VALUES(weight), prize_kind=VALUES(prize_kind), cash_fen=VALUES(cash_fen);
INSERT INTO gacha_marketing.campaign_wheel_slots
  (campaign_id, slot_index, label, weight, prize_kind, cash_fen, points_amount, coupon_template_no, prize_config,
   daily_stock, remaining, daily_spent, created_at, updated_at, tenant_id)
SELECT id, 5, '100 积分', 2, 2, 0, 100, '', '{}', -1, -1, 0, NOW(), NOW(), 1 FROM gacha_marketing.campaigns WHERE tenant_id=1 AND campaign_key='lucky-wheel'
ON DUPLICATE KEY UPDATE label=VALUES(label), weight=VALUES(weight), prize_kind=VALUES(prize_kind), points_amount=VALUES(points_amount);

INSERT INTO gacha_marketing.campaign_box_entitlements
  (entitlement_no, user_id, box_id, campaign_id, status, granted_at, created_at, updated_at, tenant_id)
VALUES ('ce_demo_box', 1000012, 2000002, 2, 1, NOW(), NOW(), NOW(), 1)
ON DUPLICATE KEY UPDATE status=VALUES(status), granted_at=VALUES(granted_at);