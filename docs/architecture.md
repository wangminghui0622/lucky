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
gashapon_pools
gashapon_prizes
gashapon_prize_counters
gashapon_buckets
gashapon_order_buckets
gashapon_orders
gashapon_participations
gashapon_participants
gashapon_records
gashapon_awards
gashapon_outbox_events

infinite_pools
infinite_prizes
infinite_prize_groups
infinite_orders
infinite_records
infinite_awards
infinite_outbox_events

match_pools
match_prizes
match_sessions
match_rounds
match_records
match_awards
match_settlements
match_outbox_events
match_king_states
match_king_reigns
match_king_reward_carry

game_sessions
game_session_transitions

user_warehouse_items
box_templates
box_drop_items
box_open_records
```

`game_sessions.state` 是三种玩法的状态事实源；业务表保存订单、票号、牌局和结算明细。旧冠军表 `match_champion_*` 已删除。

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
gashapon_buckets
  pool_id
  bucket_no
  remaining
  total

UNIQUE KEY uk_pool_bucket (pool_id, bucket_no)
```

桶只负责库存预占。

```sql
UPDATE gashapon_buckets
SET remaining = remaining - ?
WHERE pool_id = ? AND bucket_no = ? AND remaining >= ?
```

影响行数为 0 就换桶；全部桶总剩余不足时进入跨桶拆单。单桶快路径让正常购买只锁一行；尾部碎片时按 `bucket_no` 升序锁定全部桶，一次性从多个桶扣减。

```text
固定 10 个桶 -> 正常购买最多 10 路并发；尾部跨桶保证不会假售罄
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

普通奖品按 10 个库存分片扣减：

```text
gashapon_prize_counters
  tenant_id
  pool_id
  prize_index
  shard_no     0..9
  remaining
  total
```

抽奖时用 `FOR UPDATE SKIP LOCKED` 领取一个有剩余的库存分片：

```sql
SELECT shard_no
FROM gashapon_prize_counters
WHERE tenant_id = ? AND pool_id = ? AND prize_index = ? AND remaining > 0
ORDER BY shard_no
LIMIT 1
FOR UPDATE SKIP LOCKED;
```

不同抽奖会跳过已被其他事务锁住的分片，避免所有请求争抢同一个热门奖品行。分片数量固定 10，不随总票数增长。

### 4.4 特别奖

```text
Last:
  ticket_end == total_tickets 的那次确认抽奖

阶段 Lucky:
  以已确认订单的购买顺序合成票号区间
  按阶段阈值和确定性随机选出票主

MVP:
  gashapon_participants 按 user_id 汇总 count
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
         prize_counter 库存分片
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

玩法会话状态机见 `docs/state-machine.md`；`game_sessions.state` 是吉祥赏、无限赏、对对碰的状态事实源。

自动过期：

```text
吉祥赏 RESERVED 未支付且 expire_at 到期 -> EXPIRED，释放桶容量
对对碰非终态且 24 小时未更新          -> EXPIRED
吉仓盒子到期                          -> EXPIRED
```

已支付订单不会自动过期。

## 8. Outbox

每个库本地事务写 `outbox_events`，由 Outbox Dispatcher 投递 Kafka：

```text
gacha:
  outbox -> gacha.outbox -> gacha-outbox-worker -> 发奖

assets:
  outbox -> assets.outbox -> 下游消费者

trade:
  outbox -> trade.outbox -> 下游消费者
```

Kafka 只做传输，MySQL 仍是事实源；详细见 `docs/kafka-outbox.md`。

事件：

```text
order.paid
draw.completed            -- 信息类，无消费者
infinite.draw.completed   -- 信息类，无消费者
match.final_settled       -- 信息类，无消费者
match.king.reward         -- 吉王收益发放
match.champion.payout     -- 旧冠军历史事件，已下线并安全消费
prize.grant
payment.refund
notification.push
```

消费端必须幂等。

券奖品由 worker 调 `marketing-rpc GrantPlayCoupon` 发放，幂等键按玩法拼接；`match.champion.payout` 只做安全消费并标记完成。

清理：gacha worker 启动时及每 6 小时删除 30 天前的信息类事件，以及 DONE/FAILED 的履约事件；PENDING/PROCESSING 的履约事件保留。三张 outbox 表都有 `idx_created (created_at)`。`game_session_transitions` 保留 180 天。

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
count 1~200，poolId >= 1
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
