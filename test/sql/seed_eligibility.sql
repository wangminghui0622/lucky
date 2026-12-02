-- 条件政策展示数据（幂等，tenant_id=1）
-- 已发布：VIP 抽赏准入
INSERT INTO eligibility_policies (policy_code, name, current_version, latest_version, tenant_id)
VALUES ('draw.vip_guard', 'VIP 抽赏准入', 1, 1, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), current_version = VALUES(current_version), latest_version = VALUES(latest_version);

SET @vip_id := (SELECT id FROM eligibility_policies WHERE tenant_id = 1 AND policy_code = 'draw.vip_guard');

INSERT INTO eligibility_policy_versions
  (policy_id, version, scene, status, combination, required_facts, config_hash, published_at, tenant_id)
VALUES
  (@vip_id, 1, 3, 2, 1, JSON_ARRAY('user_level', 'user_tags'), UNHEX(SHA2('draw.vip_guard:v1', 256)), NOW(), 1)
ON DUPLICATE KEY UPDATE status = VALUES(status), published_at = VALUES(published_at);

INSERT INTO eligibility_policy_rules
  (policy_id, policy_version, rule_id, expression, failure_code, sort_order, tenant_id)
VALUES
  (@vip_id, 1, 'level', 'facts.user_level >= 3', 'VIP_LEVEL_REQUIRED', 0, 1),
  (@vip_id, 1, 'tags', 'has(facts.user_tags, "vip")', 'VIP_TAG_REQUIRED', 1, 1)
ON DUPLICATE KEY UPDATE expression = VALUES(expression), failure_code = VALUES(failure_code);

-- 已发布：吉仓预约余额门槛
INSERT INTO eligibility_policies (policy_code, name, current_version, latest_version, tenant_id)
VALUES ('book.balance_guard', '吉仓预约余额门槛', 1, 1, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), current_version = VALUES(current_version), latest_version = VALUES(latest_version);

SET @book_id := (SELECT id FROM eligibility_policies WHERE tenant_id = 1 AND policy_code = 'book.balance_guard');

INSERT INTO eligibility_policy_versions
  (policy_id, version, scene, status, combination, required_facts, config_hash, published_at, tenant_id)
VALUES
  (@book_id, 1, 4, 2, 1, JSON_ARRAY('wallet_balance_fen'), UNHEX(SHA2('book.balance_guard:v1', 256)), NOW(), 1)
ON DUPLICATE KEY UPDATE status = VALUES(status), published_at = VALUES(published_at);

INSERT INTO eligibility_policy_rules
  (policy_id, policy_version, rule_id, expression, failure_code, sort_order, tenant_id)
VALUES
  (@book_id, 1, 'balance', 'facts.wallet_balance_fen >= 1000', 'BALANCE_NOT_ENOUGH', 0, 1)
ON DUPLICATE KEY UPDATE expression = VALUES(expression), failure_code = VALUES(failure_code);

-- 草稿：新客抽赏保护
INSERT INTO eligibility_policies (policy_code, name, current_version, latest_version, tenant_id)
VALUES ('draw.newcomer_guard', '新客抽赏保护', 0, 1, 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), latest_version = VALUES(latest_version);

SET @newcomer_id := (SELECT id FROM eligibility_policies WHERE tenant_id = 1 AND policy_code = 'draw.newcomer_guard');

INSERT INTO eligibility_policy_versions
  (policy_id, version, scene, status, combination, required_facts, config_hash, published_at, tenant_id)
VALUES
  (@newcomer_id, 1, 3, 1, 2, JSON_ARRAY('register_days', 'risk_score'), UNHEX(SHA2('draw.newcomer_guard:v1', 256)), NULL, 1)
ON DUPLICATE KEY UPDATE status = VALUES(status);

INSERT INTO eligibility_policy_rules
  (policy_id, policy_version, rule_id, expression, failure_code, sort_order, tenant_id)
VALUES
  (@newcomer_id, 1, 'days', 'facts.register_days <= 7', 'NOT_NEWCOMER', 0, 1),
  (@newcomer_id, 1, 'risk', 'facts.risk_score < 60', 'RISK_SCORE_HIGH', 1, 1)
ON DUPLICATE KEY UPDATE expression = VALUES(expression), failure_code = VALUES(failure_code);
