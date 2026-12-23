-- ============================================================
-- gacha_catalog 商品目录 ID 序列
-- 用于创建商品及规格修订草稿时为商品/SKU/选项/选项值分配稳定 ID。
-- 初始值对齐目录 ID 区间，并跳过已有最大 ID，兼容已部署数据。
-- ============================================================

SET NAMES utf8mb4;
USE `gacha_catalog`;

CREATE TABLE IF NOT EXISTS `catalog_id_sequence` (
  `name` varchar(64) NOT NULL COMMENT '序列名称',
  `next_id` bigint unsigned NOT NULL COMMENT '下一个可用 ID',
  PRIMARY KEY (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品目录 ID 序列';

INSERT IGNORE INTO `catalog_id_sequence` (`name`, `next_id`)
SELECT 'product', GREATEST(800000001, COALESCE(MAX(`id`), 0) + 1) FROM `products`;

INSERT IGNORE INTO `catalog_id_sequence` (`name`, `next_id`)
SELECT 'sku', GREATEST(1, COALESCE(MAX(`id`), 0) + 1) FROM `skus`;

INSERT IGNORE INTO `catalog_id_sequence` (`name`, `next_id`)
SELECT 'option', GREATEST(1, COALESCE(MAX(`id`), 0) + 1) FROM `product_options`;

INSERT IGNORE INTO `catalog_id_sequence` (`name`, `next_id`)
SELECT 'option_value', GREATEST(1, COALESCE(MAX(`id`), 0) + 1) FROM `option_values`;
