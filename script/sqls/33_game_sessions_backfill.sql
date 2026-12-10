-- 将现有三个玩法的历史会话补齐到通用 game_sessions 投影。
-- 只补缺失行，不覆盖已经由业务写入的投影。
SET NAMES utf8mb4;
USE `gacha_play`;

INSERT IGNORE INTO `game_sessions`
  (`tenant_id`, `mode`, `request_id`, `user_id`, `pool_id`, `state`, `state_blob`, `version`, `created_at`, `updated_at`)
SELECT
  `tenant_id`, 'gashapon', `request_id`, `user_id`, `pool_id`, `status`,
  JSON_OBJECT(
    'orderId', `id`, 'requestId', `request_id`, 'count', `count`,
    'amountFen', `amount_fen`, 'ticketStart', `ticket_start`, 'ticketEnd', `ticket_end`,
    'bucketNo', `bucket_no`, 'paymentId', `payment_id`, 'paymentMethod', `payment_method`
  ),
  1, `created_at`, `updated_at`
FROM `gashapon_orders`;

INSERT IGNORE INTO `game_sessions`
  (`tenant_id`, `mode`, `request_id`, `user_id`, `pool_id`, `state`, `state_blob`, `version`, `created_at`, `updated_at`)
SELECT
  `tenant_id`, 'infinite', `request_id`, `user_id`, `pool_id`, `status`,
  JSON_OBJECT(
    'orderId', `id`, 'requestId', `request_id`, 'count', `count`, 'amountFen', `amount_fen`
  ),
  1, `created_at`, `updated_at`
FROM `infinite_orders`;

INSERT IGNORE INTO `game_sessions`
  (`tenant_id`, `mode`, `request_id`, `user_id`, `pool_id`, `state`, `state_blob`, `version`, `created_at`, `updated_at`)
SELECT
  `tenant_id`, 'match', `request_id`, `user_id`, `pool_id`, `state`,
  JSON_OBJECT(
    'sessionId', `id`, 'requestId', `request_id`, 'purchasedRounds', `purchased_rounds`,
    'totalPairCount', `total_pair_count`, 'currentRoundNo', `current_round_no`,
    'destinyPattern', `destiny_pattern`
  ),
  1, `created_at`, `updated_at`
FROM `match_sessions`;

SELECT 'game_sessions' AS section, mode, COUNT(*) AS total
FROM `game_sessions`
GROUP BY mode
ORDER BY mode;
