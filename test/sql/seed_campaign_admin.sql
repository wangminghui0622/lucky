-- 后台活动管理展示数据（幂等，tenant_id=1）
SET NAMES utf8mb4;

INSERT INTO gacha_marketing.campaigns
  (id, campaign_key, name, kind, config_json, start_at, end_at, status, published_version, created_at, updated_at, tenant_id)
VALUES
  (101, 'admin_sign_in_demo', '每日签到活动', 1,
   '{"signIn":{"rewards":[{"day":1,"loyaltyPoints":"10","prizes":[]},{"day":2,"loyaltyPoints":"20","prizes":[]}]}}',
   DATE_SUB(NOW(), INTERVAL 5 DAY), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, 1, NOW(), NOW(), 1),
  (102, 'admin_wheel_demo', '夏日幸运转盘', 13,
   '{"prizeWheel":{"slots":[{"weight":10,"prizes":[{"kind":"PRIZE_KIND_POINTS","amount":"50","count":1}],"dailyStock":0}],"dailyLimit":2}}',
   DATE_SUB(NOW(), INTERVAL 3 DAY), DATE_ADD(NOW(), INTERVAL 20 DAY), 1, 1, NOW(), NOW(), 1),
  (103, 'admin_redeem_demo', '兑换码福利活动', 2,
   '{"redemption":{"codes":[{"code":"LUCKY2026","loyaltyPoints":"100","maxRedemptions":100,"perUserLimit":1,"prizes":[]}]}}',
   DATE_SUB(NOW(), INTERVAL 1 DAY), DATE_ADD(NOW(), INTERVAL 60 DAY), 1, 1, NOW(), NOW(), 1)
ON DUPLICATE KEY UPDATE name=VALUES(name), kind=VALUES(kind), config_json=VALUES(config_json),
  start_at=VALUES(start_at), end_at=VALUES(end_at), status=1, published_version=VALUES(published_version), updated_at=NOW();

INSERT INTO gacha_marketing.campaign_versions
  (campaign_id, version, kind, name, state, config_json, start_at, end_at, created_at, tenant_id)
VALUES
  (101, 1, 1, '每日签到活动', 2,
   '{"signIn":{"rewards":[{"day":1,"loyaltyPoints":"10","prizes":[]},{"day":2,"loyaltyPoints":"20","prizes":[]}]}}',
   DATE_SUB(NOW(), INTERVAL 5 DAY), DATE_ADD(NOW(), INTERVAL 30 DAY), NOW(), 1),
  (102, 1, 13, '夏日幸运转盘', 2,
   '{"prizeWheel":{"slots":[{"weight":10,"prizes":[{"kind":"PRIZE_KIND_POINTS","amount":"50","count":1}],"dailyStock":0}],"dailyLimit":2}}',
   DATE_SUB(NOW(), INTERVAL 3 DAY), DATE_ADD(NOW(), INTERVAL 20 DAY), NOW(), 1),
  (103, 1, 2, '兑换码福利活动', 2,
   '{"redemption":{"codes":[{"code":"LUCKY2026","loyaltyPoints":"100","maxRedemptions":100,"perUserLimit":1,"prizes":[]}]}}',
   DATE_SUB(NOW(), INTERVAL 1 DAY), DATE_ADD(NOW(), INTERVAL 60 DAY), NOW(), 1)
ON DUPLICATE KEY UPDATE kind=VALUES(kind), name=VALUES(name), state=2, config_json=VALUES(config_json),
  start_at=VALUES(start_at), end_at=VALUES(end_at);
