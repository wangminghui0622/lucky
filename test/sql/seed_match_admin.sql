-- 对对碰管理后台展示数据（幂等，tenant_id=1）
SET NAMES utf8mb4;

INSERT INTO gacha_play.match_global_rules
  (tenant_id, name, pair_probability_mode, initial_hand_count, pair_size, replenish_count,
   second_destiny_enabled, destiny_double_enabled, destiny_income, double_destiny_buff,
   destiny_replenish_cost, resume_enabled, host_mode_enabled, host_min_pairs, host_share_bps,
   revenue_base, ledger_type, status)
VALUES
  (1, '默认全局规则', 0, 9, 2, 1, 1, 1, 1, 1, 1, 1, 1, 14, 50, 1, 0, 1)
ON DUPLICATE KEY UPDATE
  name=VALUES(name), pair_probability_mode=VALUES(pair_probability_mode),
  initial_hand_count=VALUES(initial_hand_count), pair_size=VALUES(pair_size),
  replenish_count=VALUES(replenish_count), second_destiny_enabled=VALUES(second_destiny_enabled),
  destiny_double_enabled=VALUES(destiny_double_enabled), destiny_income=VALUES(destiny_income),
  double_destiny_buff=VALUES(double_destiny_buff), destiny_replenish_cost=VALUES(destiny_replenish_cost),
  resume_enabled=VALUES(resume_enabled), host_mode_enabled=VALUES(host_mode_enabled),
  host_min_pairs=VALUES(host_min_pairs), host_share_bps=VALUES(host_share_bps),
  revenue_base=VALUES(revenue_base), ledger_type=VALUES(ledger_type), status=VALUES(status);

INSERT INTO gacha_play.match_deck_templates
  (tenant_id, name, status, total_cards, weight, config_json)
SELECT 1, '默认卡组', 1, 54, 0, JSON_OBJECT()
WHERE NOT EXISTS (
  SELECT 1 FROM gacha_play.match_deck_templates WHERE tenant_id=1 AND name='默认卡组'
);

INSERT INTO gacha_play.match_deck_templates
  (tenant_id, name, status, total_cards, weight, config_json)
SELECT 1, '稀有卡组', 1, 54, 20, JSON_OBJECT('strategy', 'rare')
WHERE NOT EXISTS (
  SELECT 1 FROM gacha_play.match_deck_templates WHERE tenant_id=1 AND name='稀有卡组'
);
