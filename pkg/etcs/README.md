# pkg/etcs

服务配置统一放这里；启动时用 `-f` 指定：

```bash
go run ./apps/gacha -f pkg/etcs/gacha-rpc.yaml
go run ./apps/gateway -f pkg/etcs/gateway-api.yaml
```

## 环境变量

```text
MYSQL_HOST
MYSQL_PORT
MYSQL_USER
MYSQL_PASSWORD

REDIS_HOST
REDIS_PORT
REDIS_PASSWORD

ETCD_ENDPOINTS

KAFKA_BROKERS

JWT_SECRET
INITIAL_ADMIN_PASSWORD
ADMIN_TOKEN
```

本地示例：

```powershell
$env:MYSQL_HOST="127.0.0.1"
$env:MYSQL_PORT="3306"
$env:MYSQL_USER="lucky_app"
$env:MYSQL_PASSWORD="***"
$env:REDIS_HOST="127.0.0.1"
$env:REDIS_PORT="6379"
$env:REDIS_PASSWORD="***"
$env:ETCD_ENDPOINTS="127.0.0.1:2379"
$env:JWT_SECRET="***"
$env:INITIAL_ADMIN_PASSWORD="***"
$env:ADMIN_TOKEN="***"
# Kafka 为必填
$env:KAFKA_BROKERS="127.0.0.1:29092"
```

## 端口

| 服务 | 端口 |
|---|---|
| gateway | 9310 |
| identity-rpc | 9311 |
| assets-rpc | 9312 |
| trade-rpc | 9313 |
| base-rpc | 9314 |
| marketing-rpc | 9315 |
| gacha-rpc | 9316 |
| task-rpc | 9317 |
| catalog-rpc | 9318 |
| integration-rpc | 9319 |
| ops-rpc | 9320 |
| admin-gateway | 9321 |

`gacha-rpc` 额外依赖：

```text
AssetsRpc     奖品现金/积分入账
MarketingRpc  玩法券发奖
Kafka         发奖 outbox
```

## 数据库

| 服务 | 数据库 |
|---|---|
| identity-rpc | gacha_identity |
| assets-rpc | gacha_assets |
| trade-rpc | gacha_trade |
| gacha-rpc | gacha_play |
| base-rpc | gacha_base |
| marketing-rpc | gacha_marketing |
| task-rpc | gacha_task |
| catalog-rpc | gacha_catalog |
| integration-rpc | gacha_thirdparty |
| ops-rpc | gacha_ops |
