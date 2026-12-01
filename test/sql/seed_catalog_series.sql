SET NAMES utf8mb4;

INSERT INTO `catalog_brands` (`id`, `tenant_id`, `name`, `logo`, `created_at`, `updated_at`) VALUES
  (486, 1, 'LV', '', NOW(3), NOW(3)),
  (487, 1, 'JND Studios', '', NOW(3), NOW(3)),
  (488, 1, 'HotToys', '', NOW(3), NOW(3)),
  (489, 1, 'Prime 1 Studio', '', NOW(3), NOW(3)),
  (490, 1, 'Funism玩乐主义', '', NOW(3), NOW(3)),
  (491, 1, '海澜之家', '', NOW(3), NOW(3)),
  (492, 1, 'TES', '', NOW(3), NOW(3)),
  (493, 1, 'LELABO BERGAMOTE', '', NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `updated_at` = NOW(3);

INSERT INTO `catalog_series` (`id`, `tenant_id`, `name`, `brand_id`, `sort_weight`, `created_at`, `updated_at`) VALUES
  (72,  1, 'LV',             486, 13, NOW(3), NOW(3)),
  (12,  1, 'KOJUN WORKS',    487, 10, NOW(3), NOW(3)),
  (11,  1, 'HMS001',         487, 9,  NOW(3), NOW(3)),
  (10,  1, 'CAS0001',        487, 8,  NOW(3), NOW(3)),
  (9,   1, 'MMS484',         488, 7,  NOW(3), NOW(3)),
  (8,   1, '珍藏品摆件',      488, 6,  NOW(3), NOW(3)),
  (7,   1, 'TMS158',         488, 5,  NOW(3), NOW(3)),
  (6,   1, '胶发版',          488, 4,  NOW(3), NOW(3)),
  (74,  1, 'HDMMDS-02',      489, 3,  NOW(3), NOW(3)),
  (4,   1, '宝可梦',          490, 3,  NOW(3), NOW(3)),
  (818, 1, '鬼刀作品',        475, 2,  NOW(3), NOW(3)),
  (815, 1, '手办雕像系列',     477, 2,  NOW(3), NOW(3)),
  (313, 1, '男士腰带',        491, 2,  NOW(3), NOW(3)),
  (280, 1, '手办系列1',       492, 2,  NOW(3), NOW(3)),
  (209, 1, '香香系列',        493, 2,  NOW(3), NOW(3))
ON DUPLICATE KEY UPDATE
  `name` = VALUES(`name`),
  `brand_id` = VALUES(`brand_id`),
  `sort_weight` = VALUES(`sort_weight`),
  `updated_at` = NOW(3);
