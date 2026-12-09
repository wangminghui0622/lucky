-- 吉王配置统一存为 JSON 数字，避免后台表单/迁移把数值写成字符串。
SET NAMES utf8mb4;
USE gacha_play;

UPDATE match_pools
SET config_json = JSON_SET(
        config_json,
        '$.kingPrizeTotalPairCount',
        CAST(JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.kingPrizeTotalPairCount')) AS UNSIGNED),
        '$.kingRewardCentiPoints',
        CAST(JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.kingRewardCentiPoints')) AS UNSIGNED)
    ),
    updated_at = NOW()
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010
  AND JSON_EXTRACT(config_json, '$.kingRewardCentiPoints') IS NOT NULL;

SELECT id,
       JSON_TYPE(JSON_EXTRACT(config_json, '$.kingPrizeTotalPairCount')) AS king_prize_type,
       JSON_TYPE(JSON_EXTRACT(config_json, '$.kingRewardCentiPoints')) AS king_reward_type
FROM match_pools
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010
ORDER BY id;
