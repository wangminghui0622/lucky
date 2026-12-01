-- ============================================================
-- 宝箱开箱测试数据：DIOR 宝箱模板 + 3 个掉落物品
-- 仅测试环境执行
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

DELETE FROM `box_drop_items` WHERE `tenant_id` = 1 AND `template_id` = 9001;
DELETE FROM `box_templates` WHERE `tenant_id` = 1 AND `id` = 9001;

INSERT INTO `box_templates`
  (`id`, `tenant_id`, `name`, `description`, `image_url`, `expires_days`, `daily_open_limit`, `status`)
VALUES
  (9001, 1, 'DIOR 宝箱', '测试宝箱', '', 0, 0, 1);

INSERT INTO `box_drop_items`
  (`tenant_id`, `template_id`, `item_no`, `sku_id`, `name`, `image_url`, `weight`, `quantity`, `remaining`)
VALUES
  (1, 9001, 1, 5001, 'DIOR 香水', '', 30, -1, -1),
  (1, 9001, 2, 5002, 'DIOR 口红', '', 35, -1, -1),
  (1, 9001, 3, 5003, 'DIOR 套装', '', 35, -1, -1);
