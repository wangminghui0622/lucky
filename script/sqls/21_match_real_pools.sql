-- 对对碰真实奖池示例：10 个赏池，0..14 碰全部为商品奖，不含谢谢参与。
-- 依赖商品 800000016..800000031 及其封面图已存在；会补齐缺失 SKU。

SET NAMES utf8mb4;
USE gacha_play;

START TRANSACTION;

INSERT INTO gacha_catalog.skus
  (tenant_id, product_id, sku_code, title, status, fulfillment_mode, sale_amount_minor, reference_amount_minor, currency, external_code, version)
SELECT 1, p.id, CONCAT('MM-', p.id), p.title, 2, 1,
       CASE WHEN p.id <= 800000022 THEN 12900 ELSE 2900 END,
       CASE WHEN p.id <= 800000022 THEN 15900 ELSE 3900 END,
       'CNY', '', 1
FROM gacha_catalog.products p
WHERE p.tenant_id = 1 AND p.id BETWEEN 800000016 AND 800000031
  AND NOT EXISTS (
    SELECT 1 FROM gacha_catalog.skus s WHERE s.tenant_id = 1 AND s.product_id = p.id
  );

DROP TEMPORARY TABLE IF EXISTS tmp_mm_mapping;
CREATE TEMPORARY TABLE tmp_mm_mapping (
  pool_id BIGINT NOT NULL,
  tier INT NOT NULL,
  product_id BIGINT NOT NULL,
  PRIMARY KEY (pool_id, tier)
);

INSERT INTO tmp_mm_mapping (pool_id, tier, product_id) VALUES
(3000001, 0, 800000031),
(3000001, 1, 800000029),
(3000001, 2, 800000027),
(3000001, 3, 800000022),
(3000001, 4, 800000019),
(3000001, 5, 800000016),
(3000002, 0, 800000030),
(3000002, 1, 800000028),
(3000002, 2, 800000026),
(3000002, 3, 800000021),
(3000002, 4, 800000018),
(3000002, 5, 800000017),
(3000003, 0, 800000029),
(3000003, 1, 800000031),
(3000003, 2, 800000025),
(3000003, 3, 800000020),
(3000003, 4, 800000017),
(3000003, 5, 800000016),
(3000004, 0, 800000028),
(3000004, 1, 800000030),
(3000004, 2, 800000024),
(3000004, 3, 800000019),
(3000004, 4, 800000022),
(3000004, 5, 800000018),
(3000005, 0, 800000027),
(3000005, 1, 800000026),
(3000005, 2, 800000023),
(3000005, 3, 800000018),
(3000005, 4, 800000021),
(3000005, 5, 800000020),
(3000006, 0, 800000026),
(3000006, 1, 800000025),
(3000006, 2, 800000031),
(3000006, 3, 800000017),
(3000006, 4, 800000020),
(3000006, 5, 800000019),
(3000007, 0, 800000025),
(3000007, 1, 800000024),
(3000007, 2, 800000030),
(3000007, 3, 800000016),
(3000007, 4, 800000019),
(3000007, 5, 800000022),
(3000008, 0, 800000024),
(3000008, 1, 800000023),
(3000008, 2, 800000029),
(3000008, 3, 800000022),
(3000008, 4, 800000018),
(3000008, 5, 800000021),
(3000009, 0, 800000023),
(3000009, 1, 800000031),
(3000009, 2, 800000028),
(3000009, 3, 800000021),
(3000009, 4, 800000017),
(3000009, 5, 800000020),
(3000010, 0, 800000031),
(3000010, 1, 800000030),
(3000010, 2, 800000027),
(3000010, 3, 800000020),
(3000010, 4, 800000016),
(3000010, 5, 800000018);

DELETE FROM match_prizes
WHERE tenant_id = 1 AND pool_id BETWEEN 3000001 AND 3000010;

INSERT INTO match_prizes
  (tenant_id, pool_id, prize_index, total_pair_count, quantity, remaining, name, grade, prize_kind,
   cash_fen, points_amount, coupon_template_no, sku_id, image_url, created_at, updated_at)
SELECT 1,
       m.pool_id,
       m.tier + 1,
       CASE m.tier WHEN 0 THEN 0 WHEN 1 THEN 3 WHEN 2 THEN 6 WHEN 3 THEN 9 WHEN 4 THEN 12 ELSE 14 END,
       CASE m.tier WHEN 0 THEN 500 WHEN 1 THEN 300 WHEN 2 THEN 150 WHEN 3 THEN 50 WHEN 4 THEN 10 ELSE 3 END,
       CASE m.tier WHEN 0 THEN 500 WHEN 1 THEN 300 WHEN 2 THEN 150 WHEN 3 THEN 50 WHEN 4 THEN 10 ELSE 3 END,
       LEFT(p.title, 64),
       CASE m.tier WHEN 0 THEN 'N' WHEN 1 THEN 'E' WHEN 2 THEN 'D' WHEN 3 THEN 'C' WHEN 4 THEN 'B' ELSE 'A' END,
       4,
       0,
       0,
       '',
       s.sku_id,
       p.cover_url,
       NOW(),
       NOW()
FROM tmp_mm_mapping m
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = m.product_id
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = m.product_id
ORDER BY m.pool_id, m.tier;

UPDATE match_pools
SET name = '欧气翻牌',
    price_fen = 1000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-01.png'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000001;

UPDATE match_pools
SET name = '星愿配对',
    price_fen = 1000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-02.png'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000002;

UPDATE match_pools
SET name = '甜蜜碰碰',
    price_fen = 2000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-03.jpg'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000003;

UPDATE match_pools
SET name = '潮玩连连看',
    price_fen = 2000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-04.jpg'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000004;

UPDATE match_pools
SET name = '幸运对对碰',
    price_fen = 3000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-05.jpg'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000005;

UPDATE match_pools
SET name = '吉运翻翻乐',
    price_fen = 3000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-06.jpg'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000006;

UPDATE match_pools
SET name = '盲盒派对',
    price_fen = 5000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-07.jpg'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000007;

UPDATE match_pools
SET name = '好运成双',
    price_fen = 5000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-08.png'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000008;

UPDATE match_pools
SET name = '惊喜配对',
    price_fen = 1000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-09.png'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000009;

UPDATE match_pools
SET name = '限定收藏',
    price_fen = 2000,
    max_pair_count = 14,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1, '$.kingPrizeTotalPairCount', 0, '$.kingRewardCentiPoints', 139, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-10.png'),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 3000010;

COMMIT;

SELECT 'pools' AS section, id, name, price_fen,
       JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.coverImage')) AS cover
FROM match_pools WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010 ORDER BY id;

SELECT 'tiers' AS section, pool_id, COUNT(*) AS prize_count,
       MIN(total_pair_count) AS min_tier, MAX(total_pair_count) AS max_tier,
       SUM(prize_kind = 0) AS none_count
FROM match_prizes WHERE tenant_id = 1 AND pool_id BETWEEN 3000001 AND 3000010
GROUP BY pool_id ORDER BY pool_id;

SELECT 'sample' AS section, pool_id, prize_index, total_pair_count, name, grade, prize_kind, sku_id, image_url
FROM match_prizes WHERE tenant_id = 1 AND pool_id = 3000001 ORDER BY total_pair_count;
