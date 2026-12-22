-- 支付路由策略（对齐 server_v2 payment_route_policy / payment_route_candidate）
SET NAMES utf8mb4;
USE `gacha_assets`;

CREATE TABLE IF NOT EXISTS `payment_route_policy` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL,
  `channel` tinyint NOT NULL COMMENT '1 wechat 2 alipay',
  `scene` tinyint NOT NULL COMMENT '1 app 2 mini_program 3 h5',
  `mode` tinyint NOT NULL DEFAULT '1' COMMENT '1 auto 2 pinned',
  `pinned_provider` tinyint NOT NULL DEFAULT '0' COMMENT '1 wechat 2 alipay 3 huifu',
  `pinned_merchant_account_id` varchar(64) NOT NULL DEFAULT '',
  `version` bigint NOT NULL DEFAULT '1',
  `updated_by` bigint NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_payment_route_scope` (`tenant_id`,`channel`,`scene`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付路由策略';

CREATE TABLE IF NOT EXISTS `payment_route_candidate` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `policy_id` bigint unsigned NOT NULL,
  `provider` tinyint NOT NULL COMMENT '1 wechat 2 alipay 3 huifu',
  `merchant_account_id` varchar(64) NOT NULL DEFAULT '',
  `priority` int NOT NULL DEFAULT '0',
  `weight` int NOT NULL DEFAULT '100',
  `enabled` tinyint NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_payment_route_candidate` (`policy_id`,`provider`,`merchant_account_id`),
  KEY `idx_payment_route_candidate` (`policy_id`,`enabled`,`priority`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付路由候选';

INSERT INTO `payment_route_policy`
  (`tenant_id`,`channel`,`scene`,`mode`,`pinned_provider`,`pinned_merchant_account_id`,`version`,`updated_by`)
SELECT 1,2,3,1,0,'',1,1
WHERE NOT EXISTS (SELECT 1 FROM `payment_route_policy` WHERE `tenant_id`=1 AND `channel`=2 AND `scene`=3);

INSERT INTO `payment_route_candidate`
  (`policy_id`,`provider`,`merchant_account_id`,`priority`,`weight`,`enabled`)
SELECT p.`id`,2,'local',1,100,1
FROM `payment_route_policy` p
WHERE p.`tenant_id`=1 AND p.`channel`=2 AND p.`scene`=3
  AND NOT EXISTS (
    SELECT 1 FROM `payment_route_candidate` c
    WHERE c.`policy_id`=p.`id` AND c.`provider`=2 AND c.`merchant_account_id`='local'
  );
