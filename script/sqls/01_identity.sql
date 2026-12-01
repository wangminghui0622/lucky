-- ============================================================
-- gacha_identity - 账号域
-- identity-rpc 唯一写入方。
-- 所有表按 tenant_id 隔离。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_identity`;

SET FOREIGN_KEY_CHECKS = 0;


CREATE TABLE IF NOT EXISTS `user_users` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `public_id` varchar(32) CHARACTER SET ascii COLLATE ascii_bin DEFAULT NULL COMMENT '对外字符串用户ID（u+Base62；NULL=待回填）',
  `username` varchar(32) NOT NULL COMMENT '用户名（登录账号）',
  `password` varchar(100) NOT NULL COMMENT 'bcrypt 密码哈希',
  `nickname` varchar(32) NOT NULL DEFAULT '' COMMENT '昵称',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_username` (`tenant_id`,`username`),
  UNIQUE KEY `uk_tenant_public_id` (`tenant_id`,`public_id`),
  KEY `idx_tenant_id` (`tenant_id`,`id`)
) ENGINE=InnoDB AUTO_INCREMENT=1000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户表';


CREATE TABLE IF NOT EXISTS `user_phones` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `ciphertext` varbinary(64) NOT NULL COMMENT 'AES-256-GCM 手机号密文',
  `nonce` varbinary(12) NOT NULL COMMENT 'GCM nonce',
  `enc_key_id` varchar(64) NOT NULL COMMENT '加密密钥ID',
  `index_version` smallint NOT NULL COMMENT '盲索引版本',
  `exact_token` binary(32) NOT NULL COMMENT '精确索引 token',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_user` (`tenant_id`,`user_id`),
  UNIQUE KEY `uk_tenant_exact_token` (`tenant_id`,`exact_token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户手机号（盲索引加密存储）';


CREATE TABLE IF NOT EXISTS `user_phone_grams` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `index_version` smallint NOT NULL COMMENT '索引版本',
  `gram_token` binary(32) NOT NULL COMMENT '4-gram HMAC 索引 token',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_gram` (`tenant_id`,`index_version`,`gram_token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户手机号 4-gram 搜索索引';


CREATE TABLE IF NOT EXISTS `user_third_parties` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `kind` tinyint NOT NULL COMMENT '第三方类型：1 微信小程序 / 2 微信 App',
  `open_id` varchar(128) NOT NULL COMMENT '第三方 openid',
  `union_id` varchar(128) NOT NULL DEFAULT '' COMMENT 'unionid（空时以 openid 回填）',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_kind_open` (`tenant_id`,`kind`,`open_id`),
  KEY `idx_tenant_kind_user` (`tenant_id`,`kind`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户第三方身份绑定';


CREATE TABLE IF NOT EXISTS `user_profiles` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `avatar_url` varchar(512) NOT NULL DEFAULT '' COMMENT '头像URL',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1正常 2禁用',
  `lucky_display` varchar(32) NOT NULL DEFAULT '初始化' COMMENT '展示状态',
  `register_ip` varchar(64) NOT NULL DEFAULT '' COMMENT '注册IP',
  `register_device` varchar(128) NOT NULL DEFAULT '' COMMENT '注册设备码',
  `rebate_rate` int NOT NULL DEFAULT '10' COMMENT '返佣比例',
  `identity` varchar(32) NOT NULL DEFAULT '用户' COMMENT '身份',
  `parent_user_id` bigint NOT NULL DEFAULT '0' COMMENT '上级用户ID',
  `reissue_luck_points` tinyint NOT NULL DEFAULT '0' COMMENT '是否补发欧气值',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_user` (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户资料';


CREATE TABLE IF NOT EXISTS `user_invite_codes` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `code` varchar(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT '邀请码',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`tenant_id`,`user_id`),
  UNIQUE KEY `uk_tenant_code` (`tenant_id`,`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户邀请码';


CREATE TABLE IF NOT EXISTS `user_invite_records` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `invitee_user_id` bigint NOT NULL COMMENT '被邀请人用户ID',
  `inviter_user_id` bigint NOT NULL COMMENT '邀请人用户ID',
  `invite_code` varchar(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT '使用的邀请码',
  `reward_points` bigint NOT NULL DEFAULT '0' COMMENT '邀请奖励',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态：0待领取 1已发放 2已过期',
  `bound_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '绑定时间',
  `reward_at` datetime DEFAULT NULL COMMENT '发放时间',
  `expires_at` datetime NOT NULL COMMENT '领取截止时间',
  PRIMARY KEY (`tenant_id`,`invitee_user_id`),
  KEY `idx_tenant_inviter` (`tenant_id`,`inviter_user_id`),
  KEY `idx_tenant_status_expires` (`tenant_id`,`status`,`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户邀请关系';


CREATE TABLE IF NOT EXISTS `user_finance_settings` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `wallet_settings_json` text NOT NULL COMMENT '钱包开关 JSON',
  `refund_limit_fen` bigint NOT NULL DEFAULT '0' COMMENT '退款上限（分）',
  `refund_limit_count` int NOT NULL DEFAULT '0' COMMENT '退款次数',
  `sms_limit_reset_at` datetime DEFAULT NULL COMMENT '短信限制重置时间',
  `realname_limit_reset_at` datetime DEFAULT NULL COMMENT '实名认证次数重置时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_user` (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户财务设置';


CREATE TABLE IF NOT EXISTS `user_payment_bindings` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '姓名',
  `payment_account` varchar(128) NOT NULL DEFAULT '' COMMENT '支付账号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户支付绑定';


CREATE TABLE IF NOT EXISTS `user_realname_bindings` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '姓名',
  `id_card` varchar(32) NOT NULL DEFAULT '' COMMENT '身份证',
  `phone` varchar(32) NOT NULL DEFAULT '' COMMENT '手机号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户实名认证';

SET FOREIGN_KEY_CHECKS = 1;
