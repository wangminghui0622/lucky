-- ============================================================
-- gacha_marketing - 营销域
-- marketing-rpc 唯一写入方。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_marketing`;

SET FOREIGN_KEY_CHECKS = 0;


CREATE TABLE IF NOT EXISTS `campaign_box_entitlements` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `entitlement_no` varchar(96) NOT NULL COMMENT '资格单号（"ce_"+grant_no，uk）',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `box_id` bigint NOT NULL COMMENT '宝箱ID（draw 箱）',
  `campaign_id` bigint NOT NULL COMMENT '来源活动ID',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 AVAILABLE 2 LOCKED 3 USED',
  `locked_by` varchar(64) NOT NULL DEFAULT '' COMMENT '锁定方 quote_token（LOCKED 时非空）',
  `granted_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '资格发放时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_entitlement_no` (`tenant_id`, `entitlement_no`),
  KEY `idx_user_status` (`user_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动宝箱资格表';


CREATE TABLE IF NOT EXISTS `campaign_participations` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `idem_key` varchar(96) NOT NULL COMMENT '幂等键（客户端 Idempotency-Key，uk）',
  `campaign_id` bigint NOT NULL COMMENT '活动ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `kind` tinyint NOT NULL COMMENT '活动类型（冗余，便于查询）',
  `result_json` text NOT NULL COMMENT '参与结果 JSON（重放原样返回）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_idem_key` (`tenant_id`, `idem_key`),
  KEY `idx_user_created` (`user_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动参与幂等表';


CREATE TABLE IF NOT EXISTS `campaign_prize_grants` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `grant_no` varchar(96) NOT NULL COMMENT '发放单号（"pg_"+idem_key+"#"+序号，uk）',
  `participation_id` bigint NOT NULL COMMENT '参与记录ID',
  `idem_key` varchar(96) NOT NULL COMMENT '参与幂等键（冗余，便于重放补发）',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `prize_kind` tinyint NOT NULL COMMENT '奖品类型：1 CASH 2 POINTS 3 COUPON 4 GACHA_BOX',
  `amount_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金金额（分，prize_kind=1）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分数（prize_kind=2）',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板单号（prize_kind=3）',
  `box_id` bigint NOT NULL DEFAULT '0' COMMENT '宝箱ID（prize_kind=4，发放活动宝箱资格）',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0 PENDING 1 GRANTED',
  `granted_at` datetime DEFAULT NULL COMMENT '发放完成时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_grant_no` (`tenant_id`, `grant_no`),
  KEY `idx_participation` (`participation_id`),
  KEY `idx_user_status` (`user_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动奖品发放流水表';


CREATE TABLE IF NOT EXISTS `campaign_redemption_codes` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_id` bigint NOT NULL COMMENT '活动ID',
  `code` varchar(64) NOT NULL COMMENT '兑换码（uk）',
  `max_redemptions` int NOT NULL DEFAULT '0' COMMENT '总可兑换次数',
  `redeemed_count` int NOT NULL DEFAULT '0' COMMENT '已兑换次数',
  `per_user_limit` int NOT NULL DEFAULT '1' COMMENT '每用户可兑换次数',
  `prize_config` text NOT NULL COMMENT '奖品数组 JSON：[{"kind":1,"cashFen":100},{"kind":3,"couponTemplateNo":"T-FIX-500"}]',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 启用 0 停用',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`tenant_id`, `code`),
  KEY `idx_campaign` (`campaign_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='兑换码表';


CREATE TABLE IF NOT EXISTS `campaign_redemption_users` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_id` bigint NOT NULL COMMENT '活动ID',
  `code` varchar(64) NOT NULL COMMENT '兑换码',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `times` int NOT NULL DEFAULT '0' COMMENT '该用户已兑换次数',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_campaign_code_user` (`tenant_id`, `campaign_id`,`code`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='兑换用户计数表';


CREATE TABLE IF NOT EXISTS `campaign_sign_ins` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_id` bigint NOT NULL COMMENT '活动ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `streak` int NOT NULL DEFAULT '0' COMMENT '连续签到天数（断签重置）',
  `total_days` int NOT NULL DEFAULT '0' COMMENT '累计签到天数',
  `last_signed_on` date DEFAULT NULL COMMENT '最近签到日期',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_campaign_user` (`tenant_id`, `campaign_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='签到状态表';


CREATE TABLE IF NOT EXISTS `campaign_versions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_id` bigint unsigned NOT NULL COMMENT '活动ID（campaigns.id）',
  `version` int unsigned NOT NULL COMMENT '版本号（1 起递增）',
  `kind` tinyint unsigned NOT NULL COMMENT 'CampaignKind：1 SIGN_IN 2 REDEMPTION_CODE 13 PRIZE_WHEEL',
  `name` varchar(128) NOT NULL COMMENT '活动名称',
  `state` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '状态：1 DRAFT 2 PUBLISHED',
  `config_json` text NOT NULL COMMENT 'console 形状配置（protojson，发布时转 player 形状物化）',
  `start_at` datetime NOT NULL COMMENT '开始时间',
  `end_at` datetime NOT NULL COMMENT '结束时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_campaign_version` (`tenant_id`, `campaign_id`,`version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动版本表（console 草稿/发布）';


CREATE TABLE IF NOT EXISTS `campaign_wheel_daily` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_id` bigint NOT NULL COMMENT '活动ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `spin_date` date NOT NULL COMMENT '日期（服务本地日）',
  `spin_count` int NOT NULL DEFAULT '0' COMMENT '当日已抽次数',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_campaign_user_date` (`tenant_id`, `campaign_id`,`user_id`,`spin_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='转盘日计数表';


CREATE TABLE IF NOT EXISTS `campaign_wheel_slots` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_id` bigint NOT NULL COMMENT '活动ID',
  `slot_index` int NOT NULL COMMENT '槽位序号（0 起）',
  `label` varchar(64) NOT NULL DEFAULT '' COMMENT '槽位名称',
  `weight` int NOT NULL DEFAULT '0' COMMENT '权重（只在 remaining≠0 的槽中加权）',
  `prize_kind` tinyint NOT NULL COMMENT '奖品类型：1 CASH 2 POINTS 3 COUPON',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金金额（分）',
  `points_amount` bigint NOT NULL DEFAULT '0' COMMENT '积分数',
  `coupon_template_no` varchar(64) NOT NULL DEFAULT '' COMMENT '券模板单号',
  `prize_config` text NOT NULL COMMENT '奖品数组 JSON（console 多奖品槽；空=走单奖品列）',
  `daily_stock` int NOT NULL DEFAULT '-1' COMMENT '每日库存（-1 不限量）',
  `remaining` int NOT NULL DEFAULT '-1' COMMENT '剩余（-1 不限量；0 不参与抽取）',
  `daily_spent` int NOT NULL DEFAULT '0' COMMENT '当日已中次数（daily_stock>0 时生效，跨日重置）',
  `daily_stock_date` date DEFAULT NULL COMMENT '日库存计数所属日期（跨日重置依据）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_campaign_slot` (`tenant_id`, `campaign_id`,`slot_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='转盘槽位表';


CREATE TABLE IF NOT EXISTS `campaigns` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `campaign_key` varchar(64) NOT NULL COMMENT '活动唯一键（uk）',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '活动名称',
  `kind` tinyint NOT NULL DEFAULT '1' COMMENT '类型：1 签到 2 兑换码 3 转盘',
  `config_json` text NOT NULL COMMENT '按 kind 的配置 JSON（签到阶梯/转盘日限等）',
  `start_at` datetime NOT NULL COMMENT '活动开始时间',
  `end_at` datetime NOT NULL COMMENT '活动结束时间',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 ACTIVE 0 停用',
  `published_version` int unsigned NOT NULL DEFAULT '0' COMMENT '已发布版本（0=未发布；发布后指向 campaign_versions.version）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_campaign_key` (`tenant_id`, `campaign_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动配置表';


CREATE TABLE IF NOT EXISTS `coupon_template_heads` (
  `template_id` bigint unsigned NOT NULL COMMENT '模板ID（console 端指定，跨版本稳定）',
  `next_version` int unsigned NOT NULL DEFAULT '1' COMMENT '下一个版本号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`template_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='券模板头表（不可变版本指针）';


CREATE TABLE IF NOT EXISTS `coupon_template_versions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `template_id` bigint unsigned NOT NULL COMMENT '模板ID',
  `version` int unsigned NOT NULL COMMENT '版本号（1 起递增）',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '券名称',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '券描述',
  `natural_day` tinyint NOT NULL DEFAULT '0' COMMENT '有效期是否为自然日：1=是 0=否',
  `enabled` tinyint NOT NULL DEFAULT '1' COMMENT '启用状态：1=启用 0=禁用',
  `kind` tinyint unsigned NOT NULL COMMENT '类型：1 FIXED_MINOR 2 PERCENT_BPS 3 FREE 4 CUSTOM_MINOR',
  `amount_minor` bigint NOT NULL DEFAULT '0' COMMENT '直减金额（分）',
  `percent_bps` int NOT NULL DEFAULT '0' COMMENT '折扣万分比（10000=100%）',
  `min_gross_minor` bigint NOT NULL DEFAULT '0' COMMENT '使用门槛（分）',
  `currency` varchar(3) NOT NULL COMMENT '币种（3 字母）',
  `funder` tinyint unsigned NOT NULL DEFAULT '0' COMMENT '出资方：1 PLATFORM 2 MERCHANT',
  `scene` tinyint unsigned NOT NULL DEFAULT '0' COMMENT '结算场景：0 全场景',
  `min_unit_price_minor` bigint NOT NULL DEFAULT '0' COMMENT '单件价下限（分），0=不限',
  `max_unit_price_minor` bigint NOT NULL DEFAULT '0' COMMENT '单件价上限（分），0=不限',
  `min_item_count` int unsigned NOT NULL DEFAULT '0' COMMENT '件数下限，0=不限',
  `max_item_count` int unsigned NOT NULL DEFAULT '0' COMMENT '件数上限，0=不限',
  `target_business_key` varchar(64) NOT NULL DEFAULT '' COMMENT '业务键匹配（空=全匹配）',
  `validity_days` int unsigned NOT NULL DEFAULT '0' COMMENT '发券后有效天数，0=无期限',
  `request_id` varchar(64) NOT NULL COMMENT '发布请求号（幂等键）',
  `published_at` datetime NOT NULL COMMENT '发布时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_template_version` (`tenant_id`, `template_id`,`version`),
  UNIQUE KEY `uk_request_id` (`tenant_id`, `request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='券模板版本表（不可变，发布即生效）';


CREATE TABLE IF NOT EXISTS `coupon_pool_entries` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `template_id` bigint unsigned NOT NULL COMMENT '引用的优惠券模板ID',
  `count` int unsigned NOT NULL DEFAULT '0' COMMENT '初始张数',
  `remaining_count` int unsigned NOT NULL DEFAULT '0' COMMENT '当前剩余张数（并发扣减）',
  `draw_count` int unsigned NOT NULL DEFAULT '0' COMMENT '满抽次数',
  `start_at` bigint NOT NULL DEFAULT '0' COMMENT '生效开始时间（毫秒时间戳，0=立即）',
  `enabled` tinyint NOT NULL DEFAULT '1' COMMENT '是否启用：1=启用 0=禁用',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  KEY `idx_template_id` (`template_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='券池记录表（创建优惠券，独立于券模板版本）';


CREATE TABLE IF NOT EXISTS `coupon_ledger` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `entry_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '券池记录ID；0=非库存事件',
  `user_coupon_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户券ID；0=纯库存事件',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `event_type` varchar(32) NOT NULL COMMENT 'ADMIN_ADD/ADMIN_SUB/INIT/GRANT/LOCK/USE/RELEASE/EXPIRE',
  `delta` int NOT NULL DEFAULT '0' COMMENT '库存变化值；用户券事件为0',
  `before_count` int unsigned NOT NULL DEFAULT '0' COMMENT '操作前剩余',
  `after_count` int unsigned NOT NULL DEFAULT '0' COMMENT '操作后剩余',
  `before_status` tinyint NOT NULL DEFAULT '0' COMMENT '用户券操作前状态',
  `after_status` tinyint NOT NULL DEFAULT '0' COMMENT '用户券操作后状态',
  `operator_type` varchar(16) NOT NULL DEFAULT '' COMMENT 'ADMIN/USER/SYSTEM',
  `operator_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '操作人ID',
  `order_id` varchar(64) NOT NULL DEFAULT '' COMMENT '订单号/报价令牌',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  KEY `idx_tenant_id` (`tenant_id`,`id`),
  PRIMARY KEY (`id`),
  KEY `idx_entry_id` (`entry_id`,`id`),
  KEY `idx_user_coupon_id` (`user_coupon_id`,`id`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='券池库存/用户券变动流水';


CREATE TABLE IF NOT EXISTS `coupon_templates` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `template_no` varchar(64) NOT NULL COMMENT '模板单号（uk，确定性）',
  `pool_entry_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '来源券池记录ID；0=非券池发券',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '券名称',
  `kind` tinyint NOT NULL DEFAULT '1' COMMENT '类型：1 FIXED_MINOR 2 PERCENT_BPS 3 FREE 4 CUSTOM_MINOR',
  `value` bigint NOT NULL DEFAULT '0' COMMENT '面值：kind1/4=直减金额（分）；kind2=折扣 bps（万分比，如 5000=5折）；kind3=0',
  `min_gross` bigint NOT NULL DEFAULT '0' COMMENT '使用门槛：订单原价下限（分），0=无门槛',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：0 草稿 1 已发布 2 已停用',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_template_no` (`tenant_id`, `template_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='券模板表';





CREATE TABLE IF NOT EXISTS `loyalty_offset_config` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键（恒为 1）',
  `points_per_yuan` int NOT NULL DEFAULT '10' COMMENT '每元消耗积分（10=1 积分抵 0.1 元，即 1 积分=10 分）',
  `max_ratio_bps` int NOT NULL DEFAULT '7000' COMMENT '最高抵扣比例 bps（7000=订单原价 70%）',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 启用 0 停用',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='积分抵扣配置表';


CREATE TABLE IF NOT EXISTS `quote_locks` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `quote_token` varchar(64) NOT NULL COMMENT '报价令牌："q_"+requestId 确定性派生',
  `request_id` varchar(64) NOT NULL COMMENT '全局事务 gid（幂等键）',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `box_id` bigint NOT NULL COMMENT '宝箱ID',
  `gross_fen` bigint NOT NULL COMMENT '宝箱原价（分，网关取自 draw 服务端定价）',
  `coupon_no` varchar(64) NOT NULL DEFAULT '' COMMENT '锁定的券号（空=未用券）',
  `coupon_discount_fen` bigint NOT NULL DEFAULT '0' COMMENT '券抵扣金额（分）',
  `entitlement_no` varchar(64) NOT NULL DEFAULT '' COMMENT '活动宝箱资格单号（空=未用资格）',
  `use_loyalty_offset` tinyint NOT NULL DEFAULT '0' COMMENT '是否使用积分抵扣：1 是 0 否',
  `loyalty_points_debit` bigint NOT NULL DEFAULT '0' COMMENT '实际扣积分（点）',
  `loyalty_fen` bigint NOT NULL DEFAULT '0' COMMENT '积分抵扣金额（分，LOYALTY 腿）',
  `payable_fen` bigint NOT NULL COMMENT '实付总额（分）= cash_fen + loyalty_fen',
  `cash_fen` bigint NOT NULL COMMENT '现金腿金额（分）',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 OPEN 2 LOCKED 3 USED 4 RELEASED 5 EXPIRED',
  `expires_at` datetime NOT NULL COMMENT '报价过期时间（创建+15 分钟）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_quote_token` (`tenant_id`, `quote_token`),
  UNIQUE KEY `uk_request_id` (`tenant_id`, `request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='报价锁表';


CREATE TABLE IF NOT EXISTS `user_coupons` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `coupon_no` varchar(64) NOT NULL COMMENT '券号："uc_"+claimRequestId 确定性派生',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `template_no` varchar(64) NOT NULL COMMENT '券模板单号',
  `pool_entry_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '来源券池记录ID；0=非券池发券',
  `custom_amount_minor` bigint NOT NULL DEFAULT '0' COMMENT '自定义面额（分，CUSTOM_MINOR 券；0=用模板面额）',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1 AVAILABLE 2 LOCKED 3 USED 4 EXPIRED',
  `locked_by` varchar(64) NOT NULL DEFAULT '' COMMENT '锁定方 quote_token（LOCKED 时非空）',
  `expires_at` datetime DEFAULT NULL COMMENT '过期时间（NULL=无期限）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '领取时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_coupon_no` (`tenant_id`, `coupon_no`),
  KEY `idx_user_status` (`user_id`,`status`),
  KEY `idx_pool_entry` (`pool_entry_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户券表';


-- ============================================================
-- 种子数据（幂等；按里程碑序归并）
-- ============================================================

-- 券模板 ×2：直减 5 元（无门槛）/ 5 折券（满 10 元可用）



-- 积分抵扣配置：10 积分=1 元，最高抵订单原价 70%



-- 活动 ×3：签到（7 天积分阶梯，第 7 天加现金）/ 兑换码 / 转盘（日限 2）



-- 兑换码 ×3（幂等覆盖；redeemed_count 复原为 0，测试前 reset 也可清空用户计数）



-- 转盘槽 ×3：现金 1 元 w10 / 积分 50 w80 / 5 元券 w10（daily_stock=-1 不限量）



-- kind 对齐  CampaignKind：转盘 3 → 13（PRIZE_WHEEL）
UPDATE `campaigns` SET `kind` = 13 WHERE `kind` = 3;

SET FOREIGN_KEY_CHECKS = 1;


CREATE TABLE IF NOT EXISTS `fortune_rewards` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '名称',
  `exchange_points` bigint NOT NULL DEFAULT '0' COMMENT '兑换积分',
  `direct_buy_minor` bigint NOT NULL DEFAULT '0' COMMENT '直购金额（分）',
  `stock` int NOT NULL DEFAULT '0' COMMENT '库存',
  `start_at` datetime DEFAULT NULL COMMENT '开始时间',
  `end_at` datetime DEFAULT NULL COMMENT '结束时间',
  `cashback_minor` bigint NOT NULL DEFAULT '0' COMMENT '返现金额（分）',
  `rewards_json` text NOT NULL COMMENT '奖励列表 JSON',
  `cover_url` varchar(512) NOT NULL DEFAULT '' COMMENT '封面大图',
  `tag` varchar(64) NOT NULL DEFAULT '' COMMENT '标签',
  `enabled` tinyint NOT NULL DEFAULT '1' COMMENT '是否开启',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  KEY `idx_enabled` (`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉祥值奖励配置';


CREATE TABLE IF NOT EXISTS `activities` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `activity_key` varchar(64) NOT NULL DEFAULT '' COMMENT '活动Key',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '活动名称',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '活动描述',
  `protocol` varchar(64) NOT NULL DEFAULT '' COMMENT '协议',
  `enabled` tinyint NOT NULL DEFAULT '0' COMMENT '是否开启',
  `start_at` datetime DEFAULT NULL COMMENT '活动开始时间',
  `end_at` datetime DEFAULT NULL COMMENT '活动结束时间',
  `daily_start` varchar(8) NOT NULL DEFAULT '' COMMENT '每日开始时间 HH:mm:ss',
  `daily_end` varchar(8) NOT NULL DEFAULT '' COMMENT '每日结束时间 HH:mm:ss',
  `images_json` text NOT NULL COMMENT '活动图片列表 JSON',
  `image_map_json` text NOT NULL COMMENT '活动图片Map JSON',
  `params_json` text NOT NULL COMMENT '活动参数Map JSON',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_activity_key` (`tenant_id`, `activity_key`),
  KEY `idx_enabled` (`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='活动列表';


CREATE TABLE IF NOT EXISTS `announcements` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `title` varchar(255) NOT NULL DEFAULT '' COMMENT '公告标题',
  `type` int NOT NULL DEFAULT '0' COMMENT '公告类型',
  `publish_at` datetime DEFAULT NULL COMMENT '公告日期/发布时间',
  `visible` tinyint NOT NULL DEFAULT '0' COMMENT '是否展示',
  `jump_type` varchar(32) NOT NULL DEFAULT '' COMMENT '跳转类型',
  `jump_target` varchar(255) NOT NULL DEFAULT '' COMMENT '跳转目标/跳转id',
  `content` mediumtext NOT NULL COMMENT '公告内容 HTML',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  KEY `idx_visible_publish` (`visible`,`publish_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='公告列表';


CREATE TABLE IF NOT EXISTS `banners` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `position` int NOT NULL DEFAULT '0' COMMENT '位置',
  `banner_type` varchar(64) NOT NULL DEFAULT '' COMMENT '类型',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT 'Banner名称',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '图片',
  `visible` tinyint NOT NULL DEFAULT '0' COMMENT '是否展示',
  `target_pool_id` bigint NOT NULL DEFAULT '0' COMMENT '目标赏池ID',
  `popup_type` varchar(64) NOT NULL DEFAULT '' COMMENT '弹窗类型',
  `popup_target_type` varchar(64) NOT NULL DEFAULT '' COMMENT '弹窗目标类型',
  `popup_target_id` varchar(255) NOT NULL DEFAULT '' COMMENT '弹窗目标ID',
  `popup_content` mediumtext NOT NULL COMMENT '弹窗内容 HTML',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  KEY `idx_position` (`position`),
  KEY `idx_visible` (`visible`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='Banner列表';


CREATE TABLE IF NOT EXISTS `popups` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `active_display` tinyint NOT NULL DEFAULT '0' COMMENT '主动展示',
  `status` varchar(16) NOT NULL DEFAULT '未开启' COMMENT '状态',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '序号',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '名称',
  `popup_type` varchar(64) NOT NULL DEFAULT '' COMMENT '类型',
  `condition_text` varchar(64) NOT NULL DEFAULT '' COMMENT '条件',
  `jump_type` varchar(64) NOT NULL DEFAULT '' COMMENT '跳转类型',
  `jump_target` varchar(255) NOT NULL DEFAULT '' COMMENT '跳转目标',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '弹窗图片',
  `content` mediumtext NOT NULL COMMENT '弹窗内容 HTML',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  KEY `idx_sort_order` (`sort_order`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='弹窗列表';
