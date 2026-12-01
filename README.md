# lucky

单池千人并发抽赏平台，目标：

```text
1000 人同时抢一个池子
支付完成后秒级出结果
站内钱包 + 支付宝 + 微信 + 银行卡
Redis 单点/哨兵
不用 DTM
尽量不用 Kafka
```

## 技术栈

```text
go-zero
gorm
go-redis
MySQL 8
Redis 6+
```

## 12 个部署单元

```text
2 个网关 + 10 个 RPC
```

| 服务 | 职责 |
|---|---|
| gateway | 玩家 HTTP、鉴权、路由（WebSocket/SSE 可选） |
| admin-gateway | 管理后台 |
| identity-rpc | 账号、登录、手机号、三方绑定 |
| catalog-rpc | 商品、SKU、目录 |
| base-rpc | 资格、风控 |
| marketing-rpc | 券、活动、报价 |
| money-rpc | 钱包余额、hold/capture、支付单、支付宝/微信/银行卡回调 |
| trade-rpc | 订单状态机、支付编排、outbox、补偿 |
| gacha-rpc | 所有玩法 + 扭蛋热路径 + 分桶库存 + 抽奖 + 记录 |
| task-rpc | 任务、签到、通行证 |
| ops-rpc | 运营后台 |
| integration-rpc | 短信、OSS、三方集成 |

## 核心原则

```text
1. 抽奖是 gacha 的本地事务
   桶扣减 + 订单 + 参与记录 + 抽奖记录 + 奖品 + outbox 同一事务

2. 库存分桶
   单池 64 个 gacha_buckets，不再让所有请求抢 gashapon_state 一行

3. 支付状态机
   钱包同步 hold/capture；外部支付回调/查单后确认
   支付成功后立即抽奖；首期用 HTTP 轮询出结果，WebSocket 可选

4. 不用 DTM
   本地事务 + 幂等键 + outbox + 对账

5. 不用 Kafka
   MySQL outbox + worker；Redis 只做幂等、票号、缓存、推送

6. 热路径独立部署
   gacha-rpc 独立实例组，避免被其他玩法拖慢
```

## 目录

```text
app/
  gateway/
  admin-gateway/
  identity/
  catalog/
  base/
  marketing/
  money/
  trade/
  gacha/
  task/
  ops/
  integration/
pkg/
  config/
  db/
  redisx/
  outbox/
  httpx/
  idgen/
script/
  schema/
docs/
  architecture.md
```

## 当前阶段

```text
M0 项目骨架 + 目标架构
M1 gacha 单池热路径 POC
M2 trade + money 支付状态机
M3 其他玩法迁移
M4 1000 并发压测与容量验收
```
