-- 优惠券控制台展示数据（幂等，tenant_id=1）
-- 将旧版 C 端券模板统一到控制台模板号 CONSOLE-<template_id>，保证发券后可展示/使用。

SET NAMES utf8mb4;

-- 旧数据迁移（只处理示例券）
UPDATE gacha_marketing.coupon_templates SET template_no='CONSOLE-1', name='新人立减 5 元', kind=1, value=500, min_gross=0, status=1 WHERE tenant_id=1 AND (template_no='T-NEW-5' OR (id=1 AND template_no='CONSOLE-1'));
UPDATE gacha_marketing.coupon_templates SET template_no='CONSOLE-2', name='满 100 减 10', kind=1, value=1000, min_gross=10000, status=1 WHERE tenant_id=1 AND (template_no='T-100-10' OR (id=2 AND template_no='CONSOLE-2'));
UPDATE gacha_marketing.coupon_templates SET template_no='CONSOLE-3', name='全场 9 折券', kind=2, value=9000, min_gross=0, status=1 WHERE tenant_id=1 AND (template_no='T-ALL-90' OR (id=3 AND template_no='CONSOLE-3'));
UPDATE gacha_marketing.user_coupons SET template_no='CONSOLE-1' WHERE tenant_id=1 AND template_no='T-NEW-5';
UPDATE gacha_marketing.user_coupons SET template_no='CONSOLE-2' WHERE tenant_id=1 AND template_no='T-100-10';
UPDATE gacha_marketing.user_coupons SET template_no='CONSOLE-3' WHERE tenant_id=1 AND template_no='T-ALL-90';

UPDATE gacha_marketing.coupon_template_heads h
JOIN (
  SELECT template_id, MAX(version) + 1 AS next_version
  FROM gacha_marketing.coupon_template_versions
  WHERE tenant_id=1
  GROUP BY template_id
) v ON v.template_id = h.template_id
SET h.next_version = GREATEST(h.next_version, v.next_version);

-- 模板不可变版本
INSERT INTO gacha_marketing.coupon_template_heads (template_id, next_version, tenant_id)
VALUES (1, 2, 1), (2, 2, 1), (3, 2, 1)
ON DUPLICATE KEY UPDATE next_version = GREATEST(next_version, VALUES(next_version));

INSERT INTO gacha_marketing.coupon_template_versions
  (template_id, version, name, description, natural_day, enabled, kind, amount_minor, percent_bps,
   min_gross_minor, currency, funder, scene, min_unit_price_minor, max_unit_price_minor,
   min_item_count, max_item_count, target_business_key, validity_days, request_id, published_at, tenant_id)
VALUES
  (1, 1, '新人立减 5 元', '新客专享，抽赏满 0 元可用', 0, 1, 1, 500, 0,
   0, 'CNY', 1, 0, 0, 0, 0, 0, '', 30, 'seed-coupon-1', NOW(), 1),
  (2, 1, '满 100 减 10', '单笔抽赏满 100 元可用', 0, 1, 1, 1000, 0,
   10000, 'CNY', 1, 1, 500, 100000, 1, 100, 'mode:gashapon', 15, 'seed-coupon-2', NOW(), 1),
  (3, 1, '全场 9 折券', '全场景 9 折，最高优惠按模板上限', 0, 1, 2, 0, 9000,
   0, 'CNY', 1, 0, 0, 0, 0, 0, '', 7, 'seed-coupon-3', NOW(), 1)
ON DUPLICATE KEY UPDATE name=VALUES(name), description=VALUES(description), enabled=VALUES(enabled),
  kind=VALUES(kind), amount_minor=VALUES(amount_minor), percent_bps=VALUES(percent_bps),
  min_gross_minor=VALUES(min_gross_minor), validity_days=VALUES(validity_days);

-- 券池
INSERT INTO gacha_marketing.coupon_pool_entries
  (id, template_id, count, remaining_count, draw_count, start_at, enabled, created_at, updated_at, tenant_id)
VALUES
  (1, 1, 100, 97, 1, 0, 1, NOW(), NOW(), 1),
  (2, 2, 60, 59, 2, 0, 1, NOW(), NOW(), 1),
  (3, 3, 40, 39, 3, 0, 1, NOW(), NOW(), 1)
ON DUPLICATE KEY UPDATE template_id=VALUES(template_id), count=VALUES(count),
  remaining_count=VALUES(remaining_count), draw_count=VALUES(draw_count), enabled=VALUES(enabled);

-- 券池流水
INSERT INTO gacha_marketing.coupon_ledger
  (id, entry_id, user_coupon_id, user_id, event_type, delta, before_count, after_count,
   before_status, after_status, operator_type, operator_id, order_id, remark, created_at, tenant_id)
VALUES
  (1, 1, 0, 0, 'INIT', 100, 0, 100, 0, 0, 'ADMIN', 0, '', '创建券池', DATE_SUB(NOW(), INTERVAL 3 DAY), 1),
  (2, 2, 0, 0, 'INIT', 60, 0, 60, 0, 0, 'ADMIN', 0, '', '创建券池', DATE_SUB(NOW(), INTERVAL 3 DAY), 1),
  (3, 3, 0, 0, 'INIT', 40, 0, 40, 0, 0, 'ADMIN', 0, '', '创建券池', DATE_SUB(NOW(), INTERVAL 3 DAY), 1),
  (4, 1, 1, 1000012, 'GRANT', -3, 100, 97, 0, 0, 'ADMIN', 1, 'seed-grant-1', '发券', DATE_SUB(NOW(), INTERVAL 2 DAY), 1),
  (5, 2, 2, 1000012, 'GRANT', -1, 60, 59, 0, 0, 'ADMIN', 1, 'seed-grant-2', '发券', DATE_SUB(NOW(), INTERVAL 1 DAY), 1),
  (6, 3, 3, 1000012, 'GRANT', -1, 40, 39, 0, 0, 'ADMIN', 1, 'seed-grant-3', '发券', DATE_SUB(NOW(), INTERVAL 1 DAY), 1)
ON DUPLICATE KEY UPDATE remark=VALUES(remark), delta=VALUES(delta), before_count=VALUES(before_count),
  after_count=VALUES(after_count), created_at=VALUES(created_at);

-- 忠诚度默认值
INSERT INTO gacha_marketing.loyalty_offset_config (id, points_per_yuan, max_ratio_bps, status, tenant_id)
VALUES (1, 10, 7000, 1, 1)
ON DUPLICATE KEY UPDATE points_per_yuan=VALUES(points_per_yuan), max_ratio_bps=VALUES(max_ratio_bps), status=1;
