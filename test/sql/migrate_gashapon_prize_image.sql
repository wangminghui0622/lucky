-- 吉祥赏奖品增加商品图片字段（幂等）
SET NAMES utf8mb4;
USE `gacha_play`;

DROP PROCEDURE IF EXISTS `migrate_gashapon_prize_image`;

DELIMITER $$
CREATE PROCEDURE `migrate_gashapon_prize_image`()
BEGIN
  IF NOT EXISTS(
      SELECT 1 FROM information_schema.columns
      WHERE table_schema = DATABASE()
        AND table_name = 'gashapon_prizes'
        AND column_name = 'image_url'
    ) THEN
    ALTER TABLE `gashapon_prizes`
      ADD COLUMN `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '商品图片' AFTER `sku_id`;
  END IF;
END$$
DELIMITER ;

CALL `migrate_gashapon_prize_image`();
DROP PROCEDURE IF EXISTS `migrate_gashapon_prize_image`;
