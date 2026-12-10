-- 火模式单笔最多 200 抽；将“大额订单”风控阈值从 800 元调整到 10 万元，
-- 避免正常 100/200 抽以及高单价赏池被拦截。
SET NAMES utf8mb4;
USE `gacha_base`;

UPDATE `risk_rules`
SET `expected_value` = '10000000',
    `updated_at` = NOW()
WHERE `tenant_id` = 1 AND `rule_no` = 'rule.amount.high';

SELECT `rule_no`, `fact_key`, `op`, `expected_value`, `action`, `enabled`
FROM `risk_rules`
WHERE `tenant_id` = 1 AND `rule_no` = 'rule.amount.high';
