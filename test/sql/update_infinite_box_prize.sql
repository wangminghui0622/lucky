SET NAMES utf8mb4;
USE `gacha_play`;

UPDATE `infinite_prizes`
SET `name` = '毛绒惊喜宝箱',
    `box_template_id` = 9911,
    `image_url` = 'http://192.168.197.128:9321/console/v2/api/uploads/25a5a88e998a16e5cdc230a0f9fc0c6d.png'
WHERE `tenant_id` = 1 AND `pool_id` = 2000001 AND `prize_index` = 6;
