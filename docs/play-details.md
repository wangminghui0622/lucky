# Lucky 三种赏玩法全链路说明

> 范围：吉祥赏（Gashapon）、无限赏（Infinite）、对对碰（Memory Match）
>
> 链路：创建商品 → 组装赏池 → 用户抽奖/牌局 → 发奖 → 落入吉仓
>
> 代码基线：当前 `lucky` 工作区，SQL 以 `script/sqls/` 为准，接口以 `pkg/proto/` 和 `apps/*/internal/handler/routes.go` 为准。
>
> 最后更新：2026-12-11
>
> 吉祥赏逐步详解（推荐先读）：[吉祥赏购买详细流程.md](吉祥赏购买详细流程.md)
>
> 无限赏逐步详解：[无限赏购买详细流程.md](无限赏购买详细流程.md)
>
> 对对碰逐步详解：[对对碰购买详细流程.md](对对碰购买详细流程.md)

---

## 0. 先看结论

三种玩法共用同一套“钱包 + 吉仓 + 发件箱”基础设施，但库存和抽奖模型不同：

| 玩法 | 赏池表 | 奖品/库存表 | 核心抽奖模型 | 结果落点 |
|---|---|---|---|---|
| 吉祥赏 | `gashapon_pools` | `gashapon_prizes`、`gashapon_prize_counters`、`gashapon_buckets`、`gashapon_order_buckets` | 全局连续票号 + 奖品权重 + 奖品库存分片 | 现金/积分进钱包；商品进吉仓 |
| 无限赏 | `infinite_pools` | `infinite_prizes`、`infinite_prize_groups`、`box_templates`、`box_drop_items` | 单层概率（默认按剩余数量，可配 FIXED_WEIGHT）+ 有限库存；档位仅展示 | 现金/积分进钱包；商品/宝箱进吉仓 |
| 对对碰 | `match_pools` | `match_prizes`、`match_global_rules`、`match_deck_templates`、`match_appearance_presets` | 回合制配对，按最终总碰数命中奖品档位 + 奖档库存 | 现金/积分进钱包；商品进吉仓 |

一句话理解：

- 吉祥赏是“固定票池 + 10 个分桶库存预占 + 全局连续票号 + 按剩余库存分片/权重开奖”。
- 无限赏是“有限库存的 KUJI 概率奖池 + 宝箱二次开奖”，档位只用于运营展示。
- 对对碰是“先买回合，再玩配对，最后按总碰数结算”。

### 开奖内核

- 公共概率引擎：`apps/gacha/internal/drawengine` 使用 `sha256(seed || pool || version || request_id || counter)` 取随机数、权重/库存选择和 audit hash。
- 引擎种子：`engine_seed` 为 32 字节、64 位十六进制字符串，由客户端生成并随购买请求透传；trade 写入 `gacha_trade.orders.engine_seed`，gacha/infinite 写入各自订单表，开奖时使用客户端种子。缺失或非法直接拒绝。
- 吉祥赏：普通奖使用 `REMAINING_TICKETS` 策略；票号使用 `gashapon_pools.ticket_next` 全局连续分配；`gashapon_buckets` 固定 10 个桶，只负责库存预占，尾部按订单跨桶拆单；特殊奖使用 `LAST / MVP / LUCKY`、`stage_order`、阶段阈值和确定性随机用户加权。
- 无限赏：使用 `KUJI` 单层概率，默认按剩余数量，`config_json.probabilityStrategy=FIXED_WEIGHT` 时按权重；`infinite_prize_groups` 只用于展示/运营分组，不参与开奖。
- 对对碰：使用 `memory-match/v1/round` 种子派生、SHA256 RNG、UNIFORM/DYNAMIC/EXACT 发牌策略和命定/补牌规则。

---

## 1. 通用约定

### 1.1 租户

所有业务表都带 `tenant_id`。当前演示环境固定为 `1`。

所有查询、写入、RPC 调用都必须带租户上下文；不要写不带 `tenant_id` 的 SQL。

### 1.2 玩法 ID 分段

| 玩法 | ID 范围 | 起始值 |
|---|---|---|
| 吉祥赏 | `1000001` - `1999999` | `1000001` |
| 无限赏 | `2000001` - `2999999` | `2000001` |
| 对对碰 | `3000001` - `3999999` | `3000001` |

交易服务通过赏池 ID 段判断玩法：

```text
1000001 <= pool_id < 2000001  -> 吉祥赏
2000001 <= pool_id < 3000001  -> 无限赏
3000001 <= pool_id < 4000001  -> 对对碰
```

### 1.3 金额

所有金额字段统一为整数“分”：

- `price_fen`
- `amount_fen`
- `cash_fen`
- `available`
- `held`
- `cost_amount_minor`
- `sale_amount_minor`

展示层再除以 `100` 转成元。

### 1.4 幂等键

| 场景 | 幂等字段 | 说明 |
|---|---|---|
| C 端购买 | `request_id` / `Idempotency-Key` | 同一个 key 重复请求必须返回同一订单/同一结果 |
| 抽奖 | `request_id` | 与购买请求共用 |
| 发奖 | `request_id + unit` | 防止重复发奖 |
| 吉仓 | `tenant_id + source_key` | 防止重复入库 |
| 支付回调 | `payment_id + request_id` | `payment_callbacks` 唯一键 |
| 退款 | `request_id` | `refunds` 唯一键 |

前端幂等键约定：

- 前端在“一次业务动作”开始时生成 UUID，作为 `Idempotency-Key` 请求头；网络超时/重试必须复用同一个 key。
- 后端网关把它转成 `request_id`；缺失时兜底生成，但兜底值无法跨请求复用，不应用于重试场景。
- 同一个 key + 相同参数返回同一订单；同一个 key + 不同参数返回冲突。
- 同一个 key + 不同 `engine_seed` 返回冲突（HTTP 409 / gRPC FailedPrecondition），避免重试时换种子改变开奖结果。
- `trade-rpc Buy` 在钱包/外部支付、吉祥赏/无限赏分流之前统一查一次 `orders.request_id` 并校验 `user_id/pool_id/count/payment_method/mode/engine_seed`，参数不一致直接返回冲突，避免串单。
- 对对碰报价同 key 还会校验 `use_loyalty_offset` 标记，避免同一报价键中途切换积分抵扣。
- 购买成功、或订单明确失败后换新 key；吉祥赏页和盒子购买页会先按 key 查单，确认无订单后再重试或新购。
- 小程序生成工具：`front/mini-app/src/utils/id.ts`；吉祥赏页：`front/mini-app/src/pages/gashapon/index.vue`；盒子购买页：`front/mini-app/src/pages/buy/index.vue`。

### 1.5 服务拓扑

```text
后台前端 9374
  └─ admin-gateway 9321
       ├─ catalog-rpc 9318  -> gacha_catalog
       ├─ gacha-rpc 9316    -> gacha_play
       └─ ops-rpc 9320      -> gacha_ops

小程序 H5 9375 / 微信小程序
  └─ gateway 9310
       ├─ trade-rpc 9313   -> gacha_trade
       ├─ gacha-rpc 9316   -> gacha_play
       ├─ assets-rpc 9312  -> gacha_assets
       ├─ base-rpc 9314    -> gacha_base（资格/风控）
       ├─ identity-rpc 9311
       └─ catalog-rpc 9318

gacha-rpc 内部 worker
  └─ Outbox Dispatcher -> gacha.outbox -> Consumer Group
       ├─ 现金/积分 -> assets-rpc Credit
       └─ 实物 -> gacha_play.user_warehouse_items
```

设计约束：

- `gateway` / `admin-gateway` 不直连 MySQL/Redis。
- 不使用 DTM、XA/2PC；gacha / assets / trade outbox 统一走 Kafka。
- 本地事务 + outbox 保证最终一致。
- 外部支付靠回调/主动查单 + HTTP 短轮询。
- 赏池库存通过数据库条件更新/行锁防超卖。

### 1.6 开奖种子 `engine_seed`

- 格式：32 字节随机数的 64 位小写十六进制字符串；前端由 `front/mini-app/src/utils/id.ts` 的 `randomSeedHex()` 生成。
- 透传链路：
  - 小程序 `engineSeed` → gateway `BuyReq.EngineSeed` → `trade.BuyRequest.EngineSeed`
  - trade 写入 `gacha_trade.orders.engine_seed`，并在 Reserve/Draw 时传给 gacha
  - 吉祥赏写入 `gashapon_orders.engine_seed`；无限赏写入 `infinite_orders.engine_seed`
- 幂等：前端同一次购买的重试必须复用同一个 `Idempotency-Key` 和同一个 `engineSeed`；同 key 换 seed 返回 409。
- 必填：所有购买请求必须携带 64 位十六进制 seed；缺失或非法返回 400，不能从 `request_id` 派生。
- 外部支付：`createPayment` 把 seed 写入 trade 订单，支付回调/查单确认后 Draw 使用同一 seed，不需要前端再次提交。

### 1.7 outbox 清理

gacha worker 内置清理定时器：

- 启动后立即执行一次，之后每 6 小时执行一次。
- 保留期 30 天，按 `created_at` 分批删除（每批 1000 行），避免长事务锁表。
- 删除范围：
  - 信息类事件：`draw.completed`、`infinite.draw.completed`、`match.final_settled`，无论状态，超过 30 天直接删除；
  - 履约类事件：仅删除 `status IN (2,3)`（DONE / FAILED）且超过 30 天的记录；
  - `PENDING` / `PROCESSING` 的 `prize.grant` / `infinite.prize.grant` / `match.prize.grant` 永不删除，避免丢失未完成发奖。
- 三张 outbox 表都有 `idx_created (created_at)`。

### 1.8 Kafka outbox

gacha 发奖 outbox 走 Kafka：

```text
三张 outbox 表
  -> 事务提交后 NotifyOutbox 立即唤醒 Dispatcher
  -> Kafka: gacha.outbox
  -> Consumer Group: gacha-outbox-worker
  -> 发奖

5 秒 ticker 仅作为兜底：通知丢失、进程崩溃或多实例未收到通知时补扫 outbox。
```

- Topic：`gacha.outbox`
- 死信：`gacha.outbox.dlq`
- 消息 key：`tenant_id:aggregate_id`
- 投递失败只增加 `publish_attempts`，不影响业务重试次数 `attempts`
- 业务消费失败最多 5 次，之后 `status=3` + DLQ
- Kafka 是发奖唯一传输链路

assets / trade 也通过各自的 `assets.outbox` / `trade.outbox` 发布事件：

```text
assets.outbox
trade.outbox
```

详细配置、部署和排障见 [kafka-outbox.md](kafka-outbox.md)。

---

## 2. 商品创建（所有玩法共用）

### 2.1 商品相关表

数据库：`gacha_catalog`

#### `products` 商品头表

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint unsigned | 商品 ID，从 `800000001` 开始 |
| `product_code` | varchar(64) | 商品编码，租户内唯一 |
| `title` | varchar(255) | 商品标题 |
| `status` | tinyint unsigned | `1=DRAFT`、`2=ACTIVE`、`3=ARCHIVED` |
| `version` | bigint unsigned | 商品版本 |
| `ip_id` | bigint unsigned | IP ID，关联 `catalog_ips.id` |
| `brand_id` | bigint unsigned | 品牌 ID，关联 `catalog_brands.id` |
| `series_id` | bigint unsigned | 系列 ID，关联 `catalog_series.id` |
| `sale_type` | varchar(32) | `IN_STOCK` 现货 / `PREORDER` 预售 |
| `shipped_quantity` | int unsigned | 已发货数量 |
| `cost_amount_minor` | bigint | 成本价（分） |
| `cover_url` | mediumtext | 商品封面 URL |
| `admin_json` | mediumtext | 后台扩展字段 JSON |
| `created_at` | datetime(3) | 创建时间 |
| `updated_at` | datetime(3) | 更新时间 |
| `tenant_id` | bigint | 租户 ID |

`admin_json` 当前保存：

```json
{
  "totalStock": 100,
  "frozenStock": 0,
  "saleAmountMinor": 9900,
  "halfBodyImage": "https://...",
  "thumbUrl": "https://...",
  "detailIntro": "商品详情介绍",
  "detailImages": ["https://..."],
  "detailParams": [{"name": "材质", "value": "毛绒"}]
}
```

#### `catalog_ips` / `catalog_brands` / `catalog_series`

| 表 | 关键字段 | 说明 |
|---|---|---|
| `catalog_ips` | `id`、`name`、`sort_weight`、`tenant_id` | IP 列表 |
| `catalog_brands` | `id`、`name`、`logo`、`tenant_id` | 品牌列表 |
| `catalog_series` | `id`、`name`、`brand_id`、`sort_weight`、`tenant_id` | 系列列表，必须属于某个品牌 |

#### 多 SKU 表（完整商品目录）

| 表 | 关键字段 | 说明 |
|---|---|---|
| `product_options` | `id`、`product_id`、`name`、`sort_order` | 规格名，如“颜色”“尺寸” |
| `option_values` | `id`、`option_id`、`value`、`sort_order` | 规格值 |
| `skus` | `id`、`product_id`、`sku_code`、`title`、`status`、`fulfillment_mode`、`sale_amount_minor`、`reference_amount_minor`、`currency`、`external_code`、`version` | SKU 主表 |
| `sku_selections` | `sku_id`、`option_id`、`option_value_id` | SKU 与规格值的关联 |
| `product_published_snapshots` | `product_id`、`version`、`snapshot_json`、`published_at` | 发布快照 |
| `product_revision_drafts` | `product_id`、`base_version`、`target_version`、`draft_json` | 修订草稿 |

> 当前三种玩法的后台奖品选择器使用的是“后台商品列表”里的 `productId`，不是 `skus.id`。见 2.4 的注意点。

### 2.2 后台创建商品接口

```text
GET  /console/v2/api/catalog/admin/products
POST /console/v2/api/catalog/admin/products
GET  /console/v2/api/catalog/admin/products/:productId
PUT  /console/v2/api/catalog/admin/products/:productId
POST /console/v2/api/catalog/admin/products/:productId/copy
```

请求示例：

```json
{
  "productCode": "P900000032",
  "title": "星黛露 2023 节日星愿 23cm 毛绒公仔",
  "ipId": 30001,
  "brandId": 1001,
  "seriesId": 6000001,
  "saleType": "IN_STOCK",
  "costAmountMinor": 12000,
  "saleAmountMinor": 39900,
  "coverUrl": "http://192.168.197.128:9321/console/v2/api/uploads/xxx.png",
  "totalStock": 100,
  "frozenStock": 0,
  "halfBodyImage": "",
  "thumbUrl": "",
  "detailIntro": "春日限定毛绒公仔",
  "detailImages": [],
  "detailParams": [{"name": "材质", "value": "毛绒"}]
}
```

### 2.3 创建流程

1. 先准备 IP、品牌、系列：
   - `POST /console/v2/api/catalog/ips`
   - `POST /console/v2/api/catalog/brands`
   - `POST /console/v2/api/catalog/series`
2. 创建商品头：
   - 校验 `title` 非空且不超过 255 字；
   - 校验 `ip_id`、`brand_id`、`series_id` 存在，且系列属于品牌；
   - 自动生成 `product_code`（如果没传）；
   - 写入 `products`，`status=1 DRAFT`；
   - 后台扩展字段写入 `admin_json`。
3. 如果是多 SKU 商品，走完整商品目录接口：
   - `POST /console/v2/api/catalog/products`
   - `POST /console/v2/api/catalog/products/:productId/publish`
   - 写入 `product_options`、`option_values`、`skus`、`sku_selections`。
4. 当前后台商品页创建后默认是 DRAFT，不会自动变 ACTIVE；如果玩法只依赖商品名称/封面/成本，DRAFT 商品仍然可以被奖品选择器选中。

### 2.4 重要：`sku_id` 的语义

三种玩法的奖品表和吉仓表都有 `sku_id` 字段：

```text
后台奖品选择器 -> AdminProductItem.productId -> prize.sku_id -> warehouse.sku_id
```

也就是说，**当前 `sku_id` 存的是 `gacha_catalog.products.id`**，不是 `gacha_catalog.skus.id`。

当前抽奖/发奖链路不会在抽奖时回查商品表，而是使用奖品表里保存的：

- `name`
- `image_url`
- `sku_id`

作为快照。这样即使商品后续改名/换图，奖品和吉仓记录仍然保持抽奖时的展示。

如果以后切换为真正的多 SKU：

1. 奖品选择器改为返回 `skus.id`；
2. `prize.sku_id` 和 `warehouse.sku_id` 改为存 `skus.id`；
3. 奖品/仓库仍建议同时保存 `name`、`image_url` 快照；
4. 不要混用商品 ID 和 SKU ID。

---

## 3. 吉仓（用户仓库）

### 3.1 `user_warehouse_items` 吉仓物品表

数据库：`gacha_play`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 吉仓物品 ID |
| `tenant_id` | bigint | 租户 ID |
| `user_id` | bigint | 用户 ID |
| `item_type` | tinyint | `1=商品`、`2=宝箱` |
| `source_type` | varchar(32) | 来源玩法：`gashapon`、`infinite`、`box`、`match` |
| `source_request_id` | varchar(64) | 来源抽奖/购买请求 ID |
| `source_key` | varchar(160) | 来源幂等键，租户内唯一 |
| `pool_id` | bigint | 来源赏池 ID |
| `prize_index` | int | 来源奖品序号 |
| `box_template_id` | bigint | 宝箱模板 ID，商品为 0 |
| `sku_id` | bigint | 当前为商品 ID / 未来可为 SKU ID |
| `name` | varchar(128) | 物品名称快照 |
| `image_url` | varchar(512) | 物品图片快照 |
| `quantity` | int | 数量，默认 1 |
| `status` | tinyint | `1=在吉仓`、`2=已开箱`、`3=已过期`、`4=已发货` |
| `expires_at` | datetime | 过期时间，宝箱可用 |
| `opened_at` | datetime | 开箱时间 |
| `created_at` | datetime | 入库时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_source (tenant_id, source_key)
```

常用索引：

```sql
idx_tenant_user_status_created (tenant_id, user_id, status, created_at)
idx_tenant_user_type_status   (tenant_id, user_id, item_type, status)
```

### 3.2 来源幂等键格式

| 来源 | `source_type` | `source_key` 格式 | 写入方 |
|---|---|---|---|
| 吉祥赏商品 | `gashapon` | `gashapon:<request_id>:<unit>` | gacha worker |
| 无限赏商品 | `infinite` | `infinite:<request_id>:<prize_index>:<unit>` | gacha worker |
| 无限赏宝箱 | `infinite` | `infinite:<request_id>:<prize_index>:<unit>` | 无限赏 Draw 事务内同步写入 |
| 宝箱开箱结果 | `box` | `box:<box_item_id>:<request_id>` | 开箱事务 |
| 对对碰商品 | `match` | `match:<request_id>:<prize_index>` | gacha worker |

### 3.3 入库时机

| 奖品类型 | 入库方式 |
|---|---|
| 现金 | 不进吉仓，worker 调 `assets-rpc Credit` 入钱包 |
| 积分 | 不进吉仓，worker 调 `assets-rpc Credit` 入积分钱包 |
| 商品 | worker 写入 `user_warehouse_items` |
| 宝箱 | 无限赏 Draw 事务内直接写入 `user_warehouse_items`，`item_type=2` |
| 券 | worker 调 `marketing-rpc GrantPlayCoupon`，幂等键 `gashapon:<requestId>:<unit>` |

### 3.4 宝箱开箱

表 `box_open_records`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `user_id` | bigint | 用户 ID |
| `box_item_id` | bigint | 吉仓宝箱物品 ID |
| `request_id` | varchar(64) | 开箱请求 ID |
| `result_item_id` | bigint | 开出的吉仓物品 ID |
| `item_no` | int | 箱内掉落序号 |
| `sku_id` | bigint | 商品 ID / SKU ID |
| `name` | varchar(128) | 开出物品名称 |
| `created_at` | datetime | 开箱时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_box     (tenant_id, box_item_id)
UNIQUE KEY uk_tenant_request (tenant_id, request_id)
```

开箱流程：

1. `POST /gacha/api/v1/warehouse/:itemId/open`
2. 校验吉仓物品 `item_type=2`、`status=1`、未过期；
3. 校验 `box_templates.status=1`；
4. 如果 `daily_open_limit>0`，按 `box_open_records` 统计当天同模板开箱次数；
5. 在 `box_drop_items` 中按 `weight` 抽一个掉落；
6. 有限库存 `quantity>=0` 时条件扣减 `remaining`；
7. 原宝箱 `status=2`，写 `opened_at`；
8. 新商品写入 `user_warehouse_items`，`source_type='box'`，`status=1`；
9. 写 `box_open_records`。

### 3.5 吉仓接口

```text
GET  /gacha/api/v1/warehouse
GET  /gacha/api/v1/warehouse/records
GET  /gacha/api/v1/warehouse/:itemId
POST /gacha/api/v1/warehouse/:itemId/open
```

---

## 4. 吉祥赏（Gashapon）

### 4.1 数据模型总览

```text
gashapon_pools
  ├─ 1:N gashapon_prizes
  │       └─ 1:N gashapon_prize_counters（普通奖品 10 个库存分片）
  ├─ 1:N gashapon_buckets（库存预占，固定 10 个）
  ├─ 1:N gashapon_order_buckets（跨桶拆单明细）
  ├─ 1:N gashapon_orders（购买/抽奖订单）
  ├─ 1:N gashapon_participations（每次参与）
  ├─ 1:N gashapon_participants（用户累计参与）
  ├─ 1:N gashapon_records（抽奖记录 JSON）
  ├─ 1:N gashapon_awards（中奖明细）
  └─ 1:N gashapon_outbox_events（发奖事件）
```

### 4.2 表字段

#### `gashapon_pools` 吉祥赏池

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 赏池 ID，从 1000001 起 |
| `tenant_id` | bigint | 租户 ID |
| `name` | varchar(64) | 赏池名称 |
| `status` | tinyint | `0=DRAFT`、`1=LIVE`、`2=SOLD_OUT`、`3=SETTLED`、`4=VOID` |
| `total_tickets` | int | 总票数 |
| `price_fen` | bigint | 单票价格（分） |
| `bucket_count` | int | 分桶数量，固定 10 |
| `ticket_next` | bigint | 下一个全局连续票号，从 1 开始 |
| `config_json` | text | 展示配置：封面、标签、期数、折扣、描述 |
| `version` | int | 配置版本 |
| `published_at` | datetime | 上架时间 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

`config_json` 示例：

```json
{
  "coverImage": "https://.../cover.png",
  "coverThumb": "https://.../thumb.png",
  "description": "星黛露春日花园限定赏",
  "periods": 1,
  "discount": 0,
  "tags": ["毛绒", "春日限定"]
}
```

#### `gashapon_prizes` 吉祥赏奖品

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `prize_index` | int | 赏池内奖品序号，`(pool_id, prize_index)` 唯一 |
| `name` | varchar(128) | 奖品名称 |
| `grade` | varchar(32) | 赏别，如 SSR/SR/R/N |
| `weight` | int | 抽取权重 |
| `quantity` | int | 总数量 |
| `remaining` | int | 剩余数量；普通奖品以 `gashapon_prize_counters` 分片汇总为准，特别赏以本字段为准 |
| `prize_kind` | tinyint | `0=NONE`、`1=CASH`、`2=POINTS`、`3=COUPON`、`4=GOODS`、`5=BOX`（当前吉祥赏运行时主要使用 0-4） |
| `cash_fen` | bigint | 现金金额（分） |
| `points_amount` | bigint | 积分数量 |
| `coupon_template_no` | varchar(64) | 券模板号 |
| `sku_id` | bigint | 当前为商品 ID |
| `image_url` | varchar(512) | 商品图片 |
| `special_kind` | tinyint | `0=NONE`、`1=LAST`、`2=LUCKY`、`3=MVP` |
| `stage_order` | int | 阶段顺序 |
| `target_value` | varchar(64) | LUCKY 目标票号等 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

约束：

```sql
UNIQUE KEY uk_pool_prize (pool_id, prize_index)
CHECK weight >= 0
CHECK quantity >= 0
CHECK remaining >= 0 AND remaining <= quantity
```

#### `gashapon_prize_counters` 普通奖品库存分片

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `prize_index` | int | 奖品序号 |
| `shard_no` | tinyint | 分片号，固定 `0..9` |
| `remaining` | int | 分片剩余数量 |
| `total` | int | 分片总数量 |
| `updated_at` | datetime | 更新时间 |

主键：

```sql
PRIMARY KEY (tenant_id, pool_id, prize_index, shard_no)
```

所有普通奖品（`special_kind=0 AND quantity>0`）都会按数量生成固定 10 个分片，不存在“谢谢参与”档位，例如：

```text
C 赏 4700 -> 10 个分片，每片 470
SP 赏 300 -> 10 个分片，每片 30
```

抽中时按 `shard_no` 选一个有剩余的分片，条件更新 `remaining = remaining - 1`。分片和库存桶没有绑定关系，桶负责“还能卖多少抽”，分片负责“这个奖品还剩多少”。

#### `gashapon_buckets` 库存预占桶

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `bucket_no` | int | 桶号，`0..9` |
| `remaining` | int | 桶内剩余可预订票数 |
| `total` | int | 桶内总票数 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_pool_bucket (pool_id, bucket_no)
```

桶只负责库存预占：`total` 之和必须等于 `gashapon_pools.total_tickets`，上架时会校验；每个赏池固定 10 个桶。预占成功后 `remaining` 递减，释放时回补。

正常购买优先从单桶扣减；当所有桶都小于本次连抽数时，会进入跨桶拆单：按 `bucket_no` 升序锁定全部桶，一次性从多个桶扣减，避免“总库存还有但大额连抽买不了”。

#### `gashapon_order_buckets` 订单跨桶明细

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `order_id` | bigint | 订单 ID |
| `pool_id` | bigint | 赏池 ID |
| `bucket_no` | int | 被占用的桶号 |
| `count` | int | 该桶占用票数 |
| `created_at` | datetime | 创建时间 |

主键：

```sql
PRIMARY KEY (tenant_id, order_id, bucket_no)
```

只有真正跨多个桶的订单才写明细；单桶订单直接使用 `gashapon_orders.bucket_no` 回补。释放时按明细逐桶回补，保证跨桶订单不会漏还库存。

#### `gashapon_orders` 吉祥赏订单

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 业务请求 ID（幂等键） |
| `request_hash` | varchar(64) | 请求参数摘要 |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `count` | int | 购买票数，1..200（火模式最高 200 抽） |
| `amount_fen` | bigint | 订单金额 |
| `payment_method` | tinyint | `1=WALLET`、`2=ALIPAY`、`3=WECHAT`、`4=BANK_CARD` |
| `status` | tinyint | `0 CREATED`、`1 RESERVED`、`2 PAYING`、`3 PAID`、`4 DRAWN`、`5 GRANTED`、`6 CLOSED`、`7 EXPIRED`、`8 REFUNDED`、`9 FAILED` |
| `ticket_start` | bigint | 起始票号 |
| `ticket_end` | bigint | 结束票号 |
| `bucket_no` | int | 主预占桶号，-1 表示未分配；跨桶时为首个桶 |
| `payment_id` | varchar(64) | 支付单号 |
| `engine_seed` | varchar(64) | 开奖种子，64 位十六进制 |
| `expire_at` | datetime | 预占过期时间 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_request (tenant_id, request_id)
```

#### `gashapon_participations` 单次参与

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `count` | int | 购买票数 |
| `ticket_start` | bigint | 起始票号 |
| `ticket_end` | bigint | 结束票号 |
| `bucket_no` | int | 主桶号（跨桶时为首个桶） |
| `created_at` | datetime | 创建时间 |

约束：

```sql
UNIQUE KEY uk_tenant_request (tenant_id, request_id)
CHECK ticket_end - ticket_start + 1 = count
```

#### `gashapon_participants` 用户累计参与

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `count` | int | 累计购买票数 |
| `first_at` | datetime | 首次参与时间 |
| `last_at` | datetime | 最近参与时间 |

唯一键：

```sql
UNIQUE KEY uk_pool_user (pool_id, user_id)
```

MVP 特别赏按 `count DESC, user_id ASC` 取第一名。

#### `gashapon_records` 抽奖记录

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `count` | int | 抽数 |
| `entries_json` | mediumtext | 本次结果 JSON 快照；200 抽可能超过 64KB |
| `status` | tinyint | `1=DRAWN` |
| `created_at` | datetime | 创建时间 |

#### `gashapon_awards` 中奖明细

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `prize_index` | int | 奖品序号 |
| `unit` | int | 批次内序号 |
| `special_kind` | tinyint | 特别赏类型 |
| `prize_kind` | tinyint | 奖品类型 |
| `cash_fen` | bigint | 现金 |
| `points_amount` | bigint | 积分 |
| `coupon_template_no` | varchar(64) | 券模板号 |
| `sku_id` | bigint | 商品 ID |
| `grant_status` | tinyint | `0=PENDING`、`1=GRANTED`、`2=FAILED` |
| `granted_at` | datetime | 发奖完成时间 |
| `created_at` | datetime | 创建时间 |

> `gashapon_awards` 不存名称/图片；查询时 LEFT JOIN `gashapon_prizes` 取 `name`、`grade`、`image_url`。

#### `gashapon_outbox_events` 吉祥赏发件箱

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `event_key` | varchar(128) | 事件幂等键 |
| `aggregate_id` | varchar(64) | 聚合 ID，通常是 `request_id` |
| `event_type` | varchar(64) | `prize.grant`、`draw.completed` |
| `payload` | mediumtext | 事件 JSON；200 抽的 `draw.completed` 可能超过 64KB |
| `status` | tinyint | `0=PENDING`、`1=PROCESSING`、`2=DONE`、`3=FAILED` |
| `attempts` | int | 业务消费失败次数 |
| `publish_attempts` | int | Kafka 投递失败次数（投递成功后清零） |
| `next_at` | datetime | 下次执行时间 |
| `last_error` | varchar(512) | 最后一次错误 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_event_key (tenant_id, event_key)
```

### 4.3 后台组装赏池

接口：

```text
POST /console/v2/api/gacha/pools
PUT  /console/v2/api/gacha/pools/:poolId
POST /console/v2/api/gacha/pools/:poolId/publish
POST /console/v2/api/gacha/pools/:poolId/retire
POST /console/v2/api/gacha/pools/:poolId/void
GET  /console/v2/api/gacha/pools/:poolId/history
```

创建请求示例：

```json
{
  "name": "星黛露的春日花园",
  "totalTickets": 100,
  "priceFen": 3900,
  "bucketCount": 10,
  "configJson": "{\"coverImage\":\"https://...\",\"coverThumb\":\"https://...\",\"tags\":[\"毛绒\"]}",
  "prizes": [
    {
      "prizeIndex": 1,
      "name": "星黛露 2023 节日星愿 23cm 毛绒公仔",
      "grade": "SSR",
      "weight": 1,
      "quantity": 2,
      "isPrize": true,
      "prizeKind": "GOODS",
      "cashFen": 0,
      "pointsAmount": 0,
      "couponTemplateNo": "",
      "skuId": 800000016,
      "imageUrl": "https://.../stella.png",
      "specialKind": "NONE",
      "stageOrder": 0,
      "targetValue": ""
    }
  ]
}
```

创建事务：

1. 校验名称、`total_tickets>0`、`price_fen>0`、`bucket_count=10`；
2. 校验普通奖品的 `quantity` 之和等于 `total_tickets`；
3. 写 `gashapon_pools`，`status=0 DRAFT`，`ticket_next=1`；
4. 写 `gashapon_prizes`；
5. 普通奖品按 `quantity` 写 `gashapon_prize_counters`（固定 10 个分片）；
6. 按固定 10 桶均分票数写 `gashapon_buckets`（只用于库存预占）。

分桶算法（只切库存，不切票号）：

```text
base = total_tickets / bucket_count
rem  = total_tickets % bucket_count
前 rem 个桶 = base + 1 张
其余桶     = base 张
```

真正的票号在 Draw 时从 `gashapon_pools.ticket_next` 全局连续分配。

发布校验：

1. 普通奖品 `quantity` 总和必须等于 `total_tickets`；
2. `gashapon_buckets.total` 总和必须等于 `total_tickets`；
3. 设置 `status=1 LIVE`、`published_at=NOW()`。

> 进行中/已下架的赏池如果已有订单，只允许改名称和价格；没有任何订单时允许完整重建一次，后台会先弹警告确认。这是 `UpdatePool` 的明确限制。

### 4.4 抽奖流程

C 端入口：

```text
GET  /gacha/api/v1/pools
GET  /gacha/api/v1/pools/:poolId
POST /gacha/api/v1/buy
GET  /gacha/api/v1/records
GET  /gacha/api/v1/records?scope=public&poolId=:poolId
```

`scope=public` 返回该赏池的全站中奖播报，按时间倒序；`userNickname` 已脱敏（保留首尾字符），原始 `userId` 不下发。不传 `scope` 时仍返回当前用户自己的记录。

钱包同步购买时序（定价 -> 资格 -> 风控 -> 报价 -> 预占 -> 冻结 -> 开奖 -> 扣款 -> 提交报价）：

```text
小程序
  -> gateway POST /buy (Idempotency-Key, requestId, engineSeed, eligibilityFacts, riskNumericFeatures)
  -> trade-rpc Buy
       1. 写/查 gacha_trade.orders（mode=1，保存 request_id、idempotency_key、engine_seed、资格/风控快照）
       2. gacha-rpc GetPool（读取已发布赏池价格和 eligibilityBindings）
       3. base-rpc 资格校验 EvaluatePolicy（按绑定 policyId/policyVersion + eligibilityFacts）
       4. base-rpc 风控 RiskEvaluate（amount_fen + riskNumericFeatures/riskContext；仅 allow/observe 放行）
       5. marketing-rpc QuoteCheckout + LockQuote
            -> 优惠券 / 积分抵扣报价
            -> 校验 gross/payable/cash/loyalty 与发布价一致
       6. gacha-rpc Reserve（预占库存）
            -> 单桶足够时只锁一个桶；所有连抽数超过单桶时跨桶拆单
            -> 扣桶 remaining
            -> 写 gashapon_orders(status=1 RESERVED，保存 engine_seed)
       7. assets-rpc Hold（现金与积分分别冻结）
            -> wallet_holds(status=1 HELD)
            -> wallet_ledgers(direction=HOLD)
       8. gacha-rpc Draw
            -> 合并分配器从赏池 ticket_next 分配全局连续票号
            -> drawengine(REMAINING_TICKETS, engine_seed)
            -> 占用 prize_counter 分片
            -> 写 participations / participants
            -> 写 records / awards
            -> 写 outbox prize.grant
            -> gashapon_orders(status=4 DRAWN)
       9. assets-rpc CaptureHold
            -> wallet_holds(status=2 CAPTURED)
            -> wallet_ledgers(direction=CAPTURE)
      10. marketing-rpc CommitQuote
      11. trade-rpc Grant
            -> gacha_trade.orders(order_status=5 GRANTED)
  -> 返回订单、票号、奖品列表
```

> 钱包冻结使用单条条件 `UPDATE wallet_accounts SET available=available-?, held=held+? WHERE ... AND available >= ?`，避免 `SELECT FOR UPDATE` + `UPDATE` 两次持锁。单用户 500 并发实测 500/500 成功。

**代码入口（点击跳转）**

| 步骤 | 代码 |
|---|---|
| 小程序发起购买 | [services/draw.ts:304](../front/mini-app/src/services/draw.ts) · [pages/buy/index.vue:128](../front/mini-app/src/pages/buy/index.vue) |
| gateway POST /buy | [routes.go:72](../apps/gateway/internal/handler/routes.go) · [buyHandler.go:16](../apps/gateway/internal/handler/gacha/buyHandler.go) · [buyLogic.go:30](../apps/gateway/internal/logic/gacha/buyLogic.go) |
| trade-rpc Buy | [buyLogic.go:32](../apps/trade/internal/logic/buyLogic.go) |
| 1. 写/查 gacha_trade.orders | [store.go Get:53](../apps/trade/internal/store/store.go) · [store.go Create:71](../apps/trade/internal/store/store.go) |
| 2. gacha-rpc GetPool 定价 | [getPoolLogic.go:24](../apps/gacha/internal/logic/getPoolLogic.go) · [store.go GetPool:70](../apps/gacha/internal/store/store.go) |
| 3. base-rpc 资格校验 | [evaluatePolicyLogic.go:29](../apps/base/internal/logic/evaluatePolicyLogic.go) · [eligibility_facts.go:14](../apps/base/internal/logic/eligibility_facts.go) |
| 4. base-rpc 风控 | [riskEvaluateLogic.go:31](../apps/base/internal/logic/riskEvaluateLogic.go) · [checkRisk](../apps/trade/internal/logic/buyLogic.go) |
| 5. gacha-rpc Reserve | [reserveLogic.go:28](../apps/gacha/internal/logic/reserveLogic.go) · [store/order.go:27](../apps/gacha/internal/store/order.go) |
| 5a. 选桶、扣桶剩余 | [reserveBucketAt:158](../apps/gacha/internal/store/order.go) |
| 5b. 写 gashapon_orders RESERVED | [order.go:103](../apps/gacha/internal/store/order.go) |
| 6. assets-rpc Hold | [holdLogic.go:22](../apps/assets/internal/logic/holdLogic.go) · [store.go:74](../apps/assets/internal/store/store.go) |
| 6a. wallet_holds HELD / wallet_ledgers HOLD | [wallet_holds:119](../apps/assets/internal/store/store.go) · [wallet_ledgers:125](../apps/assets/internal/store/store.go) |
| 7. gacha-rpc Draw | [drawLogic.go:27](../apps/gacha/internal/logic/drawLogic.go) · [store/draw.go:27](../apps/gacha/internal/store/draw.go) |
| 7a. 合并分配全局票号 | [ticket_allocator.go](../apps/gacha/internal/store/ticket_allocator.go) · [ensureTicketRange](../apps/gacha/internal/store/draw.go) |
| 7b. 权重抽奖 / 占用 prize_counter | [drawRegular:221](../apps/gacha/internal/store/draw.go) · [pickPrizeV2:313](../apps/gacha/internal/store/draw.go) · [claimPrizeCounter:391](../apps/gacha/internal/store/draw.go) |
| 7c. participations / records / awards | [participations:114](../apps/gacha/internal/store/draw.go) · [records:120](../apps/gacha/internal/store/draw.go) · [awards:128](../apps/gacha/internal/store/draw.go) |
| 7d. outbox prize.grant / order DRAWN | [outbox:146](../apps/gacha/internal/store/draw.go) · [prize.grant:154](../apps/gacha/internal/store/draw.go) · [order DRAWN:134](../apps/gacha/internal/store/draw.go) |
| 8. assets-rpc CaptureHold | [captureHoldLogic.go:22](../apps/assets/internal/logic/captureHoldLogic.go) · [store.go:199](../apps/assets/internal/store/store.go) |
| 8a. wallet_holds CAPTURED / wallet_ledgers CAPTURE | [wallet_holds:231](../apps/assets/internal/store/store.go) · [wallet_ledgers:237](../apps/assets/internal/store/store.go) |
| 9. trade-rpc Grant | [buyLogic.go:178](../apps/trade/internal/logic/buyLogic.go) · [store.Grant:96](../apps/trade/internal/store/store.go) |
| 9a. orders GRANTED | [order_status=5:102](../apps/trade/internal/store/store.go) |
| 返回订单、票号、奖品列表 | [trade response:172](../apps/trade/internal/logic/buyLogic.go) · [gateway response:49](../apps/gateway/internal/logic/gacha/buyLogic.go) |

关键点：

- 票号是赏池级全局连续序号，决定“第几抽”和 LAST/MVP 等特别赏位置，不决定普通奖品。
- 普通奖品按 `weight` 在“仍有库存分片”的奖品中加权抽取，使用 `drawengine` 的 `REMAINING_TICKETS` 策略。
- 占用库存分片使用：

```sql
SELECT shard_no
FROM gashapon_prize_counters
WHERE tenant_id=? AND pool_id=? AND prize_index=? AND remaining > 0
ORDER BY shard_no
LIMIT 1
FOR UPDATE SKIP LOCKED;
```

然后条件更新：

```sql
UPDATE gashapon_prize_counters
SET remaining = remaining - 1, updated_at = NOW()
WHERE tenant_id=? AND pool_id=? AND prize_index=? AND shard_no=? AND remaining > 0;
```

- 如果没有可用分片，会跳过该奖品继续抽，直到找到有库存的奖品。
- 特别赏规则：
  - `LUCKY`：按 `stage_order` 排序，在累计票号跨过阶段阈值时，从该阶段票号区间内用确定性随机选出票主；剩余 LUCKY 在终局按参与数加权随机。运营可在 `gashapon_lucky_assignments` 按 `pool_id + prize_index` 指派用户：阶段 LUCKY 的首个单位优先发给该阶段票号区间内已参与的指派用户，终局首个剩余 LUCKY 优先发给已参与的指派用户；
  - `LAST`：赏池最后一张票被抽走时，发给当前抽奖用户；
  - `MVP`：终局时按 `gashapon_participants.count DESC, user_id ASC` 取第一名。
- 特别赏直接扣 `gashapon_prizes.remaining`。

### 4.5 发奖与吉仓

Draw 事务只写：

- `gashapon_awards`（grant_status=0）
- `gashapon_outbox_events`（event_type=`prize.grant`）

gacha worker 消费 outbox（Kafka `gacha.outbox`）：

| prize_kind | 动作 |
|---|---|
| 0 NONE | 无动作，标记完成 |
| 1 CASH | `assets-rpc Credit` 现金钱包 |
| 2 POINTS | `assets-rpc Credit` 积分钱包 |
| 3 COUPON | `marketing-rpc GrantPlayCoupon`，幂等键 `gashapon:<requestId>:<unit>` |
| 4 GOODS | 写 `user_warehouse_items`，`source_type='gashapon'`，图片使用奖品 `image_url` |
| 5 BOX | 吉祥赏当前运行时未使用 |

发奖成功后：

```sql
UPDATE gashapon_awards SET grant_status=1, granted_at=NOW()
WHERE tenant_id=? AND request_id=? AND unit=?;
```

并更新 outbox 为 DONE。

worker 同时每 6 小时清理一次 30 天前的 outbox 事件：信息类 `draw.completed` 直接删除；`prize.grant` 只删除 DONE/FAILED，未完成的发奖事件保留。规则见 1.7。

### 4.6 记录查询

```sql
-- 订单
SELECT * FROM gacha_play.gashapon_orders
WHERE tenant_id=1 AND request_id='<request_id>';

-- 中奖明细（带奖品名称/图片）
SELECT a.*, p.name, p.grade, p.image_url
FROM gacha_play.gashapon_awards a
LEFT JOIN gacha_play.gashapon_prizes p
  ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
WHERE a.tenant_id=1 AND a.request_id='<request_id>'
ORDER BY a.unit;

-- 发件箱
SELECT * FROM gacha_play.gashapon_outbox_events
WHERE tenant_id=1 AND aggregate_id='<request_id>';

-- 吉仓
SELECT * FROM gacha_play.user_warehouse_items
WHERE tenant_id=1 AND source_request_id='<request_id>';
```

### 4.7 关键不变量

1. `sum(普通奖品.quantity) = gashapon_pools.total_tickets`。
2. `sum(gashapon_buckets.total) = total_tickets`，桶只用于库存预占。
3. 普通奖品库存以 `gashapon_prize_counters` 的分片 `remaining` 汇总为准，不以 `gashapon_prizes.remaining` 为准。
4. 同一 `request_id` 只能有一个订单、一条 records、一组 awards。
5. 同一 `tenant_id + source_key` 只能有一条吉仓记录。
6. 赏池票号由 `gashapon_pools.ticket_next` 全局连续分配，同一赏池内不重号、不空洞。
7. 同一个 `request_id + engine_seed` 只能开奖一次；换 seed 必须拒绝。

---

## 5. 无限赏（Infinite）

### 5.1 数据模型总览

```text
infinite_pools
  ├─ 1:N infinite_prizes
  ├─ 0:N infinite_prize_groups（仅展示/运营分组）
  ├─ 1:N infinite_orders
  ├─ 1:N infinite_records
  ├─ 1:N infinite_awards
  └─ 1:N infinite_outbox_events

box_templates
  └─ 1:N box_drop_items

user_warehouse_items（宝箱/商品）
  └─ box_open_records（开箱记录）
```

### 5.2 表字段

#### `infinite_pools` 无限赏池

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 赏池 ID，从 2000001 起 |
| `tenant_id` | bigint | 租户 ID |
| `name` | varchar(64) | 赏池名称 |
| `status` | tinyint | `0=DRAFT`、`1=LIVE`、`2=OFFLINE`、`3=VOID` |
| `price_fen` | bigint | 单次价格（分） |
| `config_json` | text | 展示/概率配置 |
| `version` | int | 配置版本 |
| `published_at` | datetime | 上架时间 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

`config_json` 示例：

```json
{
  "coverImage": "https://.../cover.jpg",
  "coverThumb": "https://.../thumb.jpg",
  "tags": ["无限赏", "毛绒"],
  "periods": 1,
  "discount": 0,
  "totalDraws": 25122,
  "description": "毛绒无限赏，抽到即得",
  "sinceLastBox": 2,
  "sinceLastSuper": 4
}
```

#### `infinite_prize_groups` 展示分组

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `group_code` | varchar(64) | 分组编码 |
| `name` | varchar(64) | 分组名称 |
| `weight` | int | 仅用于运营展示/排序参考，不参与开奖 |
| `sort_order` | int | 排序 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_pool_group (pool_id, group_code)
```

> 开奖是单层奖品权重，档位权重不参与抽取。档位只用于后台/前台展示分组，组概率按组内奖品权重汇总计算。

#### `infinite_prizes` 无限赏奖品

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `prize_index` | int | 奖品序号 |
| `name` | varchar(128) | 奖品名称 |
| `grade` | varchar(32) | 赏别，如 超神款/欧皇款/宝箱赏 |
| `weight` | int | 抽取权重 |
| `stock_mode` | tinyint | `1=FINITE` |
| `quantity` | int | 总数量，必须 > 0 |
| `remaining` | int | 剩余数量 |
| `prize_kind` | tinyint | `0 NONE`、`1 CASH`、`2 POINTS`、`3 COUPON`、`4 GOODS`、`5 BOX` |
| `cash_fen` | bigint | 现金 |
| `points_amount` | bigint | 积分 |
| `coupon_template_no` | varchar(64) | 券模板号 |
| `image_url` | varchar(512) | 奖品图片 |
| `sku_id` | bigint | 当前为商品 ID |
| `box_template_id` | bigint | 宝箱模板 ID，`prize_kind=5` 时必填 |
| `group_code` | varchar(64) | 展示分组编码 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

约束：

```sql
UNIQUE KEY uk_pool_prize (pool_id, prize_index)

-- 有限库存
(stock_mode=1 AND quantity>=1 AND remaining>=0 AND remaining<=quantity)
```

#### `infinite_orders` 无限赏订单

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `request_hash` | varchar(64) | 参数摘要 |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `count` | int | 抽数，1..200 |
| `amount_fen` | bigint | 金额 |
| `payment_method` | tinyint | 1 WALLET / 2 ALIPAY / 3 WECHAT / 4 BANK_CARD |
| `status` | tinyint | 0..9，同吉祥赏 |
| `payment_id` | varchar(64) | 支付单号 |
| `engine_seed` | varchar(64) | 开奖种子，64 位十六进制 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_request (tenant_id, request_id)
```

#### `infinite_records` / `infinite_awards`

与吉祥赏类似：

- `infinite_records.entries_json` 保存本次抽奖结果快照；
- `infinite_awards` 保存中奖明细，`grant_status` 0/1/2；
- `infinite_awards` 不存名称/图片，查询时 JOIN `infinite_prizes`。

#### `box_templates` 宝箱模板

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 宝箱模板 ID |
| `tenant_id` | bigint | 租户 ID |
| `name` | varchar(128) | 宝箱名称，租户内唯一 |
| `description` | varchar(512) | 说明 |
| `image_url` | varchar(512) | 宝箱图片 |
| `expires_days` | int | 有效天数，0=不过期 |
| `daily_open_limit` | int | 单用户每日开箱上限，0=不限 |
| `status` | tinyint | 1=启用，0=停用 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

#### `box_drop_items` 宝箱掉落

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `template_id` | bigint | 宝箱模板 ID |
| `item_no` | int | 箱内序号 |
| `sku_id` | bigint | 商品 ID / SKU ID |
| `name` | varchar(128) | 物品名称 |
| `image_url` | varchar(512) | 物品图片 |
| `weight` | int | 权重 |
| `quantity` | int | 数量，-1=不限 |
| `remaining` | int | 剩余数量，-1=不限 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_template_item (template_id, item_no)
```

### 5.3 后台组装

接口：

```text
GET  /console/v2/api/infinite/pools
POST /console/v2/api/infinite/pools
PUT  /console/v2/api/infinite/pools/:poolId
POST /console/v2/api/infinite/pools/:poolId/publish
POST /console/v2/api/infinite/pools/:poolId/offline

GET  /console/v2/api/box-templates
POST /console/v2/api/box-templates
PUT  /console/v2/api/box-templates/:templateId
```

创建宝箱模板：

```json
{
  "name": "毛绒惊喜宝箱",
  "description": "内含 1 个毛绒公仔",
  "imageUrl": "https://.../box.png",
  "expiresDays": 30,
  "dailyOpenLimit": 0,
  "dropItems": [
    {
      "itemNo": 1,
      "skuId": 800000016,
      "name": "星黛露毛绒公仔",
      "imageUrl": "https://.../stella.png",
      "weight": 1,
      "quantity": -1,
      "remaining": -1
    }
  ]
}
```

创建无限赏池：

```json
{
  "name": "毛绒无限赏",
  "priceFen": 990,
  "configJson": "{\"coverImage\":\"https://...\",\"tags\":[\"无限赏\",\"毛绒\"]}",
  "groups": [],
  "prizes": [
    {
      "prizeIndex": 1,
      "name": "星黛露毛绒公仔",
      "grade": "超神款",
      "weight": 1,
      "stockMode": 2,
      "quantity": -1,
      "remaining": -1,
      "isPrize": true,
      "prizeKind": "GOODS",
      "cashFen": 0,
      "pointsAmount": 0,
      "couponTemplateNo": "",
      "imageUrl": "https://.../stella.png",
      "skuId": 800000016,
      "boxTemplateId": 0,
      "groupCode": ""
    },
    {
      "prizeIndex": 2,
      "name": "毛绒惊喜宝箱",
      "grade": "宝箱赏",
      "weight": 2,
      "stockMode": 2,
      "quantity": -1,
      "remaining": -1,
      "isPrize": true,
      "prizeKind": "BOX",
      "imageUrl": "https://.../box.png",
      "skuId": 0,
      "boxTemplateId": 9911,
      "groupCode": ""
    }
  ]
}
```

创建事务：

1. 写 `infinite_pools`，`status=0 DRAFT`；
2. 如果有档位，写 `infinite_prize_groups`；
3. 写 `infinite_prizes`；
4. `stock_mode` 只允许 `1 FINITE`，`quantity>=1`、`remaining>=0`、`remaining<=quantity`；
5. `prize_kind=5 BOX` 时强制 `box_template_id>0`。

发布：

- `status=1 LIVE`，写 `published_at`；
- 已下架（2）可以重新上架；
- 只有 DRAFT 状态允许编辑奖品/配置。

### 5.4 抽奖流程

入口与吉祥赏相同：

```text
POST /gacha/api/v1/buy
```

交易服务按 `pool_id` 段识别为无限赏，走 `buyInfinite`：

```text
gateway
  -> trade-rpc Buy
       -> 写/查 gacha_trade.orders（mode=2）
       -> base 资格 + 风控
       -> assets Hold
       -> gacha-rpc Infinite.Draw
       -> assets CaptureHold
       -> trade order GRANTED
```

`Infinite.Draw` 事务：

1. 校验 `infinite_pools.status=1`；
2. 加载 `infinite_prizes`；`infinite_prize_groups` 仅用于展示，不参与开奖；
3. 按 `count` 循环，使用 `drawengine` 在全部可用奖品中做单层权重抽奖：
   - `stock_mode=1` 时条件扣减 `remaining`；
   - 库存被并发抢空时，用确定性回退重新在可用奖品中选择；
4. 写 `infinite_orders`，`status=4 DRAWN`，保存 `engine_seed`；
5. 写 `infinite_records`，`entries_json` 保存本次结果；
6. 写 `infinite_awards`；
7. 如果是宝箱：
   - `grant_status=1`；
   - 同步写 `user_warehouse_items`，`item_type=2`，`box_template_id`；
   - 计算 `expires_at`；
   - 不写 `infinite.prize.grant` outbox（已经直接入库）；
8. 如果是其他奖品：
   - 写 `infinite.prize.grant` outbox。

worker 发奖：

| prize_kind | 动作 |
|---|---|
| 0 NONE | 无动作 |
| 1 CASH | 现金入钱包 |
| 2 POINTS | 积分入钱包 |
| 3 COUPON | `marketing-rpc GrantPlayCoupon`，幂等键 `infinite:<requestId>:<unit>` |
| 4 GOODS | 写 `user_warehouse_items`，`source_type='infinite'`，带 `image_url` |
| 5 BOX | 已在 Draw 事务内入库，worker 直接返回成功 |

### 5.5 宝箱开箱

见 3.4。无限赏宝箱的关键字段：

- `user_warehouse_items.item_type=2`
- `box_template_id=box_templates.id`
- `expires_at=抽中时间 + box_templates.expires_days`
- `status=1`

开箱后：

- 宝箱 `status=2`；
- 写 `box_open_records`；
- 开出商品写 `user_warehouse_items`，`source_type='box'`，带 `image_url`。

### 5.6 无限赏关键不变量

1. `stock_mode` 只允许 `1 FINITE`。
2. 抽中奖品必须条件扣减 `remaining`，不能扣成负数。
3. `prize_kind=5` 必须有 `box_template_id`。
4. 宝箱模板必须 `status=1` 才能抽中/开箱。
5. 同一个 `request_id` 只能生成一组 `infinite_awards`。
6. 吉仓宝箱开箱只能成功一次（`box_open_records` 唯一键）。
7. 开奖是 KUJI 单层概率：默认按剩余数量，`FIXED_WEIGHT` 时按权重；`infinite_prize_groups.weight` 不参与抽取。

---

## 6. 对对碰（Memory Match）

> 吉王：抽中赏池指定赏档（默认最高档）成为吉王；新旧吉王之间的抽数 × 单抽奖励结算吉祥值，收益在换王时发放。

### 6.1 数据模型总览

```text
match_global_rules         全局规则
match_deck_templates       牌堆模板
match_appearance_presets   外观池（卡面/卡背）
match_user_appearances     用户选择的卡面/卡背

match_pools
  ├─ 1:N match_prizes（按 total_pair_count 分档）
  ├─ 1:N match_sessions
  │       ├─ 1:N match_rounds
  │       └─ 1:1 match_settlements
  ├─ 1:N match_records
  ├─ 1:N match_awards
  ├─ 1:1 match_king_states（当前吉王与赏池累计抽数）
  ├─ 1:N match_king_reigns（吉王任期与收益历史）
  └─ 1:N match_outbox_events
```

### 6.2 表字段

#### `match_global_rules` 全局规则

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID，唯一 |
| `name` | varchar(64) | 规则名称 |
| `pair_probability_mode` | int | 0=自然发牌，1=按配箱数量精确分配 |
| `initial_hand_count` | int | 初始手牌数，最多 9 |
| `pair_size` | int | 几张成碰，2-6 |
| `replenish_count` | int | 每次成碰后补牌数 |
| `second_destiny_enabled` | tinyint | 第二命运开关 |
| `destiny_double_enabled` | tinyint | 天命双倍开关 |
| `destiny_income` | int | 出天命收益 |
| `double_destiny_buff` | int | 双倍碰天命 buff |
| `destiny_replenish_cost` | int | 天命补牌消耗 |
| `resume_enabled` | tinyint | 中断续玩开关 |
| `host_mode_enabled` | tinyint | 播主模式开关（历史字段） |
| `host_min_pairs` | int | 历史字段：旧冠军最低总碰数，已不参与吉王 |
| `host_share_bps` | int | 历史字段：旧冠军分成，已不参与吉王 |
| `revenue_base` | int | 1=实付金额，2=单抽标价 |
| `ledger_type` | int | 资金流水类型 |
| `status` | tinyint | 1=启用，0=停用 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant (tenant_id)
```

> 注意：`host_mode_enabled`、`host_min_pairs`、`host_share_bps`、`revenue_base`、`ledger_type` 是后台配置字段，不参与牌局，也不产生收益结算。
>
> 吉王收益已改为赏池级配置：`config_json.kingPrizeTotalPairCount` 指定吉王赏档（`0`=最高档），`config_json.kingRewardCentiPoints` 指定每抽奖励（单位 0.01 吉祥值，默认 `139` 即 1.39）。

#### `match_deck_templates` 牌堆模板

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `name` | varchar(64) | 牌堆名称 |
| `status` | tinyint | 1=启用，0=停用 |
| `total_cards` | int | 总牌数，默认 54 |
| `weight` | bigint | 权重 |
| `config_json` | json | 扩展配置，如牌面权重 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

#### `match_appearance_presets` 外观池

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `appearance_type` | tinyint | 1=卡面，2=卡背 |
| `name` | varchar(64) | 名称 |
| `image_url` | varchar(512) | 图片 |
| `back_image_url` | varchar(512) | 卡面背景 |
| `status` | tinyint | 1=启用，0=停用 |
| `free` | tinyint | 是否免费 |
| `exchange_points` | decimal(12,2) | 兑换积分 |
| `function_type` | varchar(64) | 功能类型 |
| `function_config` | varchar(1024) | 功能配置 |
| `weight` | bigint | 权重 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

#### `match_user_appearances` 用户外观选择

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `user_id` | bigint | 用户 ID |
| `pool_id` | bigint | 赏池 ID |
| `pool_version` | int | 赏池版本 |
| `face_preset_id` | bigint | 卡面预设 ID |
| `back_preset_id` | bigint | 卡背预设 ID |
| `version` | bigint | 乐观锁版本 |
| `updated_at` | datetime | 更新时间 |

主键：

```sql
PRIMARY KEY (tenant_id, user_id, pool_id, pool_version)
```

#### `match_pools` 对对碰池

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 赏池 ID，从 3000001 起 |
| `tenant_id` | bigint | 租户 ID |
| `name` | varchar(64) | 玩法名称 |
| `status` | tinyint | `0=DRAFT`、`1=LIVE`、`2=OFFLINE`、`3=VOID` |
| `price_fen` | bigint | 每次购买价格 |
| `rounds_per_purchase` | int | 每次购买回合数，1..100 |
| `max_pair_count` | int | 每回合配对上限，1..27 |
| `config_json` | text | 命定/牌堆/外观/吉王/资格绑定/展示配置 |
| `version` | int | 配置版本 |
| `published_at` | datetime | 上架时间 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

`config_json` 示例：

```json
{
  "coverImage": "https://.../cover.png",
  "tags": ["高达", "新品"],
  "periods": 1,
  "secondDestinyEnabled": false,
  "deckStrategy": 0,
  "followGlobal": true,
  "buffChanceBps": 10000,
  "kingPrizeTotalPairCount": 0,
  "kingRewardCentiPoints": 139
}
```

吉王配置：

- `kingPrizeTotalPairCount`：抽中该碰数奖档即成为吉王；`0`=自动使用最高奖档
- `kingRewardCentiPoints`：每抽奖励，单位 0.01 吉祥值；默认 `139`（1.39 吉祥值）
- 按最保守口径（1 吉祥值最多兑 1 元）要求单抽奖励低于赏池售价，避免低价池出现奖励倒挂

`buffChanceBps` 是超吉BUFF出现概率的万分比：

- `0` = 本局不出现 BUFF 互动
- `10000` = 必出
- 不配置时默认 `10000`

#### `match_prizes` 对对碰奖品档位

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `prize_index` | int | 奖品序号 |
| `total_pair_count` | int | 总配对数档位 |
| `quantity` | int | 总库存，必须 > 0 |
| `remaining` | int | 剩余库存 |
| `name` | varchar(128) | 奖品名称 |
| `grade` | varchar(32) | 赏别 |
| `prize_kind` | tinyint | 0 NONE / 1 CASH / 2 POINTS / 3 COUPON / 4 GOODS / 5 BOX |
| `cash_fen` | bigint | 现金 |
| `points_amount` | bigint | 积分 |
| `coupon_template_no` | varchar(64) | 券模板号 |
| `sku_id` | bigint | 当前为商品 ID |
| `image_url` | varchar(512) | 商品图片 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_pool_prize (pool_id, prize_index)
UNIQUE KEY uk_pool_pair  (pool_id, total_pair_count)
```

> 每个档位对应一个总配对数值；结算时取 `total_pair_count <= 总碰数` 的最高档。0 碰必须有实际奖品，不支持“谢谢参与”，因此任何总碰数都会命中一个奖档。

#### `match_sessions` 会话

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `pool_id` | bigint | 赏池 ID |
| `pool_version` | int | 赏池版本 |
| `user_id` | bigint | 用户 ID |
| `state` | tinyint | `0 AWAITING_DESTINY`、`1 PLAYING`、`2 SETTLING`、`3 COMPLETED`、`4 EXPIRED`、`5 AWAITING_SECOND_DESTINY` |
| `current_round_no` | int | 当前回合号 |
| `total_pair_count` | int | 累计配对数 |
| `destiny_pattern` | int | 命定图案 1..9 |
| `second_destiny_pattern` | int | 第二命定图案，0=未启用 |
| `buff_offered` | tinyint | 本局是否出现超吉BUFF互动：1=是 |
| `buff_active` | tinyint | 超吉BUFF是否激活：1=是 |
| `buff_choice` | tinyint | 超吉BUFF选择的图案，0=未选择 |
| `engine_seed` | binary(32) | 发牌种子 |
| `purchased_rounds` | int | 购买回合数 |
| `max_pair_count` | int | 每回合配对上限 |
| `price_fen` | bigint | 购买价格 |
| `rules_json` | text | 规则快照 |
| `appearance_json` | text | 外观快照 |
| `payment_id` | varchar(64) | 支付单号 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_request (tenant_id, request_id)
UNIQUE KEY uk_tenant_payment (tenant_id, payment_id)
```

#### `match_rounds` 回合

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `session_id` | bigint | 会话 ID |
| `round_no` | int | 回合号 |
| `state` | tinyint | `0 READY`、`1 PLAYING`、`2 RESOLVED`、`3 SKIPPED` |
| `state_json` | text | 回合状态快照：`deck`、`drawPos`、`hand`、`pairCount`、`availableDestiny`、`actions` |
| `pair_count` | int | 本回合配对数 |
| `result_json` | text | 回合结果快照 |
| `version` | bigint | 乐观锁版本 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_session_round (session_id, round_no)
```

#### `match_settlements` 结算

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `session_id` | bigint | 会话 ID，主键 |
| `total_pair_count` | int | 总配对数 |
| `result_hash` | binary(32) | 结算结果哈希 |
| `reward_json` | text | 发奖结果 JSON |
| `status` | tinyint | `0 CREATED`、`1 GRANTED`、`2 FAILED` |
| `version` | bigint | 乐观锁版本 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

#### `match_records` 参与记录

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `purchased_rounds` | int | 购买回合数 |
| `total_pair_count` | int | 总配对数 |
| `status` | tinyint | `0 PLAYING`、`1 COMPLETED`、`2 EXPIRED` |
| `created_at` | datetime | 创建时间 |

#### `match_awards` 中奖明细

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `pool_id` | bigint | 赏池 ID |
| `user_id` | bigint | 用户 ID |
| `prize_index` | int | 奖品序号 |
| `unit` | int | 批次内序号 |
| `prize_kind` | tinyint | 奖品类型 |
| `cash_fen` | bigint | 现金 |
| `points_amount` | bigint | 积分 |
| `coupon_template_no` | varchar(64) | 券模板号 |
| `sku_id` | bigint | 商品 ID |
| `grant_status` | tinyint | 0 PENDING / 1 GRANTED / 2 FAILED |
| `granted_at` | datetime | 发奖完成时间 |
| `created_at` | datetime | 创建时间 |

> `match_awards` 不存名称/图片；查询时 JOIN `match_prizes` 取名称/赏别。

#### `match_king_states` 当前吉王状态

按 `tenant_id + pool_id` 唯一，不随赏池版本重置。

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `pool_version` | int | 最近一次写入的赏池版本 |
| `draw_seq` | bigint | 赏池累计完成抽数 |
| `king_user_id` | bigint | 当前吉王用户 ID，0=暂无 |
| `king_session_id` | bigint | 当前吉王中奖会话 ID |
| `king_start_draw` | bigint | 当前吉王中奖抽数 |
| `king_started_at` | datetime | 当前吉王开始时间 |
| `version` | bigint | 乐观锁版本 |

#### `match_king_reigns` 吉王任期

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `pool_version` | int | 中奖时的赏池版本 |
| `user_id` | bigint | 吉王用户 ID |
| `session_id` | bigint | 中奖会话 ID，唯一 |
| `start_draw` | bigint | 成为吉王的抽数 |
| `end_draw` | bigint | 被替换的抽数，当前任期为 0 |
| `draw_count` | bigint | 收益区间抽数 |
| `reward_per_draw_centi` | bigint | 每抽奖励（0.01 吉祥值） |
| `reward_centi_points` | bigint | 该任期收益（0.01 吉祥值） |
| `credited_points` | bigint | 实际入账吉祥值（整数） |
| `status` | tinyint | 0=当前吉王，1=已结算 |
| `reward_status` | tinyint | 0=待发放，1=已发放，2=发放失败 |
| `started_at` | datetime | 开始时间 |
| `ended_at` | datetime | 结束时间 |

#### `match_king_reward_carry` 吉王收益进位

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_id` | bigint | 租户 ID |
| `user_id` | bigint | 用户 ID |
| `remainder_centi` | bigint | 吉祥值小数进位余额（0.01 吉祥值），范围 -50..49 |
| `version` | bigint | 版本号 |

收益规则：

1. 每次会话结算时，赏池 `draw_seq + 1`；
2. 本局命中的奖档 == 吉王赏档时，新吉王产生；
3. 上一任吉王收益 = `(新吉王中奖抽数 - 旧吉王中奖抽数) × 每抽奖励`；
4. 收益以 0.01 吉祥值精确记账，通过 `match.king.reward` outbox 入吉祥值钱包；
5. 同一用户再次中奖：先结算上一段任期，再开启新任期；
6. 旧冠军模型 `match_champions` / `match_champion_events` / `match_champion_payouts` 已删除；`GetChampion` 仅保留接口兼容，统一返回空冠军。

#### 购买流程

1. `assets-rpc Hold`
2. `match-rpc StartSession`
3. `assets-rpc CaptureHold`

#### `match_outbox_events`

结构同其他 outbox：

- `event_type='match.prize.grant'`：奖品发放
- `event_type='match.final_settled'`：终局信息事件
- `event_type='match.king.reward'`：吉王任期收益发放
- `event_type='match.champion.payout'`：旧冠军模型历史事件，仅兼容存量
- `aggregate_id` 为 request_id 或中奖 session_id
- `status` 0/1/2/3
- `payload` 使用 `mediumtext`，避免大批量事件超过 TEXT 上限

### 6.3 后台配置

接口：

```text
GET  /console/v2/api/gacha/match/pools
POST /console/v2/api/gacha/match/pools
PUT  /console/v2/api/gacha/match/pools/:poolId
POST /console/v2/api/gacha/match/pools/:poolId/publish
POST /console/v2/api/gacha/match/pools/:poolId/offline

GET  /console/v2/api/gacha/match/rules
PUT  /console/v2/api/gacha/match/rules

GET    /console/v2/api/gacha/match/deck-templates
POST   /console/v2/api/gacha/match/deck-templates
DELETE /console/v2/api/gacha/match/deck-templates/:id

GET    /console/v2/api/gacha/match/appearances
POST   /console/v2/api/gacha/match/appearances
DELETE /console/v2/api/gacha/match/appearances/:id
```

创建赏池：

```json
{
  "name": "高达·星尘对对碰",
  "priceFen": 1000,
  "roundsPerPurchase": 1,
  "maxPairCount": 14,
  "configJson": "{\"coverImage\":\"https://...\",\"tags\":[\"高达\",\"新品\"],\"secondDestinyEnabled\":false,\"deckStrategy\":0,\"kingPrizeTotalPairCount\":0,\"kingRewardCentiPoints\":139}",
  "prizes": [
    {
      "prizeIndex": 1,
      "totalPairCount": 0,
      "name": "随机徽章",
      "grade": "N",
      "prizeKind": 4,
      "cashFen": 0,
      "pointsAmount": 0,
      "couponTemplateNo": "",
      "skuId": 800000031
    },
    {
      "prizeIndex": 4,
      "totalPairCount": 14,
      "name": "犬夜叉 杀生丸 徽章",
      "grade": "A",
      "prizeKind": 4,
      "cashFen": 0,
      "pointsAmount": 0,
      "couponTemplateNo": "",
      "skuId": 800000031
    }
  ]
}
```

创建约束：

- `price_fen>0`
- `rounds_per_purchase 1..100`
- `max_pair_count 1..27`
- 后端要求 `total_pair_count >= 0`，且必须存在 0 碰奖档；
- 所有奖档都不允许 `prizeKind=0`（谢谢参与）或空名称；
- 同一赏池 `total_pair_count` 不能重复
- 同一赏池 `prize_index` 不能重复
- 同一商品 SKU 是否重复由运营规范约束，后端当前不强制去重
- `kingRewardCentiPoints` 按最保守口径必须低于 `price_fen`，防止单抽奖励高于售价

#### 当前运行时说明

`match_global_rules`、`match_deck_templates`、`match_appearance_presets` 是后台配置/配置源，但当前牌局引擎还没有把所有字段接入运行时：

- `StartSession` 会把 `match_pools.config_json` 原样快照到 `match_sessions.rules_json`；
- 发牌固定使用 54 张牌、初始 9 张手牌、2 张成碰；
- `pair_probability_mode`、`initial_hand_count`、`pair_size`、`replenish_count` 等全局规则字段只作为后台配置，不参与发牌；
- `match_deck_templates` 当前不会按模板 ID 参与 `deckForRound`，牌局引擎直接按种子洗 54 张；
- 用户选择的卡面/卡背写入 `match_user_appearances`，牌局外观快照写入 `match_sessions.appearance_json`；
- 吉王能力已提供：抽中指定赏档成为吉王，按新旧吉王之间的抽数 × 每抽奖励结算吉祥值；
- `match_global_rules.host_min_pairs/host_share_bps` 仅为历史字段，不再参与吉王结算。

### 6.4 购买与会话

入口：

```text
POST /gacha/api/v1/memory-match/quote              # 报价试算
POST /gacha/api/v1/memory-match/purchase           # 余额/支付宝/微信/银行卡购买
GET  /gacha/api/v1/memory-match/payments/:requestId # 外部支付短轮询
GET  /gacha/api/v1/memory-match/configs/:configId/king         # 当前吉王状态
GET  /gacha/api/v1/memory-match/configs/:configId/king/history # 吉王任期历史
```

支付方式：

- 余额（现金钱包）
- 支付宝 / 微信 / 银行卡（外部支付）
- 优惠券抵扣
- 吉祥值抵扣（使用 `wallet_kind=4 WALLET_KIND_FORTUNE` 的吉祥值钱包；`wallet_kind=3` 是积分钱包，二者不要混用）

报价与购买共用同一个 `Idempotency-Key`。购买时后端会复用该报价，避免重复锁券。

余额购买：

```text
gateway
  -> marketing QuoteCheckout
        -> 计算 gross / 券抵扣 / 积分抵扣 / cash / payable
        -> 写 quote_locks(status=1 OPEN)
  -> marketing LockQuote
        -> quote OPEN -> LOCKED
        -> 锁定 user_coupons(status=1 -> 2)
        -> 写 coupon_ledger(LOCK)
  -> assets Hold（现金腿，request_id 后缀 :c）
  -> assets Hold（吉祥值腿，request_id 后缀 :p，如使用吉祥值）
  -> match-rpc StartSession
        -> 写 match_sessions
        -> 写 match_user_appearances（如果传了卡面/卡背预设）
        -> 写 match_records（status=0 PLAYING）
  -> assets CaptureHold（现金腿）
  -> assets CaptureHold（吉祥值腿）
  -> marketing CommitQuote
        -> quote LOCKED -> USED
        -> user_coupons(status=2 -> 3)
        -> 写 coupon_ledger(USE)
  -> 返回 sessionId / state / rounds / 金额明细
```

外部支付购买：

```text
gateway
  -> QuoteCheckout + LockQuote
  -> assets Hold（吉祥值腿，如有）
  -> assets CreatePayment
        -> amount_fen = cashFen
        -> method = ALIPAY/WECHAT/BANK_CARD
        -> metadata_json = 对碰购买上下文
             （poolId/quoteToken/facePreset/backPreset/吉祥值/金额）
  -> 返回 status=pending + payUrl + paymentId
  -> 前端短轮询 GET /memory-match/payments/:requestId
        -> assets GetPayment
        -> 已支付：
             -> match-rpc StartSession
             -> assets CaptureHold（吉祥值腿）
             -> marketing CommitQuote
             -> 返回 status=success + sessionId
        -> 未支付：返回 status=pending
        -> 失败/关闭：释放吉祥值冻结 + ReleaseQuote，返回 status=failed
```

支付回调也会调用同一套确认逻辑：

```text
POST /payment/callback/:provider
  -> assets HandlePaymentCallback
        -> 原始渠道回调：按 :provider 选渠道，先验签/解密拿到 out_trade_no/trade_no
        -> Mock/重放回调：按 request_id 找支付单，确定渠道
        -> provider.VerifyCallback（支付宝/微信验签、金额校验）
        -> 校验回调渠道与支付单渠道一致
        -> 支付单置 PAID
  -> 判断 payment.metadata_json.biz == "match"
        -> 是：创建对碰会话 + Capture 吉祥值 + CommitQuote
        -> 否：继续 trade.ConfirmPayment（吉祥赏/无限赏）
  -> 渠道原始回调返回渠道要求的 ACK（支付宝 success / 微信 SUCCESS）
```

支付渠道适配层：

- `apps/assets/internal/payment/provider.go`
  - `Provider` 接口：`Create / Query / VerifyCallback / Refund`
  - `AlipayProvider`、`WechatProvider`
- 当前 `assets-rpc.yaml` 配置：

```yaml
Payment:
  Mock: true
  Alipay:
    AppId: "2021000000000000"
    PrivateKey: "fake..."
    PublicKey: "fake-alipay-platform-public-key"
    Gateway: "https://openapi.alipay.com/gateway.do"
  Wechat:
    AppId: "wx0000000000000000"
    MchId: "1900000000"
    ApiV3Key: "fake..."
    SerialNo: "FAKE-SERIAL-NO"
    PlatformPublicKey: "fake-wechat-platform-public-key"
    ApiBase: "https://api.mch.weixin.qq.com"
```

- `Mock=true` 时：
  - 支付宝返回模拟 `pay_url`
  - 微信返回模拟 `pay_params`（`prepay_id`/`timeStamp`/`nonceStr`/`signType`/`paySign`）
  - 回调验签直接放行，金额以支付单为准
- `Mock=false` 时已实现真实渠道 HTTP 与签名：
  - 支付宝（`alipay.go`）：
    - `alipay.trade.precreate` 下单，`RSA2` 私钥签名，返回 `qr_code` 作为 `pay_url`
    - `alipay.trade.query` 查单、`alipay.trade.refund` 退款
    - 回调支持表单/JSON，按支付宝平台公钥验 `sign`，校验 `app_id` 与金额
  - 微信支付 v3（`wechat.go`）：
    - `POST /v3/pay/transactions/native` 下单（无 openid 时扫码）
    - 传入 `OpenID` 时走 `POST /v3/pay/transactions/jsapi` 并生成 `wx.requestPayment` 参数
    - 请求 `WECHATPAY2-SHA256-RSA2048` 签名，响应/回调按平台公钥验签
    - 回调用 `ApiV3Key` 做 `AEAD_AES_256_GCM` 解密；查单、退款已实现
  - 回调入口同时支持业务 JSON 重放和渠道原始请求体；微信验签头经 gateway 透传给 assets-rpc
  - 退款由 assets `RefundLogic` 先调渠道退款，再落 `refunds` 表（渠道退款号回填）
- 仍需真实商户配置才能上线：
  - `Mock=false`
  - 支付宝 `AppId/PrivateKey/PublicKey/NotifyUrl`
  - 微信 `AppId/MchId/SerialNo/PrivateKey/PlatformPublicKey/ApiV3Key/NotifyUrl`
  - 微信小程序 JSAPI 需要把登录态 `openid` 透传到 `CreatePayment`；当前未接入时默认走 Native 扫码

支付单新增：

- `metadata_json`：对碰购买上下文
- `pay_params_json`：微信小程序 `wx.requestPayment` 参数

失败补偿：

- 报价后未锁券：等待 `quote_locks.expires_at` 过期，不占库存。
- `LockQuote` 后 Hold 或 `StartSession` 失败：调用 `ReleaseQuote`，券从 `2 LOCKED` 回到 `1 AVAILABLE`，并写 `coupon_ledger(RELEASE)`。
- 外部支付最终失败/关闭：释放吉祥值冻结 + `ReleaseQuote`，券回到 `AVAILABLE`。
- `StartSession` 成功后 `CaptureHold` 失败：不释放冻结，保持 `LOCKED`，用同一个 `request_id` 重试补扣。
- 同一 `request_id` 重试：报价、支付单、Hold、StartSession、CaptureHold、CommitQuote 全部幂等。

金额口径：

```text
grossFen    = 单局价格
payableFen  = cashFen + loyaltyFen
cashFen     = grossFen - couponDiscountFen - loyaltyFen
```

说明：

- `match_sessions.state` 初始为 `0 AWAITING_DESTINY`。
- 如果`pool_config.secondDestinyEnabled=true`，在特定条件下会进入 `5 AWAITING_SECOND_DESTINY`。
- 购买价格是单局价格，不是每回合价格；`rounds_per_purchase` 是这一局包含的回合数。
- 现金腿和吉祥值腿使用不同的钱包 `request_id`（`:c` / `:p`），因为 `wallet_holds` 以 `request_id` 唯一。
- 券和吉祥值互斥；`useLoyaltyOffset=true` 时不能再传 `userCouponId`。
- 外部支付只收现金腿；吉祥值仍在创建支付单时冻结，支付成功后 Capture，失败/关闭后 Release。

**代码入口（点击跳转）**

| 步骤 | 代码 |
|---|---|
| 对碰报价/购买/支付状态路由 | [routes.go:155](../apps/gateway/internal/handler/routes.go) · [routes.go:161](../apps/gateway/internal/handler/routes.go) · [routes.go:167](../apps/gateway/internal/handler/routes.go) |
| 对碰报价 | [matchLogic.go:391](../apps/gateway/internal/logic/match/matchLogic.go) |
| 对碰购买 | [matchLogic.go:434](../apps/gateway/internal/logic/match/matchLogic.go) |
| 外部支付创建 | [matchLogic.go:652](../apps/gateway/internal/logic/match/matchLogic.go) · [assets/payment.go:42](../apps/assets/internal/store/payment.go) |
| 支付渠道适配 | [provider.go](../apps/assets/internal/payment/provider.go) · [alipay.go](../apps/assets/internal/payment/alipay.go) · [wechat.go](../apps/assets/internal/payment/wechat.go) |
| 支付单落库 | [createPaymentLogic.go:27](../apps/assets/internal/logic/createPaymentLogic.go) |
| 回调验签/入账 | [handlePaymentCallbackLogic.go:27](../apps/assets/internal/logic/handlePaymentCallbackLogic.go) · [paymentCallbackHandler.go](../apps/gateway/internal/handler/payment/paymentCallbackHandler.go) |
| 外部支付状态/确认 | [matchLogic.go:724](../apps/gateway/internal/logic/match/matchLogic.go) · [matchLogic.go:804](../apps/gateway/internal/logic/match/matchLogic.go) |
| 支付回调分流 | [paymentCallbackLogic.go:30](../apps/gateway/internal/logic/payment/paymentCallbackLogic.go) · [matchLogic.go:843](../apps/gateway/internal/logic/match/matchLogic.go) |
| 报价试算 | [quoteCheckoutLogic.go:34](../apps/marketing/internal/logic/quoteCheckoutLogic.go) |
| 锁定报价/券 | [lockQuoteLogic.go:33](../apps/marketing/internal/logic/lockQuoteLogic.go) |
| 释放报价/券 | [releaseQuoteLogic.go:32](../apps/marketing/internal/logic/releaseQuoteLogic.go) |
| 提交报价/核销券 | [commitQuoteLogic.go:32](../apps/marketing/internal/logic/commitQuoteLogic.go) |
| 小程序报价 | [memoryMatch.ts:29](../front/mini-app/src/services/memoryMatch.ts) |
| 小程序购买 | [memoryMatch.ts:41](../front/mini-app/src/services/memoryMatch.ts) |
| 购买页优惠交互 | [memory-match/index.vue:370](../front/mini-app/src/pages/memory-match/index.vue) · [memory-match/index.vue:473](../front/mini-app/src/pages/memory-match/index.vue) |

### 6.5 玩家规则（以小程序规则页为准）

对对碰不是“按奖品权重抽一次”，而是“翻牌配对累计碰数，最后按总碰数命中奖档”。

规则原文要点：

1. 游戏一共有 **9 种图案**的卡，每种 **6 张**，合计 **54 张**。
2. 每局开始，玩家从 9 张不同类型的卡片中选择一种作为 **“吉祥卡”**。
3. 系统随机从 54 张卡片中拿 **9 张**到卡桌；出现与吉祥卡图案一致的，本局 **吉祥数 +1**。
4. 选择卡桌上两张相同图案的卡片进行消除，**碰数 +1**，同时从卡堆中再拿 **1 张**新的卡片；如果新卡图案与吉祥卡一致，**吉祥数 +1**。
5. 当卡桌上无卡可碰，且还有位置（卡桌位置数最大为 9）可以补卡时，可以消耗吉祥数补卡；**每补 1 张消耗 1 个吉祥数**。
6. 桌面上无卡可碰且无法拿新的卡（吉祥数消耗完，或者卡桌上 9 个位置被占满）时，游戏结束；结束时根据对应的碰数发放对应赏品。
7. 根据累积碰数获得对应赏品会即时开赏并展示；赏品自动进入用户“吉仓”。

超级 buff 规则：

1. 完成“吉祥卡”选择后，有机会进入超吉 buff 活动互动画面。
2. 玩家从 9 张卡牌中选择一张，如果所选卡牌与当前“吉祥卡”一致，则激活“超吉 buff”。
3. 激活后，在对对碰过程中，若选择两张“吉祥卡”完成 1 碰，则 **吉祥数额外 +1**。

#### 实现要点

- 9 种图案 × 6 张 = 54 张牌；
- 选择吉祥卡；
- 初始 9 张；
- 初始牌中每出现一张吉祥卡，吉祥数 +1；
- 两张同图案消除，碰数 +1，并补 1 张；
- 消除两张吉祥卡时吉祥数 +1；
- 卡桌已有 9 张且无牌可碰时，不能再用吉祥数补牌，回合结束；
- 按 `total_pair_count <= 总碰数` 命中最高奖档结算；0 碰必须有奖，不支持谢谢参与；
- 结算后商品进吉仓；
- 通过 `rounds_per_purchase` 支持多回合，最后按总碰数结算；
- 超吉 buff 出现概率由 `config_json.buffChanceBps` 控制：`0=不出`，`10000=必出`，未配置默认 `10000`。

### 6.6 牌局接口流程

```text
POST /memory-match/sessions/:sessionId/destiny
  选择命定图案 1..9
  buffChoice: 0=跳过，1..9=超吉BUFF选择
  -> 创建 match_rounds 第 1 回合
  -> 发 9 张手牌（当前运行时固定 9 张）
  -> 如果 buffChoice == patternId，buff_active=1
  -> buff_offered 由池配置 buffChanceBps 决定；false 时客户端不弹 BUFF 层

GET /memory-match/sessions/:sessionId/rounds/:roundNo
  读取当前手牌、当前碰数、可用天命数

POST /memory-match/sessions/:sessionId/rounds/:roundNo/pair
  提交两张牌
  -> 命中则 pairCount+1
  -> 从牌堆再拿 1 张（不是补满9张）
  -> 更新 match_rounds.state_json

POST /memory-match/sessions/:sessionId/rounds/:roundNo/destiny-draw
  使用1个吉祥数补1张牌
  -> 手牌已满9张或无牌可碰时不可补

POST /memory-match/sessions/:sessionId/rounds/:roundNo/complete
  完成本回合
  -> 累计 total_pair_count
  -> 还有回合则创建下一回合
  -> 否则 settle

POST /memory-match/sessions/:sessionId/skip
  跳过当前会话
  行为：把 match_sessions.state 置为 4 EXPIRED，不自动结算剩余回合
```

回合状态：

- `match_rounds.state=1 PLAYING`
- `state_json` 内有 `deck`、`drawPos`、`hand`、`pairCount`、`availableDestiny`、`actions`
- 完成回合：
  - `match_rounds.state=2 RESOLVED`
  - `match_sessions.total_pair_count += pair_count`
  - `match_sessions.current_round_no += 1`
  - 如果还有回合，`match_sessions.state=1` 并创建下一回合
  - 如果没有回合，`match_sessions.state=3 COMPLETED` 并进入结算

### 6.7 结算

结算逻辑：

1. 按 `match_sessions.total_pair_count` 精确查 `match_prizes.total_pair_count`；
2. 如果命中档位：
   - 条件扣减 `match_prizes.remaining`，扣不到返回冲突；
   - 写 `match_awards`（grant_status=0）；
   - 写 `match.prize.grant` outbox；
3. 写 `match_settlements`：
   - `total_pair_count`
   - `result_hash=sha256(reward_json)`
   - `reward_json`
   - `status=0`（有奖品，等待 worker）或 `status=1`（无奖品）
4. 更新 `match_records`：
   - `total_pair_count`
   - `status=1 COMPLETED`
5. 写 `match.final_settled` outbox；
6. 吉王结算：
   - 赏池累计抽数 `draw_seq + 1`；
   - 本局命中的奖档等于 `kingPrizeTotalPairCount`（0 时取最高奖档）时，新吉王产生；
   - 上一任吉王收益 = `(新吉王中奖抽数 - 旧吉王中奖抽数) × reward_per_draw_centi`；
   - 任期收益写 `match_king_reigns`，并写 `match.king.reward` outbox；
   - gacha 结算时按 `(收益 + 进位余额)` 换算整数吉祥值，写入 `credited_points` 并保留 0.01 精度进位；
   - worker 只负责按 `credited_points` 入 `WALLET_KIND_FORTUNE` 钱包；
   - 同一用户再次中奖时，先结算上一段任期，再开启新任期。

> 旧 `match.champion.payout` 事件只做安全消费并标记完成，不再发放；新结算不再生成。

worker 发奖：

| prize_kind | 动作 |
|---|---|
| 0 NONE | 无动作 |
| 1 CASH | `assets-rpc Credit` 现金 |
| 2 POINTS | `assets-rpc Credit` 积分 |
| 3 COUPON | `marketing-rpc GrantPlayCoupon`，幂等键 `match:<requestId>:<prizeIndex>` |
| 4 GOODS | 写 `user_warehouse_items`，`source_type='match'`，带 `match_prizes.image_url` |
| 5 BOX | 当前未使用 |

发奖完成后：

- `match_awards.grant_status=1`
- `match_settlements.status=1`
- `match_outbox_events.status=2`

业务重试达到上限时：

- `match_awards.grant_status=2`
- `match_settlements.status=2`
- `match_outbox_events.status=3`

### 6.8 关键不变量

1. 一个 `session_id` 只有一个结算行。
2. 一个 `request_id` 只有一条 `match_records`。
3. `match_prizes.total_pair_count` 在赏池内唯一。
4. 结算按 `total_pair_count <= 总碰数` 取最高档；0 碰必须有奖；命中档位必须还有库存。
5. 牌局中途不能重复完成同一回合。
6. 商品档位使用 `match_prizes.image_url` 展示/入库；发奖 worker 会把它写入吉仓 `image_url`。
7. 每个赏池同一时刻只有一个 `status=0` 的当前吉王任期。
8. 吉王收益区间 = 新吉王中奖抽数 - 旧吉王中奖抽数；同一抽不会重复计入两段任期。
9. 吉王收益按 0.01 吉祥值精确记录；整数入账 + 进位余额必须满足 `累计精确收益 = 已入账吉祥值 × 100 + 进位余额`。

---

## 7. 钱包、订单、支付

### 7.1 钱包表

数据库：`gacha_assets`

#### `wallet_accounts`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `user_id` | bigint | 用户 ID |
| `wallet_kind` | tinyint | 1 CASH、2 BONUS、3 POINTS |
| `currency` | varchar(8) | 币种 |
| `available` | bigint | 可用金额（分） |
| `held` | bigint | 冻结金额（分） |
| `version` | bigint | 乐观锁版本 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_user_kind (tenant_id, user_id, wallet_kind)
```

#### `wallet_holds`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `user_id` | bigint | 用户 ID |
| `wallet_kind` | tinyint | 钱包类型 |
| `amount_fen` | bigint | 冻结金额 |
| `status` | tinyint | 1 HELD、2 CAPTURED、3 RELEASED、4 EXPIRED |
| `biz_type` | varchar(32) | 业务类型：`trade`、`match`、`infinite` |
| `biz_id` | varchar(64) | 业务单号 |
| `expires_at` | datetime | 过期时间 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

#### `wallet_ledgers`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `ledger_no` | varchar(64) | 流水号 |
| `request_id` | varchar(64) | 请求 ID |
| `user_id` | bigint | 用户 ID |
| `wallet_kind` | tinyint | 钱包类型 |
| `amount_fen` | bigint | 变动金额，正负号表示方向 |
| `direction` | tinyint | 1 CREDIT、2 DEBIT、3 HOLD、4 RELEASE、5 CAPTURE |
| `balance_after` | bigint | 变动后可用余额 |
| `biz_type` | varchar(32) | 业务类型 |
| `biz_id` | varchar(64) | 业务单号 |
| `created_at` | datetime | 创建时间 |

### 7.2 交易订单

数据库：`gacha_trade`

#### `orders`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `request_id` | varchar(64) | 请求 ID |
| `request_hash` | varchar(64) | 参数摘要 |
| `user_id` | bigint | 用户 ID |
| `pool_id` | bigint | 赏池 ID |
| `mode` | tinyint | 1 GASHAPON、2 INFINITE、3 MATCH |
| `count` | int | 购买数量 |
| `amount_fen` | bigint | 金额 |
| `payment_method` | tinyint | 1 WALLET、2 ALIPAY、3 WECHAT、4 BANK_CARD |
| `payment_status` | tinyint | 0 UNPAID、1 PAYING、2 PAID、3 REFUNDING、4 REFUNDED、5 CLOSED |
| `order_status` | tinyint | 0 CREATED、1 RESERVED、2 PAYING、3 PAID、4 DRAWN、5 GRANTED、6 CLOSED、7 EXPIRED、8 REFUNDED、9 FAILED |
| `payment_id` | varchar(64) | 支付单号 |
| `expire_at` | datetime | 过期时间 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant_request (tenant_id, request_id)
```

说明：

- 吉祥赏钱包购买：`mode=1`。
- 无限赏钱包购买：`mode=2`。
- 对对碰当前不写 `gacha_trade.orders`，直接钱包冻结/扣款 + `match_sessions`。

### 7.3 外部支付

表：

- `payment_orders`
- `payment_callbacks`
- `refunds`

外部支付流程：

1. 用户选择 ALIPAY/WECHAT/BANK_CARD；
2. `trade-rpc` 先 GetPool 定价、资格和风控，不预占库存；外部支付不支持积分抵扣，优惠券通过 marketing 报价；
3. `marketing-rpc QuoteCheckout + LockQuote`，`assets-rpc CreatePayment` 按报价现金腿创建 `payment_orders`；报价快照（gross/discount/payable/cash/loyalty/quoteToken）写入 `payment_orders.metadata_json`，现金应付为 0 时不建支付单，直接进入开奖；
4. 返回 `pay_url` / 二维码参数；
5. 渠道回调写 `payment_callbacks`，或前端短轮询查单；
6. 支付确认后 `trade-rpc ConfirmPayment` -> `Gacha.Reserve`（吉祥赏）-> `Gacha.Draw` / `Infinite.Draw`；外部支付是渠道扣款，不存在钱包 CaptureHold；
7. 支付成功后的 Reserve/Draw 确定失败会释放预占并退款；不确定错误保留 PAYING，由同 request_id 重试或恢复 worker 继续。

真实渠道实现：

- 支付宝 `alipay.trade.precreate/query/refund`，RSA2 签名；回调验签校验 `app_id`、`out_trade_no`、`total_amount`。
- 微信支付 v3 `transactions/native`（默认）/`transactions/jsapi`（传 `OpenID` 时），SHA256-RSA 请求签名；回调按平台公钥验签并用 `ApiV3Key` 解密。
- 无限赏外部支付订单固定 `mode=2`，确认后走 `paymentFlow.syncInfinitePaid` -> `Infinite.Draw`；不会误走吉祥赏 `Gacha.Draw`。
- 外部支付创建可恢复：订单处于 `CREATED` 且支付单尚未创建时，同一个 `request_id` 重试会幂等补跑定价/资格/风控/建支付单；支付确认后才 Reserve；只有确定失败才置 `FAILED`，超时等不确定错误保留状态等待重试。
- `POST /gacha/api/v1/payment/callback/:provider` 支持渠道原始表单/JSON，原始 body 与微信验签头透传 assets-rpc。
- 回调与主动查单都会调用同一套幂等发放逻辑；同一 `request_id` 用 Redis 支付同步锁串行化，重复回调等待后直接读回已发放订单。
- 外部支付成功且开奖后调用 `marketing-rpc CommitQuote`；确定失败退款后释放报价，退款失败保留状态等待恢复任务重试。
- trade recovery worker 每 30 秒扫描两分钟未更新的外部支付订单：已支付则继续 Reserve/Draw/发奖/CommitQuote，支付失败/关闭则释放预占和报价并置 EXPIRED。
- 同一个 worker 也会扫描钱包订单（以及外部零现金订单）的 `CREATED/RESERVED/PAYING/DRAWN` 中间态，继续执行状态机；过期且未开奖的订单释放现金/积分冻结、报价和库存后置 EXPIRED。
- 重复回调若锁等待超时返回非 2xx，由渠道按自身重试策略再次投递；前端短轮询也会补偿。

#### 渠道映射

| 业务枚举 | 数值 | 渠道实现 |
|---|---:|---|
| `ALIPAY` | 2 | `AlipayProvider` |
| `WECHAT` | 3 | `WechatProvider` |
| `BANK_CARD` | 4 | 复用支付宝渠道适配器（待接银行卡收单） |

#### 支付宝验签

- 请求签名：除 `sign` 外的参数按字典序拼接，包含 `sign_type`，使用商户私钥做 RSA2。
- 异步通知：支持 `application/x-www-form-urlencoded` 和 JSON；验签时排除 `sign`、`sign_type`。
- 校验 `app_id`、`out_trade_no`、`total_amount`；`trade_status` 为 `TRADE_SUCCESS` / `TRADE_FINISHED` 才算支付成功。
- 回调事件字段：`out_trade_no -> request_id`、`trade_no -> payment_id`、`notify_id -> provider_event_id`。
- 下单返回 `qr_code`，当前作为 `pay_url` 返回，前端按二维码渲染。

#### 微信支付 v3 验签与解密

- 请求头：`Authorization: WECHATPAY2-SHA256-RSA2048 mchid/nonce_str/signature/timestamp/serial_no`。
- 回调头：`Wechatpay-Timestamp`、`Wechatpay-Nonce`、`Wechatpay-Signature`、`Wechatpay-Serial`。
- 验签串：`timestamp + "\n" + nonce + "\n" + body + "\n"`，使用平台公钥校验。
- 回调 `resource` 使用 `ApiV3Key` 做 `AEAD_AES_256_GCM` 解密；校验 `appid`、`mchid`。
- 无 `OpenID` 时走 Native 扫码；传 `OpenID` 时走 JSAPI，并返回 `pay_params_json`。
- 小程序 JSAPI 需要身份服务提供 openid；当前未接入时默认 Native。

#### 回调幂等与补偿

- `payment_callbacks` 唯一键 `(tenant_id, payment_id, request_id)`，重复通知不会重复入账。
- `MarkPaymentPaid` 在事务内 `FOR UPDATE` 支付单，已 PAID 直接返回。
- `trade-rpc` 对同一 `request_id` 用 Redis 锁串行发放；重复回调等待后读回已发放订单。
- 锁等待超时返回 `409 same payment is still syncing, retry`；渠道重试或前端查单会继续完成。
- 主动查单走 `paymentFlow.sync`：先查 assets 支付单，已支付才执行发放。
- 支付回调走 `paymentFlow.confirmPaid`：assets 已验签并落库，不重复查单。

#### 退款

- `assets RefundLogic`：
  1. 先按退款 `request_id` 查 `refunds`，已存在直接返回；
  2. 校验原支付单 `status=PAID`；
  3. 调渠道 `Provider.Refund`；
  4. 渠道退款号回填 `refunds.provider_refund_id`；
  5. 支付单置 `status=6 REFUNDED`，退款单置 `status=2 SUCCEEDED`，写 `payment.refunded` outbox。
- 支付宝 `out_request_no`、微信 `out_refund_no` 都使用退款 `request_id`，渠道侧天然幂等。

#### 真实配置

```yaml
Payment:
  Mock: false
  Alipay:
    AppId: "真实应用ID"
    PrivateKey: "商户 RSA2 私钥"
    PublicKey: "支付宝平台公钥"
    Gateway: "https://openapi.alipay.com/gateway.do"
    NotifyUrl: "https://域名/gacha/api/v1/payment/callback/alipay"
  Wechat:
    AppId: "小程序 AppID"
    MchId: "商户号"
    SerialNo: "商户证书序列号"
    PrivateKey: "商户私钥"
    ApiV3Key: "32 字节 APIv3 密钥"
    PlatformPublicKey: "微信平台证书公钥"
    PlatformSerialNo: "平台证书序列号（可选）"
    ApiBase: "https://api.mch.weixin.qq.com"
    NotifyUrl: "https://域名/gacha/api/v1/payment/callback/wechat"
```

代码入口：

| 能力 | 代码 |
|---|---|
| 渠道接口/密钥解析 | [provider.go](../apps/assets/internal/payment/provider.go) |
| 支付宝下单/查单/验签/退款 | [alipay.go](../apps/assets/internal/payment/alipay.go) |
| 微信下单/查单/验签/解密/退款 | [wechat.go](../apps/assets/internal/payment/wechat.go) |
| 回调入账 | [handlePaymentCallbackLogic.go](../apps/assets/internal/logic/handlePaymentCallbackLogic.go) |
| 退款 | [refundLogic.go](../apps/assets/internal/logic/refundLogic.go) · [payment.go](../apps/assets/internal/store/payment.go) |
| 回调入口/渠道 ACK | [paymentCallbackHandler.go](../apps/gateway/internal/handler/payment/paymentCallbackHandler.go) |
| 发放幂等/锁 | [external.go](../apps/trade/internal/logic/external.go) · [confirmPaymentLogic.go](../apps/trade/internal/logic/confirmPaymentLogic.go) |
| 签名/解密单测 | [provider_test.go](../apps/assets/internal/payment/provider_test.go) |

#### 验证

- `apps/assets/internal/payment/provider_test.go`：
  - 支付宝回调 RSA2 验签、篡改金额失败
  - 微信回调平台公钥验签、AES-256-GCM 解密、篡改 body 失败
  - 请求签名包含 `sign_type`、通知验签排除 `sign_type`
- Mock 1000 并发外付回归：
  - 支付宝：1000 单创建成功，2000 次回调后 1000 订单/1000 奖品全部 GRANTED
  - 微信：1000 单创建成功，3000 次回调后 1000 订单/1000 奖品全部 GRANTED，每单仅 1 条 grant 日志
  - 重复回调返回 `409 same payment is still syncing, retry` 时由渠道重试或前端查单补偿

不使用 WebSocket，前端只做 HTTP 短轮询。

### 7.4 资格校验与风控

#### 资格校验 `EvaluatePolicy`

- 入口：`apps/base/internal/logic/evaluatePolicyLogic.go`
- 赏池可通过 `config_json.eligibilityBindings` 绑定 `scene + policyId + policyVersion`；每个场景最多一个绑定
- 有绑定时只评估对应策略版本；未声明 `eligibilityBindings` 视为无资格限制
- 玩家端赏池列表会按 `DISCOVER` 绑定过滤，详情会按 `VIEW` 绑定拦截；匿名用户命中绑定场景时列表隐藏、详情要求登录
- 吉祥赏、无限赏在交易购买链路评估 `DRAW`；对对碰在网关创建会话前评估 `DRAW`，购买请求可携带 `eligibilityFacts`，缺失必需事实按拒绝处理
- 支持表达式子集：
  - `facts.x >= n`、`<=`、`>`、`<`、`==`、`!=`
  - `facts.x == true`、`facts.x == false`
  - `has(facts.x, "value")`
  - `facts.x in ["a","b"]`
  - `&&` / `||`
- 事实来源：
  - 客户端随请求传入的 `eligibilityFacts` 优先
  - 基础事实：`user_id`、`box_id`、`scene`
  - `user_level`：`gacha_task.task_member.level`
  - `user_tags`：按等级推导，`level>=1` 含 `member`，`level>=3` 含 `vip`
  - `register_days`：`gacha_identity.user_users.created_at` 到当前时间的天数
  - `risk_score`：该用户未结案风控案件的最大风险分（`status IN (1,2)`）
  - `wallet_balance_fen`：`gacha_assets.wallet_accounts.available`
  - `risk.allowed`：风控决策写入的短期放行事实，读取时自动过滤过期数据
  - `device.trust_level`：风控决策写入的短期设备信任等级，读取时自动过滤过期数据
- 绑定策略要求的事实缺失时直接拒绝，返回原因 `MISSING_REQUIRED_FACT`
- 决策写入 `eligibility_decision_logs`，幂等键 `decision_no='d_'+request_id`（绑定时追加 `:eligibility:<index>`）
- 拒绝时返回 gRPC `Aborted`，交易订单标记失败
- 当前线上赏池均未配置 `eligibilityBindings`，因此资格校验默认放行；已存在的 `draw.standard_guard` / `draw.vip_guard` / `book.balance_guard` 策略需要绑定后才会生效
- 客户端传入的 `eligibilityFacts` 会覆盖服务端加载的同名事实，关键资格判断应优先使用服务端事实

#### 风控 `RiskEvaluate`

- 入口：`apps/base/internal/logic/riskEvaluateLogic.go`
- 读取 `risk_rules` 中 `scene` 匹配且 `enabled=1` 的规则
- 事实：`amount_fen`、`user_id`、`box_id`、`device_id`，以及请求传入的 `riskNumericFeatures` / `riskContext`
- 支持操作符：`eq`、`neq`、`gte`、`lte`、`in`
- 每条规则带 `action`：`ALLOW`、`OBSERVE`、`CHALLENGE`、`LIMIT`、`REVIEW`、`DENY`
- 多条规则命中时取动作等级最高的一条，风险分取最高分，原因码收集全部命中规则
- `ALLOW/OBSERVE` 放行；`CHALLENGE/LIMIT/REVIEW/DENY` 返回不通过，交易释放预占桶并标记失败
- `risk_score`：支持 LOW=30、MEDIUM=60、HIGH=90，或直接配置 1-100 的数字分值
- 当前线上规则：
  - `rule.amount.high`：`amount_fen >= 10000000`（10 万元）-> `CHALLENGE`，HIGH
  - `device.integrity_failures >= 1` -> `CHALLENGE`，60 分
  - `device.registration_count_24h >= 5` -> `LIMIT`，75 分
  - `payment.chargeback_count >= 1` -> `REVIEW`，90 分
- 客户端通过 `riskNumericFeatures` 传同名特征；未传特征时规则自动跳过
- 当前小程序购买请求未上报 `riskNumericFeatures`，因此设备/注册数/拒付规则实际不会命中；真正稳定生效的是服务端计算的 `amount_fen` 金额规则
- 只有 `REVIEW` 会生成 `risk_cases` 和 `risk_case_events`；`CHALLENGE/LIMIT/DENY` 直接返回决策，不建案件，与 `server_v2` 一致

#### 风控候选策略 / 灰度 / 影子 / 决策审计

- `risk_policy_versions` + `risk_policy_rules`：候选策略版本，状态支持 `SHADOW/CANARY`，规则按数值特征 `feature_key >= minimum_value` 命中
- `risk_canary_config`：按场景配置灰度策略、万分比和稳定分桶盐
  - 分桶使用 `sha256(scene + salt + user_id/device_id)`，跨实例、跨比例调整保持稳定
  - 命中灰度时用候选策略决策替换主策略决策
- `risk_shadow_config`：影子策略只评估、不生效
  - 对比结果写入 `risk_decision_logs.shadow_blob`
- `risk_decision_logs`：每一笔决策都落审计流水，包含请求哈希、动作、分数、原因码、生效策略、灰度/影子对比
  - 同一 `decision_id` + 相同请求哈希重放原决策
  - 同一 `decision_id` 但请求参数不同返回 `FailedPrecondition`
- 后台接口：
  - `GET /console/v2/api/risk/policies`
  - `POST /console/v2/api/risk/policies`
  - `GET /console/v2/api/risk/policy-configs?sceneCode=DRAW`
  - `POST /console/v2/api/risk/canary`
  - `POST /console/v2/api/risk/shadow`
  - `GET /console/v2/api/risk/decisions`

#### 风控事实快照

- `eligibility_user_facts` 保存风控决策产生的短期资格事实
- 事实与 `risk_decision_logs` 在同一事务写入，事实版本使用决策流水自增 ID；旧决策不会覆盖新决策写入的事实
- `risk.allowed`：`ALLOW/OBSERVE` 写入 `true`，其余动作写入 `false`，有效期 1 分钟
- `device.trust_level`：按动作写入 `trusted/observed/challenged/limited/review/denied`，有效期 5 分钟；仅 `device_id != 0` 时写入
- 资格策略可直接引用 `facts.risk.allowed` / `facts.device.trust_level`；读取时只返回未过期事实，缺失时按策略要求处理

#### 风险规则后台管理

接口（admin-gateway）：

```text
GET    /console/v2/api/risk/rules
POST   /console/v2/api/risk/rules      # id>0 编辑，id=0 新增
DELETE /console/v2/api/risk/rules/:id
```

- 页面入口：`front/admin/src/views/risk/RiskCaseView.vue` 的“风控规则”卡片
- 支持按场景筛选、启用/停用、编辑和删除
- 可维护字段：规则编号、场景、事实键、操作符、期望值、严重级别、是否启用
- 事实键限制：`amount_fen`、`user_id`、`box_id`
- 操作符限制：`eq`、`neq`、`gte`、`lte`、`in`
- 规则修改即时生效，无需重启服务

交易侧顺序：

```text
Gacha.GetPool（服务端定价）
  -> EvaluatePolicy
  -> RiskEvaluate(amount_fen)
  -> Gacha.Reserve
  -> Assets.Hold
  -> Gacha.Draw
  -> Assets.CaptureHold
  -> Trade.Grant
```

因此风控在库存预占之前执行；命中时不会占用桶，预占之后的失败才走释放/补偿。

### 7.5 赏箱营收报表

- 页面：`front/admin/src/views/query/BoxRevenueView.vue`
- 接口：`GET /console/v2/api/reporting/box-revenue`
- RPC：`ops.GetBoxRevenueReport`
- 按赏池聚合吉祥赏、无限赏、对对碰，不做箱子实例和 SP 剩余列

指标口径：

- `抽取数`
  - 吉祥赏：`SUM(gashapon_participations.count)`
  - 无限赏：`SUM(infinite_records.count)`
  - 对对碰：`SUM(match_sessions.purchased_rounds)`
- `总消费`：`gacha_trade.orders` 中 `payment_status=2` 且 `order_status IN (3,4,5)` 的 `amount_fen`，按模式与赏池汇总
- `待消费`：吉祥赏按 `(total_tickets - 抽取数) × price_fen` 计算；无限赏和对对碰为 0
- `成本价(已发放)`：已发奖数量 × 单件成本；现金奖按 `cash_fen`，商品奖按 `gacha_catalog.products.cost_amount_minor`
- `成本价(剩余)`：剩余库存 × 单件成本
  - 吉祥赏普通奖使用 `gashapon_prize_counters.remaining`，特殊奖使用 `gashapon_prizes.remaining`
  - 无限赏、对对碰使用各自奖品的 `remaining`
- `营收`：`总消费 - 成本价(已发放)`
- `营收率`：`营收 / 总消费`
- `折扣价`：赏池 `config_json.discount` 在 1-99 时按 `单价 × discount / 100` 计算，否则为空
- `箱子单价(已发/剩余)`：已发成本 / 已抽数；剩余成本 / 剩余票数（无限赏、对对碰剩余为 0）
- `箱子配置品值(已发/剩余)`：已发奖品成本 / 剩余奖品成本
- `成本价(剩余)(普遍卖)`：优先按商品 SKU 原售价计算剩余价值；当前商品没有 SKU 原售价时回退为普通奖剩余成本（排除特殊奖）
- `SP剩余数值`：吉祥赏特殊奖（LUCKY/LAST/MVP）剩余数量
- `是否按箱统计`：当前版本按赏池统计，不支持按箱实例统计，页面开关为禁用状态

支持按项目、项目名称、已抽取占比、营收、营收率筛选，可过滤福利池并按当前筛选导出 CSV。

缓存：

- ops 启动时预热，之后每 30 分钟定时刷新 Redis，key：`ops:box-revenue:v1:<tenant>:all`
- Redis TTL 60 分钟，作为定时任务异常时的兜底
- 管理端报表直接读取 Redis 中的全量赏池聚合行，项目筛选、搜索、排序、分页在内存中执行
- 缓存缺失（冷启动）或 Redis 异常时回退数据库查询，并回写缓存

### 7.6 余额流水

- 页面：`front/admin/src/views/query/BalanceFlowView.vue`
- 接口：`GET /console/v2/api/balance-flows`
- RPC：`ops.ListBalanceFlows`
- 数据源：`gacha_assets.wallet_ledgers`

流水口径：

- `余额变动`：直接使用 `wallet_ledgers.amount_fen`，正数入账、负数出账
- `变动前余额`：`balance_after - amount_fen`
- `变动后余额`：`wallet_ledgers.balance_after`
- 流水类型：钱包类型，`余额/吉豆/积分/吉祥值/吉祥币`
- 项目类型按 `biz_type` 推导：
  - `trade` / `trade_loyalty` / `gacha_prize` -> 扭蛋机
  - `infinite` / `infinite_loyalty` / `infinite_prize` -> 无限赏
  - `match` / `match_loyalty` / `match_prize` / `match_king` -> 对对碰
  - `match_champion` -> 对对碰旧冠军模型历史流水（表已删除，仅保留历史流水的标签）
  - `campaign_prize` -> 活动
  - `mock_recharge` -> 充值
- 项目名称通过业务单号关联对应赏池：
  - 消费冻结：`gacha_trade.orders` -> 赏池
  - 奖品发放：`gashapon_awards` / `infinite_awards` / `match_awards` -> 赏池
  - 对对碰吉王：`match_king_reigns` -> 赏池
  - 旧冠军历史：相关表已删除，历史流水不再解析赏池名称
- 备注按业务类型展示：抽赏奖励、开箱奖励、对对碰奖励、吉王收益、旧冠军收益、活动奖励、充值、冻结、解冻、扣款
- 支持按时间、用户ID、昵称、手机号、项目类型、项目名称、钱包类型、方向、余额变动范围筛选
- 手机号通过 identity 精确查询解析为用户ID

新资产表没有旧后台的独立“充值目标/第三方订单ID”字段：充值目标按钱包类型展示，第三方订单ID取支付单的 `provider_order_id`，没有时为空。

### 7.7 优惠券流水

- 页面：`front/admin/src/views/query/CouponFlowView.vue`
- 接口：`GET /console/v2/api/coupon-flows`
- RPC：`ops.ListCouponFlows`
- 数据源：`gacha_marketing.coupon_ledger`，只展示用户券事件（`user_coupon_id > 0`）

口径：

- 优惠券类型、名称来自 `user_coupons` -> `coupon_templates`
- 行为：`GRANT/LOCK/USE/RELEASE/EXPIRE/ADMIN_ADD/ADMIN_SUB/INIT`
- 抵扣金额：优先取 `gacha_trade.orders.coupon_discount_fen`，其次取 `quote_locks.coupon_discount_fen`，没有则为 0
- 支持按时间、用户ID、昵称、手机号、优惠券ID/券号、优惠券类型、优惠券名称、行为筛选

### 7.8 邀请记录

- 页面：`front/admin/src/views/reporting/InviteReportView.vue`
- 查询入口：`/query/invite`
- 接口：`GET /console/v2/api/reporting/invite`
- RPC：`ops.GetInviteReport`
- 数据源：`gacha_identity.user_invite_records`
- 支持按时间、用户类型、用户ID、昵称、手机号筛选
- 展示日期、被邀请用户ID/昵称、邀请用户ID/昵称，以及被邀请用户抽赏金额

### 7.9 任务流水

- 页面：`front/admin/src/views/query/TaskFlowView.vue`
- 接口：`GET /console/v2/api/task-flows`
- RPC：`ops.ListTaskFlows`
- 数据源：`gacha_task.task_progress`
- 任务名称、类型、目标值、奖励来自当前已发布任务计划 `gacha_ops.task_plan_version.config_blob`
- 状态：
  - `IN_PROGRESS`：进行中
  - `CLAIMABLE`：进度达到目标，可领取
  - `FINISHED`：达到领取次数上限
- 支持按时间、用户ID、昵称、手机号、任务类型、任务ID、任务名称筛选

### 7.10 用户财务管理

- 页面：`front/admin/src/views/customers/CustomerManageModal.vue` 的「财务管理」页签
- 接口：
  - `GET /console/v2/api/users/:userId/finance`
  - `PUT /console/v2/api/users/:userId/finance`
  - `POST /console/v2/api/users/:userId/finance/recharge`
  - `POST /console/v2/api/users/:userId/finance/refund-beans`
- 钱包余额实时读取 `gacha_assets.wallet_accounts`（admin-gateway -> assets.GetWallet），钱包类型 1～5 全部展示；类型 1 现金按元展示两位小数，其余类型按整数单位展示
- 钱包开关与退款上限存放在 `gacha_identity.user_finance_settings`
- 充值/加币通过 assets.Credit 入账：现金类型金额按元转分，其他类型按整数数量；请求号使用 `admin-recharge:<X-Request-Id>` 作为幂等键
- 退还吉豆通过 assets.Credit 入账到吉豆钱包，业务类型 `admin_refund_beans`

---

## 8. 状态字典

### 8.1 赏池状态

| 值 | 吉祥赏 | 无限赏 | 对对碰 |
|---|---|---|---|
| 0 | DRAFT | DRAFT | DRAFT |
| 1 | LIVE | LIVE | LIVE |
| 2 | SOLD_OUT | OFFLINE | OFFLINE |
| 3 | SETTLED | VOID | VOID |
| 4 | VOID | - | - |

> 后台前端为了展示会把“LIVE”映射成状态 2，这是前端展示值；数据库以本节为准。

### 8.2 奖品类型 `prize_kind`

| 值 | 含义 | 当前履约 |
|---|---|---|
| 0 | NONE / 谢谢参与 | 无动作 |
| 1 | CASH | 钱包现金 |
| 2 | POINTS | 积分钱包 |
| 3 | COUPON | 调 marketing-rpc GrantPlayCoupon 发券 |
| 4 | GOODS | 吉仓 |
| 5 | BOX | 仅无限赏使用，Draw 时直接入吉仓 |

### 8.3 吉仓状态

| 值 | 含义 |
|---|---|
| 1 | 在吉仓 |
| 2 | 已开箱 |
| 3 | 已过期 |
| 4 | 已发货 |

### 8.4 发件箱状态

| 值 | 含义 |
|---|---|
| 0 | PENDING |
| 1 | PROCESSING |
| 2 | DONE |
| 3 | FAILED |

### 8.5 对对碰会话状态

| 值 | 含义 |
|---|---|
| 0 | AWAITING_DESTINY |
| 1 | PLAYING |
| 2 | SETTLING |
| 3 | COMPLETED |
| 4 | EXPIRED |
| 5 | AWAITING_SECOND_DESTINY |

### 8.6 对对碰回合状态

| 值 | 含义 |
|---|---|
| 0 | READY |
| 1 | PLAYING |
| 2 | RESOLVED |
| 3 | SKIPPED |

---

## 9. 排障 SQL 速查

以下 SQL 都建议带 `tenant_id`。

### 9.1 吉祥赏

```sql
-- 交易订单
SELECT * FROM gacha_trade.orders
WHERE tenant_id=1 AND request_id='<request_id>';

-- 吉祥赏订单
SELECT * FROM gacha_play.gashapon_orders
WHERE tenant_id=1 AND request_id='<request_id>';

-- 全局票号水位
SELECT id, total_tickets, ticket_next
FROM gacha_play.gashapon_pools
WHERE tenant_id=1 AND id=<pool_id>;

-- 票号区间（按票号排序）
SELECT request_id, user_id, count, ticket_start, ticket_end, status
FROM gacha_play.gashapon_orders
WHERE tenant_id=1 AND pool_id=<pool_id> AND ticket_start > 0
ORDER BY ticket_start;

-- 库存预占桶
SELECT * FROM gacha_play.gashapon_buckets
WHERE tenant_id=1 AND pool_id=<pool_id>
ORDER BY bucket_no;

-- 奖品库存
SELECT pool_id, prize_index, SUM(total) AS total,
       SUM(remaining) AS available
FROM gacha_play.gashapon_prize_counters
WHERE tenant_id=1 AND pool_id=<pool_id>
GROUP BY pool_id, prize_index;

-- 中奖
SELECT a.*, p.name, p.grade, p.image_url
FROM gacha_play.gashapon_awards a
LEFT JOIN gacha_play.gashapon_prizes p
  ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
WHERE a.tenant_id=1 AND a.request_id='<request_id>'
ORDER BY a.unit;

-- 发件箱
SELECT * FROM gacha_play.gashapon_outbox_events
WHERE tenant_id=1 AND aggregate_id='<request_id>';

-- 吉仓
SELECT * FROM gacha_play.user_warehouse_items
WHERE tenant_id=1 AND source_request_id='<request_id>';
```

### 9.2 无限赏

```sql
SELECT * FROM gacha_play.infinite_orders
WHERE tenant_id=1 AND request_id='<request_id>';

SELECT * FROM gacha_play.infinite_records
WHERE tenant_id=1 AND request_id='<request_id>';

SELECT a.*, p.name, p.grade, p.image_url
FROM gacha_play.infinite_awards a
LEFT JOIN gacha_play.infinite_prizes p
  ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
WHERE a.tenant_id=1 AND a.request_id='<request_id>';

SELECT * FROM gacha_play.infinite_outbox_events
WHERE tenant_id=1 AND aggregate_id='<request_id>';

SELECT * FROM gacha_play.user_warehouse_items
WHERE tenant_id=1 AND source_request_id='<request_id>';
```

### 9.3 对对碰

```sql
SELECT * FROM gacha_play.match_sessions
WHERE tenant_id=1 AND request_id='<request_id>';

SELECT * FROM gacha_play.match_rounds
WHERE tenant_id=1 AND session_id=<session_id>
ORDER BY round_no;

SELECT * FROM gacha_play.match_settlements
WHERE tenant_id=1 AND session_id=<session_id>;

SELECT a.*, p.name, p.grade
FROM gacha_play.match_awards a
LEFT JOIN gacha_play.match_prizes p
  ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
WHERE a.tenant_id=1 AND a.request_id='<request_id>';

SELECT * FROM gacha_play.match_outbox_events
WHERE tenant_id=1 AND aggregate_id='<request_id>';

SELECT * FROM gacha_play.user_warehouse_items
WHERE tenant_id=1 AND source_request_id='<request_id>';
```

### 9.4 钱包

```sql
SELECT * FROM gacha_assets.wallet_accounts
WHERE tenant_id=1 AND user_id=<user_id>;

SELECT * FROM gacha_assets.wallet_holds
WHERE tenant_id=1 AND request_id='<request_id>';

SELECT * FROM gacha_assets.wallet_ledgers
WHERE tenant_id=1 AND request_id='<request_id>'
ORDER BY id;
```

---

## 10. 种子数据与重置

### 10.1 真实样例

`test/sql/seed_catalog_products.sql`：

- 16 个商品，ID `800000016` - `800000031`
- 覆盖迪士尼毛绒、咒术回战徽章、犬夜叉徽章

`test/sql/seed_showcase_pools.sql`：

| 玩法 | ID | 名称 | 价格 | 说明 |
|---|---|---|---|---|
| 吉祥赏 | 1000001 | 星黛露的春日花园 | ¥39 | 100 票，10 桶 |
| 吉祥赏 | 1000002 | 犬夜叉·战国徽章 | ¥19 | 120 票，10 桶 |
| 无限赏 | 2000001 | 毛绒无限赏 | ¥9.90 | 含宝箱模板 9911 |
| 无限赏 | 2000002 | 徽章无限赏 | ¥5.90 | 无宝箱档 |
| 对对碰 | 3000001 | 高达·星尘对对碰 | ¥1 | 1 回合，最多 3 对 |
| 对对碰 | 3000002 | 高达·命运对对碰 | ¥3 | 3 回合，最多 3 对 |

`test/sql/seed_real_match.sql`：

- 9 张高达卡面
- 2 张卡背
- 赏池封面

### 10.2 重置

```text
test/sql/reset_play_data.sql
test/sql/seed_demo_pool.sql
```

会清空：

- 吉祥赏/无限赏/对对碰的赏池、订单、记录、奖品、库存分片、桶、会话
- 吉仓物品、开箱记录
- trade 抽赏订单、支付单/回调/退款、钱包冻结与流水
- 资格决策日志、风控案例、营销报价锁
- `pool_operation_logs`

会把钱包余额重置为：现金 1,000,000 分、积分 100,000、吉祥值 100,000，`held=0`。

不会清空：

- 商品目录
- 宝箱模板与掉落
- 对对碰规则/牌桌/外观预设
- 资格策略、风控规则
- 优惠券、活动、公告
- 用户账号

---

## 11. 一页纸链路总结

```text
商品
  products
    id / title / cover_url / cost_amount_minor / admin_json
        │
        │ 奖品选择器把 productId 写入 prize.sku_id
        ▼
赏池
  吉祥赏：gashapon_pools + gashapon_prizes + gashapon_prize_counters + gashapon_buckets + gashapon_order_buckets
  无限赏：infinite_pools + infinite_prizes (+ groups) + box_templates + box_drop_items
  对对碰：match_pools + match_prizes + match_sessions + match_rounds
        │
        ▼
购买
  gateway -> trade-rpc -> assets-rpc Hold
        │
        ▼
抽奖/牌局
  吉祥赏：Reserve -> Draw -> prize_counter / awards / outbox
  无限赏：Draw -> awards / box warehouse / outbox
  对对碰：StartSession -> destiny -> pair -> complete -> settle
        │
        ▼
发奖
  gacha worker
    cash/points -> assets-rpc Credit -> wallet_accounts / wallet_ledgers
    goods       -> user_warehouse_items
    box         -> user_warehouse_items(item_type=2)
        │
        ▼
吉仓
  user_warehouse_items
    ├─ 商品：status=1 在吉仓
    └─ 宝箱：status=1，可 open
          └─ box_open_records -> 新商品入吉仓
```

---

## 12. 相关文件索引

| 内容 | 文件 |
|---|---|
| 建库/建表 | `script/sqls/00_databases.sql` - `script/sqls/20_pool_history.sql` |
| 商品目录 schema | `script/sqls/08_catalog.sql` |
| 三玩法 schema | `script/sqls/04_gacha.sql` |
| 对对碰后台 schema | `script/sqls/18_match_admin.sql` |
| 钱包/支付 schema | `script/sqls/02_assets.sql` |
| 交易订单 schema | `script/sqls/03_trade.sql` |
| proto | `pkg/proto/gacha.proto`、`infinite.proto`、`match.proto`、`trade.proto`、`assets.proto`、`catalog.proto` |
| 后台路由 | `apps/admin-gateway/internal/handler/routes.go` |
| C 端路由 | `apps/gateway/internal/handler/routes.go` |
| 商品后台逻辑 | `apps/admin-gateway/internal/logic/catalog/adminProductLogic.go` |
| 吉祥赏存储/抽奖 | `apps/gacha/internal/store/pool.go`、`draw.go`、`order.go` |
| 无限赏存储/抽奖 | `apps/gacha/internal/infinite/store.go` |
| 对对碰存储/牌局 | `apps/gacha/internal/match/store.go` |
| 对对碰后台 | `apps/gacha/internal/match/admin.go` |
| 吉仓/开箱 | `apps/gacha/internal/store/warehouse.go` |
| 发奖 worker | `apps/gacha/internal/worker/worker.go`、`kafka.go`、`match.go` |
| Kafka outbox | `pkg/utils/kafka/`、`docs/kafka-outbox.md` |
| 交易购买 | `apps/trade/internal/logic/buyLogic.go`、`infinite.go`、`createPaymentLogic.go` |
| 种子/重置 | `test/sql/seed_catalog_products.sql`、`seed_showcase_pools.sql`、`seed_real_match.sql`、`reset_pools.sql` |

---

## 10. 通用玩法会话

### 10.1 `game_sessions`

三种玩法的状态事实源：

```text
gashapon -> game_sessions(mode='gashapon')
infinite -> game_sessions(mode='infinite')
match    -> game_sessions(mode='match')
```

关键字段：

| 字段 | 说明 |
|---|---|
| `tenant_id` / `mode` | 租户与玩法 |
| `request_id` | 业务幂等键，`uk_game_session_request` |
| `user_id` / `pool_id` | 归属 |
| `state` | 玩法状态，状态码见第 8 节 |
| `state_blob` | 玩法快照，`mediumtext` |
| `version` | 乐观锁版本，每次迁移 +1 |
| `created_at` / `updated_at` | 创建/更新时间 |

业务表 `gashapon_orders` / `infinite_orders` / `match_sessions` 继续保存订单、票号、牌局和结算明细；状态读路径使用 `COALESCE(gs.state, 业务表状态)` 兼容历史。

### 10.2 `game_session_transitions`

状态迁移历史：

```text
tenant_id / mode / session_id / request_id
from_state / to_state
event / actor
created_at
```

- `SessionStore.Create` 写 `from_state=-1, event='create'`
- 现有玩法投影迁移写 `event='projection.transition', actor='gacha'`
- 保留 180 天，由 gacha worker 每 6 小时清理

### 10.3 后台状态中心

```text
GET  /console/v2/api/gacha/sessions
GET  /console/v2/api/gacha/sessions/:sessionId/transitions
POST /console/v2/api/gacha/sessions/:sessionId/actions
POST /console/v2/api/gacha/sessions/:sessionId/resync
GET  /console/v2/api/gacha/session-modes
```

支持：

- 按玩法/状态/请求 ID/用户/赏池筛选
- 卡单筛选：`stuckOnly` + `stuckMinutes`
- 释放未支付吉祥赏订单、跳过对对碰会话
- 前向同步投影

### 10.4 自动过期

```text
吉祥赏 RESERVED 未支付且 expire_at 到期 -> EXPIRED，释放桶容量
对对碰非终态且 24 小时未更新          -> EXPIRED，记录同步标记过期
吉仓盒子到期                          -> EXPIRED
```

已支付订单不会自动过期，退款走人工流程。

### 10.5 排障 SQL

```sql
-- 会话状态
SELECT id, mode, request_id, user_id, pool_id, state, version, updated_at
FROM gacha_play.game_sessions
WHERE tenant_id=1 AND mode='<mode>' AND request_id='<request_id>';

-- 迁移历史
SELECT from_state, to_state, event, actor, created_at
FROM gacha_play.game_session_transitions
WHERE tenant_id=1 AND mode='<mode>' AND request_id='<request_id>'
ORDER BY id;

-- 对对碰卡单（终态 3=COMPLETED / 4=EXPIRED）
SELECT id, mode, request_id, state, updated_at
FROM gacha_play.game_sessions
WHERE tenant_id=1 AND mode='match' AND state NOT IN (3,4)
  AND updated_at < NOW()-INTERVAL 30 MINUTE
ORDER BY updated_at;

-- 吉祥赏/无限赏卡单（终态 4-9）
SELECT id, mode, request_id, state, updated_at
FROM gacha_play.game_sessions
WHERE tenant_id=1 AND mode IN ('gashapon','infinite') AND state < 4
  AND updated_at < NOW()-INTERVAL 30 MINUTE
ORDER BY updated_at;
```

---

如果后续要扩展，优先按这个顺序改：

1. 先改 SQL（表/字段/约束）；
2. 再改 proto（字段/枚举/RPC）；
3. 再改 gacha/admin-gateway/gateway 的 mapper；
4. 再改后台表单；
5. 最后改小程序展示和 seed；
6. 每一步都跑 `go build ./...`、后台 `type-check`、小程序 `type-check + build:mp-weixin`。
