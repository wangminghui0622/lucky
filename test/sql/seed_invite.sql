INSERT INTO gacha_identity.user_invite_codes (tenant_id, user_id, code)
VALUES (1, 1000012, 'L1000012')
ON DUPLICATE KEY UPDATE code=VALUES(code);

INSERT INTO gacha_identity.user_invite_records
  (tenant_id, invitee_user_id, inviter_user_id, invite_code, reward_points, status, bound_at, reward_at, expires_at)
VALUES
  (1, 1000002, 1000012, 'L1000012', 10, 1, DATE_SUB(NOW(), INTERVAL 2 DAY), DATE_SUB(NOW(), INTERVAL 2 DAY), DATE_ADD(NOW(), INTERVAL 5 DAY)),
  (1, 1000003, 1000012, 'L1000012', 10, 1, DATE_SUB(NOW(), INTERVAL 1 DAY), DATE_SUB(NOW(), INTERVAL 1 DAY), DATE_ADD(NOW(), INTERVAL 6 DAY)),
  (1, 1000011, 1000012, 'L1000012', 10, 0, NOW(), NULL, DATE_ADD(NOW(), INTERVAL 7 DAY))
ON DUPLICATE KEY UPDATE
  reward_points=VALUES(reward_points), status=VALUES(status), bound_at=VALUES(bound_at),
  reward_at=VALUES(reward_at), expires_at=VALUES(expires_at);
