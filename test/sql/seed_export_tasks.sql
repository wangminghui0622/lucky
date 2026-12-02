-- 下载中心展示数据（幂等，tenant_id=1）
SET NAMES utf8mb4;

INSERT INTO gacha_ops.export_task
  (id, tenant_id, task_type, task_name, status, progress, filename, params, file_size, failure_reason, created_at, updated_at)
WITH RECURSIVE n AS (SELECT 0 AS n UNION ALL SELECT n + 1 FROM n WHERE n < 45)
SELECT
  46 - n, 1,
  CASE n % 3 WHEN 0 THEN 'item_bet_export' WHEN 1 THEN 'delivery_order_export' ELSE 'gacha_revenue_export' END,
  CASE n % 3 WHEN 0 THEN '用户背包剩余导出' WHEN 1 THEN '发货日报导出' ELSE '赏箱营收导出' END,
  CASE WHEN n < 3 THEN 3 WHEN n = 3 THEN 4 ELSE 5 END,
  100,
  CASE n % 3 WHEN 0 THEN 'user_bag_items_0.xlsx' WHEN 1 THEN 'delivery_order_daily.xlsx' ELSE 'gacha_revenue_1.xlsx' END,
  CASE n % 3 WHEN 1 THEN '2026-10-11 00:00:00 ~ 2026-11-11 23:59:59' ELSE '' END,
  CASE n % 3 WHEN 0 THEN 6199 WHEN 1 THEN 6980 ELSE 6465 END,
  CASE WHEN n = 3 THEN '导出文件已过期，请重新生成' ELSE '' END,
  DATE_SUB(NOW(), INTERVAL n DAY),
  CASE WHEN n < 3 THEN DATE_SUB(NOW(), INTERVAL n DAY) ELSE DATE_SUB(NOW(), INTERVAL n DAY) + INTERVAL 7 DAY END
FROM n
ON DUPLICATE KEY UPDATE task_type=VALUES(task_type), task_name=VALUES(task_name), status=VALUES(status),
  progress=VALUES(progress), filename=VALUES(filename), params=VALUES(params), file_size=VALUES(file_size),
  failure_reason=VALUES(failure_reason), created_at=VALUES(created_at), updated_at=VALUES(updated_at);
