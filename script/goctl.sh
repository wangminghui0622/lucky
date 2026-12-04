#!/usr/bin/env bash
# lucky 代码生成脚本
# 用法：在项目根目录执行 bash script/goctl.sh <all|identity|base|marketing|gacha|trade|task|catalog|integration|ops|assets|gateway|admin-gateway>
#
# 映射：
#   assets      -> pkg/proto/assets.proto
#   gacha       -> pkg/proto/gacha.proto
#   trade       -> pkg/proto/trade.proto
#   integration -> pkg/proto/integration.proto
#
# 生成文件禁止手改；业务实现写在 apps/<svc>/internal。
set -eu

PKG_DIR="pkg"
API_FILE="${PKG_DIR}/api/gateway.api"
API_ADMIN_FILE="${PKG_DIR}/api_admin/gateway.api"

# service:proto
SERVICES="
identity:identity
base:base
marketing:marketing
gacha:gacha
trade:trade
task:task
catalog:catalog
integration:integration
ops:ops
assets:assets
"

gen_http() {
    local svc="$1"
    local api_file="$2"
    local tmp out mod
    tmp=$(mktemp -d)
    out="${tmp}/gen"
    mkdir -p "${out}"
    echo "=== 生成 ${svc} HTTP（api: ${api_file}）==="
    goctl api go -api "${api_file}" -dir "${out}" --style goZero
    mod=$(basename "${out}")
    sed -i "s#${mod}/internal/#lucky/apps/${svc}/internal/#g" "${out}/internal/handler/routes.go"
    cp "${out}/internal/handler/routes.go" "apps/${svc}/internal/handler/routes.go"
    cp "${out}/internal/types/types.go" "apps/${svc}/internal/types/types.go"
    rm -rf "${tmp}"
    echo "完成：apps/${svc}/internal/handler/routes.go + internal/types/types.go"
}

gen_gateway() {
    gen_http gateway "${API_FILE}"
}

gen_admin_gateway() {
    gen_http admin-gateway "${API_ADMIN_FILE}"
}

gen_rpc() {
    local svc="$1"
    local proto_name="$2"
    local proto="${PKG_DIR}/proto/${proto_name}.proto"
    if [ ! -f "${proto}" ]; then
        echo "错误：找不到 ${proto}"
        exit 1
    fi
    echo "=== 生成 ${svc} RPC（proto: ${proto_name}.proto）==="
    goctl rpc protoc "${proto}" \
        --proto_path "${PKG_DIR}/proto" \
        --proto_path "${PKG_DIR}/proto/include" \
        --go_out="apps/${svc}" \
        --go-grpc_out="apps/${svc}" \
        --zrpc_out="apps/${svc}" \
        --style goZero
    rm -rf "apps/${svc}/etc"
    echo "完成：apps/${svc}（配置统一放 pkg/etcs）"
}

case "${1:-}" in
    all)
        for entry in ${SERVICES}; do
            gen_rpc "${entry%%:*}" "${entry##*:}"
        done
        gen_gateway
        gen_admin_gateway
        ;;
    gateway) gen_gateway ;;
    admin-gateway) gen_admin_gateway ;;
    identity|base|marketing|task|catalog|ops)
        gen_rpc "$1" "$1"
        ;;
    assets) gen_rpc assets assets ;;
    gacha) gen_rpc gacha gacha ;;
    trade) gen_rpc trade trade ;;
    integration) gen_rpc integration integration ;;
    *)
        echo "用法：bash script/goctl.sh <all|identity|base|marketing|gacha|trade|task|catalog|integration|ops|assets|gateway|admin-gateway>"
        exit 1
        ;;
esac

echo "代码生成完成。生成文件禁止手改；业务实现放 apps/<svc>/internal。"
