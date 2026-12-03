# lucky 目标架构

## 1. 目标

```text
单池 1000 并发
支付完成后秒级出结果
站内钱包 / 支付宝 / 微信 / 银行卡
Redis 单点或哨兵
MySQL 作为事实源
```

技术栈：

```text
go-zero
gorm
go-redis
MySQL 8
Redis 6+
```

## 2. 服务边界

### 网关

```text
gateway
  - 玩家 HTTP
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

assets-rpc
  - 钱包余额、hold、capture、ledger
  - 支付单、支付路由
  - 支付宝 / 微信 / 银行卡回调与查单
  - 退款

trade-rpc
  - 订单状态机
  - 支付编排
  - 超时释放、补偿
  - outbox

gacha-rpc
  - 所有玩法
  - 单池分桶库存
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
gacha_prize_units
gacha_buckets
gacha_orders
gacha_participations
gacha_participants
gacha_records
gacha_awards
outbox_events
```

`gacha_sequences` 保留为兼容表，当前发票使用 `gashapon_pools.ticket_next`。

抽奖本地事务只碰 gacha 库。

### trade 库

```text
orders
order_state_logs
outbox_events
```

### assets 库

```text
wallet_accounts
wallet_holds
wallet_ledgers
payment_orders
payment_callbacks
refunds
outbox_events
```

### 其他

```text
identity / catalog / base / marketing / task / ops / integration
```

## 4. 单池库存与票号

### 4.1 分桶库存

```text
gacha_buckets
  pool_id
  bucket_no
  remaining
  total
  ticket_start   -- 历史字段，不再使用
  ticket_next    -- 历史字段，不再使用

UNIQUE KEY uk_pool_bucket (pool_id, bucket_no)
```

桶只负责库存预占，不再拥有独立票号段。热点扣减只走唯一索引：

```sql
UPDATE gacha_buckets
SET remaining = remaining - ?
WHERE pool_id = ? AND bucket_no = ? AND remaining >= ?
```

影响行数为 0 就换桶；全部桶为空才是售罄。每个候选桶在一个独立事务里尝试，桶满立即回滚，避免一个事务持有多行桶锁。

```text
64 个桶，1000 并发 -> 每桶约 16 个等待者
```

### 4.2 全局连续票号

票号只在 Draw 时分配，不在创建订单时分配。

票号由赏池级水位统一分配：

```text
gashapon_pools.ticket_next
  = 下一个可分配的全局票号
```

同一赏池的并发 Draw 会进入合并分配器：收集同一时刻的订单，按订单 ID 排序后在一个短事务里连续分配票号并推进 `ticket_next`。这样既保持全局连续无空洞，又避免每个抽奖都串行等待一次独立提交。

```text
ticket_start = 当前水位
ticket_end   = ticket_start + count - 1
ticket_next  = ticket_end + 1
```

分配和订单更新在同一个事务里；失败回滚，不产生票号空洞。跨实例并发通过 `gashapon_pools` 行锁 + 订单当前读保证不重号。

### 4.3 奖品库存

普通奖品不再直接扣减 `gashapon_prizes.remaining`，而是预先拆成库存单元：

```text
gashapon_prize_units
  pool_id
  prize_index
  unit_no
  request_id
  status      0 available / 1 granted
```

抽奖时用 `FOR UPDATE SKIP LOCKED` 领取一个库存单元：

```sql
SELECT unit_no
FROM gashapon_prize_units
WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND status = 0
ORDER BY unit_no
LIMIT 1
FOR UPDATE SKIP LOCKED;
```

不同抽奖会跳过已被占用的单元，避免所有请求争抢同一个高权重奖品行。

### 4.4 特别奖

```text
Last:
  ticket_end == total_tickets 的那次确认抽奖

阶段 Lucky:
  以已确认订单的购买顺序合成票号区间
  按阶段阈值和确定性随机选出票主

MVP:
  gacha_participants 按 user_id 汇总 count
```

支付失败/超时：

```text
只释放 bucket 容量
不分配票号
不写 participation/record
```

## 5. 站内钱包快路径

```text
POST /buy
  gateway
    -> trade 资格/风控（base）
    -> trade 创建幂等订单（保存 engine_seed）
    -> gacha 预占容量
    -> assets 同步 hold
    -> gacha 本地事务抽奖
         合并分配全局连续票号
         prize_units 库存单元
         participation
         record
         participants
         awards
         outbox
    -> assets capture
    -> trade 一次性写入最终状态
    -> 返回奖品
    -> outbox：发奖 / 通知
```

失败：

```text
hold 失败 -> gacha 释放容量 -> 订单失败
抽奖确定失败 -> assets 取消 hold -> gacha 释放容量
抽奖结果不确定 -> 保留状态，同 request_id 重放
capture 失败 -> 下次同 request_id 查询继续 capture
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

## 6. 外部支付

```text
POST /buy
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
- payment_id + request_id 唯一
- 状态机只向前
- TTL 到期：gacha 释放容量，订单过期
- 晚到回调：容量还在则抽奖；已释放则退款
- 用户返回：主动查单，不被动等待回调
```

## 7. 订单状态机

```text
CREATED -> RESERVED -> PAYING -> PAID -> DRAWN -> GRANTED -> CLOSED
                       |         |
                       v         v
                    EXPIRED   REFUNDING -> REFUNDED
```

所有状态变更必须带 `request_id` / `payment_id` 幂等键。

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
draw.completed            -- 信息类，无消费者
infinite.draw.completed   -- 信息类，无消费者
match.final_settled       -- 信息类，无消费者
prize.grant
payment.refund
notification.push
```

消费端必须幂等。

清理：gacha worker 启动时及每 6 小时删除 30 天前的信息类事件，以及 DONE/FAILED 的履约事件；PENDING/PROCESSING 的履约事件保留。三张 outbox 表都有 `idx_created (created_at)`。

## 9. Redis

```text
幂等键
奖池详情缓存
限流
```

库存和订单最终事实在 MySQL。

Redis 单点/哨兵；AOF 开启。

## 10. 结果查询

```text
钱包购买：HTTP 响应直接返回结果
外部支付：支付返回后查订单
PAYING：短轮询
DRAWN / EXPIRED / REFUNDED：终态直接返回
```

订单查询：

```http
GET /gacha/api/v1/orders/{requestId}
```

要求：

```text
request_id 唯一索引
Redis 缓存终态 5 分钟
同一 requestId singleflight 合并查询
PAYING 返回 retryAfterMs
```

### 10.1 参数校验原则

```text
HTTP 层 validate tag + RPC 层二次校验
userId 从 JWT 取，不接受 body 传入
price/amount 服务端计算，客户端不能传价格
count 1~100，poolId >= 1
Idempotency-Key 1~64 字符；同 key 同参数返回已有结果
回调验签 + timestamp + nonce + 金额 + 状态机
金额统一整数分，不用浮点
错误码按域分段，禁止返回 SQL/堆栈
```

## 11. 验收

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

## 12. 阶段

```text
M0 项目骨架 + 目标架构
M1 gacha 单池热路径 POC
M2 trade + assets 支付状态机
M3 其他玩法接入
M4 1000 并发压测与容量验收
```
