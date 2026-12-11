# Lucky 服务流转与核心字段

> SQL 是事实源；金额统一 `int64` 分；`request_id` / `event_key` 为幂等键。
> 可交互版：[service-flow-core.html](service-flow-core.html)；完整时序 + ER：[service-flow.html](service-flow.html)。

## 1. 核心服务流转

```mermaid
flowchart TB
  classDef client fill:#f8fafc,stroke:#94a3b8,color:#0f172a,stroke-width:1.2px
  classDef gw fill:#e0f2fe,stroke:#0284c7,color:#0c4a6e,stroke-width:1.4px
  classDef core fill:#eef2ff,stroke:#6366f1,color:#312e81,stroke-width:1.7px
  classDef support fill:#f8fafc,stroke:#94a3b8,color:#334155,stroke-dasharray:4 3
  classDef db fill:#ecfdf5,stroke:#10b981,color:#065f46,stroke-width:1.5px

  subgraph L1["客户端"]
    P["玩家<br/>小程序 / H5"]
    A["管理员<br/>admin 控制台"]
  end

  subgraph L2["接入层"]
    GW["gateway<br/>JWT / 限流 / 路由"]
    AGW["admin-gateway<br/>会话 / 权限"]
  end

  subgraph L3["核心交易"]
    T["trade-rpc<br/>订单状态机 / 支付编排"]
    G["gacha-rpc<br/>分桶库存 / 全局票号 / 抽奖"]
    AS["assets-rpc<br/>钱包 / 支付 / 退款"]
  end

  subgraph L4["MySQL 事实源"]
    TDB[("gacha_trade<br/>orders: request_id, payment_status, order_status<br/>order_state_logs: from_status, to_status")]
    GDB[("gacha_play<br/>game_sessions: mode, state, version<br/>pools: ticket_next 全局票号<br/>buckets: 10 个桶，remaining<br/>order_buckets: 跨桶明细<br/>prize_counters: 10 个库存分片<br/>orders: request_id, ticket_start, ticket_end, engine_seed<br/>awards: request_id, prize_index, unit, grant_status")]
    ADB[("gacha_assets<br/>wallet_accounts: available, held, version<br/>wallet_holds: request_id, amount_fen, status<br/>payment_orders: request_id, method, status")]
  end

  subgraph L5["支撑服务"]
    ID["identity-rpc"]
    BASE["base-rpc"]
    MKT["marketing-rpc"]
    CAT["catalog-rpc"]
    TASK["task-rpc"]
    OPS["ops-rpc"]
    INT["integration-rpc"]
  end

  P -->|"1 登录 / 鉴权"| GW
  GW -->|"2 Buy / CreatePayment / GetOrder"| T
  T -->|"3 资格 / 风控（先校验）"| BASE
  GW -->|"4 资料 / 余额"| ID
  T -.->|"5 报价 / 券"| MKT
  T -->|"6 Reserve / Draw / Release"| G
  T -->|"7 Hold / Capture / Release"| AS
  G -->|"8 本地事务"| GDB
  T -->|"9 状态机"| TDB
  AS -->|"10 本地事务"| ADB
  AS -.->|"11 支付回调"| GW
  G -.->|"12 outbox: draw.completed / prize.grant"| TASK
  G -.->|"13 outbox: 发奖"| AS
  G -.->|"14 outbox: 商品 / SKU"| CAT
  A -->|"15 后台登录"| AGW
  AGW -->|"16 会话 / 权限"| OPS
  AGW -->|"17 赏池 CRUD / 发布"| G
  GW -.->|"18 短信 / 微信 / OSS"| INT

  class P,A client
  class GW,AGW gw
  class T,G,AS core
  class ID,BASE,MKT,CAT,TASK,OPS,INT support
  class TDB,GDB,ADB db
```

## 2. 钱包购买：同步出结果

```mermaid
sequenceDiagram
  autonumber
  actor U as 玩家
  participant GW as gateway
  participant T as trade-rpc
  participant B as base-rpc
  participant G as gacha-rpc
  participant A as assets-rpc
  participant DBT as gacha_trade
  participant DBG as gacha_play
  participant DBA as gacha_assets

  U->>GW: POST /buy (WALLET, count, engineSeed)
  GW->>T: Buy(requestId,userId,poolId,count,engineSeed)
  T->>B: EvaluatePolicy + RiskEvaluate
  B-->>T: allow
  T->>DBT: insert orders (CREATED, engine_seed)
  T->>G: Reserve(requestId,poolId,count,engineSeed)
  G->>DBG: UPDATE gashapon_buckets remaining -= count（单桶或跨桶拆单）
  G->>DBG: insert gashapon_orders (RESERVED, engine_seed)
  T->>A: Hold(requestId,userId,amount_fen)
  A->>DBA: UPDATE wallet_accounts available/held
  T->>G: Draw(requestId,paymentId)
  G->>DBG: 合并分配 gashapon_pools.ticket_next 全局票号
  G->>DBG: insert participations / participants / records / awards / outbox
  G-->>T: DRAWN + awards
  T->>A: CaptureHold(requestId)
  A->>DBA: held -= amount; insert wallet_ledgers
  T->>DBT: orders -> DRAWN
  T-->>GW: DRAWN + prizes
  GW-->>U: 立即返回结果
```

## 3. 外部支付：回调 / 查单后抽奖

```mermaid
sequenceDiagram
  autonumber
  actor U as 玩家
  participant GW as gateway
  participant T as trade-rpc
  participant B as base-rpc
  participant G as gacha-rpc
  participant A as assets-rpc
  participant P as 支付渠道
  participant DBT as gacha_trade
  participant DBG as gacha_play
  participant DBA as gacha_assets

  U->>GW: POST /buy (ALIPAY / WECHAT / BANK_CARD, engineSeed)
  GW->>T: Buy(...)
  T->>B: EvaluatePolicy + RiskEvaluate
  B-->>T: allow
  T->>G: Reserve (TTL 5min, engineSeed)
  G->>DBG: 扣桶 + gashapon_orders (RESERVED, engine_seed)
  T->>A: CreatePayment(requestId,amount_fen)
  A->>DBA: insert payment_orders (PAYING)
  A-->>T: payUrl / expireAt
  T->>DBT: orders (PAYING, engine_seed)
  T-->>GW: PAYING + payment
  GW-->>U: 返回支付参数
  U->>P: 完成支付
  P->>GW: POST /payment/callback/:provider
  GW->>A: HandlePaymentCallback(payload)
  A->>DBA: 验签 + payment_orders -> PAID
  A-->>GW: accepted
  GW->>T: ConfirmPayment(requestId,paymentId)
  T->>G: Draw(requestId,paymentId)
  G->>DBG: 分配全局票号 + 写参与/记录/奖品/outbox
  G-->>T: DRAWN + awards
  T->>DBT: orders -> DRAWN
  U->>GW: GET /orders/:requestId（短轮询）
  GW->>T: GetOrder(requestId)
  T-->>GW: DRAWN + prizes
  GW-->>U: 结果
```

## 4. 核心字段

| 库 / 表 | 核心字段 | 作用 |
|---|---|---|
| `gacha_play.gashapon_pools` | `id, status, total_tickets, price_fen, bucket_count, ticket_next, version` | 赏池配置、发布状态与全局票号水位；bucket_count 固定 10 |
| `gacha_play.gashapon_buckets` | `pool_id, bucket_no, remaining, total` | 10 个分桶库存预占，防超卖；尾部支持跨桶拆单 |
| `gacha_play.gashapon_order_buckets` | `order_id, bucket_no, count` | 跨桶订单的预占明细 |
| `gacha_play.gashapon_prize_counters` | `prize_index, shard_no, remaining, total` | 普通奖固定 10 个库存分片 |
| `gacha_play.gashapon_orders` | `request_id, status, ticket_start, ticket_end, bucket_no, engine_seed` | 抽赏订单、票号区间与开奖种子 |
| `gacha_play.gashapon_awards` | `request_id, prize_index, unit, special_kind, grant_status` | 中奖明细，唯一键防重复发奖 |
| `gacha_assets.wallet_accounts` | `user_id, available, held, version` | 钱包可用/冻结双余额 |
| `gacha_assets.wallet_holds` | `request_id, amount_fen, status, expires_at` | 冻结单，支付失败释放 |
| `gacha_assets.payment_orders` | `request_id, method, status, provider_order_id, expire_at` | 外部支付单与回调幂等 |
| `gacha_trade.orders` | `request_id, payment_method, payment_status, order_status, payment_id, engine_seed` | 订单状态机与支付编排 |
| `gacha_*.outbox_events` | `event_key, event_type, payload, status, attempts, publish_attempts, next_at` | 本地事务发件箱，异步补偿；gacha/assets/trade outbox 统一投递 Kafka |

核心链路：

```text
gateway -> trade -> gacha / assets
抽奖是 gacha 的本地事务
支付失败只释放 bucket 容量，不分配票号
```

outbox 清理：gacha worker 启动时及每 6 小时清理 30 天前的信息类事件（`draw.completed` / `infinite.draw.completed` / `match.final_settled`）和 DONE/FAILED 的履约事件；未完成的履约事件保留。
