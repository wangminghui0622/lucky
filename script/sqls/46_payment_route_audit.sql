-- 支付路由审计快照，对齐 server_v2 payment_route_audit
SET NAMES utf8mb4;
USE `gacha_assets`;

CREATE TABLE IF NOT EXISTS `payment_route_audit` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `policy_id` bigint unsigned NOT NULL,
  `tenant_id` bigint NOT NULL,
  `old_version` bigint NOT NULL DEFAULT '0',
  `new_version` bigint NOT NULL DEFAULT '1',
  `operator_user_id` bigint NOT NULL DEFAULT '0',
  `old_snapshot` json DEFAULT NULL,
  `new_snapshot` json NOT NULL,
  `changed_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_payment_route_audit_version` (`policy_id`,`new_version`),
  KEY `idx_payment_route_audit_tenant` (`tenant_id`,`changed_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付路由审计快照';
