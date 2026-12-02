-- 钱包重置任务展示数据（幂等，tenant_id=1）
SET NAMES utf8mb4;

INSERT INTO gacha_ops.wallet_reset_config (id, tenant_id, enabled, reset_amount_fen, updated_at)
VALUES (1, 1, 1, 10000, NOW())
ON DUPLICATE KEY UPDATE enabled=VALUES(enabled), reset_amount_fen=VALUES(reset_amount_fen), updated_at=NOW();

INSERT IGNORE INTO gacha_ops.wallet_reset_user (tenant_id, user_id, created_at)
VALUES
  (1, 1000012, DATE_SUB(NOW(), INTERVAL 3 DAY)),
  (1, 1000011, DATE_SUB(NOW(), INTERVAL 2 DAY)),
  (1, 1000003, DATE_SUB(NOW(), INTERVAL 1 DAY)),
  (1, 1000002, NOW()),
  (1, 1000101, NOW());
