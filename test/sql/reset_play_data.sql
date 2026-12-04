-- ============================================================
-- 重置三玩法全部游玩数据，便于从 0 创建赏池重新体验。
--
-- 会清空：
--   gacha_play   吉祥赏 / 无限赏 / 对对碰的赏池、奖品、库存、订单、记录、奖品、outbox、吉仓、开箱记录、操作日志
--   gacha_trade  抽赏订单 / 状态日志 / outbox
--   gacha_assets 支付单 / 回调 / 退款 / 冻结单 / 钱包流水 / outbox
--   gacha_base   资格决策日志 / 风控案例
--   gacha_marketing 报价锁
--
-- 会保留：
--   商品目录、宝箱模板与掉落、对对碰全局规则/牌桌/外观预设、
--   资格策略、风控规则、优惠券/活动/公告等配置数据。
--
-- 执行后会把钱包余额重置为：
--   现金 1,000,000 分 / 积分 100,000 / 吉祥值 100,000，held=0。
--
-- 仅用于测试/演示环境，执行前请先备份。
-- ============================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ---------- gacha_play：吉祥赏 ----------
TRUNCATE TABLE gacha_play.gashapon_awards;
TRUNCATE TABLE gacha_play.gashapon_order_buckets;
TRUNCATE TABLE gacha_play.gashapon_buckets;
TRUNCATE TABLE gacha_play.gashapon_orders;
TRUNCATE TABLE gacha_play.gashapon_outbox_events;
TRUNCATE TABLE gacha_play.gashapon_participants;
TRUNCATE TABLE gacha_play.gashapon_participations;
TRUNCATE TABLE gacha_play.gashapon_pools;
TRUNCATE TABLE gacha_play.gashapon_prize_counters;
TRUNCATE TABLE gacha_play.gashapon_prizes;
TRUNCATE TABLE gacha_play.gashapon_records;

-- ---------- gacha_play：无限赏 ----------
TRUNCATE TABLE gacha_play.infinite_awards;
TRUNCATE TABLE gacha_play.infinite_orders;
TRUNCATE TABLE gacha_play.infinite_outbox_events;
TRUNCATE TABLE gacha_play.infinite_pools;
TRUNCATE TABLE gacha_play.infinite_prize_groups;
TRUNCATE TABLE gacha_play.infinite_prizes;
TRUNCATE TABLE gacha_play.infinite_records;

-- ---------- gacha_play：对对碰 ----------
TRUNCATE TABLE gacha_play.match_user_appearances;
TRUNCATE TABLE gacha_play.match_awards;
TRUNCATE TABLE gacha_play.match_outbox_events;
TRUNCATE TABLE gacha_play.match_pools;
TRUNCATE TABLE gacha_play.match_prizes;
TRUNCATE TABLE gacha_play.match_records;
TRUNCATE TABLE gacha_play.match_rounds;
TRUNCATE TABLE gacha_play.match_sessions;
TRUNCATE TABLE gacha_play.match_settlements;

-- ---------- 吉仓 / 操作日志 ----------
TRUNCATE TABLE gacha_play.user_warehouse_items;
TRUNCATE TABLE gacha_play.box_open_records;
TRUNCATE TABLE gacha_play.pool_operation_logs;

-- ---------- gacha_trade：抽赏订单 ----------
TRUNCATE TABLE gacha_trade.orders;
TRUNCATE TABLE gacha_trade.order_state_logs;
TRUNCATE TABLE gacha_trade.outbox_events;

-- ---------- gacha_assets：支付 / 钱包流水 ----------
TRUNCATE TABLE gacha_assets.payment_orders;
TRUNCATE TABLE gacha_assets.payment_callbacks;
TRUNCATE TABLE gacha_assets.refunds;
TRUNCATE TABLE gacha_assets.stored_value_refunds;
TRUNCATE TABLE gacha_assets.wallet_holds;
TRUNCATE TABLE gacha_assets.wallet_ledgers;
TRUNCATE TABLE gacha_assets.outbox_events;

-- ---------- gacha_base：资格/风控运行记录 ----------
TRUNCATE TABLE gacha_base.eligibility_decision_logs;
TRUNCATE TABLE gacha_base.risk_case_events;
TRUNCATE TABLE gacha_base.risk_cases;

-- ---------- gacha_marketing：报价锁 ----------
TRUNCATE TABLE gacha_marketing.quote_locks;

-- ---------- 重置钱包余额 ----------
UPDATE gacha_assets.wallet_accounts
SET held = 0,
    available = CASE wallet_kind
      WHEN 1 THEN 1000000
      WHEN 3 THEN 100000
      WHEN 4 THEN 100000
      ELSE available
    END,
    version = version + 1,
    updated_at = NOW();

SET FOREIGN_KEY_CHECKS = 1;
