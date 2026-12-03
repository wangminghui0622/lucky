-- 无限赏真实展示：中文赏别 + 宝箱奖
SET NAMES utf8mb4;
USE `gacha_play`;

UPDATE `infinite_prizes` SET `grade` = '超神款' WHERE `tenant_id` = 1 AND `pool_id` = 2000001 AND `prize_index` = 1;
UPDATE `infinite_prizes` SET `grade` = '超神款' WHERE `tenant_id` = 1 AND `pool_id` = 2000001 AND `prize_index` = 2;
UPDATE `infinite_prizes` SET `grade` = '欧皇款' WHERE `tenant_id` = 1 AND `pool_id` = 2000001 AND `prize_index` IN (3, 4, 5);
UPDATE `infinite_prizes`
SET `name` = '欧气宝箱', `grade` = '宝箱赏', `weight` = 1, `stock_mode` = 2,
    `quantity` = -1, `remaining` = -1, `is_prize` = 1, `prize_kind` = 5,
    `image_url` = 'http://192.168.197.128:9321/console/v2/api/uploads/25a5a88e998a16e5cdc230a0f9fc0c6d.png',
    `sku_id` = 0, `box_template_id` = 9907
WHERE `tenant_id` = 1 AND `pool_id` = 2000001 AND `prize_index` = 6;

UPDATE `infinite_prizes` SET `grade` = '超神款' WHERE `tenant_id` = 1 AND `pool_id` = 2000002 AND `prize_index` IN (1, 2);
UPDATE `infinite_prizes` SET `grade` = '超神款' WHERE `tenant_id` = 1 AND `pool_id` = 2000002 AND `prize_index` = 3;
UPDATE `infinite_prizes` SET `grade` = '欧皇款' WHERE `tenant_id` = 1 AND `pool_id` = 2000002 AND `prize_index` IN (4, 5, 6);
