-- 对对碰表名统一迁移（幂等）
-- 旧表：match_appearances / memory_match_appearances / memory_match_deck_templates / memory_match_global_rules
-- 新表：match_user_appearances / match_appearance_presets / match_deck_templates / match_global_rules
--
-- 说明：
--   match_user_appearances  用户每个赏池选择的卡面/卡背
--   match_appearance_presets 后台配置的卡面/卡背外观池
SET NAMES utf8mb4;
USE `gacha_play`;

DROP PROCEDURE IF EXISTS `migrate_match_table_names`;

DELIMITER $$
CREATE PROCEDURE `migrate_match_table_names`()
BEGIN
  IF EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'match_appearances'
    ) AND NOT EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'match_user_appearances'
    ) THEN
    RENAME TABLE `match_appearances` TO `match_user_appearances`;
  END IF;

  IF EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'memory_match_appearances'
    ) AND NOT EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'match_appearance_presets'
    ) THEN
    RENAME TABLE `memory_match_appearances` TO `match_appearance_presets`;
  END IF;

  IF EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'memory_match_deck_templates'
    ) AND NOT EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'match_deck_templates'
    ) THEN
    RENAME TABLE `memory_match_deck_templates` TO `match_deck_templates`;
  END IF;

  IF EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'memory_match_global_rules'
    ) AND NOT EXISTS(
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = DATABASE() AND table_name = 'match_global_rules'
    ) THEN
    RENAME TABLE `memory_match_global_rules` TO `match_global_rules`;
  END IF;
END$$
DELIMITER ;

CALL `migrate_match_table_names`();
DROP PROCEDURE IF EXISTS `migrate_match_table_names`;
