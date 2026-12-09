-- 火模式单笔最多 200 抽；当前赏池单价 10 元时单笔最高 2000 元，
-- 将“大额订单”风控阈值从 800 元调整到 5000 元，避免正常 100/200 抽被拦截。
SET NAMES utf8mb4;
USE `gacha_base`;

UPDATE `risk_rules`
SET `expected_value` = '500000',
    `updated_at` = NOW()
WHERE `tenant_id` = 1 AND `rule_no` = 'rule.amount.high';

SELECT `rule_no`, `fact_key`, `op`, `expected_value`, `action`, `enabled`
FROM `risk_rules`
WHERE `tenant_id` = 1 AND `rule_no` = 'rule.amount.high';
