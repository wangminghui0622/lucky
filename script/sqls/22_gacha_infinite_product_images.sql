-- 吉祥赏 1000001..1000010 与无限赏 2000001..2000010 的商品奖与图片示例：
-- 全部奖档改为商品奖（prize_kind=4），复用 800000016..800000031 的商品图与 SKU；不改变权重/库存。

SET NAMES utf8mb4;
USE gacha_play;

START TRANSACTION;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000001 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000024
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000002 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000025
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000003 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000026
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000004 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000027
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000005 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000028
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000006 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000029
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000007 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000030
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000008 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000031
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000009 AND x.prize_index = 12;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 1;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 2;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 3;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 4;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 5;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 6;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 7;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 8;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 9;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 10;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 11;

UPDATE gashapon_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 1000010 AND x.prize_index = 12;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000024
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000025
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000026
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000001 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000024
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000025
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000026
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000027
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000002 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000025
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000026
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000027
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000028
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000003 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000026
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000027
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000028
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000029
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000004 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000027
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000028
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000029
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000030
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000005 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000021
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000028
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000029
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000030
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000031
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000006 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000022
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000029
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000030
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000031
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000007 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000016
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000030
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000031
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000024
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000008 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000017
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000031
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000024
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000025
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000009 AND x.prize_index = 7;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000018
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 1;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000019
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 2;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000020
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 3;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000023
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 4;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000024
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 5;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000025
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 6;

UPDATE infinite_prizes x
JOIN gacha_catalog.products p ON p.tenant_id = 1 AND p.id = 800000026
JOIN (
  SELECT product_id, MIN(id) AS sku_id
  FROM gacha_catalog.skus
  WHERE tenant_id = 1
  GROUP BY product_id
) s ON s.product_id = p.id
SET x.name = LEFT(p.title, 64),
    x.prize_kind = 4,
    x.cash_fen = 0,
    x.points_amount = 0,
    x.coupon_template_no = '',
    x.sku_id = s.sku_id,
    x.image_url = p.cover_url,
    x.updated_at = NOW()
WHERE x.tenant_id = 1 AND x.pool_id = 2000010 AND x.prize_index = 7;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-01.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000001;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-02.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000002;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-03.jpg'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000003;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-04.jpg'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000004;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-05.jpg'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000005;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-06.jpg'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000006;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-07.jpg'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000007;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-08.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000008;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-09.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000009;

UPDATE gashapon_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-10.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 1000010;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-11.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000001;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-12.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000002;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-13.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000003;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-14.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000004;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-15.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000005;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-16.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000006;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-11.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000007;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-12.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000008;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-13.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000009;

UPDATE infinite_pools
SET config_json = JSON_SET(config_json, '$.coverImage', 'http://192.168.197.128:9321/console/v2/api/uploads/product-14.png'),
    updated_at = NOW()
WHERE tenant_id = 1 AND id = 2000010;

COMMIT;

SELECT 'gashapon' AS section, pool_id, COUNT(*) AS prizes,
       SUM(prize_kind = 4) AS goods, SUM(image_url <> '') AS with_image
FROM gashapon_prizes WHERE tenant_id = 1 AND pool_id BETWEEN 1000001 AND 1000010
GROUP BY pool_id ORDER BY pool_id;

SELECT 'infinite' AS section, pool_id, COUNT(*) AS prizes,
       SUM(prize_kind = 4) AS goods, SUM(image_url <> '') AS with_image
FROM infinite_prizes WHERE tenant_id = 1 AND pool_id BETWEEN 2000001 AND 2000010
GROUP BY pool_id ORDER BY pool_id;

SELECT 'sample_gashapon' AS section, pool_id, prize_index, name, grade, prize_kind, sku_id, image_url
FROM gashapon_prizes WHERE tenant_id = 1 AND pool_id = 1000001 ORDER BY prize_index;

SELECT 'sample_infinite' AS section, pool_id, prize_index, name, grade, prize_kind, sku_id, image_url
FROM infinite_prizes WHERE tenant_id = 1 AND pool_id = 2000001 ORDER BY prize_index;
