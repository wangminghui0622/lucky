SET NAMES utf8mb4;

INSERT INTO `catalog_ips` (`id`, `tenant_id`, `name`, `sort_weight`, `created_at`, `updated_at`) VALUES
  (365, 1, '布兰兔', 44, NOW(3), NOW(3)),
  (368, 1, '宇宙的猜想', 43, NOW(3), NOW(3)),
  (364, 1, 'Handhandhand', 42, NOW(3), NOW(3)),
  (367, 1, '欧舒丹', 41, NOW(3), NOW(3)),
  (366, 1, '野兽派', 40, NOW(3), NOW(3)),
  (363, 1, 'BYREDO', 39, NOW(3), NOW(3)),
  (362, 1, 'Baccarat', 38, NOW(3), NOW(3)),
  (35, 1, '奢侈品', 37, NOW(3), NOW(3)),
  (33, 1, '富士山', 36, NOW(3), NOW(3)),
  (32, 1, '蝙蝠侠', 35, NOW(3), NOW(3)),
  (31, 1, '英雄联盟', 34, NOW(3), NOW(3)),
  (30, 1, '变形金刚', 33, NOW(3), NOW(3)),
  (29, 1, '剑风传奇', 32, NOW(3), NOW(3)),
  (28, 1, '生化危机', 31, NOW(3), NOW(3)),
  (27, 1, '明日方舟', 30, NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `sort_weight` = VALUES(`sort_weight`),
  `updated_at` = NOW(3);

INSERT INTO `catalog_brands` (`id`, `tenant_id`, `name`, `logo`, `created_at`, `updated_at`) VALUES
  (485, 1, 'MEGA SPACE MOLLY x CLOT', '', NOW(3), NOW(3)),
  (484, 1, 'DIPTYQUE 蒂普提克', '', NOW(3), NOW(3)),
  (483, 1, '刺客信条', '', NOW(3), NOW(3)),
  (482, 1, '梦见堂', '', NOW(3), NOW(3)),
  (481, 1, 'BearPandax玄机科技', '', NOW(3), NOW(3)),
  (480, 1, 'EinStudio', '', NOW(3), NOW(3)),
  (479, 1, '末那魂燃', '', NOW(3), NOW(3)),
  (478, 1, '玄机科技', '', NOW(3), NOW(3)),
  (477, 1, '闪鹰', '', NOW(3), NOW(3)),
  (476, 1, '天工造物', '', NOW(3), NOW(3)),
  (475, 1, 'Innate Art x玄机科技', '', NOW(3), NOW(3)),
  (474, 1, '梦WLOP', '', NOW(3), NOW(3)),
  (473, 1, 'EinStudio+WLOP玄机科技', '', NOW(3), NOW(3)),
  (472, 1, 'TRIEAGLES', '', NOW(3), NOW(3)),
  (471, 1, 'Serise雕像', '', NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `logo` = VALUES(`logo`),
  `updated_at` = NOW(3);
