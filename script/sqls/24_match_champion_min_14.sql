-- 历史迁移：旧冠军模型的最低总碰数配置。
-- 新环境请以 25_match_king.sql / 27_match_king_config_numbers.sql / 28_match_king_state_by_pool.sql 为准；
-- 本文件保留用于已执行过旧迁移的环境。
SET NAMES utf8mb4;
USE gacha_play;

START TRANSACTION;

UPDATE match_pools
SET config_json = JSON_SET(config_json, '$.championMinTotalPairs', 14),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010;

UPDATE match_global_rules
SET host_min_pairs = 14,
    updated_at = NOW()
WHERE tenant_id = 1;

COMMIT;

SELECT id, name,
       JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.championMinTotalPairs')) AS champion_min_total_pairs,
       JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.championShareBps')) AS champion_share_bps
FROM match_pools
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010
ORDER BY id;
