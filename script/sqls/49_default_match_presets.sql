-- 新库默认对碰面预设与背预设种子（仅当租户 1 尚无启用的对应预设时写入）
SET NAMES utf8mb4;
USE `gacha_play`;

SET @has_face := (
  SELECT COUNT(*) FROM `match_appearance_presets`
  WHERE `tenant_id` = 1 AND `appearance_type` = 1 AND `status` = 1
);
INSERT INTO `match_appearance_presets`
  (`tenant_id`, `appearance_type`, `name`, `image_url`, `back_image_url`, `status`, `free`,
   `exchange_points`, `function_type`, `function_config`, `weight`)
SELECT 1, 1, seed.`name`, seed.`image_url`, '', 1, 1, 0.00, '', '', 0
FROM (
  SELECT '默认图案 01' AS `name`, '/static/art/avatar.png' AS `image_url`
  UNION ALL SELECT '默认图案 02', '/static/art/box-1.png'
  UNION ALL SELECT '默认图案 03', '/static/art/box-2.png'
  UNION ALL SELECT '默认图案 04', '/static/art/box-3.png'
  UNION ALL SELECT '默认图案 05', '/static/art/gashapon.png'
  UNION ALL SELECT '默认图案 06', '/static/art/hero-1.png'
  UNION ALL SELECT '默认图案 07', '/static/art/hero-2.png'
  UNION ALL SELECT '默认图案 08', '/static/art/hero-3.png'
  UNION ALL SELECT '默认图案 09', '/static/art/invite-qr.png'
) AS seed
WHERE @has_face = 0;

SET @has_back := (
  SELECT COUNT(*) FROM `match_appearance_presets`
  WHERE `tenant_id` = 1 AND `appearance_type` = 2 AND `status` = 1
);
INSERT INTO `match_appearance_presets`
  (`tenant_id`, `appearance_type`, `name`, `image_url`, `back_image_url`, `status`, `free`,
   `exchange_points`, `function_type`, `function_config`, `weight`)
SELECT 1, 2, seed.`name`, seed.`image_url`, seed.`back_image_url`, 1, 1, 0.00, '', '', 0
FROM (
  SELECT '默认蓝背' AS `name`, '/static/art/box-1.png' AS `image_url`, '/static/art/hero-1.png' AS `back_image_url`
  UNION ALL SELECT '默认金背', '/static/art/box-2.png', '/static/art/hero-2.png'
  UNION ALL SELECT '默认红背', '/static/art/box-3.png', '/static/art/hero-3.png'
) AS seed
WHERE @has_back = 0;
