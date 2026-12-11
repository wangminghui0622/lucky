#!/usr/bin/env bash
# 并发/超卖/竞态回归。
# 需要 Linux + CGO + gcc（-race 依赖），以及可写的测试库：
#   LUCKY_TEST_MYSQL_DSN='user:pass@tcp(127.0.0.1:3306)/gacha_play?charset=utf8mb4&parseTime=True&loc=Local'
set -euo pipefail

: "${LUCKY_TEST_MYSQL_DSN:?LUCKY_TEST_MYSQL_DSN is required}"

echo "== go vet =="
go vet ./...

echo "== 并发/超卖（race + 3 轮）=="
go test -race -count=3 \
  ./pkg/utils/gamekit \
  ./apps/gacha/internal/engine \
  ./apps/gacha/internal/infinite \
  ./apps/gacha/internal/match \
  ./apps/gacha/internal/store \
  ./apps/gacha/internal/worker

echo "== 重点并发用例（race + 5 轮）=="
go test -race -count=5 \
  -run 'Concurrent|Oversell|Idempotent|KingConcurrent|CleanupTransitions|ExpireReserved' \
  ./apps/gacha/internal/store \
  ./apps/gacha/internal/infinite \
  ./apps/gacha/internal/match \
  ./pkg/utils/gamekit
