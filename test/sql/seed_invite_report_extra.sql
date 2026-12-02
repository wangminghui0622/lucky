-- 邀请报表补充用户与邀请关系（幂等）
SET NAMES utf8mb4;

INSERT IGNORE INTO gacha_identity.user_users (id, tenant_id, public_id, username, password, nickname, created_at, updated_at)
VALUES
  (1000101, 1, NULL, 'invitee_demo_1', '$2a$10$inviteReportDemoOnly', '邀请好友·小满', DATE_SUB(NOW(), INTERVAL 20 DAY), NOW()),
  (1000102, 1, NULL, 'invitee_demo_2', '$2a$10$inviteReportDemoOnly', '邀请好友·阿梨', DATE_SUB(NOW(), INTERVAL 16 DAY), NOW()),
  (1000103, 1, NULL, 'invitee_demo_3', '$2a$10$inviteReportDemoOnly', '邀请好友·小北', DATE_SUB(NOW(), INTERVAL 12 DAY), NOW()),
  (1000104, 1, NULL, 'invitee_demo_4', '$2a$10$inviteReportDemoOnly', '邀请好友·圆圆', DATE_SUB(NOW(), INTERVAL 7 DAY), NOW()),
  (1000105, 1, NULL, 'invitee_demo_5', '$2a$10$inviteReportDemoOnly', '邀请好友·嘉嘉', DATE_SUB(NOW(), INTERVAL 3 DAY), NOW());

INSERT INTO gacha_identity.user_invite_records
  (tenant_id, invitee_user_id, inviter_user_id, invite_code, reward_points, status, bound_at, reward_at, expires_at)
VALUES
  (1, 1000101, 1000012, 'L1000012', 10, 1, DATE_SUB(NOW(), INTERVAL 20 DAY), DATE_SUB(NOW(), INTERVAL 20 DAY), DATE_ADD(NOW(), INTERVAL 5 DAY)),
  (1, 1000102, 1000012, 'L1000012', 10, 1, DATE_SUB(NOW(), INTERVAL 16 DAY), DATE_SUB(NOW(), INTERVAL 16 DAY), DATE_ADD(NOW(), INTERVAL 5 DAY)),
  (1, 1000103, 1000012, 'L1000012', 10, 1, DATE_SUB(NOW(), INTERVAL 12 DAY), DATE_SUB(NOW(), INTERVAL 12 DAY), DATE_ADD(NOW(), INTERVAL 5 DAY)),
  (1, 1000104, 1000012, 'L1000012', 10, 0, DATE_SUB(NOW(), INTERVAL 7 DAY), NULL, DATE_ADD(NOW(), INTERVAL 7 DAY)),
  (1, 1000105, 1000012, 'L1000012', 10, 0, DATE_SUB(NOW(), INTERVAL 3 DAY), NULL, DATE_ADD(NOW(), INTERVAL 7 DAY))
ON DUPLICATE KEY UPDATE reward_points=VALUES(reward_points), status=VALUES(status), bound_at=VALUES(bound_at),
  reward_at=VALUES(reward_at), expires_at=VALUES(expires_at);

INSERT INTO gacha_trade.orders
  (tenant_id, request_id, request_hash, user_id, pool_id, mode, count, amount_fen,
   payment_method, payment_status, order_status, payment_id, expire_at, created_at)
VALUES
  (1, 'seed-invite-report-1', '', 1000101, 1000001, 1, 3, 2970, 1, 2, 5, '', DATE_SUB(NOW(), INTERVAL 19 DAY), DATE_SUB(NOW(), INTERVAL 19 DAY)),
  (1, 'seed-invite-report-2', '', 1000102, 2000001, 2, 2, 1980, 1, 2, 5, '', DATE_SUB(NOW(), INTERVAL 15 DAY), DATE_SUB(NOW(), INTERVAL 15 DAY)),
  (1, 'seed-invite-report-3', '', 1000103, 1000001, 1, 5, 4950, 1, 2, 5, '', DATE_SUB(NOW(), INTERVAL 11 DAY), DATE_SUB(NOW(), INTERVAL 11 DAY)),
  (1, 'seed-invite-report-4', '', 1000104, 3000001, 3, 1, 990, 1, 2, 5, '', DATE_SUB(NOW(), INTERVAL 6 DAY), DATE_SUB(NOW(), INTERVAL 6 DAY)),
  (1, 'seed-invite-report-5', '', 1000105, 2000001, 2, 3, 2970, 1, 2, 5, '', DATE_SUB(NOW(), INTERVAL 2 DAY), DATE_SUB(NOW(), INTERVAL 2 DAY))
ON DUPLICATE KEY UPDATE amount_fen=VALUES(amount_fen), created_at=VALUES(created_at), payment_status=2, order_status=5;
