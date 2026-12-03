-- 对对碰超吉 BUFF 字段（幂等）
SET NAMES utf8mb4;
USE `gacha_play`;

DROP PROCEDURE IF EXISTS `migrate_match_buff`;

DELIMITER $$
CREATE PROCEDURE `migrate_match_buff`()
BEGIN
  IF NOT EXISTS(
      SELECT 1 FROM information_schema.columns
      WHERE table_schema = DATABASE()
        AND table_name = 'match_sessions'
        AND column_name = 'buff_offered'
    ) THEN
    ALTER TABLE `match_sessions`
      ADD COLUMN `buff_offered` tinyint NOT NULL DEFAULT '0' COMMENT '是否出现超吉BUFF互动：1=是' AFTER `second_destiny_pattern`;
  END IF;

  IF NOT EXISTS(
      SELECT 1 FROM information_schema.columns
      WHERE table_schema = DATABASE()
        AND table_name = 'match_sessions'
        AND column_name = 'buff_active'
    ) THEN
    ALTER TABLE `match_sessions`
      ADD COLUMN `buff_active` tinyint NOT NULL DEFAULT '0' COMMENT '超吉BUFF是否激活：1=是' AFTER `buff_offered`;
  END IF;

  IF NOT EXISTS(
      SELECT 1 FROM information_schema.columns
      WHERE table_schema = DATABASE()
        AND table_name = 'match_sessions'
        AND column_name = 'buff_choice'
    ) THEN
    ALTER TABLE `match_sessions`
      ADD COLUMN `buff_choice` tinyint NOT NULL DEFAULT '0' COMMENT '超吉BUFF选择的图案 0=未选择' AFTER `buff_active`;
  END IF;
END$$
DELIMITER ;

CALL `migrate_match_buff`();
DROP PROCEDURE IF EXISTS `migrate_match_buff`;
