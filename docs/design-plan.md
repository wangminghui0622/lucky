# lucky 设计计划（评审稿）

> 目标：单池 1000 并发、支付完成后秒级出结果、支持站内钱包/支付宝/微信/银行卡、Redis 单点/哨兵、不用 DTM、尽量不用 Kafka。
>
> 技术栈：go-zero + gorm + go-redis + MySQL 8 + Redis 6+。

---

## 1. 目标与非目标

### 1.1 目标

```text
1. 单池 1000 并发购买，0 超卖
2. 钱包支付：同步 hold + 抽奖，HTTP 直接返回结果
3. 外部支付：支付确认（回调/主动查单）后 1 秒内出结果
4. 支付宝/微信/银行卡回调延迟、重复、乱序、超时可处理
5. 不用 DTM；用本地事务 + 幂等 + outbox + 对账
6. 不用 Kafka；用 MySQL outbox + worker
7. Redis 单点/哨兵，不依赖 Redis Cluster
```

### 1.2 非目标

```text
1. 首期不追求多机房/跨地域
2. 首期不做通用资产中台，奖品发放按玩法域内处理
3. 首期不重写 mini/admin 前端，只保持 API 兼容
4. 首期不迁移全部历史数据，按池/租户灰度
```

---

## 2. 关键决策摘要

| 决策 | 结论 |
|---|---|
| 服务数量 | 2 网关 + 10 RPC = 12 个部署单元 |
| 抽奖事务 | gacha 本地 MySQL 事务 |
| 库存 | 每池 64 个 bucket，原子扣减 |
| 票号 | 支付确认/抽奖时分配，MySQL 序列行 + 同事务 |
| Last | `ticket_end == total_tickets` 的那次抽奖 |
| 阶段赏 | 按已确认票号区间计算，参与记录表查询 |
| 钱包 | money 同步 hold，抽奖后 outbox capture |
| 外部支付 | 预占容量 + TTL；回调/查单确认后抽奖 |
| 队列 | 不用 Kafka；MySQL outbox + worker |
| 缓存/幂等 | Redis 单点/哨兵 |
| DTM | 不进入新链路 |
| 热路径隔离 | gacha-rpc 独立实例组 |

---

## 3. 服务边界

### 3.1 部署单元

| # | 服务 | 类型 | 职责 |
|---|---|---|---|
| 1 | gateway | 网关 | HTTP、WebSocket/SSE、JWT、限流、路由 |
| 2 | admin-gateway | 网关 | 管理后台 |
| 3 | identity-rpc | RPC | 账号、登录、手机号、三方绑定 |
| 4 | catalog-rpc | RPC | 商品、SKU、目录 |
| 5 | base-rpc | RPC | 资格、风控 |
| 6 | marketing-rpc | RPC | 券、活动、报价 |
| 7 | money-rpc | RPC | 钱包、hold/capture、支付单、支付回调/查单 |
| 8 | trade-rpc | RPC | 订单状态机、支付编排、outbox、补偿 |
| 9 | gacha-rpc | RPC | 玩法、分桶库存、抽奖、记录、特别奖 |
| 10 | task-rpc | RPC | 任务、签到、通行证 |
| 11 | ops-rpc | RPC | 运营后台 |
| 12 | integration-rpc | RPC | 短信、OSS、三方集成 |

### 3.2 调用关系

```text
gateway
  -> trade-rpc        创建订单/查询订单
  -> gacha-rpc        奖池详情/记录
  -> money-rpc        余额/支付参数（只读）

trade-rpc
  -> gacha-rpc        预占容量/抽奖/释放
  -> money-rpc        hold/capture/cancel/refund
  -> marketing-rpc    报价/券（如需要）

money-rpc
  -> payment providers 支付宝/微信/银行卡
  -> trade-rpc        支付成功通知（同步或 outbox）
```

原则：

```text
- 抽奖本地事务只在 gacha
- 钱包本地事务只在 money
- 订单状态机只在 trade
- gateway 不直接写业务库
```

---

## 4. 单池库存与票号

### 4.1 Bucket

```sql
gacha_buckets (
  pool_id     bigint,
  bucket_no   int,
  remaining   int,
  total       int,
  PRIMARY KEY (pool_id, bucket_no)
)
```

每个池默认 64 个桶。

预占容量：

```sql
UPDATE gacha_buckets
SET remaining = remaining - ?
WHERE pool_id = ? AND bucket_no = ? AND remaining >= ?
```

影响行数为 0 就换桶；全部桶为空才是售罄。

```text
1000 并发 / 64 桶 ≈ 每桶 16 个等待者
```

### 4.2 票号

票号只在**支付确认/抽奖**时分配，不在创建订单时分配。

```sql
gacha_sequences (
  pool_id bigint PRIMARY KEY,
  next_ticket bigint NOT NULL
)
```

抽奖事务内：

```sql
UPDATE gacha_sequences
SET next_ticket = next_ticket + ?
WHERE pool_id = ?;
```

```text
ticket_start = next_ticket - count + 1
ticket_end   = next_ticket
```

因为更新和抽奖在同一个 MySQL 事务里，失败会回滚，不会产生票号空洞。

### 4.3 Last / 阶段赏 / MVP

```text
Last:
  本次 ticket_end == total_tickets
  且该次抽奖已确认支付

阶段 Lucky:
  以已确认票号区间为准
  中奖票在主键索引 (pool_id, ticket_start, ticket_end) 上查询

MVP:
  gacha_participants 按 user_id 汇总 count
```

支付失败/超时：

```text
- 只释放 bucket 容量
- 不分配票号
- 不写 participation/record
- 因此不会出现票号空洞或 Last 错位
```

---

## 5. 支付流程

### 5.1 站内钱包（快路径）

```text
POST /api/v1/gacha/buy
  gateway
    -> trade 创建订单（CREATED）
    -> gacha 预占 bucket 容量（RESERVED）
    -> money 同步 hold（HOLD）
    -> gacha 抽奖本地事务（ticket + participation + record + awards + outbox）
    -> trade 订单 DRAWN
    -> 返回奖品
    -> outbox：money capture / 发奖 / 通知
```

失败：

```text
hold 失败 -> gacha 释放容量 -> 订单 CLOSED
抽奖失败 -> money cancel hold -> gacha 释放容量 -> 订单 CLOSED
capture 失败 -> outbox 重试；超过阈值退款/告警
```

延迟预算：

```text
gateway 5ms
trade 10ms
gacha 预占 5ms
money hold 20ms
gacha 抽奖 20ms
返回 5ms
合计约 65ms + 网络
p99 目标 < 1s
```

### 5.2 支付宝/微信/银行卡

```text
POST /api/v1/gacha/buy
  gateway
    -> trade 创建支付单（PAYING）
    -> gacha 预占容量（RESERVED，TTL 5 分钟）
    -> money 创建支付参数
    -> 返回跳转/二维码/支付参数

用户支付
  渠道回调 -> money 验签/幂等
    或 用户返回 -> money 主动查单
  -> money 更新支付单 PAID
  -> trade 确认支付
  -> gacha 抽奖本地事务
  -> WebSocket/SSE 推送结果
  -> outbox 发奖/通知
```

回调延迟处理：

```text
- 回调重复：payment_id + request_id 唯一
- 回调乱序：状态机只向前
- TTL 到期：gacha 释放容量，订单 EXPIRED
- 晚到回调：容量还在则抽奖；已释放则退款
- 用户返回：主动查单，不被动等回调
```

### 5.3 订单状态机

```text
CREATED -> RESERVED -> PAYING -> PAID -> DRAWN -> GRANTED -> CLOSED
                       |         |
                       v         v
                    EXPIRED   REFUNDING -> REFUNDED
```

所有状态迁移必须带 `request_id` / `payment_id` 幂等键。

---

## 6. 数据模型

### 6.1 gacha 库

```sql
gacha_pools
  id, name, status, total_tickets, price_fen, bucket_count,
  config_json, created_at, updated_at

gacha_prizes
  id, pool_id, prize_index, name, grade,
  weight, quantity, remaining, is_prize,
  cash_fen, points_amount, coupon_template_no, sku_id,
  special_kind, target_value, created_at, updated_at

gacha_buckets
  pool_id, bucket_no, remaining, total,
  PRIMARY KEY (pool_id, bucket_no)

gacha_sequences
  pool_id, next_ticket,
  PRIMARY KEY (pool_id)

gacha_orders
  id, request_id UNIQUE, pool_id, user_id, count,
  amount_fen, status, ticket_start, ticket_end, bucket_no,
  payment_id, created_at, updated_at

gacha_participations
  id, request_id UNIQUE, pool_id, user_id, count,
  ticket_start, ticket_end, bucket_no, created_at

gacha_participants
  pool_id, user_id, count,
  PRIMARY KEY (pool_id, user_id)

gacha_records
  id, request_id UNIQUE, pool_id, user_id, count,
  entries_json, status, created_at

gacha_awards
  id, request_id, pool_id, prize_index, unit,
  user_id, special_kind, prize_kind, cash_fen,
  points_amount, coupon_template_no, sku_id,
  created_at

outbox_events
  id, aggregate_id, event_type, payload,
  status, attempts, next_at, created_at
```

### 6.2 trade 库

```sql
orders
  id, request_id UNIQUE, user_id, pool_id, count,
  amount_fen, payment_method, payment_status, order_status,
  payment_id, expire_at, created_at, updated_at

order_state_logs
  id, request_id, from_status, to_status, reason, created_at

outbox_events
  id, aggregate_id, event_type, payload,
  status, attempts, next_at, created_at
```

### 6.3 money 库

```sql
wallet_accounts
  user_id, available, held, version, updated_at

wallet_holds
  id, request_id UNIQUE, user_id, amount_fen, status, created_at, updated_at

wallet_ledgers
  id, user_id, request_id, amount_fen, direction, created_at

payment_orders
  id, request_id UNIQUE, user_id, amount_fen, method,
  provider, provider_order_id, status, created_at, updated_at

payment_callbacks
  id, payment_id, provider, payload, status, created_at
```

---

## 7. 一致性与补偿

### 7.1 本地事务

抽奖：

```text
gacha_sequences
gacha_participations
gacha_participants
gacha_records
gacha_awards
gacha_orders
outbox_events
```

同一 MySQL 事务。

钱包：

```text
wallet_accounts
wallet_holds
wallet_ledgers
outbox_events
```

同一 MySQL 事务。

### 7.2 outbox

每个本地事务写 `outbox_events`，worker 扫描：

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

消费者必须幂等。

### 7.3 失败矩阵

| 失败点 | 处理 |
|---|---|
| bucket 预占失败 | 售罄/换桶 |
| 钱包 hold 失败 | 释放 bucket |
| 抽奖本地事务失败 | cancel hold + 释放 bucket |
| 抽奖成功、capture 失败 | outbox 重试；超限退款/告警 |
| 抽奖成功、发奖失败 | outbox 重试；奖品幂等键 |
| 支付成功、抽奖失败 | 重试抽奖；不可恢复则退款 |
| 回调重复/乱序 | 状态机 + 唯一键 |
| 回调晚于 TTL | 容量在则抽奖，否则退款 |

---

## 8. API

### 8.1 购买

```http
POST /api/v1/gacha/buy
Authorization: Bearer <token>
Idempotency-Key: <request_id>
Content-Type: application/json

{
  "poolId": 1000001,
  "count": 1,
  "paymentMethod": "WALLET" | "ALIPAY" | "WECHAT" | "BANK_CARD"
}
```

钱包同步返回：

```json
{
  "code": 0,
  "data": {
    "requestId": "...",
    "status": "DRAWN",
    "ticketStart": 1001,
    "ticketEnd": 1001,
    "prizes": [
      {"prizeIndex": 12, "name": "SP赏", "isPrize": true}
    ],
    "remainingTickets": 8999
  }
}
```

外部支付返回：

```json
{
  "code": 0,
  "data": {
    "requestId": "...",
    "status": "PAYING",
    "payment": {"method": "ALIPAY", "payUrl": "..."},
    "expireAt": 1730000000
  }
}
```

### 8.2 订单查询

```http
GET /api/v1/gacha/orders/{requestId}
```

返回 `PAYING / DRAWN / EXPIRED / REFUNDED` 和奖品结果。

### 8.3 支付回调

```http
POST /api/v1/payment/callback/{provider}
```

验签 -> 幂等 -> 更新支付单 -> 通知 trade。

### 8.4 WebSocket：Melody

依赖：

```text
github.com/olahol/melody v1.4.0
```

gateway 内置 Melody，WebSocket 独立端口，避免 go-zero `rest` 的超时中间件杀掉长连接。

```text
HTTP API   :9310
WebSocket  :9331  /ws?token=...&requestId=...
```

连接：

```text
1. 校验 JWT / 会话
2. 提取 userId、requestId
3. HandleRequestWithKeys 写入 session keys
4. 连接建立后订阅该 requestId 的结果
```

Melody 配置：

```go
m := melody.New()
m.Config.WriteWait = 10 * time.Second
m.Config.PongWait = 60 * time.Second
m.Config.PingPeriod = 54 * time.Second
m.Config.MaxMessageSize = 4096
m.Config.MessageBufferSize = 256
```

多副本：

```text
每个 gateway 副本都有自己的 Melody 实例
结果事件写 Redis pub/sub: lucky:ws
每个 gateway 订阅 lucky:ws
收到事件后按 requestId 过滤本地 session 并推送
```

事件格式：

```json
{
  "type": "order.result",
  "requestId": "req_123",
  "status": "DRAWN",
  "payload": {}
}
```

推送：

```go
m.BroadcastFilter(payload, func(s *melody.Session) bool {
    v, ok := s.Get("requestId")
    return ok && v == targetRequestID
})
```

断线/超时：

```text
- 客户端定时 ping，服务端 pong
- 写超时或缓冲满则关闭连接
- 断线后客户端按 requestId 轮询订单接口兜底
- 不允许把 WebSocket 当唯一结果通道
```

### 8.5 Redis Pub/Sub 会丢消息

Redis Pub/Sub 是 **at-most-once**，消息不持久化，以下情况都会丢：

```text
gateway 不在线 / 连接断开
Redis 重启 / 主从切换
客户端慢 / 发送缓冲满
gateway 副本重启
```

因此：

```text
抽奖结果必须先落 MySQL
outbox 必须持久化
WebSocket 只做“低延迟通知”
客户端断线/重连必须查订单
```

客户端兜底：

```text
连接成功/重连：
  GET /api/v1/gacha/orders/{requestId}

状态 PAYING：
  1s 轮询，指数退避，最长 60s

状态 DRAWN/EXPIRED/REFUNDED：
  直接展示最终结果

事件带 eventId，客户端去重
```

关键事件不能只靠 Pub/Sub：

```text
支付回调 -> 先写 MySQL payment_callbacks
发奖/退款 -> outbox + worker
通知用户 -> Redis Pub/Sub
```

如果要求推送本身 at-least-once：

```text
Redis Streams + consumer group + ack + AOF
或 Kafka
```

但即使使用 Streams/Kafka，客户端仍然要能按 requestId 查询最终状态，避免“消息到了但业务没落库”或“业务落库了但消息没到”。

原则：

```text
MySQL 是事实源
outbox 是可靠事件源
Redis Pub/Sub 只是通知加速器
轮询是最终兜底
```

### 8.6 首期决策：不上 WebSocket，用 HTTP 轮询

前端同事不想引入 WebSocket，首期直接取消前端 WS：

```text
M1/M2 不接 WebSocket
钱包购买：HTTP 响应直接返回结果
外部支付：支付返回后查订单 + 1s 轮询
pkg/ws 保留为可选能力，不接 gateway
```

订单查询接口：

```http
GET /api/v1/gacha/orders/{requestId}
```

要求：

```text
- request_id 唯一索引
- Redis 缓存最终结果 5 分钟
- 同一 requestId 用 singleflight 合并查询
- DRAWN/EXPIRED/REFUNDED 为终态，直接返回
- PAYING 返回当前状态 + retryAfterMs
```

客户端轮询策略：

```text
支付返回/下单后立即查一次
PAYING:
  前 10 秒 1 秒一次
  之后 2 秒、3 秒、5 秒退避
  最长 60 秒
  加 20% 随机抖动，避免 1000 人同一秒打满
```

容量：

```text
1000 个 pending 订单 × 1 QPS = 1000 QPS
订单查询走 Redis + 唯一索引，MySQL 压力可控
钱包路径不需要轮询，直接返回结果
```

如果以后前端愿意接 WS，再加回 `pkg/ws`，订单查询接口不变；WS 只做加速，不做事实源。

---

## 9. 并发与容量

### 9.1 目标

```text
单池 1000 并发
64 bucket
128 worker
MySQL 连接池 200~300
Redis 单点/哨兵
```

### 9.2 压测场景

```text
1. 钱包 count=1，1000 并发
2. 钱包 count=10，1000 并发
3. 外部支付回调，1000 并发，延迟 0/1/5/30 秒
4. 重复回调、乱序回调
5. TTL 到期释放
6. 抽奖失败/发奖失败注入
7. Redis 主从切换
```

### 9.3 指标

```text
p50/p95/p99 延迟
错误率
超卖数
重复发奖数
outbox pending / oldest age
bucket 等待时间
MySQL 行锁等待
Redis 命中率
```

---

## 10. 迁移与灰度

```text
1. 新仓 lucky 先实现 gacha 单池 POC
2. gateway 新路由按 poolId 灰度
3. 数据迁移：旧池只读，新池走新链路
4. mini/admin 保持 API 兼容
5. 其他玩法逐步迁移
6. 旧 DTM 链路只保留历史池
```

---

## 11. 待确认问题

```text
1. 支付宝/微信/银行卡是否支持预授权或同步确认？
2. 现金/积分/券是否允许异步到账？
3. 票号是否必须连续？（当前设计是连续，支付失败不消耗票号）
4. 是否接受 gacha-rpc 独立实例组，而不是马上物理拆更多服务？
5. 旧 gacha_srv 的 mini/admin API 是否需要完全兼容？
6. 首期是否只做 gashapon，其他玩法后续迁移？
7. Redis 是否开启 AOF？哨兵切换期间是否允许短暂降级？
```

---

## 12. 里程碑

```text
M0 设计评审 + 项目骨架
M1 gacha 单池热路径 POC
    - 64 bucket
    - MySQL 序列 + 本地事务
    - Redis 幂等
    - 1000 并发钱包压测

M2 trade + money 支付状态机
    - 钱包 hold/capture
    - 支付宝/微信/银行卡
    - 回调/查单/TTL/退款
    - outbox

M3 其他玩法迁移
M4 1000 并发验收 + 故障注入
```
