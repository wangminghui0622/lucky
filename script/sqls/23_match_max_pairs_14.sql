-- 对对碰真实奖池：每回合最大碰数统一为 14，奖档重排为 0/3/6/9/12/14。
-- 现有牌局会话保留创建时的规则快照，新会话按本脚本后的配置生效。
SET NAMES utf8mb4;
USE gacha_play;

START TRANSACTION;

UPDATE match_pools
SET max_pair_count = 14,
    rounds_per_purchase = 1,
    config_json = JSON_SET(config_json, '$.maxPairCount', 14, '$.roundsPerPurchase', 1),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010;

-- 先临时偏移，避免更新过程中命中 uk_pool_pair(pool_id, total_pair_count)。
UPDATE match_prizes
SET total_pair_count = total_pair_count + 100
WHERE tenant_id = 1 AND pool_id BETWEEN 3000001 AND 3000010;

UPDATE match_prizes
SET total_pair_count = CASE prize_index
        WHEN 1 THEN 0
        WHEN 2 THEN 3
        WHEN 3 THEN 6
        WHEN 4 THEN 9
        WHEN 5 THEN 12
        WHEN 6 THEN 14
        ELSE total_pair_count - 100
    END,
    updated_at = NOW()
WHERE tenant_id = 1 AND pool_id BETWEEN 3000001 AND 3000010;

COMMIT;

SELECT 'pools' AS section, id, name, max_pair_count, rounds_per_purchase, version
FROM match_pools
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010
ORDER BY id;

SELECT 'tiers' AS section, pool_id, MIN(total_pair_count) AS min_tier, MAX(total_pair_count) AS max_tier,
       COUNT(*) AS prize_count, SUM(prize_kind = 0) AS none_count
FROM match_prizes
WHERE tenant_id = 1 AND pool_id BETWEEN 3000001 AND 3000010
GROUP BY pool_id
ORDER BY pool_id;

SELECT 'sample' AS section, pool_id, prize_index, total_pair_count, name, grade, prize_kind, sku_id
FROM match_prizes
WHERE tenant_id = 1 AND pool_id = 3000001
ORDER BY total_pair_count;
