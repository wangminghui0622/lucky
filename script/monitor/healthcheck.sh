#!/usr/bin/env bash
set -uo pipefail

BASE="${LUCKY_BASE:-/home/master/workspace}"
ENV_FILE="${LUCKY_ENV_FILE:-$BASE/lucky.env}"
source "$ENV_FILE"

LOG="${LUCKY_HEALTH_LOG:-$BASE/logs/healthcheck.log}"
ALERT_LOG="${LUCKY_ALERT_LOG:-$BASE/logs/alerts.log}"

discover_container() {
  docker ps --filter "label=com.docker.swarm.service.name=$1" --format '{{.ID}}' 2>/dev/null | head -1
}

MYSQL_CONTAINER="${MYSQL_CONTAINER:-$(discover_container gacha-infra_mysql)}"
REDIS_CONTAINER="${REDIS_CONTAINER:-$(discover_container gacha-infra_redis)}"

mkdir -p "$(dirname "$LOG")" "$(dirname "$ALERT_LOG")"
touch "$LOG" "$ALERT_LOG"

fail=0
issues=()

add_fail() {
  fail=1
  issues+=("$1")
}

mysql_query() {
  docker exec -e MYSQL_PWD="$MYSQL_PASSWORD" "$MYSQL_CONTAINER" \
    mysql -h127.0.0.1 -u"$MYSQL_USER" -N -e "$1" 2>/dev/null
}

for svc in gacha gateway assets catalog admin-gateway ops identity task trade base marketing; do
  pgrep -x "$svc" >/dev/null 2>&1 || add_fail "process:$svc"
done

curl -fsS --max-time 5 -o /dev/null http://127.0.0.1:9321/console/v2/api/health || add_fail "admin-health"

if [ -z "$MYSQL_CONTAINER" ]; then
  add_fail "mysql-container"
elif [ "$(mysql_query 'SELECT 1' || true)" != "1" ]; then
  add_fail "mysql"
fi

if [ -z "$REDIS_CONTAINER" ]; then
  add_fail "redis-container"
elif [ "$(docker exec -e REDISCLI_AUTH="$REDIS_PASSWORD" "$REDIS_CONTAINER" redis-cli --no-auth-warning PING 2>/dev/null || true)" != "PONG" ]; then
  add_fail "redis"
fi

outbox=$(mysql_query "
SELECT COALESCE(SUM(c), 0) FROM (
  SELECT COUNT(*) c FROM gacha_assets.outbox_events WHERE status=3 OR (status=0 AND next_at < NOW()-INTERVAL 10 MINUTE) OR (status=1 AND updated_at < NOW()-INTERVAL 10 MINUTE)
  UNION ALL SELECT COUNT(*) FROM gacha_trade.outbox_events WHERE status=3 OR (status=0 AND next_at < NOW()-INTERVAL 10 MINUTE) OR (status=1 AND updated_at < NOW()-INTERVAL 10 MINUTE)
  UNION ALL SELECT COUNT(*) FROM gacha_play.gashapon_outbox_events WHERE event_type='prize.grant' AND (status=3 OR (status=0 AND next_at < NOW()-INTERVAL 10 MINUTE) OR (status=1 AND updated_at < NOW()-INTERVAL 10 MINUTE))
  UNION ALL SELECT COUNT(*) FROM gacha_play.infinite_outbox_events WHERE event_type='infinite.prize.grant' AND (status=3 OR (status=0 AND next_at < NOW()-INTERVAL 10 MINUTE) OR (status=1 AND updated_at < NOW()-INTERVAL 10 MINUTE))
  UNION ALL SELECT COUNT(*) FROM gacha_play.match_outbox_events WHERE event_type IN ('match.prize.grant','match.champion.payout') AND (status=3 OR (status=0 AND next_at < NOW()-INTERVAL 10 MINUTE) OR (status=1 AND updated_at < NOW()-INTERVAL 10 MINUTE))
) t;" || true)
if [ -z "$outbox" ]; then
  add_fail "outbox-query"
elif [ "$outbox" -gt 0 ]; then
  add_fail "outbox-backlog:$outbox"
fi

stale_orders=$(mysql_query "
SELECT COUNT(*) FROM gacha_trade.orders
WHERE order_status < 5 AND updated_at < NOW()-INTERVAL 10 MINUTE;" || true)
if [ -z "$stale_orders" ]; then
  add_fail "orders-query"
elif [ "$stale_orders" -gt 0 ]; then
  add_fail "stale-orders:$stale_orders"
fi

stale_sessions=$(mysql_query "
SELECT COUNT(*) FROM gacha_play.game_sessions
WHERE (mode='gashapon' AND state=1 AND updated_at < NOW()-INTERVAL 30 MINUTE)
   OR (mode='match' AND state NOT IN (3,4) AND updated_at < NOW()-INTERVAL 26 HOUR);" || true)
if [ -z "$stale_sessions" ]; then
  add_fail "sessions-query"
elif [ "$stale_sessions" -gt 0 ]; then
  add_fail "stale-game-sessions:$stale_sessions"
fi

disk_pct=$(df --output=pcent /home | tail -1 | tr -dc '0-9')
if [ -z "$disk_pct" ]; then
  add_fail "disk-query"
elif [ "$disk_pct" -ge 90 ]; then
  add_fail "disk:${disk_pct}%"
fi

ts=$(date -Is)
if [ "$fail" -eq 0 ]; then
  echo "$ts status=ok disk=${disk_pct}% outbox=${outbox:-?} stale_orders=${stale_orders:-?} stale_sessions=${stale_sessions:-?}" >> "$LOG"
else
  detail=$(IFS=,; echo "${issues[*]}")
  echo "$ts status=fail disk=${disk_pct:-?}% outbox=${outbox:-?} stale_orders=${stale_orders:-?} stale_sessions=${stale_sessions:-?} issues=$detail" >> "$LOG"
  echo "$ts ALERT $detail" >> "$ALERT_LOG"
  if [ -n "${ALERT_WEBHOOK:-}" ]; then
    curl -fsS --max-time 5 -X POST -H 'Content-Type: application/json' \
      --data "{\"text\":\"Lucky alert: $detail\"}" "$ALERT_WEBHOOK" >/dev/null 2>&1 || true
  fi
fi

if [ -f "$LOG" ] && [ "$(stat -c %s "$LOG")" -gt 5242880 ]; then
  tail -n 2000 "$LOG" > "$LOG.tmp" && mv "$LOG.tmp" "$LOG"
fi
