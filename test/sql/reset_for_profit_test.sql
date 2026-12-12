-- ============================================================
-- 清空三玩法全部订单/赏池/记录，用于收益压测重建
--
-- 清空范围：
--   gacha_play    吉祥赏 / 无限赏 / 对对碰的全部赏池、奖品、库存、订单、
--                 记录、奖品、outbox、吉王任期、牌局、结算、吉仓、开箱记录
--   gacha_trade   抽赏订单 / 状态日志 / outbox
--   gacha_assets  支付单 / 回调 / 退款 / 冻结 / 钱包流水 / outbox
--   gacha_base    资格决策日志 / 风控案例
--   gacha_marketing 报价锁 / 吉王收益记录
--
-- 保留：
--   商品目录、宝箱模板与掉落、对对碰全局规则/牌桌/外观预设、
--   资格策略、风控规则、优惠券/活动/公告等配置数据
--
-- 钱包：
--   现金统一 5,000,000 分（50,000 元），积分/吉祥值清零，held=0
--
-- 仅用于测试/演示环境，执行前请先备份。
-- ============================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ---------- gacha_play：吉祥赏 ----------
TRUNCATE TABLE gacha_play.gashapon_lucky_assignments;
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
TRUNCATE TABLE gacha_play.match_king_reward_carry;
TRUNCATE TABLE gacha_play.match_king_reigns;
TRUNCATE TABLE gacha_play.match_king_states;

-- ---------- 状态事实源 ----------
TRUNCATE TABLE gacha_play.game_session_transitions;
TRUNCATE TABLE gacha_play.game_sessions;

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

-- ---------- gacha_base：资格 / 风控运行记录 ----------
TRUNCATE TABLE gacha_base.eligibility_decision_logs;
TRUNCATE TABLE gacha_base.risk_case_events;
TRUNCATE TABLE gacha_base.risk_cases;

-- ---------- gacha_marketing：报价锁 / 吉王收益 ----------
TRUNCATE TABLE gacha_marketing.quote_locks;
TRUNCATE TABLE gacha_marketing.fortune_rewards;

-- ---------- 赏池 ID 区间重新从固定起点开始 ----------
ALTER TABLE gacha_play.gashapon_pools AUTO_INCREMENT = 1000001;
ALTER TABLE gacha_play.infinite_pools AUTO_INCREMENT = 2000001;
ALTER TABLE gacha_play.match_pools AUTO_INCREMENT = 3000001;

-- outbox ID 跳过旧 Kafka 消息使用过的区间，避免旧消息误命中新事件
ALTER TABLE gacha_play.gashapon_outbox_events AUTO_INCREMENT = 100000;
ALTER TABLE gacha_play.infinite_outbox_events AUTO_INCREMENT = 100000;
ALTER TABLE gacha_play.match_outbox_events AUTO_INCREMENT = 100000;
ALTER TABLE gacha_trade.outbox_events AUTO_INCREMENT = 100000;
ALTER TABLE gacha_assets.outbox_events AUTO_INCREMENT = 100000;

-- ---------- 钱包重置 ----------
UPDATE gacha_assets.wallet_accounts
SET held = 0,
    available = CASE wallet_kind
      WHEN 1 THEN 5000000
      ELSE 0
    END,
    version = version + 1,
    updated_at = NOW()
WHERE tenant_id = 1;

SET FOREIGN_KEY_CHECKS = 1;
