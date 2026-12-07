-- ============================================================
-- gacha_ops - 运营域
-- ops-rpc 唯一写入方。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_ops`;

SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `console_accounts` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `username` varchar(64) NOT NULL COMMENT '登录用户名',
  `password_hash` varchar(255) NOT NULL COMMENT 'bcrypt 密码哈希',
  `display_name` varchar(128) NOT NULL DEFAULT '' COMMENT '显示名称',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '1 启用 / 2 停用',
  `role_version` bigint unsigned NOT NULL DEFAULT '1' COMMENT '主体角色乐观锁版本（PutPrincipalRoles 用）',
  `totp_secret` varchar(64) NOT NULL DEFAULT '' COMMENT '空=未绑定 TOTP',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_username` (`tenant_id`,`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='控制台账号';

CREATE TABLE IF NOT EXISTS `console_sessions` (
  `jti` varchar(64) NOT NULL COMMENT 'JWT 唯一标识（主键）',
  `family_id` varchar(64) NOT NULL COMMENT 'refresh 旋转家族，泄露时整族吊销',
  `account_id` bigint unsigned NOT NULL COMMENT '控制台账号ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `refresh_hash` char(64) NOT NULL COMMENT 'SHA256(refresh_token) 十六进制',
  `previous_refresh_hash` char(64) NOT NULL DEFAULT '' COMMENT '上一枚 refresh 哈希（重放已刷新令牌 → 家族吊销）',
  `fingerprint_hash` char(64) NOT NULL COMMENT 'SHA256(client_fingerprint) 十六进制',
  `expires_at` datetime NOT NULL COMMENT '过期时间',
  `revoked_at` datetime DEFAULT NULL COMMENT '吊销时间（未吊销 NULL）',
  `compromised` tinyint NOT NULL DEFAULT '0' COMMENT '是否已泄露：1 是 / 0 否',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`jti`),
  UNIQUE KEY `uk_refresh_hash` (`tenant_id`, `refresh_hash`),
  KEY `idx_account` (`account_id`),
  KEY `idx_family` (`family_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='控制台会话（access=JWT jti / refresh=SHA256 存储）';

CREATE TABLE IF NOT EXISTS `console_user_tabs` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `account_id` bigint unsigned NOT NULL COMMENT '控制台账号ID',
  `tabs_json` text NOT NULL COMMENT '页签数组 JSON：[{path,titleKey}]',
  `active_path` varchar(512) NOT NULL DEFAULT '' COMMENT '当前激活页签路径',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`tenant_id`,`account_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='控制台账号页签';

CREATE TABLE IF NOT EXISTS `ops_audit_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `account_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '操作账号ID',
  `operation_id` varchar(128) NOT NULL COMMENT '操作目录ID',
  `resource` varchar(64) NOT NULL COMMENT '资源标识',
  `action` varchar(64) NOT NULL COMMENT '动作',
  `target_id` varchar(64) NOT NULL DEFAULT '' COMMENT '操作对象ID',
  `request_id` varchar(64) NOT NULL DEFAULT '' COMMENT '请求ID',
  `detail_json` text NOT NULL COMMENT '操作详情 JSON',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  KEY `idx_created` (`created_at`),
  KEY `idx_account` (`account_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='管理操作审计日志';

CREATE TABLE IF NOT EXISTS `principal_roles` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `account_id` bigint unsigned NOT NULL COMMENT '控制台账号ID',
  `role_id` bigint unsigned NOT NULL COMMENT '角色ID',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '绑定时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account_role` (`tenant_id`, `account_id`,`role_id`),
  KEY `idx_role` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='主体角色绑定';

CREATE TABLE IF NOT EXISTS `reporting_dashboard` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '看板 id',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `dashboard_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '看板编码（租户内唯一）',
  `title` varchar(128) NOT NULL COMMENT '标题',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '1 DRAFT / 2 PUBLISHED / 3 ARCHIVED',
  `version` bigint unsigned NOT NULL DEFAULT '1' COMMENT '乐观锁版本（保存/发布均 +1）',
  `created_at` datetime(3) NOT NULL COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  `published_at` datetime(3) DEFAULT NULL COMMENT '发布时间（未发布 NULL）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_reporting_dashboard_code` (`tenant_id`,`dashboard_code`),
  KEY `idx_reporting_dashboard_tenant_status` (`tenant_id`,`status`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='报表看板（保存全量替换 widgets）';

CREATE TABLE IF NOT EXISTS `reporting_dashboard_widget` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'widget id',
  `dashboard_id` bigint unsigned NOT NULL COMMENT '看板 id',
  `widget_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT 'widget 编码（看板内唯一）',
  `title` varchar(128) NOT NULL COMMENT '标题',
  `kind` tinyint unsigned NOT NULL COMMENT '1 NUMBER / 2 LINE / 3 BAR / 4 TABLE',
  `metric_code` varchar(96) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '指标编码',
  `grain` tinyint unsigned NOT NULL COMMENT '1 HOUR / 2 DAY',
  `dimension_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '维度编码',
  `grid_x` int unsigned NOT NULL COMMENT '网格 x（24 列）',
  `grid_y` int unsigned NOT NULL COMMENT '网格 y 坐标',
  `grid_width` int unsigned NOT NULL COMMENT '网格宽度',
  `grid_height` int unsigned NOT NULL COMMENT '网格高度',
  `display_options` json NOT NULL COMMENT '展示选项（合法 JSON object，≤8192 字节）',
  `created_at` datetime(3) NOT NULL COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_reporting_dashboard_widget_code` (`tenant_id`, `dashboard_id`,`widget_code`),
  KEY `idx_reporting_dashboard_widget_metric` (`metric_code`,`dimension_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='报表看板 widget';

CREATE TABLE IF NOT EXISTS `reporting_dimension_definition` (
  `dimension_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '维度编码',
  `title` varchar(128) NOT NULL COMMENT '标题',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '1 启用 / 0 停用',
  `created_at` datetime(3) NOT NULL COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`dimension_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='报表维度定义';

CREATE TABLE IF NOT EXISTS `reporting_metric_bucket` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `provider_code` varchar(64) NOT NULL COMMENT '渠道编码',
  `external_account_id` varchar(128) NOT NULL COMMENT '外部账号ID',
  `standard_metric` tinyint unsigned NOT NULL COMMENT '标准指标 1-5',
  `bucket_seconds` int unsigned NOT NULL COMMENT '时间桶长度（秒）',
  `bucket_start` datetime(3) NOT NULL COMMENT '时间桶起点',
  `dimension_key` varchar(256) NOT NULL COMMENT '维度键',
  `currency` char(3) NOT NULL COMMENT '币种',
  `value` bigint NOT NULL COMMENT '指标值',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  KEY `idx_tenant` (`tenant_id`),
  KEY `idx_bucket_query` (`tenant_id`,`provider_code`,`external_account_id`,`standard_metric`,`bucket_seconds`,`dimension_key`,`bucket_start`,`currency`),
  PRIMARY KEY (`tenant_id`,`provider_code`,`external_account_id`,`standard_metric`,`bucket_seconds`,`bucket_start`,`dimension_key`,`currency`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='指标桶聚合（看板查询数据源）';

CREATE TABLE IF NOT EXISTS `reporting_metric_definition` (
  `metric_code` varchar(96) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '指标编码',
  `title` varchar(128) NOT NULL COMMENT '标题',
  `standard_metric` tinyint unsigned NOT NULL COMMENT '标准指标 1-5',
  `value_kind` tinyint unsigned NOT NULL COMMENT '1 COUNT / 2 MONEY',
  `supported_grains` set('hour','day') NOT NULL COMMENT '支持粒度',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '1 启用 / 0 停用',
  `created_at` datetime(3) NOT NULL COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`metric_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='报表指标定义（全局目录）';

CREATE TABLE IF NOT EXISTS `reporting_metric_dimension` (
  `metric_code` varchar(96) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '指标编码',
  `dimension_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '维度编码',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`metric_code`,`dimension_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='指标×维度能力表';

CREATE TABLE IF NOT EXISTS `reporting_metric_inbox` (
  `event_id` bigint unsigned NOT NULL COMMENT '事件ID（outbox 行 id）',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `event_type` varchar(128) NOT NULL COMMENT 'integration.metric.snapshot.changed.v1',
  `source_revision` bigint unsigned NOT NULL COMMENT '来源修订号',
  `received_at` datetime(3) NOT NULL COMMENT '接收时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`event_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='指标事件 inbox（幂等去重）';

CREATE TABLE IF NOT EXISTS `reporting_metric_snapshot` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `provider_code` varchar(64) NOT NULL COMMENT '渠道编码',
  `external_account_id` varchar(128) NOT NULL COMMENT '外部账号ID',
  `external_object_id` varchar(128) NOT NULL COMMENT '外部对象ID',
  `standard_metric` tinyint unsigned NOT NULL COMMENT '标准指标 1-5',
  `bucket_start` datetime(3) NOT NULL COMMENT '时间桶起点',
  `bucket_seconds` int unsigned NOT NULL COMMENT '时间桶长度（秒）',
  `dimension_key` varchar(256) NOT NULL COMMENT '维度键',
  `value` bigint NOT NULL COMMENT '指标值',
  `currency` char(3) NOT NULL DEFAULT '' COMMENT '币种',
  `source_revision` bigint unsigned NOT NULL COMMENT '来源修订号',
  `event_id` bigint unsigned NOT NULL COMMENT '最新应用的事件ID',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`tenant_id`,`provider_code`,`external_account_id`,`external_object_id`,`standard_metric`,`bucket_start`,`bucket_seconds`,`dimension_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='指标快照（槽位唯一，修订号守卫）';

CREATE TABLE IF NOT EXISTS `role_permissions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `role_id` bigint unsigned NOT NULL COMMENT '角色ID',
  `resource` varchar(64) NOT NULL COMMENT '资源标识',
  `action` varchar(64) NOT NULL COMMENT '动作',
  `data_scope` tinyint NOT NULL DEFAULT '6' COMMENT '1 SELF/2 TEAM/3 DEPARTMENT/4 ORGANIZATION/5 CUSTOM/6 ALL',
  `approval_mode` tinyint NOT NULL DEFAULT '1' COMMENT '1 NONE/2 SINGLE/3 DUAL_CONTROL',
  `condition_expr` varchar(512) NOT NULL DEFAULT '' COMMENT 'CEL 表达式（subject/resource/context 变量），空=无条件',
  `allowed_fields` text NOT NULL COMMENT 'JSON 字符串数组：字段白名单（交）',
  `denied_fields` text NOT NULL COMMENT 'JSON 字符串数组：字段黑名单（并）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_role_resource_action` (`tenant_id`, `role_id`,`resource`,`action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色权限（授权规则：rbac.<role_code>.<resource>.<action>）';

CREATE TABLE IF NOT EXISTS `roles` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `code` varchar(64) NOT NULL COMMENT '角色编码',
  `name` varchar(128) NOT NULL COMMENT '角色名称',
  `enabled` tinyint NOT NULL DEFAULT '1' COMMENT '1 启用 / 0 停用',
  `version` bigint unsigned NOT NULL DEFAULT '1' COMMENT '乐观锁版本',
  `created_by` bigint unsigned NOT NULL DEFAULT '0' COMMENT '创建者 account_id（OWNER 数据范围用）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_code` (`tenant_id`,`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='控制台角色';

CREATE TABLE IF NOT EXISTS `task_plan_head` (
  `singleton_id` tinyint unsigned NOT NULL COMMENT '恒为 1',
  `current_version` bigint unsigned NOT NULL DEFAULT '0' COMMENT '当前发布版本',
  `latest_version` bigint unsigned NOT NULL DEFAULT '0' COMMENT '最新版本（含草稿）',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`singleton_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='任务计划版本头（单行）';

CREATE TABLE IF NOT EXISTS `task_plan_publication_approval` (
  `plan_version` bigint unsigned NOT NULL COMMENT '计划版本号',
  `config_hash` binary(32) NOT NULL COMMENT '审批对象配置哈希',
  `requester_id` bigint unsigned NOT NULL COMMENT '申请人（控制台主体 id）',
  `approver_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '审批人（0=待审批）',
  `status` tinyint unsigned NOT NULL COMMENT '1 PENDING / 2 APPROVED',
  `requested_at` datetime(3) NOT NULL COMMENT '提请时间',
  `approved_at` datetime(3) DEFAULT NULL COMMENT '批准时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`plan_version`),
  KEY `idx_task_plan_approval_queue` (`status`,`requested_at`,`plan_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='任务计划发布审批表（单审批，审批人≠申请人）';

CREATE TABLE IF NOT EXISTS `task_plan_version` (
  `version` bigint unsigned NOT NULL COMMENT '版本号（head.latest+1 递增）',
  `status` tinyint unsigned NOT NULL COMMENT '1 DRAFT / 2 PUBLISHED / 3 RETIRED',
  `config_hash` binary(32) NOT NULL COMMENT 'SHA256(deterministic canonical plan)',
  `config_blob` mediumblob NOT NULL COMMENT '确定性 proto 字节（canonical：version/status 清零）',
  `created_at` datetime(3) NOT NULL COMMENT '创建时间',
  `published_at` datetime(3) DEFAULT NULL COMMENT '发布时间（未发布 NULL）',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`version`),
  UNIQUE KEY `uk_task_plan_config_hash` (`tenant_id`, `config_hash`),
  KEY `idx_task_plan_status_version` (`status`,`version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='任务计划版本表';

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================================
-- 种子数据（幂等；按里程碑序归并）
-- ============================================================

-- ── 种子：内置超管角色（admin 账号由 ops-rpc 启动时自动开通，密码 env 覆盖）──


-- 超管全量权限：resource/action 通配（授权器对 * 通配匹配，见 core/authorize.go）


-- 促销管理员角色 + 权限（  平台策略种子 v4：
--   promotion.coupon_template read/publish、promotion.tenant_loyalty read/write、
--   promotion.user_coupon grant、identity.console_account create；OpenConsoleAccount 回复的
--   role_code 即此角色）




-- ── 赏池控制台：promotion-admin 补 gacha.pool/assign_lucky（ 
-- 平台策略种子 v5：促销管理员只持有池域「指定幸运用户」，其余 pool 权限
-- create/read/publish/request_publication/approve_publication 由测试角色按场景授予）──


-- ── 种子：维度 'all' + 5 个 provider 指标（ 000026）──






-- ── 种子：bootstrap 任务计划 v1（PUBLISHED；1 个任务「每日登录」。
--    config_hash = SHA256(deterministic canonical plan)，blob 同为 canonical 字节
--    （version/status 清零，decode 时由行字段回填—— taskPlanPayload 同款）。
--    由 .smoke_risk/hashgen/main.go 生成）──




-- ── 种子：promotion-admin 任务计划/报表权限（ 000120 语义 + permission_catalog：
--    task.plan publish=DUAL_CONTROL(3) 其余 NONE(1)；task.progress read；
--    reporting.metric read；reporting.dashboard read/write/publish/query）──


