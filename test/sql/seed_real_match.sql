-- 真实环境样例：对对碰外观池 + 赏池封面
SET NAMES utf8mb4;
USE `gacha_play`;

DELETE FROM `match_appearance_presets`
WHERE `tenant_id` = 1 AND `appearance_type` IN (1, 2);

INSERT INTO `match_appearance_presets`
  (`tenant_id`, `appearance_type`, `name`, `image_url`, `back_image_url`, `status`, `free`, `exchange_points`, `function_type`, `function_config`, `weight`)
VALUES
  (1, 2, '星空卡背', 'http://192.168.197.128:9321/console/v2/api/uploads/370405845fdf9d8801ad1c091d259279.png', 'http://192.168.197.128:9321/console/v2/api/uploads/7739755fcd1e3330bed2d6d5a086b2d6.png', 1, 1, 0.00, '', '', 0),
  (1, 2, '鎏金卡背', 'http://192.168.197.128:9321/console/v2/api/uploads/87e3b759579b6d9dbe5786e7683e5982.png', 'http://192.168.197.128:9321/console/v2/api/uploads/2aed7e64e4a1fbacaf034baf8facdf46.png', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 01', 'http://192.168.197.128:9321/console/v2/api/uploads/06f21e407834bf92913603e2c16a06c6.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 02', 'http://192.168.197.128:9321/console/v2/api/uploads/e7c17d7a2d23bd5615637e607b782fd4.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 03', 'http://192.168.197.128:9321/console/v2/api/uploads/7232ad81bd9dc060d136bad532df024a.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 04', 'http://192.168.197.128:9321/console/v2/api/uploads/121b9c5be40a9ad294960e2c524446f2.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 05', 'http://192.168.197.128:9321/console/v2/api/uploads/6356f589a9d9d5abe99673c338c4f226.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 06', 'http://192.168.197.128:9321/console/v2/api/uploads/0e7756d3a15a722a926d454457d53131.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 07', 'http://192.168.197.128:9321/console/v2/api/uploads/a85d26aa9b1399ce69b69f04ce7c4509.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 08', 'http://192.168.197.128:9321/console/v2/api/uploads/4e3fec908711723d5d097c3999ff1cd2.png', '', 1, 1, 0.00, '', '', 0),
  (1, 1, '高达卡面 09', 'http://192.168.197.128:9321/console/v2/api/uploads/adf87ab5a28979aac072689170470334.png', '', 1, 1, 0.00, '', '', 0);

UPDATE `match_pools`
SET `config_json` = JSON_SET(COALESCE(NULLIF(`config_json`, ''), '{}'), '$.coverImage',
  'http://192.168.197.128:9321/console/v2/api/uploads/bee61a08d22cea5a1b31ec1e746e08ba.png')
WHERE `tenant_id` = 1 AND `id` IN (3000001, 3000002, 3000003);

USE `gacha_catalog`;
UPDATE `products` SET `status` = 3 WHERE `tenant_id` = 1 AND `id` BETWEEN 800000001 AND 800000015;
UPDATE `products` SET `status` = 2 WHERE `tenant_id` = 1 AND `id` BETWEEN 800000016 AND 800000031;
