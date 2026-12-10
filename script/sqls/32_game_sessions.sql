-- 通用玩法会话：新增玩法优先使用这张表，现有吉祥赏/无限赏/对对碰可逐步适配。
-- 玩法自己的业务状态放在 state_blob，公共字段只保留查询、并发控制和后台展示所需信息。
SET NAMES utf8mb4;
USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `game_sessions` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '会话ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `mode` varchar(32) NOT NULL COMMENT '玩法模式',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `state` int NOT NULL COMMENT '玩法状态',
  `state_blob` mediumtext NOT NULL COMMENT '玩法状态快照 JSON',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '乐观锁版本',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_game_session_request` (`tenant_id`,`mode`,`request_id`),
  KEY `idx_game_session_user` (`tenant_id`,`user_id`,`created_at`),
  KEY `idx_game_session_pool_state` (`tenant_id`,`pool_id`,`state`),
  KEY `idx_game_session_mode_state` (`tenant_id`,`mode`,`state`,`updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='通用玩法会话';
