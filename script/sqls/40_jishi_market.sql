-- ============================================================
-- gacha_trade - 吉市（玩家赏品交易市场）
-- 挂售、报价、成交、售后退货与报价区间配置。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_trade`;

CREATE TABLE IF NOT EXISTS `trade_market_config` (
  `id` tinyint unsigned NOT NULL,
  `bid_min_bps` int NOT NULL DEFAULT '7500' COMMENT '最低报价比例（基点）',
  `bid_max_bps` int NOT NULL DEFAULT '12500' COMMENT '最高报价比例（基点）',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市报价区间配置';

INSERT IGNORE INTO `trade_market_config` (`id`, `bid_min_bps`, `bid_max_bps`) VALUES (1, 7500, 12500);

CREATE TABLE IF NOT EXISTS `trade_market_listing` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '挂售ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `seller_user_id` bigint NOT NULL COMMENT '卖家用户ID',
  `listing_type` tinyint NOT NULL DEFAULT '1' COMMENT '类型：1一口价 2可议价 3换物 4混合',
  `status` tinyint NOT NULL DEFAULT '2' COMMENT '状态：1草稿 2挂售中 3已匹配 4结算中 5已完成 6已取消 7已过期 8后台关闭',
  `price_fen` bigint NOT NULL DEFAULT '0' COMMENT '要价（分）',
  `currency` varchar(16) NOT NULL DEFAULT 'CNY' COMMENT '币种',
  `allow_barter` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否支持换物',
  `description` varchar(500) NOT NULL DEFAULT '' COMMENT '商品描述',
  `expires_at` datetime NOT NULL COMMENT '挂售过期时间',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '版本号',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_market_listing_feed` (`tenant_id`,`status`,`created_at`,`id`),
  KEY `idx_market_listing_seller` (`tenant_id`,`seller_user_id`,`status`,`id`),
  KEY `idx_market_listing_expiry` (`tenant_id`,`status`,`expires_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市挂售单';

CREATE TABLE IF NOT EXISTS `trade_market_listing_asset` (
  `listing_id` bigint NOT NULL COMMENT '挂售ID',
  `asset_id` bigint NOT NULL COMMENT '吉仓商品ID',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `item_name` varchar(255) NOT NULL DEFAULT '' COMMENT '商品名称快照',
  `image_url` varchar(1024) NOT NULL DEFAULT '' COMMENT '商品图片快照',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`listing_id`,`asset_id`),
  KEY `idx_market_listing_asset` (`asset_id`,`listing_id`),
  KEY `idx_market_listing_sku` (`sku_id`,`listing_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市挂售商品明细';

CREATE TABLE IF NOT EXISTS `trade_market_offer` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '报价ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `listing_id` bigint NOT NULL COMMENT '挂售ID',
  `buyer_user_id` bigint NOT NULL COMMENT '买家用户ID',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1待处理 2已接受 3已拒绝 4已撤回 5已过期 6失败',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '现金金额（分）',
  `currency` varchar(16) NOT NULL DEFAULT 'CNY' COMMENT '币种',
  `version` bigint NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_market_offer_listing` (`tenant_id`,`listing_id`,`status`,`id`),
  KEY `idx_market_offer_buyer` (`tenant_id`,`buyer_user_id`,`status`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市买家报价';

CREATE TABLE IF NOT EXISTS `trade_market_offer_asset` (
  `offer_id` bigint NOT NULL COMMENT '报价ID',
  `asset_id` bigint NOT NULL COMMENT '吉仓商品ID',
  `sku_id` bigint NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `item_name` varchar(255) NOT NULL DEFAULT '' COMMENT '商品名称快照',
  `image_url` varchar(1024) NOT NULL DEFAULT '' COMMENT '商品图片快照',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`offer_id`,`asset_id`),
  KEY `idx_market_offer_asset` (`asset_id`,`offer_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市报价换物商品明细';

CREATE TABLE IF NOT EXISTS `trade_market_transaction` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '成交ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `listing_id` bigint NOT NULL COMMENT '挂售ID',
  `offer_id` bigint NOT NULL COMMENT '成交报价ID',
  `seller_user_id` bigint NOT NULL COMMENT '卖家用户ID',
  `buyer_user_id` bigint NOT NULL COMMENT '买家用户ID',
  `status` tinyint NOT NULL DEFAULT '4' COMMENT '状态：1已创建 2资产已预留 3资金已冻结 4结算中 5已完成 6补偿中 7失败',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '成交现金（分）',
  `description` varchar(500) NOT NULL DEFAULT '' COMMENT '商品描述快照',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_market_tx_listing` (`listing_id`),
  UNIQUE KEY `uk_market_tx_offer` (`offer_id`),
  KEY `idx_market_tx_seller` (`tenant_id`,`seller_user_id`,`status`,`id`),
  KEY `idx_market_tx_buyer` (`tenant_id`,`buyer_user_id`,`status`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市成交单';

CREATE TABLE IF NOT EXISTS `trade_market_return` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '售后ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `transaction_id` bigint NOT NULL COMMENT '成交ID',
  `listing_id` bigint NOT NULL COMMENT '挂售ID',
  `seller_user_id` bigint NOT NULL COMMENT '卖家用户ID',
  `buyer_user_id` bigint NOT NULL COMMENT '买家用户ID',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1待卖家处理 2已同意 3已拒绝',
  `reason` varchar(255) NOT NULL DEFAULT '' COMMENT '买家退货原因',
  `seller_reason` varchar(255) NOT NULL DEFAULT '' COMMENT '卖家处理说明',
  `cash_fen` bigint NOT NULL DEFAULT '0' COMMENT '退款现金（分）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_market_return_tx` (`transaction_id`),
  KEY `idx_market_return_buyer` (`tenant_id`,`buyer_user_id`,`status`,`id`),
  KEY `idx_market_return_seller` (`tenant_id`,`seller_user_id`,`status`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='吉市售后退货';
