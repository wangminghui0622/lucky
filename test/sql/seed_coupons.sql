INSERT INTO gacha_marketing.coupon_templates
  (tenant_id, template_no, name, kind, value, min_gross, status, created_at, updated_at)
VALUES
  (1, 'T-NEW-5', '新人立减 5 元', 1, 500, 0, 1, NOW(), NOW()),
  (1, 'T-100-10', '满 100 减 10', 1, 1000, 10000, 1, NOW(), NOW()),
  (1, 'T-ALL-90', '全场 9 折券', 2, 9000, 0, 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE
  name=VALUES(name), kind=VALUES(kind), value=VALUES(value), min_gross=VALUES(min_gross), status=VALUES(status);

INSERT INTO gacha_marketing.user_coupons
  (tenant_id, coupon_no, user_id, template_no, status, expires_at, created_at, updated_at)
VALUES
  (1, 'uc_demo_welcome', 1000012, 'T-NEW-5', 1, DATE_ADD(NOW(), INTERVAL 30 DAY), NOW(), NOW()),
  (1, 'uc_demo_full100', 1000012, 'T-100-10', 1, DATE_ADD(NOW(), INTERVAL 15 DAY), NOW(), NOW()),
  (1, 'uc_demo_used', 1000012, 'T-ALL-90', 3, DATE_ADD(NOW(), INTERVAL 10 DAY), NOW(), NOW())
ON DUPLICATE KEY UPDATE
  status=VALUES(status), expires_at=VALUES(expires_at), updated_at=NOW();
