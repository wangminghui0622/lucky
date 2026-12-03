-- 风控规则（幂等，tenant_id=1）
INSERT INTO gacha_base.risk_rules
  (rule_no, scene, fact_key, op, expected_value, severity, enabled, created_at, updated_at, tenant_id)
VALUES
  ('rule.amount.high', 'DRAW', 'amount_fen', 'gte', '80000', 'HIGH', 1, NOW(), NOW(), 1)
ON DUPLICATE KEY UPDATE
  fact_key=VALUES(fact_key), op=VALUES(op), expected_value=VALUES(expected_value),
  severity=VALUES(severity), enabled=VALUES(enabled), updated_at=NOW();

-- 风控案件展示数据（幂等，tenant_id=1）
INSERT INTO gacha_base.risk_cases
  (case_no, decision_id, rule_no, scene, user_id, box_id, amount_fen, risk_score, action, status,
   claimant, assigned_actor_id, resolution_code, resolution, created_at, updated_at, tenant_id)
VALUES
  ('rk_seed_open_1', 'dec_seed_1', 'rule.amount.high', 'DRAW', 1000012, 1000001, 88000, 90, 3, 1, '', 0, '', '', DATE_SUB(NOW(), INTERVAL 40 MINUTE), NOW(), 1),
  ('rk_seed_open_2', 'dec_seed_2', 'rule.freq.burst', 'DRAW', 1000002, 2000001, 29900, 60, 3, 1, '', 0, '', '', DATE_SUB(NOW(), INTERVAL 2 HOUR), NOW(), 1),
  ('rk_seed_open_3', 'dec_seed_3', 'rule.device.shared', 'DRAW', 1000011, 3000001, 9900, 60, 3, 1, '', 0, '', '', DATE_SUB(NOW(), INTERVAL 5 HOUR), NOW(), 1),
  ('rk_seed_open_4', 'dec_seed_4', 'rule.recharge.velocity', 'RECHARGE', 1000003, 0, 199900, 90, 3, 1, '', 0, '', '', DATE_SUB(NOW(), INTERVAL 8 HOUR), NOW(), 1),
  ('rk_seed_review', 'dec_seed_5', 'rule.amount.high', 'DRAW', 1000012, 1000001, 150000, 90, 3, 2, '1', 1, '', '', DATE_SUB(NOW(), INTERVAL 1 DAY), NOW(), 1),
  ('rk_seed_resolved', 'dec_seed_6', 'rule.user.blacklist', 'DRAW', 1000002, 1000001, 5000, 60, 3, 3, '1', 1, 'CONFIRMED_RISK', '', DATE_SUB(NOW(), INTERVAL 2 DAY), NOW(), 1),
  ('rk_seed_dismissed', 'dec_seed_7', 'rule.ip.shared', 'DRAW', 1000011, 2000001, 8800, 30, 3, 4, '1', 1, 'FALSE_POSITIVE', '', DATE_SUB(NOW(), INTERVAL 3 DAY), NOW(), 1)
ON DUPLICATE KEY UPDATE risk_score=VALUES(risk_score), scene=VALUES(scene), updated_at=NOW();

INSERT INTO gacha_base.risk_case_events
  (event_id, case_id, event_type, from_status, to_status, actor_id, resolution_code, occurred_at, tenant_id)
VALUES
  ('seed_evt_claim_5', 'rk_seed_review', 2, 1, 2, 1, '', DATE_SUB(NOW(), INTERVAL 20 HOUR), 1),
  ('seed_evt_resolve_6', 'rk_seed_resolved', 3, 2, 3, 1, 'CONFIRMED_RISK', DATE_SUB(NOW(), INTERVAL 1 DAY), 1),
  ('seed_evt_dismiss_7', 'rk_seed_dismissed', 4, 2, 4, 1, 'FALSE_POSITIVE', DATE_SUB(NOW(), INTERVAL 2 DAY), 1)
ON DUPLICATE KEY UPDATE occurred_at=VALUES(occurred_at);
