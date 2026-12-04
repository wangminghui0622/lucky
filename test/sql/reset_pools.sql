-- 清空全部赏池及其订单/记录数据，用于重建真实环境
-- 注意：仅用于测试/演示环境，执行前请先备份。
SET NAMES utf8mb4;
USE `gacha_play`;
SET FOREIGN_KEY_CHECKS = 0;

TRUNCATE TABLE `gashapon_awards`;
TRUNCATE TABLE `gashapon_order_buckets`;
TRUNCATE TABLE `gashapon_buckets`;
TRUNCATE TABLE `gashapon_orders`;
TRUNCATE TABLE `gashapon_outbox_events`;
TRUNCATE TABLE `gashapon_participants`;
TRUNCATE TABLE `gashapon_participations`;
TRUNCATE TABLE `gashapon_pools`;
TRUNCATE TABLE `gashapon_prize_counters`;
TRUNCATE TABLE `gashapon_prizes`;
TRUNCATE TABLE `gashapon_records`;

TRUNCATE TABLE `infinite_awards`;
TRUNCATE TABLE `infinite_orders`;
TRUNCATE TABLE `infinite_outbox_events`;
TRUNCATE TABLE `infinite_pools`;
TRUNCATE TABLE `infinite_prize_groups`;
TRUNCATE TABLE `infinite_prizes`;
TRUNCATE TABLE `infinite_records`;

TRUNCATE TABLE `match_user_appearances`;
TRUNCATE TABLE `match_awards`;
TRUNCATE TABLE `match_outbox_events`;
TRUNCATE TABLE `match_pools`;
TRUNCATE TABLE `match_prizes`;
TRUNCATE TABLE `match_records`;
TRUNCATE TABLE `match_rounds`;
TRUNCATE TABLE `match_sessions`;
TRUNCATE TABLE `match_settlements`;

TRUNCATE TABLE `pool_operation_logs`;

SET FOREIGN_KEY_CHECKS = 1;
