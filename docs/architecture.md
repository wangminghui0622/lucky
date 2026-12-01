# lucky 目标架构

## 1. 约束

```text
单池 1000 并发
支付完成后秒级出结果
站内钱包 / 支付宝 / 微信 / 银行卡
Redis 单点或哨兵
不用 DTM
尽量不用 Kafka
go-zero + gorm + go-redis
```

## 2. 服务边界

### 网关

```text
gateway
  - 玩家 HTTP
  - WebSocket/SSE 结果推送
  - JWT / 限流
  - 路由

admin-gateway
  - 管理后台 HTTP
```

### 业务 RPC

```text
identity-rpc
  - 账号、登录、手机号、三方绑定

catalog-rpc
  - 商品、SKU、目录

base-rpc
  - 资格、风控

marketing-rpc
  - 券、活动、报价

money-rpc
  - 钱包余额、hold、capture、ledger
  - 支付单、支付路由
  - 支付宝 / 微信 / 银行卡回调与查单

trade-rpc
  - 订单状态机
  - 支付编排
  - 超时释放、退款、补偿
  - outbox

gacha-rpc
  - 所有玩法
  - 扭蛋热路径
  - 分桶库存
  - 抽奖引擎
  - 参与记录 / 抽奖记录 / 特别奖
  - outbox worker

task-rpc
  - 任务、签到、通行证

ops-rpc
  - 运营后台

integration-rpc
  - 短信、OSS、三方集成
```

## 3. 数据边界

### gacha 库

```text
gacha_pools
gacha_prizes
gacha_buckets
gacha_participations
gacha_participants
gacha_records
gacha_awards
outbox_events
```

抽奖本地事务只碰 gacha 库。

### trade 库

```text
orders
order_state_logs
outbox_events
```

### money 库

```text
wallet_accounts
wallet_holds
wallet_ledgers
payment_orders
payment_callbacks
outbox_events
```

### 其他

```text
identity / catalog / base / marketing / task / ops / integration
```

## 4. 单池库存模型

```text
gacha_buckets
  pool_id
  bucket_no
  remaining
  total
  next_ticket

PRIMARY KEY (pool_id, bucket_no)
```

购买时选择一个桶：

```sql
UPDATE gacha_buckets
SET remaining = remaining - ?
WHERE pool_id = ? AND bucket_no = ? AND remaining >= ?
```

影响行数为 0 就换桶；全部桶为空才是售罄。

```text
64 个桶，1000 并发 -> 每桶约 16 个等待者
```

## 5. 站内钱包快路径

```text
POST /buy
  -> gateway 鉴权/限流
  -> trade 创建订单（RESERVED）
  -> gacha 预占桶/票
  -> money 同步 hold
  -> gacha 本地事务抽奖
       bucket
       participation
       record
       participants
       awards
       outbox
  -> 返回奖品
  -> outbox：capture / 发奖 / 通知
```

失败补偿：

```text
抽奖失败 -> money cancel hold
capture 失败 -> 重试 / 退款
```

## 6. 外部支付

```text
POST /buy
  -> trade 创建支付单
  -> gacha 预占票（TTL）
  -> 返回支付参数/跳转

用户支付
  -> 支付宝/微信/银行卡回调
  -> money 验签/幂等
  -> trade 确认支付
  -> gacha 本地事务抽奖
  -> WebSocket/SSE 推送结果
  -> outbox：发奖/通知/对账
```

回调延迟处理：

```text
- payment_id + request_id 幂等
- 状态机只向前
- TTL 到期释放预占票
- 晚到回调：票还在则出结果，否则退款
- 用户返回 App 时主动查单，不只等回调
```

## 7. 订单状态机

```text
CREATED
  -> RESERVED
  -> PAYING
  -> PAID
  -> DRAWN
  -> GRANTED
  -> CLOSED

异常：
  RESERVED/PAYING -> EXPIRED
  PAID -> REFUNDING -> REFUNDED
```

## 8. Outbox

每个库本地事务写 `outbox_events`，worker 轮询：

```sql
SELECT ...
FROM outbox_events
WHERE status = 0 AND next_at <= NOW()
ORDER BY id
LIMIT 100
FOR UPDATE SKIP LOCKED
```

事件：

```text
order.paid
draw.completed
prize.grant
payment.refund
notification.push
```

消费端必须幂等。

## 9. Redis

```text
幂等键
票号序列
奖池详情缓存
WebSocket pub/sub
限流
```

库存和订单最终事实在 MySQL。

Redis 单点/哨兵；AOF 开启。

### 9.1 WebSocket：Melody

```text
github.com/olahol/melody v1.4.0
gateway 内置
WS 独立端口，避免 go-zero rest 超时中间件
```

```text
/ws?token=...&requestId=...
  -> JWT 校验
  -> HandleRequestWithKeys 写入 userId/requestId
  -> 结果通过 Redis pub/sub lucky:ws 分发
  -> gateway BroadcastFilter 按 requestId 推给本地 session
  -> 断线后轮询订单接口兜底
```

首期前端不使用 WebSocket（M1/M2），结果通过 HTTP 订单查询 + 轮询获取；`pkg/ws` 仅保留为后续可选能力。

多副本时每个 gateway 都订阅 `lucky:ws`，只推给本机持有的 session；不要求 sticky session。

Redis Pub/Sub 是 at-most-once、不持久化，只做通知加速：

```text
结果先落 MySQL
outbox 持久化关键事件
断线/重连按 requestId 查订单
支付回调/发奖不依赖 Pub/Sub
```


## 10. 验收

```text
单池 1000 并发：
  0 超卖
  0 重复发奖
  钱包路径 p99 < 1s
  支付确认后 p99 < 1s
  回调延迟/重复/超时/退款全部幂等
  故障注入：
    支付成功但抽奖失败
    抽奖成功但发奖失败
```

## 11. 阶段

```text
M0 项目骨架 + 目标架构
M1 gacha 单池热路径 POC
M2 trade + money 支付状态机
M3 其他玩法迁移
M4 1000 并发压测与容量验收
```
