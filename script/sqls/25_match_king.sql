-- 对对碰吉王：按赏池累计抽数，抽中指定赏品成为吉王；
-- 新旧吉王之间的抽数构成上一任吉王的收益区间，收益以 0.01 吉祥值为单位精确记账。
SET NAMES utf8mb4;
USE gacha_play;

CREATE TABLE IF NOT EXISTS `match_king_states` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `pool_version` int NOT NULL COMMENT '赏池版本',
  `draw_seq` bigint NOT NULL DEFAULT '0' COMMENT '赏池累计完成抽数',
  `king_user_id` bigint NOT NULL DEFAULT '0' COMMENT '当前吉王用户ID，0=暂无',
  `king_session_id` bigint NOT NULL DEFAULT '0' COMMENT '当前吉王中奖会话ID',
  `king_start_draw` bigint NOT NULL DEFAULT '0' COMMENT '当前吉王中奖抽数',
  `king_started_at` datetime DEFAULT NULL COMMENT '当前吉王开始时间',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '版本号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`pool_id`,`pool_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰吉王状态';

CREATE TABLE IF NOT EXISTS `match_king_reigns` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `pool_version` int NOT NULL COMMENT '赏池版本',
  `user_id` bigint NOT NULL COMMENT '吉王用户ID',
  `session_id` bigint NOT NULL COMMENT '中奖会话ID',
  `start_draw` bigint NOT NULL COMMENT '成为吉王的抽数',
  `end_draw` bigint NOT NULL DEFAULT '0' COMMENT '被替换的抽数',
  `draw_count` bigint NOT NULL DEFAULT '0' COMMENT '收益区间抽数',
  `reward_per_draw_centi` bigint NOT NULL DEFAULT '139' COMMENT '每抽奖励（0.01吉祥值）',
  `reward_centi_points` bigint NOT NULL DEFAULT '0' COMMENT '该任期收益（0.01吉祥值）',
  `credited_points` bigint NOT NULL DEFAULT '0' COMMENT '实际入账吉祥值（整数）',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 当前吉王 1 已结算',
  `reward_status` tinyint NOT NULL DEFAULT '0' COMMENT '0 待发放 1 已发放 2 发放失败',
  `started_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `ended_at` datetime DEFAULT NULL COMMENT '结束时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_match_king_reign_session` (`session_id`),
  KEY `idx_match_king_reign_pool` (`tenant_id`,`pool_id`,`start_draw`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰吉王任期';

CREATE TABLE IF NOT EXISTS `match_king_reward_carry` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `remainder_centi` bigint NOT NULL DEFAULT '0' COMMENT '吉祥值小数进位余额（0.01吉祥值）',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '版本号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰吉王收益进位余额';

UPDATE match_pools
SET config_json = JSON_SET(
        JSON_REMOVE(config_json, '$.championMinTotalPairs', '$.championShareBps'),
        '$.kingPrizeTotalPairCount', COALESCE(JSON_EXTRACT(config_json, '$.kingPrizeTotalPairCount'), 0),
        '$.kingRewardCentiPoints', COALESCE(JSON_EXTRACT(config_json, '$.kingRewardCentiPoints'), 139)
    ),
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010;

SELECT id, name,
       JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.kingPrizeTotalPairCount')) AS king_prize_total_pair_count,
       JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.kingRewardCentiPoints')) AS king_reward_centi_points
FROM match_pools
WHERE tenant_id = 1 AND id BETWEEN 3000001 AND 3000010
ORDER BY id;
