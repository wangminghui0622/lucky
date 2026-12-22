-- ============================================================
-- gacha_assets - 支付对账
-- 渠道结算明细与差异/缺失问题跟踪。
-- provider：1 微信支付 2 支付宝 3 汇付（lucky 当前映射为 wechat / alipay / bank）
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_assets`;

CREATE TABLE IF NOT EXISTS `payment_provider_settlement` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `provider` tinyint NOT NULL COMMENT '支付渠道：1微信 2支付宝 3汇付',
  `merchant_account_id` varchar(64) NOT NULL COMMENT '商户账户ID',
  `settlement_date` date NOT NULL COMMENT '结算日期',
  `line_id` varchar(128) NOT NULL COMMENT '渠道明细ID',
  `provider_order_id` varchar(128) NOT NULL COMMENT '渠道订单号',
  `gross_minor` bigint NOT NULL DEFAULT '0' COMMENT '总金额（分）',
  `fee_minor` bigint NOT NULL DEFAULT '0' COMMENT '手续费（分）',
  `net_minor` bigint NOT NULL DEFAULT '0' COMMENT '结算净额（分）',
  `currency` varchar(16) NOT NULL DEFAULT 'CNY' COMMENT '币种',
  `state` tinyint NOT NULL DEFAULT '2' COMMENT '状态：1已匹配 2有差异',
  `discrepancy_code` varchar(64) NOT NULL DEFAULT '' COMMENT '差异码',
  `order_id` bigint NOT NULL DEFAULT '0' COMMENT '支付单ID',
  `attempt_id` bigint NOT NULL DEFAULT '0' COMMENT '支付尝试ID（当前等于支付单ID）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_settlement_line` (`tenant_id`,`provider`,`merchant_account_id`,`line_id`),
  UNIQUE KEY `uk_settlement_order` (`tenant_id`,`provider`,`merchant_account_id`,`provider_order_id`),
  KEY `idx_settlement_day` (`tenant_id`,`provider`,`merchant_account_id`,`settlement_date`,`id`),
  CONSTRAINT `chk_settlement_amount` CHECK (`gross_minor` > 0 AND `fee_minor` >= 0 AND `net_minor` >= 0 AND `gross_minor` = `fee_minor` + `net_minor`),
  CONSTRAINT `chk_settlement_state` CHECK (`state` IN (1,2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付渠道结算明细';

CREATE TABLE IF NOT EXISTS `payment_provider_reconciliation_issue` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `provider` tinyint NOT NULL COMMENT '支付渠道：1微信 2支付宝 3汇付',
  `merchant_account_id` varchar(64) NOT NULL COMMENT '商户账户ID',
  `settlement_date` date NOT NULL COMMENT '结算日期',
  `issue_type` tinyint NOT NULL DEFAULT '1' COMMENT '问题类型：1渠道缺失（平台已支付，渠道无结算明细）',
  `provider_order_id` varchar(128) NOT NULL DEFAULT '' COMMENT '渠道订单号',
  `order_id` bigint NOT NULL DEFAULT '0' COMMENT '支付单ID',
  `attempt_id` bigint NOT NULL DEFAULT '0' COMMENT '支付尝试ID（当前等于支付单ID）',
  `expected_gross_minor` bigint NOT NULL DEFAULT '0' COMMENT '应收总金额（分）',
  `currency` varchar(16) NOT NULL DEFAULT 'CNY' COMMENT '币种',
  `resolved_settlement_id` bigint NOT NULL DEFAULT '0' COMMENT '已解决的结算明细ID',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `resolved_at` datetime DEFAULT NULL COMMENT '解决时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_reconciliation_issue` (`tenant_id`,`provider`,`merchant_account_id`,`settlement_date`,`issue_type`,`attempt_id`),
  KEY `idx_reconciliation_issue_open` (`tenant_id`,`provider`,`merchant_account_id`,`settlement_date`,`resolved_at`,`id`),
  KEY `idx_reconciliation_issue_order` (`tenant_id`,`provider`,`merchant_account_id`,`provider_order_id`),
  CONSTRAINT `chk_reconciliation_issue_amount` CHECK (`expected_gross_minor` >= 0),
  CONSTRAINT `chk_reconciliation_issue_type` CHECK (`issue_type` = 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付对账缺失与差异问题';
