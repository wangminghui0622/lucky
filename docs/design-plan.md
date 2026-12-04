# lucky 设计计划

> 目标：单池 1000 并发、支付完成后秒级出结果、支持站内钱包/支付宝/微信/银行卡、Redis 单点/哨兵。
>
> 技术栈：go-zero + gorm + go-redis + MySQL 8 + Redis 6+。
>
> **当前实现说明（2026-12-04）**：吉祥赏票号使用 `gashapon_pools.ticket_next` 全局连续分配；`gashapon_buckets` 固定 10 个桶，只保留库存预占，尾部跨桶拆单；普通奖使用 `gashapon_prize_counters` 固定 10 个库存分片；无限赏使用 KUJI 单层权重；engine_seed 由客户端强制透传。准确字段以 [play-details.md](../play-details.md) 和 `docs/architecture.md` 为准。

---

## 1. 目标与非目标

### 1.1 目标

```text
1. 单池 1000 并发购买，0 超卖
2. 钱包支付：同步 hold + 抽奖，HTTP 直接返回结果
3. 外部支付：支付确认（回调/主动查单）后 1 秒内出结果
4. 支付宝/微信/银行卡回调延迟、重复、乱序、超时可处理
5. 本地事务 + 幂等 + outbox + 对账
6. Redis 单点/哨兵
7. 首期结果通道使用 HTTP 轮询
```

### 1.2 非目标

```text
1. 首期不做多机房/跨地域
2. 首期不做通用资产中台
3. 首期不改 mini/admin 前端
4. 首期只做 gashapon，其他玩法后续接入
```

---

## 2. 关键决策

| 决策 | 结论 |
|---|---|
| 服务数量 | 2 网关 + 10 RPC = 12 个部署单元 |
| 抽奖事务 | gacha 本地 MySQL 事务 |
| 库存 | 每池 64 个 bucket，原子扣减 |
| 票号 | 赏池级 `ticket_next` 全局连续分配 |
| Last | `ticket_end == total_tickets` 的那次抽奖 |
| 阶段赏 | 按已确认票号区间计算，参与记录表查询 |
| 钱包 | assets 同步 hold，抽奖后 outbox capture |
| 外部支付 | 预占容量 + TTL；回调/查单确认后抽奖 |
| 结果通道 | HTTP 订单查询 + 短轮询 |
| 事件 | MySQL outbox + worker |
| 缓存/幂等 | Redis 单点/哨兵 |
| 热路径隔离 | gacha-rpc 独立实例组 |

---

## 3. 服务边界

### 3.1 部署单元

| # | 服务 | 类型 | 职责 |
|---|---|---|---|
| 1 | gateway | 网关 | HTTP、JWT、限流、路由 |
| 2 | admin-gateway | 网关 | 管理后台 |
| 3 | identity-rpc | RPC | 账号、登录、手机号、三方绑定 |
| 4 | catalog-rpc | RPC | 商品、SKU、目录 |
| 5 | base-rpc | RPC | 资格、风控 |
| 6 | marketing-rpc | RPC | 券、活动、报价 |
| 7 | assets-rpc | RPC | 钱包、hold/capture、支付单、支付回调/查单、退款 |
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
  -> assets-rpc       余额/支付参数（只读）

trade-rpc
  -> gacha-rpc        预占容量/抽奖/释放
  -> assets-rpc       hold/capture/cancel/refund
  -> marketing-rpc    报价/券（如需要）

assets-rpc
  -> payment providers 支付宝/微信/银行卡
  -> trade-rpc        支付成功通知
```

原则：

```text
- 抽奖本地事务只在 gacha
- 钱包/支付本地事务只在 assets
- 订单状态机只在 trade
- gateway 不直接写业务库
```

---

## 4. 单池库存与票号

### 4.1 Bucket

```sql
gashapon_buckets (
  pool_id     bigint,
  bucket_no   int,
  remaining   int,
  total       int,
  PRIMARY KEY (pool_id, bucket_no)
)
```

每个池固定 10 个桶。

预占容量：

```sql
UPDATE gashapon_buckets
SET remaining = remaining - ?
WHERE pool_id = ? AND bucket_no = ? AND remaining >= ?
```

影响行数为 0 就换桶；所有桶总剩余不足时进入跨桶拆单。

```text
10 个桶 -> 正常购买 10 路并发；尾部碎片跨桶，不会假售罄
```

### 4.2 票号

票号只在支付确认/抽奖时分配，不在创建订单时分配。

当前实现使用赏池级全局连续票号：

```sql
gashapon_pools (
  ticket_next bigint NOT NULL DEFAULT 1
)
```

同一赏池的并发 Draw 由合并分配器在一个短事务里按订单 ID 顺序连续分配：

```text
ticket_start = ticket_next
ticket_end   = ticket_next + count - 1
ticket_next  = ticket_end + 1
```

分配和订单更新在同一个 MySQL 事务里，失败会回滚，不产生票号空洞。

### 4.3 Last / 阶段赏 / MVP

```text
Last:
  本次 ticket_end == total_tickets
  且该次抽奖已确认支付

阶段 Lucky:
  以已确认票号区间为准
  中奖票在主键索引 (pool_id, ticket_start, ticket_end) 上查询

MVP:
  gashapon_participants 按 user_id 汇总 count
```

支付失败/超时：

```text
- 只释放 bucket 容量
- 不分配票号
- 不写 participation/record
- 不会出现票号空洞或 Last 错位
```

---

## 5. 支付流程

### 5.1 站内钱包

```text
POST /gacha/api/v1/buy
  gateway
    -> trade 资格/风控（base）
    -> trade 创建订单
    -> gacha 预占 bucket 容量
    -> assets 同步 hold
    -> gacha 抽奖本地事务
         ticket_next 全局票号
         participation
         participants
         record
         awards
         outbox
    -> trade 更新订单
    -> 返回奖品
    -> outbox：assets capture / 发奖 / 通知
```

失败：

```text
hold 失败 -> gacha 释放容量 -> 订单关闭
抽奖失败 -> assets 取消 hold -> gacha 释放容量
capture 失败 -> outbox 重试；超过阈值退款/告警
```

延迟预算：

```text
gateway 5ms
trade 10ms
base 资格/风控 10ms
gacha 预占 5ms
assets hold 20ms
gacha 抽奖 20ms
返回 5ms
合计约 75ms + 网络
p99 目标 < 1s
```

### 5.2 支付宝 / 微信 / 银行卡

```text
POST /gacha/api/v1/buy
  gateway
    -> trade 资格/风控（base）
    -> trade 创建支付单
    -> gacha 预占容量（TTL 5 分钟）
    -> assets 创建支付参数
    -> 返回跳转/二维码/支付参数

用户支付
  渠道回调 -> assets 验签/幂等
    或 用户返回 -> assets 主动查单
  -> assets 更新支付单 PAID
  -> trade 确认支付
  -> gacha 抽奖本地事务
  -> 返回订单结果
  -> outbox 发奖/通知
```

回调延迟处理：

```text
- 回调重复：payment_id + request_id 唯一
- 回调乱序：状态机只向前
- TTL 到期：gacha 释放容量，订单过期
- 晚到回调：容量还在则抽奖；已释放则退款
- 用户返回：主动查单，不被动等待回调
```

### 5.3 订单状态机

```text
CREATED -> RESERVED -> PAYING -> PAID -> DRAWN -> GRANTED -> CLOSED
                       |         |
                       v         v
                    EXPIRED   REFUNDING -> REFUNDED
```

所有状态变更必须带 `request_id` / `payment_id` 幂等键。

---

## 6. 数据模型

> 字段与约束以 `script/sqls` 为准；本节为关键字段摘要。

### 6.1 gacha 库（gacha_play）

```sql
gashapon_pools
  id, name, status, total_tickets, price_fen, bucket_count（固定 10）,
  ticket_next, config_json, created_at, updated_at

gashapon_prizes
  id, pool_id, prize_index, name, grade,
  weight, quantity, remaining, is_prize,
  cash_fen, points_amount, coupon_template_no, sku_id,
  special_kind, stage_order, target_value, created_at, updated_at

gashapon_prize_counters
  tenant_id, pool_id, prize_index, shard_no（0..9）,
  remaining, total,
  PRIMARY KEY (tenant_id, pool_id, prize_index, shard_no)

gashapon_buckets
  tenant_id, pool_id, bucket_no（0..9）, remaining, total,
  UNIQUE KEY (pool_id, bucket_no)

gashapon_order_buckets
  tenant_id, order_id, pool_id, bucket_no, count,
  PRIMARY KEY (tenant_id, order_id, bucket_no)

gashapon_orders
  id, request_id UNIQUE, pool_id, user_id, count,
  amount_fen, status, ticket_start, ticket_end, bucket_no,
  payment_id, engine_seed, created_at, updated_at

gashapon_participations
  id, request_id UNIQUE, pool_id, user_id, count,
  ticket_start, ticket_end, bucket_no, created_at

gashapon_participants
  pool_id, user_id, count,
  UNIQUE KEY (pool_id, user_id)

gashapon_records
  id, request_id UNIQUE, pool_id, user_id, count,
  entries_json, status, created_at

gashapon_awards
  id, request_id, pool_id, prize_index, unit,
  user_id, special_kind, prize_kind, cash_fen,
  points_amount, coupon_template_no, sku_id,
  created_at

gashapon_outbox_events
  id, aggregate_id, event_type, payload,
  status, attempts, next_at, created_at
```

### 6.2 trade 库（gacha_trade）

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

### 6.3 assets 库（gacha_assets）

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

refunds
  id, request_id, payment_id, amount_fen, status, created_at, updated_at

outbox_events
  id, aggregate_id, event_type, payload,
  status, attempts, next_at, created_at
```

---

## 7. 一致性与补偿

### 7.1 本地事务

抽奖：

```text
gashapon_pools.ticket_next
gashapon_participations
gashapon_participants
gashapon_records
gashapon_awards
gashapon_orders
gashapon_outbox_events
```

同一 MySQL 事务（票号分配由合并分配器单独短事务完成后，抽奖事务再写记录）。

钱包/支付：

```text
wallet_accounts
wallet_holds
wallet_ledgers
payment_orders
payment_callbacks
outbox_events
```

同一 MySQL 事务。

### 7.2 outbox

每个本地事务写 `outbox_events`。

默认 worker 扫描：

```sql
SELECT ...
FROM outbox_events
WHERE status = 0 AND next_at <= NOW()
ORDER BY id
LIMIT 100
FOR UPDATE SKIP LOCKED
```

gacha 发奖 outbox 可切换 Kafka：

```text
KAFKA_ENABLED=true  -> Dispatcher -> gacha.outbox -> Consumer Group
KAFKA_ENABLED=false -> DB 轮询 worker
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

## 8. API 与结果查询

### 8.1 购买

```http
POST /gacha/api/v1/buy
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
GET /gacha/api/v1/orders/{requestId}
```

返回：

```json
{
  "requestId": "...",
  "status": "PAYING" | "DRAWN" | "EXPIRED" | "REFUNDED",
  "retryAfterMs": 1000,
  "prizes": [],
  "remainingTickets": 8999
}
```

要求：

```text
request_id 唯一索引
Redis 缓存终态 5 分钟
同一 requestId singleflight 合并查询
PAYING 返回 retryAfterMs
```

### 8.3 支付回调

```http
POST /gacha/api/v1/payment/callback/{provider}
```

验签 -> 幂等 -> 更新支付单 -> 通知 trade。

### 8.4 客户端轮询

```text
支付返回/下单后立即查一次
PAYING:
  前 10 秒 1 秒一次
  之后 2 秒、3 秒、5 秒退避
  最长 60 秒
  加 20% 随机抖动
```

```text
1000 个 pending 订单 × 1 QPS = 1000 QPS
订单查询走 Redis + 唯一索引，MySQL 压力可控
钱包路径不需要轮询，直接返回结果
```

---

## 9. 参数校验与错误码

### 9.1 分层校验

```text
HTTP 层：
  go-zero validate tag
  path / query / body
  请求体大小限制

网关：
  JWT -> userId，绝不信任 body 里的 userId
  Idempotency-Key 长度/字符校验
  限流、防重放

RPC 层：
  再次校验，不信任网关
  业务状态、金额、库存、票号

存储层：
  唯一键 request_id
  事务内数量/余量判断
  不允许负库存
```

### 9.2 购买参数

| 字段 | 规则 |
|---|---|
| poolId | int64，`gte=1` |
| count | int64，`gte=1,lte=100` |
| paymentMethod | `WALLET / ALIPAY / WECHAT / BANK_CARD` |
| Idempotency-Key | 可选；1~64 字符；`[A-Za-z0-9_-]` |
| userId | 从 JWT 取，不接受客户端传入 |
| price / amount | 服务端计算，客户端不能传价格 |

幂等规则：

```text
Idempotency-Key 为空 -> 服务端生成 requestId 并返回
同一 userId + 同一 key + 同一参数 -> 返回已有订单/结果
同一 key 不同参数 -> 400/409
同一 key 正在处理 -> 返回 PAYING + retryAfterMs
```

### 9.3 业务校验

```text
池子必须存在且状态 LIVE
count <= 桶剩余容量
count <= 100
价格必须由服务端配置计算
报价 userId / grossFen 必须匹配
支付方式必须在允许列表
回调金额必须等于订单金额
票号、桶号、ticket_start/ticket_end 必须满足区间约束
```

数据库约束：

```text
gashapon_orders.request_id UNIQUE
gashapon_participations.request_id UNIQUE
payment_orders.request_id UNIQUE
gashapon_participants (pool_id,user_id) UNIQUE KEY
bucket remaining >= 0
pool ticket_next >= 1
```

### 9.4 回调校验

```text
验签
timestamp 有效期（例如 5 分钟）
nonce 防重放
provider_order_id 必须匹配
金额必须完全相等
支付状态只允许向前
重复回调直接幂等成功
金额不一致：拒绝 + 告警 + 人工处理
```

### 9.5 后台参数

```text
池名称：1~64 字符
price_fen：> 0
total_tickets：> 0
bucket_count：固定 10
prize weight：> 0
prize quantity：> 0
special_kind：LAST / MVP / LUCKY
stage_order：>= 0
cost_fen：>= 0
不允许负数、空名称、重复 prize_index
```

### 9.6 错误码

HTTP 通用：

```text
400 参数错误
401 未登录/令牌无效
403 无权限
404 资源不存在
408 超时
409 状态冲突/幂等冲突
429 限流
500 服务端错误
503 依赖不可用
```

业务码分段：

```text
1000 identity
2000 assets
3000 trade
4000 base
5000 marketing
6000 gacha
7000 task
8000 catalog
9000 integration / ops
```

gacha：

```text
6001 奖池不存在
6002 已售罄
6003 抽数非法
6004 奖池状态不允许
6005 票号/序列冲突
6006 配置无效
6007 重复请求
```

assets：

```text
2001 余额不足
2002 金额非法
2003 hold 不存在
2004 hold 业务信息不匹配
2005 支付单不存在
2006 支付状态不允许
2007 回调非法
```

trade：

```text
3001 订单不存在
3002 订单状态不允许
3003 订单已过期
3004 重复请求
```

RPC 错误语义：

```text
参数/业务状态 -> InvalidArgument / FailedPrecondition
未登录       -> Unauthenticated
无权限       -> PermissionDenied
不存在       -> NotFound
重复幂等     -> 返回已有结果
系统错误     -> Internal / Unavailable（可重试）
```

响应：

```json
{
  "code": 6003,
  "msg": "抽数非法",
  "requestId": "..."
}
```

```text
不返回 SQL、堆栈、内部地址
日志保留 traceId / requestId
```

### 9.7 测试

```text
count = 0 / 1 / 100 / 101
poolId = 0 / 负数 / 不存在
Idempotency-Key 64 / 65 字符
同 key 同参数重复提交
同 key 不同参数
并发同 key
回调重复 / 乱序 / 金额不一致 / 超时
后台负数价格 / 0 数量 / 重复 prize_index
```

---

## 10. 并发与容量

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

## 11. 上线顺序

```text
1. gacha 单池 POC
2. gateway 新路由按 poolId 灰度
3. 新池走新链路
4. mini/admin API 联调
5. 其他玩法接入
6. 1000 并发验收
```

---

## 12. 待确认问题

```text
1. 支付宝/微信/银行卡是否支持预授权或同步确认？
2. 现金/积分/券是否允许异步到账？
3. 票号是否必须连续？（当前设计是连续，支付失败不消耗票号）
4. 是否接受 gacha-rpc 独立实例组，而不是马上物理拆更多服务？
5. mini/admin API 接口确认？
6. 其他玩法首期是否接入？
7. Redis 是否开启 AOF？哨兵切换期间是否允许短暂降级？
```

---

## 13. 里程碑

```text
M0 设计评审 + 项目骨架
M1 gacha 单池热路径 POC
    - 64 bucket
    - MySQL 序列 + 本地事务
    - Redis 幂等
    - 1000 并发钱包压测

M2 trade + assets 支付状态机
    - 钱包 hold/capture
    - 支付宝/微信/银行卡
    - 回调/查单/TTL/退款
    - outbox

M3 其他玩法接入
M4 1000 并发验收 + 故障注入
```
