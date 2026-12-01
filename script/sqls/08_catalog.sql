-- ============================================================
-- gacha_catalog - 商品目录域
-- catalog-rpc 唯一写入方。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_catalog`;

SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `option_values` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '选项值ID',
  `option_id` bigint unsigned NOT NULL COMMENT '所属选项ID',
  `value` varchar(128) NOT NULL COMMENT '值',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_option_value` (`tenant_id`, `option_id`,`value`),
  KEY `idx_catalog_value_option_sort` (`option_id`,`sort_order`,`id`),
  CONSTRAINT `fk_catalog_value_option` FOREIGN KEY (`option_id`) REFERENCES `product_options` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品选项值表';

CREATE TABLE IF NOT EXISTS `product_options` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '选项ID',
  `product_id` bigint unsigned NOT NULL COMMENT '所属商品ID',
  `name` varchar(64) NOT NULL COMMENT '选项名',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_option_name` (`tenant_id`, `product_id`,`name`),
  KEY `idx_catalog_option_product_sort` (`product_id`,`sort_order`,`id`),
  CONSTRAINT `fk_catalog_option_product` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品规格选项表';

CREATE TABLE IF NOT EXISTS `product_published_snapshots` (
  `product_id` bigint unsigned NOT NULL COMMENT '商品ID',
  `version` bigint unsigned NOT NULL COMMENT '快照版本',
  `snapshot_json` json NOT NULL COMMENT '完整商品快照（protojson）',
  `published_at` datetime(3) NOT NULL COMMENT '发布时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`product_id`,`version`),
  KEY `idx_catalog_snapshot_published` (`published_at`,`product_id`,`version`),
  CONSTRAINT `fk_catalog_snapshot_product` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品已发布快照表';

CREATE TABLE IF NOT EXISTS `product_revision_drafts` (
  `product_id` bigint unsigned NOT NULL COMMENT '商品ID',
  `base_version` bigint unsigned NOT NULL COMMENT '修订基准版本（= 当前已发布版本）',
  `target_version` bigint unsigned NOT NULL COMMENT '目标版本（= base+1）',
  `draft_json` json NOT NULL COMMENT '完整草稿（protojson）',
  `created_at` datetime(3) NOT NULL COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`product_id`),
  CONSTRAINT `fk_catalog_revision_product` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`),
  CONSTRAINT `chk_catalog_revision_version` CHECK ((`target_version` = (`base_version` + 1)))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品修订草稿表';

-- 商品 ID 从 800000001 开始，按 1 递增
CREATE TABLE IF NOT EXISTS `products` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '商品ID',
  `product_code` varchar(64) NOT NULL COMMENT '商品编码',
  `title` varchar(255) NOT NULL COMMENT '标题',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '状态：1=DRAFT 2=ACTIVE 3=ARCHIVED',
  `version` bigint unsigned NOT NULL DEFAULT '1' COMMENT '版本号（发布后快照版本）',
  `ip_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'IP ID',
  `brand_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '厂商/品牌 ID',
  `series_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '系列 ID',
  `sale_type` varchar(32) NOT NULL DEFAULT 'IN_STOCK' COMMENT '销售类型：IN_STOCK 现货 / PREORDER 预售',
  `shipped_quantity` int unsigned NOT NULL DEFAULT '0' COMMENT '已发货数量',
  `cost_amount_minor` bigint NOT NULL DEFAULT '0' COMMENT '成本价（分）',
  `cover_url` mediumtext NOT NULL COMMENT '封面图（URL 或 data URL）',
  `admin_json` mediumtext NOT NULL DEFAULT ('{}') COMMENT '后台商品扩展字段 JSON',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_product_code` (`tenant_id`, `product_code`),
  KEY `idx_catalog_product_status_updated` (`status`,`updated_at`,`id`),
  KEY `idx_catalog_product_ip` (`ip_id`),
  KEY `idx_catalog_product_brand` (`brand_id`),
  KEY `idx_catalog_product_series` (`series_id`),
  KEY `idx_catalog_product_sale_type` (`sale_type`)
) ENGINE=InnoDB AUTO_INCREMENT=800000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品头表';

-- IP ID 从 30001 开始，按 1 递增
CREATE TABLE IF NOT EXISTS `catalog_ips` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'IP ID',
  `name` varchar(128) NOT NULL COMMENT 'IP 名称',
  `sort_weight` int NOT NULL DEFAULT '0' COMMENT '排序权重（越大越靠前）',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_ip_name` (`tenant_id`, `name`),
  KEY `idx_catalog_ip_sort` (`sort_weight`,`id`)
) ENGINE=InnoDB AUTO_INCREMENT=30001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='IP 列表';

-- 品牌 ID 从 1001 开始，按 1 递增
CREATE TABLE IF NOT EXISTS `catalog_brands` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '品牌 ID',
  `name` varchar(128) NOT NULL COMMENT '品牌名称',
  `logo` varchar(512) NOT NULL DEFAULT '' COMMENT 'Logo 图片地址',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_brand_name` (`tenant_id`, `name`)
) ENGINE=InnoDB AUTO_INCREMENT=1001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='品牌列表';

-- 系列 ID 从 6000001 开始，按 1 递增
CREATE TABLE IF NOT EXISTS `catalog_series` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '系列 ID',
  `name` varchar(128) NOT NULL COMMENT '系列名称',
  `brand_id` bigint unsigned NOT NULL COMMENT '所属品牌 ID',
  `sort_weight` int NOT NULL DEFAULT '0' COMMENT '排序权重（越大越靠前）',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_series_brand_name` (`tenant_id`, `brand_id`,`name`),
  KEY `idx_catalog_series_sort` (`sort_weight`,`id`),
  KEY `fk_catalog_series_brand` (`brand_id`),
  CONSTRAINT `fk_catalog_series_brand` FOREIGN KEY (`brand_id`) REFERENCES `catalog_brands` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系列列表';

CREATE TABLE IF NOT EXISTS `sku_selections` (
  `sku_id` bigint unsigned NOT NULL COMMENT 'SKU ID',
  `option_id` bigint unsigned NOT NULL COMMENT '选项ID',
  `option_value_id` bigint unsigned NOT NULL COMMENT '选项值ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`sku_id`,`option_id`),
  UNIQUE KEY `uk_catalog_sku_option_value` (`tenant_id`, `sku_id`,`option_value_id`),
  KEY `idx_catalog_sov_value_sku` (`option_value_id`,`sku_id`),
  KEY `fk_catalog_sov_option` (`option_id`),
  CONSTRAINT `fk_catalog_sov_option` FOREIGN KEY (`option_id`) REFERENCES `product_options` (`id`),
  CONSTRAINT `fk_catalog_sov_sku` FOREIGN KEY (`sku_id`) REFERENCES `skus` (`id`),
  CONSTRAINT `fk_catalog_sov_value` FOREIGN KEY (`option_value_id`) REFERENCES `option_values` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='SKU 规格选择表';

CREATE TABLE IF NOT EXISTS `skus` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'SKU ID',
  `product_id` bigint unsigned NOT NULL COMMENT '所属商品ID',
  `sku_code` varchar(64) NOT NULL COMMENT 'SKU 编码（全局唯一）',
  `title` varchar(255) NOT NULL COMMENT 'SKU 标题',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '状态：1=DRAFT 2=ACTIVE 3=ARCHIVED',
  `fulfillment_mode` tinyint unsigned NOT NULL COMMENT '履约方式：1=PHYSICAL 2=DIGITAL 3=NONE',
  `sale_amount_minor` bigint NOT NULL COMMENT '售价（最小单位）',
  `reference_amount_minor` bigint NOT NULL COMMENT '参考价（最小单位）',
  `currency` char(3) NOT NULL COMMENT '币种（3 字母）',
  `external_code` varchar(128) NOT NULL DEFAULT '' COMMENT '外部编码',
  `version` bigint unsigned NOT NULL DEFAULT '1' COMMENT 'SKU 版本',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  KEY `idx_tenant` (`tenant_id`),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_sku_code` (`tenant_id`, `sku_code`),
  KEY `idx_catalog_sku_product_status` (`product_id`,`status`,`id`),
  KEY `idx_catalog_sku_external` (`external_code`),
  CONSTRAINT `fk_catalog_sku_product` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品 SKU 表';

-- IP 列表演示数据：仅在表为空时插入（可重复执行）


-- 品牌列表演示数据：仅在表为空时插入（可重复执行；倒序插入以匹配 ID 倒序展示）


-- 系列页涉及的品牌（增量补齐，可重复执行）


-- 系列列表演示数据：仅在表为空时插入（保留截图中的 ID 与排序）


-- 商品页涉及的 IP/品牌/系列（增量补齐，可重复执行）




-- 商品列表演示数据（倒序插入以匹配 ID 倒序展示）




SET FOREIGN_KEY_CHECKS = 1;

