-- 报表看板 / 指标目录展示数据（幂等，tenant_id=1）

INSERT INTO gacha_ops.reporting_metric_definition
  (metric_code, title, standard_metric, value_kind, supported_grains, status, created_at, updated_at, tenant_id)
VALUES
  ('gacha.draw_count', '抽赏次数', 3, 1, 'hour,day', 1, NOW(3), NOW(3), 1),
  ('gacha.draw_amount', '抽赏金额', 4, 2, 'hour,day', 1, NOW(3), NOW(3), 1),
  ('identity.registrations', '新增注册', 1, 1, 'hour,day', 1, NOW(3), NOW(3), 1),
  ('trade.recharge_amount', '充值金额', 5, 2, 'hour,day', 1, NOW(3), NOW(3), 1)
ON DUPLICATE KEY UPDATE title=VALUES(title), standard_metric=VALUES(standard_metric),
  value_kind=VALUES(value_kind), supported_grains=VALUES(supported_grains), status=1, updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_dimension (metric_code, dimension_code, tenant_id)
VALUES
  ('gacha.draw_count', 'all', 1),
  ('gacha.draw_amount', 'all', 1),
  ('identity.registrations', 'all', 1),
  ('trade.recharge_amount', 'all', 1)
ON DUPLICATE KEY UPDATE dimension_code=VALUES(dimension_code);

INSERT INTO gacha_ops.reporting_dashboard
  (id, tenant_id, dashboard_code, title, status, version, created_at, updated_at, published_at)
VALUES (1, 1, 'overview', '经营总览', 2, 2, NOW(3), NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE title=VALUES(title), status=2, version=GREATEST(version, VALUES(version)), published_at=VALUES(published_at);

INSERT INTO gacha_ops.reporting_dashboard_widget
  (id, dashboard_id, widget_code, title, kind, metric_code, grain, dimension_code,
   grid_x, grid_y, grid_width, grid_height, display_options, created_at, updated_at, tenant_id)
VALUES
  (1, 1, 'draw_count', '抽赏次数', 1, 'gacha.draw_count', 2, 'all', 0, 0, 6, 4, '{}', NOW(3), NOW(3), 1),
  (2, 1, 'draw_amount', '抽赏金额', 2, 'gacha.draw_amount', 2, 'all', 6, 0, 6, 4, '{}', NOW(3), NOW(3), 1),
  (3, 1, 'registrations', '新增注册', 3, 'identity.registrations', 2, 'all', 0, 4, 6, 4, '{}', NOW(3), NOW(3), 1),
  (4, 1, 'recharge_amount', '充值金额', 4, 'trade.recharge_amount', 2, 'all', 6, 4, 6, 4, '{}', NOW(3), NOW(3), 1)
ON DUPLICATE KEY UPDATE title=VALUES(title), kind=VALUES(kind), metric_code=VALUES(metric_code),
  grain=VALUES(grain), dimension_code=VALUES(dimension_code), grid_x=VALUES(grid_x), grid_y=VALUES(grid_y),
  grid_width=VALUES(grid_width), grid_height=VALUES(grid_height), updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_bucket
  (tenant_id, provider_code, external_account_id, standard_metric, bucket_seconds, bucket_start,
   dimension_key, currency, value, updated_at)
WITH RECURSIVE h AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM h WHERE n < 23)
SELECT 1, 'lucky', '1', 3, 3600,
       DATE_SUB(DATE_FORMAT(NOW(), '%Y-%m-%d %H:00:00'), INTERVAL n HOUR), 'all', 'CNY', 30 + n * 3, NOW(3)
FROM h
ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_bucket
  (tenant_id, provider_code, external_account_id, standard_metric, bucket_seconds, bucket_start,
   dimension_key, currency, value, updated_at)
WITH RECURSIVE h AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM h WHERE n < 23)
SELECT 1, 'lucky', '1', 4, 3600,
       DATE_SUB(DATE_FORMAT(NOW(), '%Y-%m-%d %H:00:00'), INTERVAL n HOUR), 'all', 'CNY', 12000 + n * 900, NOW(3)
FROM h
ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_bucket
  (tenant_id, provider_code, external_account_id, standard_metric, bucket_seconds, bucket_start,
   dimension_key, currency, value, updated_at)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 6)
SELECT 1, 'lucky', '1', 3, 86400,
       DATE_SUB(DATE_FORMAT(NOW(), '%Y-%m-%d 00:00:00'), INTERVAL n DAY), 'all', 'CNY', 320 + n * 12, NOW(3)
FROM d
ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_bucket
  (tenant_id, provider_code, external_account_id, standard_metric, bucket_seconds, bucket_start,
   dimension_key, currency, value, updated_at)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 6)
SELECT 1, 'lucky', '1', 4, 86400,
       DATE_SUB(DATE_FORMAT(NOW(), '%Y-%m-%d 00:00:00'), INTERVAL n DAY), 'all', 'CNY', 300000 + n * 15000, NOW(3)
FROM d
ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_bucket
  (tenant_id, provider_code, external_account_id, standard_metric, bucket_seconds, bucket_start,
   dimension_key, currency, value, updated_at)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 6)
SELECT 1, 'lucky', '1', 1, 86400,
       DATE_SUB(DATE_FORMAT(NOW(), '%Y-%m-%d 00:00:00'), INTERVAL n DAY), 'all', 'CNY', 18 + n * 2, NOW(3)
FROM d
ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=NOW(3);

INSERT INTO gacha_ops.reporting_metric_bucket
  (tenant_id, provider_code, external_account_id, standard_metric, bucket_seconds, bucket_start,
   dimension_key, currency, value, updated_at)
WITH RECURSIVE d AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM d WHERE n < 6)
SELECT 1, 'lucky', '1', 5, 86400,
       DATE_SUB(DATE_FORMAT(NOW(), '%Y-%m-%d 00:00:00'), INTERVAL n DAY), 'all', 'CNY', 150000 + n * 12000, NOW(3)
FROM d
ON DUPLICATE KEY UPDATE value=VALUES(value), updated_at=NOW(3);
