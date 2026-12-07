-- ============================================================
-- gacha_base - 资格与风控域
-- base-rpc 唯一写入方。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_base`;

SET FOREIGN_KEY_CHECKS = 0;



CREATE TABLE IF NOT EXISTS `eligibility_decision_logs` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `decision_no` varchar(64) NOT NULL COMMENT '决策单号："d_"+requestId 确定性派生',
  `scene` varchar(32) NOT NULL COMMENT '场景',
  `policy_no` varchar(64) NOT NULL DEFAULT '' COMMENT '评估所用策略单号',
  `user_id` bigint NOT NULL DEFAULT '0' COMMENT '用户ID',
  `box_id` bigint NOT NULL DEFAULT '0' COMMENT '宝箱ID',
  `result` tinyint NOT NULL COMMENT '结果：1 通过 0 拒绝',
  `matched_rule_id` bigint NOT NULL DEFAULT '0' COMMENT '拒绝时命中的规则ID',
  `reason` varchar(512) NOT NULL DEFAULT '' COMMENT '拒绝原因（中文，可透出）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_decision_no` (`tenant_id`, `decision_no`),
  KEY `idx_user` (`user_id`),
  KEY `idx_scene_result` (`scene`,`result`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='资格决策日志表（只追加不撤销）';

CREATE TABLE IF NOT EXISTS `eligibility_policies` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '政策ID（自增）',
  `policy_code` varchar(64) NOT NULL COMMENT '政策编码（uk，^[a-z][a-z0-9_.-]{1,63}$）',
  `name` varchar(128) NOT NULL COMMENT '政策名称',
  `current_version` bigint unsigned NOT NULL DEFAULT '0' COMMENT '生效版本（0=未发布）',
  `latest_version` bigint unsigned NOT NULL DEFAULT '0' COMMENT '最新版本号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_policy_code` (`tenant_id`, `policy_code`),
  KEY `idx_current_scene` (`current_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='条件政策头表';

CREATE TABLE IF NOT EXISTS `eligibility_policy_rules` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `policy_id` bigint unsigned NOT NULL COMMENT '政策ID',
  `policy_version` bigint unsigned NOT NULL COMMENT '版本号',
  `rule_id` varchar(64) NOT NULL COMMENT '规则ID（版本内唯一）',
  `expression` text NOT NULL COMMENT 'CEL 表达式（facts.xxx）',
  `failure_code` varchar(64) NOT NULL COMMENT '失败原因码（拒绝时透出）',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '规则顺序',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_policy_version_rule` (`tenant_id`, `policy_id`,`policy_version`,`rule_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='条件政策规则表（CEL）';

CREATE TABLE IF NOT EXISTS `eligibility_policy_versions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `policy_id` bigint unsigned NOT NULL COMMENT '政策ID',
  `version` bigint unsigned NOT NULL COMMENT '版本号（1 起递增）',
  `scene` tinyint unsigned NOT NULL COMMENT '场景：1 DISCOVER 2 VIEW 3 DRAW 4 BOOK',
  `status` tinyint unsigned NOT NULL COMMENT '状态：1 DRAFT 2 PUBLISHED 3 RETIRED',
  `combination` tinyint unsigned NOT NULL COMMENT '规则组合：1 ALL 2 ANY',
  `required_facts` json NOT NULL COMMENT '必需事实键数组（评估缺失即拒绝）',
  `config_hash` binary(32) NOT NULL COMMENT '内容哈希（发布 CAS 依据）',
  `published_at` datetime DEFAULT NULL COMMENT '发布时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_policy_version` (`tenant_id`, `policy_id`,`version`),
  UNIQUE KEY `uk_policy_hash` (`tenant_id`, `policy_id`,`config_hash`),
  KEY `idx_scene_status` (`scene`,`status`,`policy_id`,`version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='条件政策版本表';

CREATE TABLE IF NOT EXISTS `risk_case_events` (
  `event_id` varchar(64) NOT NULL COMMENT '事件ID（=console operation_id，uk 幂等）',
  `case_id` varchar(64) NOT NULL COMMENT '案件单号',
  `event_type` tinyint unsigned NOT NULL COMMENT '事件类型：1 OPENED 2 CLAIMED 3 RESOLVED 4 DISMISSED',
  `from_status` tinyint unsigned NOT NULL COMMENT '变更前状态',
  `to_status` tinyint unsigned NOT NULL COMMENT '变更后状态',
  `actor_id` bigint unsigned NOT NULL COMMENT '操作员ID',
  `resolution_code` varchar(64) NOT NULL DEFAULT '' COMMENT '处置码（RESOLVED/DISMISSED 事件）',
  `occurred_at` datetime NOT NULL COMMENT '发生时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`event_id`),
  KEY `idx_case` (`case_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控案件状态事件表（幂等重放）';

CREATE TABLE IF NOT EXISTS `risk_cases` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `case_no` varchar(64) NOT NULL COMMENT '案例单号："rk_"+requestId 确定性派生',
  `decision_id` varchar(64) NOT NULL DEFAULT '' COMMENT '关联决策ID（本仓风控无决策流水，置空）',
  `rule_no` varchar(64) NOT NULL COMMENT '命中规则单号',
  `scene` varchar(32) NOT NULL DEFAULT 'DRAW' COMMENT '场景',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `box_id` bigint NOT NULL DEFAULT '0' COMMENT '宝箱ID',
  `amount_fen` bigint NOT NULL DEFAULT '0' COMMENT '订单总额（分）',
  `risk_score` int NOT NULL DEFAULT '0' COMMENT '风险分（severity 映射：LOW 30/MEDIUM 60/HIGH 90）',
  `action` tinyint unsigned NOT NULL DEFAULT '3' COMMENT '决策动作：3 CHALLENGE（本仓案件全为挑战）',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '状态：1 OPEN 2 IN_REVIEW 3 RESOLVED 4 DISMISSED',
  `claimant` varchar(64) NOT NULL DEFAULT '' COMMENT '认领人',
  `assigned_actor_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '认领操作员ID（IN_REVIEW 起非 0）',
  `resolution_code` varchar(64) NOT NULL DEFAULT '' COMMENT '处置码（RESOLVED/DISMISSED 时非空）',
  `resolution` varchar(512) NOT NULL DEFAULT '' COMMENT '处置备注',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_case_no` (`tenant_id`, `case_no`),
  KEY `idx_status` (`status`),
  KEY `idx_user` (`user_id`),
  KEY `idx_tenant_created` (`tenant_id`,`created_at`,`case_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控案例表（只增不改，人工处置走 Claim/Resolve）';

CREATE TABLE IF NOT EXISTS `risk_rules` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `rule_no` varchar(64) NOT NULL COMMENT '规则单号',
  `scene` varchar(32) NOT NULL DEFAULT 'DRAW' COMMENT '适用场景',
  `fact_key` varchar(64) NOT NULL COMMENT '事实键：内置事实或调用方特征键',
  `op` varchar(16) NOT NULL COMMENT '比较符：eq/neq/gte/lte/in',
  `expected_value` varchar(64) NOT NULL COMMENT '期望值（in 用逗号分隔）',
  `severity` varchar(16) NOT NULL DEFAULT 'MEDIUM' COMMENT '严重级别：LOW/MEDIUM/HIGH',
  `action` tinyint unsigned NOT NULL DEFAULT '3' COMMENT '决策动作：1 ALLOW 2 OBSERVE 3 CHALLENGE 4 LIMIT 5 REVIEW 6 DENY',
  `enabled` tinyint NOT NULL DEFAULT '1' COMMENT '是否启用：1 是 0 否',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_rule_no` (`tenant_id`, `rule_no`),
  KEY `idx_scene_enabled` (`scene`,`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控规则表';


CREATE TABLE IF NOT EXISTS `risk_policy_versions` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `policy_id` varchar(64) NOT NULL COMMENT '策略ID',
  `version` int unsigned NOT NULL COMMENT '策略版本',
  `scene_code` varchar(64) NOT NULL COMMENT '场景编码，* 表示全局',
  `status` tinyint unsigned NOT NULL COMMENT '状态：1 DRAFT 2 PRIMARY 3 SHADOW 4 CANARY',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `published_at` datetime DEFAULT NULL COMMENT '发布时间',
  PRIMARY KEY (`tenant_id`,`policy_id`,`version`),
  KEY `idx_tenant_scene_status` (`tenant_id`,`scene_code`,`status`,`version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控候选策略版本';


CREATE TABLE IF NOT EXISTS `risk_policy_rules` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `policy_id` varchar(64) NOT NULL COMMENT '策略ID',
  `policy_version` int unsigned NOT NULL COMMENT '策略版本',
  `rule_id` varchar(64) NOT NULL COMMENT '规则ID',
  `feature_key` varchar(64) NOT NULL COMMENT '数值特征键',
  `minimum_value` bigint NOT NULL COMMENT '命中阈值（>=）',
  `action` tinyint unsigned NOT NULL COMMENT '决策动作',
  `risk_score` int NOT NULL COMMENT '风险分',
  `reason_code` varchar(64) NOT NULL COMMENT '原因码',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  PRIMARY KEY (`tenant_id`,`policy_id`,`policy_version`,`rule_id`),
  KEY `idx_tenant_policy_order` (`tenant_id`,`policy_id`,`policy_version`,`sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控候选策略规则';


CREATE TABLE IF NOT EXISTS `risk_canary_config` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `scene_code` varchar(64) NOT NULL COMMENT '场景编码，* 表示全局',
  `policy_id` varchar(64) NOT NULL COMMENT '候选策略ID',
  `policy_version` int unsigned NOT NULL COMMENT '候选策略版本',
  `percentage_basis_points` smallint unsigned NOT NULL DEFAULT '0' COMMENT '灰度比例（万分比）',
  `salt` varchar(64) NOT NULL COMMENT '稳定分桶盐',
  `enabled` tinyint NOT NULL DEFAULT '0' COMMENT '是否启用',
  `revision` bigint unsigned NOT NULL DEFAULT '1' COMMENT '配置版本',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`scene_code`),
  CONSTRAINT `chk_risk_canary_percentage` CHECK (`percentage_basis_points` <= 10000)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控灰度策略配置';


CREATE TABLE IF NOT EXISTS `risk_shadow_config` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `scene_code` varchar(64) NOT NULL COMMENT '场景编码，* 表示全局',
  `policy_id` varchar(64) NOT NULL COMMENT '影子策略ID',
  `policy_version` int unsigned NOT NULL COMMENT '影子策略版本',
  `enabled` tinyint NOT NULL DEFAULT '0' COMMENT '是否启用',
  `revision` bigint unsigned NOT NULL DEFAULT '1' COMMENT '配置版本',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`scene_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控影子策略配置';


CREATE TABLE IF NOT EXISTS `risk_decision_logs` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `decision_id` varchar(64) NOT NULL COMMENT '决策ID',
  `request_id` varchar(64) NOT NULL COMMENT '业务请求ID',
  `request_hash` char(64) NOT NULL COMMENT '请求参数 SHA-256',
  `scene_code` varchar(64) NOT NULL COMMENT '场景编码',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `device_id` bigint NOT NULL DEFAULT '0' COMMENT '设备ID',
  `action` tinyint unsigned NOT NULL COMMENT '决策动作',
  `risk_score` int NOT NULL COMMENT '风险分',
  `reason_codes` json NOT NULL COMMENT '原因码列表',
  `policy_id` varchar(64) NOT NULL COMMENT '实际生效策略ID',
  `policy_version` int unsigned NOT NULL COMMENT '实际生效策略版本',
  `decision_blob` json NOT NULL COMMENT '最终决策快照',
  `canary_blob` json DEFAULT NULL COMMENT '灰度策略对比快照',
  `shadow_blob` json DEFAULT NULL COMMENT '影子策略对比快照',
  `decided_at` datetime(3) NOT NULL COMMENT '决策时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_decision` (`tenant_id`,`decision_id`),
  KEY `idx_tenant_user_time` (`tenant_id`,`user_id`,`decided_at`,`id`),
  KEY `idx_tenant_device_time` (`tenant_id`,`device_id`,`decided_at`,`id`),
  KEY `idx_tenant_id` (`tenant_id`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='风控决策流水';


CREATE TABLE IF NOT EXISTS `eligibility_user_facts` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `fact_key` varchar(64) NOT NULL COMMENT '事实键',
  `value_type` tinyint NOT NULL COMMENT '值类型：1 INT 2 STRING 3 BOOL',
  `int_value` bigint NOT NULL DEFAULT '0' COMMENT '整数值',
  `string_value` varchar(255) NOT NULL DEFAULT '' COMMENT '字符串值',
  `bool_value` tinyint NOT NULL DEFAULT '0' COMMENT '布尔值',
  `version` bigint unsigned NOT NULL DEFAULT '0' COMMENT '事实版本',
  `expires_at` datetime(3) NOT NULL COMMENT '过期时间',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`tenant_id`,`user_id`,`fact_key`),
  KEY `idx_tenant_expires` (`tenant_id`,`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='资格用户事实快照';

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================================
-- 种子数据（幂等；按里程碑序归并）
-- ============================================================

-- 种子：与 server_v2 默认风控规则等价的三条规则。
-- 客户端通过 riskNumericFeatures 传入同名特征；未传特征时规则自动跳过。
INSERT IGNORE INTO `risk_rules`
  (`rule_no`, `scene`, `fact_key`, `op`, `expected_value`, `severity`, `action`, `enabled`, `tenant_id`)
VALUES
  ('device.integrity_failures', 'DRAW', 'device.integrity_failures', 'gte', '1', '60', 3, 1, 1),
  ('device.registration_count_24h', 'DRAW', 'device.registration_count_24h', 'gte', '5', '75', 4, 1, 1),
  ('payment.chargeback_count', 'DRAW', 'payment.chargeback_count', 'gte', '1', '90', 5, 1, 1);

-- 种子：四个场景各一条已发布空规则策略（无条件放行）；空规则列表即放行


-- 种子版本：config_hash 为占位 32 字节（发布 CAS 只比对同版本行存储值；console 新建版本由 Go 端
-- 按 proto Deterministic marshal 计算真实哈希，种子永不经 CreateRevision 修订，无需与 Go 算法一致）








