-- 对对碰管理后台：全局规则 / 牌堆模板 / 外观池
SET NAMES utf8mb4;
USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `match_global_rules` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '全局规则名称',
  `pair_probability_mode` int NOT NULL DEFAULT '0' COMMENT '碰数概率模式：0=自然发牌，1=按配箱数量精确分配',
  `initial_hand_count` int NOT NULL DEFAULT '9' COMMENT '初始手牌数（牌桌最多 9 格）',
  `pair_size` int NOT NULL DEFAULT '2' COMMENT '几张成碰（2-6）',
  `replenish_count` int NOT NULL DEFAULT '1' COMMENT '每次成碰后的补牌数（0-54）',
  `second_destiny_enabled` tinyint NOT NULL DEFAULT '1' COMMENT '第二命运开关：1=开启，0=关闭',
  `destiny_double_enabled` tinyint NOT NULL DEFAULT '1' COMMENT '天命双倍开关：1=开启，0=关闭',
  `destiny_income` int NOT NULL DEFAULT '1' COMMENT '出天命收益',
  `double_destiny_buff` int NOT NULL DEFAULT '1' COMMENT '双倍碰天命 buff 数值',
  `destiny_replenish_cost` int NOT NULL DEFAULT '1' COMMENT '天命补牌消耗',
  `resume_enabled` tinyint NOT NULL DEFAULT '1' COMMENT '中断续玩开关：1=开启，0=关闭',
  `host_mode_enabled` tinyint NOT NULL DEFAULT '1' COMMENT '播主/擂主模式开关：1=开启，0=关闭',
  `host_min_pairs` int NOT NULL DEFAULT '14' COMMENT '成为擂主所需的最低总碰数',
  `host_share_bps` int NOT NULL DEFAULT '50' COMMENT '擂主分成比例，万分比',
  `revenue_base` int NOT NULL DEFAULT '1' COMMENT '擂主收益计算基准：1=实付金额，2=单抽标价',
  `ledger_type` int NOT NULL DEFAULT '0' COMMENT '资金流水类型',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1=启用，0=停用',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰全局玩法规则';

CREATE TABLE IF NOT EXISTS `match_deck_templates` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `name` varchar(64) NOT NULL COMMENT '牌堆名称',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1=启用 0=停用',
  `total_cards` int NOT NULL DEFAULT '54' COMMENT '总牌数',
  `weight` bigint NOT NULL DEFAULT '0' COMMENT '权重',
  `config_json` json NOT NULL COMMENT '牌堆扩展配置 JSON',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_status` (`tenant_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰牌堆模板';

CREATE TABLE IF NOT EXISTS `match_appearance_presets` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `appearance_type` tinyint NOT NULL DEFAULT '1' COMMENT '类型：1=卡面 2=卡背',
  `name` varchar(64) NOT NULL COMMENT '名称',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '图片',
  `back_image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '卡面背景',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1=启用 0=停用',
  `free` tinyint NOT NULL DEFAULT '1' COMMENT '是否免费：1=是 0=否',
  `exchange_points` decimal(12,2) NOT NULL DEFAULT '0.00' COMMENT '兑换积分',
  `function_type` varchar(64) NOT NULL DEFAULT '' COMMENT '功能类型',
  `function_config` varchar(1024) NOT NULL DEFAULT '' COMMENT '功能配置',
  `weight` bigint NOT NULL DEFAULT '0' COMMENT '权重',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_type_status` (`tenant_id`,`appearance_type`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰外观池';
