SET NAMES utf8mb4;

INSERT INTO `catalog_ips` (`id`, `tenant_id`, `name`, `sort_weight`, `created_at`, `updated_at`) VALUES
  (369, 1, '泡泡玛特', 56, NOW(3), NOW(3)),
  (370, 1, 'GUCCI 古驰', 55, NOW(3), NOW(3)),
  (371, 1, 'MEGA SPACE MOLLY x CLOT', 54, NOW(3), NOW(3)),
  (372, 1, 'CPB', 53, NOW(3), NOW(3)),
  (373, 1, 'Dior', 52, NOW(3), NOW(3)),
  (374, 1, 'DIPTYQUE 蒂普提克', 51, NOW(3), NOW(3)),
  (375, 1, '香奈儿', 50, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `sort_weight` = VALUES(`sort_weight`),
  `updated_at` = NOW(3);

INSERT INTO `catalog_brands` (`id`, `tenant_id`, `name`, `logo`, `created_at`, `updated_at`) VALUES
  (494, 1, '泡泡玛特', '', NOW(3), NOW(3)),
  (495, 1, 'GUCCI 古驰', '', NOW(3), NOW(3)),
  (496, 1, 'CPB 肌肤之钥', '', NOW(3), NOW(3)),
  (497, 1, 'Dior', '', NOW(3), NOW(3)),
  (498, 1, '香奈儿', '', NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `updated_at` = NOW(3);

INSERT INTO `catalog_series` (`id`, `tenant_id`, `name`, `brand_id`, `sort_weight`, `created_at`, `updated_at`) VALUES
  (826, 1, '泡泡玛特', 494, 20, NOW(3), NOW(3)),
  (827, 1, 'GUCCI 古驰', 495, 19, NOW(3), NOW(3)),
  (828, 1, 'MEGA SPACE MOLLY x CLOT', 485, 18, NOW(3), NOW(3)),
  (829, 1, 'CPB 肌肤之钥', 496, 17, NOW(3), NOW(3)),
  (830, 1, '护肤系列3', 496, 16, NOW(3), NOW(3)),
  (831, 1, 'Dior', 497, 15, NOW(3), NOW(3)),
  (832, 1, 'DIPTYQUE 蒂普提克', 484, 14, NOW(3), NOW(3)),
  (833, 1, '香奈儿', 498, 13, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `brand_id` = VALUES(`brand_id`),
  `sort_weight` = VALUES(`sort_weight`),
  `updated_at` = NOW(3);

DELETE FROM `products` WHERE `id` IN (800000001, 800000002, 800000003);

INSERT INTO `products`
  (`id`, `product_code`, `title`, `status`, `version`, `ip_id`, `brand_id`, `series_id`, `sale_type`,
   `shipped_quantity`, `cost_amount_minor`, `cover_url`, `admin_json`, `created_at`, `updated_at`, `tenant_id`)
VALUES
  (9077567999283708, 'P9077567999283708', 'POP MART x CLOT 杠上开盲盒 拆袋拆盒 随机1个', 2, 1, 369, 494, 826, 'IN_STOCK', 0, 19900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283707, 'P9077567999283707', 'GUCCI 2026圣诞限定 唇蜜6.5ml', 2, 1, 370, 495, 827, 'IN_STOCK', 0, 23900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283706, 'P9077567999283706', 'GUCCI 2026圣诞限定 小金管口红倾色绒雾唇膏哑光自然色气3.5g（随机颜色）', 2, 1, 370, 495, 827, 'IN_STOCK', 0, 29900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283705, 'P9077567999283705', 'MEGA SPACE MOLLY x CLOT 杠上开盲盒 搪胶挂件', 2, 1, 371, 485, 828, 'IN_STOCK', 0, 32900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283704, 'P9077567999283704', 'GUCCI 2026圣诞限定 腮红5.5g', 2, 1, 370, 495, 827, 'IN_STOCK', 0, 35900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283703, 'P9077567999283703', 'CPB 2026圣诞节假期限定 琉金唇膏4g', 2, 1, 372, 496, 830, 'IN_STOCK', 0, 35900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283702, 'P9077567999283702', 'CPB 2026圣诞节假期限定 隔离霜37ml', 2, 1, 372, 496, 829, 'IN_STOCK', 0, 39900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283701, 'P9077567999283701', 'POP MART x CLOT 杠上开盲盒 拆袋拆盒 整端3个', 2, 1, 369, 494, 826, 'IN_STOCK', 0, 49900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283700, 'P9077567999283700', 'POP MART x CLOT 杠上开盲盒 骰子包装 潮流衍生品', 2, 1, 369, 494, 826, 'IN_STOCK', 0, 49900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283699, 'P9077567999283699', 'DIOR 2026圣诞限定 首饰盒五色眼影10.1g', 2, 1, 373, 497, 831, 'IN_STOCK', 0, 51900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283698, 'P9077567999283698', 'MEGA SPACE MOLLY x CLOT 杠上开盲盒 骰子挂件 潮流衍生品', 2, 1, 371, 485, 828, 'IN_STOCK', 0, 54900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283697, 'P9077567999283697', 'GUCCI 2026圣诞限定 气垫14g', 2, 1, 370, 495, 827, 'IN_STOCK', 0, 55900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283696, 'P9077567999283696', 'CPB 2026圣诞节假期限定 精华水170ml', 2, 1, 372, 496, 829, 'IN_STOCK', 0, 59900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283695, 'P9077567999283695', 'DIPTYQUE 蒂普提克 2026冬日限定 香氛蜡烛烛台', 2, 1, 374, 484, 832, 'IN_STOCK', 0, 59900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1),
  (9077567999283694, 'P9077567999283694', 'CHANEL 2026圣诞限定系列 眼影盘+收纳包', 2, 1, 375, 498, 833, 'IN_STOCK', 0, 69900, '', '{"totalStock":100,"frozenStock":0,"saleAmountMinor":0,"halfBodyImage":"","thumbUrl":"","detailIntro":"","detailImages":[],"detailParams":[]}', NOW(3), NOW(3), 1)
ON DUPLICATE KEY UPDATE
  `title` = VALUES(`title`),
  `status` = VALUES(`status`),
  `ip_id` = VALUES(`ip_id`),
  `brand_id` = VALUES(`brand_id`),
  `series_id` = VALUES(`series_id`),
  `sale_type` = VALUES(`sale_type`),
  `cost_amount_minor` = VALUES(`cost_amount_minor`),
  `cover_url` = VALUES(`cover_url`),
  `admin_json` = VALUES(`admin_json`),
  `updated_at` = NOW(3);
