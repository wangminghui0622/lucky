-- 通用玩法会话状态迁移历史，供后台审计和卡单排查。
SET NAMES utf8mb4;
USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `game_session_transitions` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `mode` varchar(32) NOT NULL COMMENT '玩法模式',
  `session_id` bigint NOT NULL COMMENT '会话ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `from_state` int NOT NULL COMMENT '原状态',
  `to_state` int NOT NULL COMMENT '新状态',
  `event` varchar(64) NOT NULL DEFAULT '' COMMENT '触发事件',
  `actor` varchar(64) NOT NULL DEFAULT '' COMMENT '操作者',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_game_session_transition_session` (`tenant_id`,`mode`,`session_id`,`created_at`),
  KEY `idx_game_session_transition_request` (`tenant_id`,`request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='通用玩法会话状态迁移历史';
