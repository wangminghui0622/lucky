-- 删除对对碰未使用的历史表（幂等）
-- match_purchase_intents：旧购买意图表，当前购买流程未使用
-- match_champions / match_champion_events / match_champion_payouts：擂主/分成预留表，当前代码未接入
SET NAMES utf8mb4;
USE `gacha_play`;

DROP TABLE IF EXISTS `match_champion_payouts`;
DROP TABLE IF EXISTS `match_champion_events`;
DROP TABLE IF EXISTS `match_champions`;
DROP TABLE IF EXISTS `match_purchase_intents`;
