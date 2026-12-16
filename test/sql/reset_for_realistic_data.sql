-- ============================================================
-- 清理历史测试/压测数据，用于重新生成接近真实的演示数据
--
-- 清空范围：
--   三玩法赏池、订单、奖品、库存、记录、会话、吉王、吉仓、outbox
--   交易订单、支付、钱包、流水、风控/资格运行记录、用户数据
--   营销用户券/参与记录、后台模拟订单、报表派生数据
--
-- 保留：
--   管理员账号/角色/权限、控制台登录会话
--   商品目录、宝箱模板、对对碰全局规则/牌桌/外观预设
--   资格策略、风控规则、优惠券模板/活动/公告
--   后台报表定义/看板、任务计划配置
--
-- 执行前请先备份。
-- ============================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ---------- gacha_play ----------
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

TRUNCATE TABLE gacha_play.infinite_awards;
TRUNCATE TABLE gacha_play.infinite_orders;
TRUNCATE TABLE gacha_play.infinite_outbox_events;
TRUNCATE TABLE gacha_play.infinite_pools;
TRUNCATE TABLE gacha_play.infinite_prize_groups;
TRUNCATE TABLE gacha_play.infinite_prizes;
TRUNCATE TABLE gacha_play.infinite_records;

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

TRUNCATE TABLE gacha_play.game_session_transitions;
TRUNCATE TABLE gacha_play.game_sessions;
TRUNCATE TABLE gacha_play.user_warehouse_items;
TRUNCATE TABLE gacha_play.box_open_records;
TRUNCATE TABLE gacha_play.pool_operation_logs;

-- ---------- gacha_trade ----------
TRUNCATE TABLE gacha_trade.orders;
TRUNCATE TABLE gacha_trade.order_state_logs;
TRUNCATE TABLE gacha_trade.outbox_events;

-- ---------- gacha_assets ----------
TRUNCATE TABLE gacha_assets.outbox_events;
TRUNCATE TABLE gacha_assets.payment_callbacks;
TRUNCATE TABLE gacha_assets.payment_orders;
TRUNCATE TABLE gacha_assets.refunds;
TRUNCATE TABLE gacha_assets.stored_value_refunds;
TRUNCATE TABLE gacha_assets.wallet_accounts;
TRUNCATE TABLE gacha_assets.wallet_holds;
TRUNCATE TABLE gacha_assets.wallet_ledgers;

-- ---------- gacha_base（保留规则/策略）----------
TRUNCATE TABLE gacha_base.eligibility_decision_logs;
TRUNCATE TABLE gacha_base.eligibility_user_facts;
TRUNCATE TABLE gacha_base.risk_case_events;
TRUNCATE TABLE gacha_base.risk_cases;
TRUNCATE TABLE gacha_base.risk_decision_logs;

-- ---------- gacha_marketing（保留模板/活动配置）----------
TRUNCATE TABLE gacha_marketing.quote_locks;
TRUNCATE TABLE gacha_marketing.user_coupons;
TRUNCATE TABLE gacha_marketing.coupon_ledger;
TRUNCATE TABLE gacha_marketing.fortune_rewards;
TRUNCATE TABLE gacha_marketing.campaign_box_entitlements;
TRUNCATE TABLE gacha_marketing.campaign_participations;
TRUNCATE TABLE gacha_marketing.campaign_prize_grants;
TRUNCATE TABLE gacha_marketing.campaign_redemption_users;
TRUNCATE TABLE gacha_marketing.campaign_sign_ins;
TRUNCATE TABLE gacha_marketing.campaign_wheel_daily;

UPDATE gacha_marketing.coupon_pool_entries
SET remaining_count = count, draw_count = 0, updated_at = NOW();

-- ---------- gacha_identity ----------
TRUNCATE TABLE gacha_identity.user_finance_settings;
TRUNCATE TABLE gacha_identity.user_invite_codes;
TRUNCATE TABLE gacha_identity.user_invite_records;
TRUNCATE TABLE gacha_identity.user_payment_bindings;
TRUNCATE TABLE gacha_identity.user_phone_grams;
TRUNCATE TABLE gacha_identity.user_phones;
TRUNCATE TABLE gacha_identity.user_profiles;
TRUNCATE TABLE gacha_identity.user_realname_bindings;
TRUNCATE TABLE gacha_identity.user_third_parties;
TRUNCATE TABLE gacha_identity.user_users;

-- ---------- gacha_ops（保留管理员/角色/看板/任务计划配置）----------
TRUNCATE TABLE gacha_ops.admin_item_flows;
TRUNCATE TABLE gacha_ops.admin_recharge_orders;
TRUNCATE TABLE gacha_ops.admin_refund_orders;
TRUNCATE TABLE gacha_ops.admin_shipment_items;
TRUNCATE TABLE gacha_ops.admin_shipment_orders;
TRUNCATE TABLE gacha_ops.admin_sms_records;
TRUNCATE TABLE gacha_ops.admin_user_bag_items;
TRUNCATE TABLE gacha_ops.console_user_tabs;
TRUNCATE TABLE gacha_ops.export_task;
TRUNCATE TABLE gacha_ops.ops_audit_logs;
TRUNCATE TABLE gacha_ops.reporting_metric_bucket;
TRUNCATE TABLE gacha_ops.reporting_metric_inbox;
TRUNCATE TABLE gacha_ops.reporting_metric_snapshot;
TRUNCATE TABLE gacha_ops.wallet_reset_user;

-- ---------- gacha_report / gacha_task / gacha_thirdparty ----------
TRUNCATE TABLE gacha_report.business_daily;
TRUNCATE TABLE gacha_report.business_daily_payer;
TRUNCATE TABLE gacha_report.market_daily;
TRUNCATE TABLE gacha_report.retention_active;
TRUNCATE TABLE gacha_report.retention_join;
TRUNCATE TABLE gacha_report.retention_new;
TRUNCATE TABLE gacha_report.retention_new_pay;
TRUNCATE TABLE gacha_report.retention_pay;
TRUNCATE TABLE gacha_report.revenue_daily;

TRUNCATE TABLE gacha_task.task_claim;
TRUNCATE TABLE gacha_task.task_event;
TRUNCATE TABLE gacha_task.task_member;
TRUNCATE TABLE gacha_task.task_member_claim;
TRUNCATE TABLE gacha_task.task_pass_claim;
TRUNCATE TABLE gacha_task.task_pass_progress;
TRUNCATE TABLE gacha_task.task_progress;
TRUNCATE TABLE gacha_task.task_sign_in;

TRUNCATE TABLE gacha_thirdparty.integration_metric_batch;
TRUNCATE TABLE gacha_thirdparty.integration_metric_current;
TRUNCATE TABLE gacha_thirdparty.integration_metric_outbox;
TRUNCATE TABLE gacha_thirdparty.integration_metric_raw;
TRUNCATE TABLE gacha_thirdparty.integration_tx_ad_click;

-- ---------- 重置业务自增起点 ----------
ALTER TABLE gacha_play.gashapon_pools AUTO_INCREMENT = 1000001;
ALTER TABLE gacha_play.infinite_pools AUTO_INCREMENT = 2000001;
ALTER TABLE gacha_play.match_pools AUTO_INCREMENT = 3000001;
ALTER TABLE gacha_identity.user_users AUTO_INCREMENT = 1000001;

-- outbox 使用一个远高于历史数据的新起点，避免旧 Kafka 消息误命中新事件
ALTER TABLE gacha_play.gashapon_outbox_events AUTO_INCREMENT = 10000000;
ALTER TABLE gacha_play.infinite_outbox_events AUTO_INCREMENT = 10000000;
ALTER TABLE gacha_play.match_outbox_events AUTO_INCREMENT = 10000000;
ALTER TABLE gacha_trade.outbox_events AUTO_INCREMENT = 10000000;
ALTER TABLE gacha_assets.outbox_events AUTO_INCREMENT = 10000000;

SET FOREIGN_KEY_CHECKS = 1;
