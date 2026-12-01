-- 展示数据：把测试命名收敛成可展示的赏池，并补充对对碰赏池
UPDATE gacha_play.gashapon_pools SET name='M1 千抽大赏' WHERE id=1000001;
UPDATE gacha_play.gashapon_pools SET name='现金好运池' WHERE id=1000002;
UPDATE gacha_play.gashapon_pools SET name='夏日限定吉赏' WHERE id=1000062;
UPDATE gacha_play.gashapon_pools SET name='吉赏草稿' WHERE id=1000063;

UPDATE gacha_play.infinite_pools SET name='DIOR 圣诞限定' WHERE id=2000002;
UPDATE gacha_play.infinite_pools SET name='全档位赏池' WHERE id=2000003;
UPDATE gacha_play.infinite_pools SET name='欧气积分池' WHERE id=2000004;
UPDATE gacha_play.infinite_pools SET name='夏日限定无限赏' WHERE id=2000033;

UPDATE gacha_play.match_pools SET name='吉运对对碰' WHERE id=3000001;

UPDATE gacha_play.box_templates SET name='欧气宝箱' WHERE id=9907;
UPDATE gacha_play.box_templates SET name='MEGA 联名宝箱' WHERE id=9908;
UPDATE gacha_play.box_templates SET name='夏日宝箱' WHERE id=9910;
UPDATE gacha_play.infinite_prizes SET name='MEGA 联名宝箱' WHERE id=45;

INSERT INTO gacha_play.match_pools
  (id, tenant_id, name, status, price_fen, rounds_per_purchase, max_pair_count, config_json, version, published_at)
VALUES
  (3000002, 1, '欧气对对碰', 1, 100, 1, 3, '{"secondDestinyEnabled":false,"deckStrategy":0}', 1, NOW()),
  (3000003, 1, '十连对对碰', 1, 300, 3, 3, '{"secondDestinyEnabled":false,"deckStrategy":0}', 1, NOW())
ON DUPLICATE KEY UPDATE
  name=VALUES(name), status=VALUES(status), price_fen=VALUES(price_fen),
  rounds_per_purchase=VALUES(rounds_per_purchase), max_pair_count=VALUES(max_pair_count),
  config_json=VALUES(config_json), published_at=VALUES(published_at);

INSERT INTO gacha_play.match_prizes
  (tenant_id, pool_id, prize_index, total_pair_count, name, grade, prize_kind, cash_fen, points_amount, coupon_template_no, sku_id)
VALUES
  (1, 3000002, 1, 0, '谢谢参与', 'N', 0, 0, 0, '', 0),
  (1, 3000002, 2, 1, '50 积分', 'C', 2, 0, 50, '', 0),
  (1, 3000002, 3, 2, '1 元现金', 'B', 1, 100, 0, '', 0),
  (1, 3000002, 4, 3, '8 元现金', 'A', 1, 800, 0, '', 0),
  (1, 3000003, 1, 0, '谢谢参与', 'N', 0, 0, 0, '', 0),
  (1, 3000003, 2, 1, '20 积分', 'E', 2, 0, 20, '', 0),
  (1, 3000003, 3, 2, '50 积分', 'E', 2, 0, 50, '', 0),
  (1, 3000003, 4, 3, '80 积分', 'D', 2, 0, 80, '', 0),
  (1, 3000003, 5, 4, '1 元现金', 'D', 1, 100, 0, '', 0),
  (1, 3000003, 6, 5, '120 积分', 'C', 2, 0, 120, '', 0),
  (1, 3000003, 7, 6, '3 元现金', 'C', 1, 300, 0, '', 0),
  (1, 3000003, 8, 7, '5 元现金', 'B', 1, 500, 0, '', 0),
  (1, 3000003, 9, 8, '8 元现金', 'A', 1, 800, 0, '', 0),
  (1, 3000003, 10, 9, '10 元现金', 'S', 1, 1000, 0, '', 0)
ON DUPLICATE KEY UPDATE
  total_pair_count=VALUES(total_pair_count), name=VALUES(name), grade=VALUES(grade),
  prize_kind=VALUES(prize_kind), cash_fen=VALUES(cash_fen), points_amount=VALUES(points_amount);
