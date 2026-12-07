#!/usr/bin/env bash
# 通用模型生成脚本
#
# 用法：
#   DB=gacha_identity DIR=../../pkg/model_nocache/gacha_identity CACHE=false \
#     bash script/model/gen.sh user_users user_phones
#
# 环境变量：
#   USER / PASS / HOST  MySQL 连接信息
#   DB                  数据库名
#   DIR                 生成目录（相对 script/model）
#   CACHE               true=缓存模型，false=无缓存模型
set -eu

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}"

DB="${DB:?DB is required}"
DIR="${DIR:?DIR is required}"
CACHE="${CACHE:-false}"

USER="${USER:-root}"
PASS="${PASS:-${MYSQL_ROOT_PASSWORD:-}}"
HOST="${HOST:-127.0.0.1:3306}"
if [ -z "$PASS" ]; then
    echo "PASS or MYSQL_ROOT_PASSWORD is required"
    exit 1
fi
URL="${USER}:${PASS}@tcp(${HOST})/${DB}"

if [ "$#" -eq 0 ]; then
    echo "用法：DB=... DIR=... CACHE=false bash script/model/gen.sh <table...>"
    exit 1
fi

for t in "$@"; do
    echo "=== ${DB}.${t} -> ${DIR} ==="
    goctl model mysql datasource \
        -url="$URL" \
        -table="$t" \
        -dir="$DIR" \
        -cache="$CACHE" \
        --style=go_zero \
        --home="../../pkg/template"
done

echo "模型生成完成：${DIR}"
