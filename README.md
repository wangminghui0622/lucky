# lucky

单池千人并发抽赏平台。

## 目标

```text
单池 1000 并发
支付完成后秒级出结果
站内钱包 + 支付宝 + 微信 + 银行卡
Redis 单点/哨兵
MySQL 作为事实源
```

## 技术栈

```text
go-zero
gorm
go-redis
MySQL 8
Redis 6+
Kafka 4.4（KRaft，无 ZooKeeper）
Sarama（Go client）
```

## 构建

Windows 二进制统一输出到 `bin/`，不要生成到仓库根目录：

```powershell
powershell -File script/build-windows.ps1
```

## 部署单元

```text
2 个网关 + 9 个常驻 RPC；integration-rpc 按需部署
```

| 服务 | 职责 |
|---|---|
| gateway | 玩家 HTTP、鉴权、路由 |
| admin-gateway | 管理后台 |
| identity-rpc | 账号、登录、手机号、三方绑定 |
| catalog-rpc | 商品、SKU、目录 |
| base-rpc | 资格、风控 |
| marketing-rpc | 券、活动、报价 |
| assets-rpc | 钱包、hold/capture、支付单、支付宝/微信/银行卡回调 |
| trade-rpc | 订单状态机、支付编排、outbox、补偿 |
| gacha-rpc | 所有玩法、分桶库存、全局连续票号、抽奖、记录、特别奖 |
| task-rpc | 任务、签到、通行证 |
| ops-rpc | 运营后台 |
| integration-rpc | 短信、OSS、三方集成 |

## 核心原则

```text
1. 抽奖是 gacha 的本地事务
   全局票号分配 + 订单 + 参与记录 + 抽奖记录 + 奖品 + outbox 最终一致

2. 库存分桶与分片
   单池固定 10 个 gashapon_buckets，只做库存预占；尾部碎片时按订单跨桶拆单
   每个普通奖固定 10 个 gashapon_prize_counters 分片，按分片 remaining 开奖
   票号由 gashapon_pools.ticket_next 全局连续分配

3. 支付状态机
   钱包同步 hold/capture；外部支付回调/查单后确认
   支付成功后立即抽奖

4. 结果通道
   钱包购买 HTTP 直接返回
   外部支付返回后查订单 + 短轮询

5. 本地事务 + 幂等 + outbox + 对账
   MySQL 是事实源，关键事件落 outbox
   gacha 发奖、assets 钱包/支付事件、trade 订单事件统一投递 Kafka

6. 热路径独立部署
   gacha-rpc 独立实例组，避免被其他玩法拖慢

7. 统一玩法状态
   game_sessions.state 是吉祥赏、无限赏、对对碰的状态事实源
   状态迁移历史写 game_session_transitions
   业务表保留订单、票号、牌局和结算明细
```

## 玩法

```text
吉祥赏 Gashapon   分桶库存 + 全局票号 + 特别奖
无限赏 Infinite   KUJI 赏池，支持 200 连
对对碰 Match      记忆配对 + 吉王任期收益
```

吉王、优惠券发奖、自动过期和后台状态中心的细节见
[docs/play-details.md](docs/play-details.md)、[docs/state-machine.md](docs/state-machine.md)。

## 目录

```text
apps/
  gateway/
  admin-gateway/
  identity/
  catalog/
  base/
  marketing/
  assets/
  trade/
  gacha/
  task/
  ops/
  integration/
pkg/
  api/
  api_admin/
  proto/
  model/
  model_nocache/
  config/
  etcs/
  utils/
    dbx/
    kafka/
    redisx/
    errorx/
    validate/
    idgen/
    httpx/
    outbox/
deploy/
  kafka/
front/
  admin/
  mini-app/
script/
  goctl.sh
  model/
  sqls/
test/
  sql/
  tools/
docs/
  README.md
  architecture.md
  design-plan.md
  service-flow.md
  kafka-outbox.md
  state-machine.md
  play-details.md
  operations.md
  new-mode-port-plan.md
```

## 本地启动

```powershell
$env:MYSQL_HOST="127.0.0.1"
$env:MYSQL_PORT="3306"
$env:MYSQL_USER="root"
$env:MYSQL_PASSWORD="***"
$env:REDIS_HOST="127.0.0.1"
$env:REDIS_PORT="6379"
$env:REDIS_PASSWORD=""
$env:ETCD_ENDPOINTS="127.0.0.1:2379"
# Kafka 为必填；先启动 deploy/kafka
$env:KAFKA_BROKERS="127.0.0.1:29092"
```

```bash
go run ./apps/gacha -f pkg/etcs/gacha-rpc.yaml
go run ./apps/assets -f pkg/etcs/assets-rpc.yaml
go run ./apps/trade -f pkg/etcs/trade-rpc.yaml
go run ./apps/gateway -f pkg/etcs/gateway-api.yaml
```

端口与数据库映射见 `pkg/etcs/README.md`。

## Kafka 事件链路

```text
docs/kafka-outbox.md
deploy/kafka/
```

启动本地 Kafka 4.4：

```bash
cd deploy/kafka
docker compose up -d
```

gacha / assets / trade 启动时会自动创建各自 topic；`KAFKA_BROKERS` 必填。
