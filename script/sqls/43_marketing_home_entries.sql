-- 首页快捷入口配置（小程序首页动态入口）
SET NAMES utf8mb4;
USE `gacha_marketing`;

CREATE TABLE IF NOT EXISTS `home_entries` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `tenant_id` bigint NOT NULL DEFAULT '1' COMMENT '租户ID',
  `entry_key` varchar(64) NOT NULL COMMENT '入口键',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '名称',
  `icon` varchar(32) NOT NULL DEFAULT '' COMMENT '图标字符',
  `icon_url` varchar(512) NOT NULL DEFAULT '' COMMENT '图标URL',
  `background` varchar(255) NOT NULL DEFAULT '' COMMENT '背景样式',
  `action` varchar(64) NOT NULL DEFAULT '' COMMENT '动作key',
  `path` varchar(255) NOT NULL DEFAULT '' COMMENT '跳转路径',
  `sort` int NOT NULL DEFAULT '0' COMMENT '排序',
  `visible` tinyint NOT NULL DEFAULT '1' COMMENT '是否展示',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_entry_key` (`tenant_id`,`entry_key`),
  KEY `idx_tenant_sort` (`tenant_id`,`visible`,`sort`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='首页快捷入口';

INSERT INTO `home_entries`
  (`tenant_id`,`entry_key`,`name`,`icon`,`icon_url`,`background`,`action`,`path`,`sort`,`visible`)
VALUES
  (1,'dig','挖宝','⛏','','linear-gradient(145deg, #b6ff3b, #42c94f)','dig','/pages/dig/index',1,1),
  (1,'codex','图鉴馆','📖','','linear-gradient(145deg, #ffd85a, #ff9f1a)','codex','',2,1),
  (1,'community','玩家社区','💬','','linear-gradient(145deg, #8dff9d, #24c46a)','community','',3,1),
  (1,'exchange','兑换中心','🎁','','linear-gradient(145deg, #ff9bd2, #b15cff)','exchange','/pages/campaigns/index',4,1),
  (1,'benefits','活动福利','⚡','','linear-gradient(145deg, #8fe8ff, #2b9bff)','benefits','/pages/tasks/index',5,1)
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`),`icon`=VALUES(`icon`),`background`=VALUES(`background`),`action`=VALUES(`action`),`path`=VALUES(`path`),`sort`=VALUES(`sort`),`visible`=VALUES(`visible`);
