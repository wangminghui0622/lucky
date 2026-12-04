# Lucky 三种赏玩法全链路说明

> 范围：吉祥赏（Gashapon）、无限赏（Infinite）、对对碰（Memory Match）
>
> 链路：创建商品 → 组装赏池 → 用户抽奖/牌局 → 发奖 → 落入吉仓
>
> 代码基线：当前 `lucky` 工作区，SQL 以 `script/sqls/` 为准，接口以 `pkg/proto/` 和 `apps/*/internal/handler/routes.go` 为准。
>
> 最后更新：2026-12-04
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
| 无限赏 | `infinite_pools` | `infinite_prizes`、`infinite_prize_groups`、`box_templates`、`box_drop_items` | 单层奖品权重（KUJI）+ 有限/无限库存；档位仅展示 | 现金/积分进钱包；商品/宝箱进吉仓 |
| 对对碰 | `match_pools` | `match_prizes`、`match_global_rules`、`match_deck_templates`、`match_appearance_presets` | 回合制配对，按最终总碰数命中奖品档位 | 现金/积分进钱包；商品进吉仓 |

一句话理解：

- 吉祥赏是“固定票池 + 10 个分桶库存预占 + 全局连续票号 + 按剩余库存分片/权重开奖”。
- 无限赏是“可无限补货的 KUJI 单层权重奖池 + 宝箱二次开奖”，档位只用于运营展示。
- 对对碰是“先买回合，再玩配对，最后按总碰数结算”。

### 与 server_v2 的算法对齐

当前 lucky 三玩法的开奖内核已按 server_v2 对齐，但保留 lucky 自己的表结构：

- 公共概率引擎：`apps/gacha/internal/drawengine` 是 server_v2 Rust 引擎的 Go 对齐实现，使用相同的 `sha256(seed || pool || version || request_id || counter)` 取随机数、权重/库存选择和 audit hash 结构。
- 引擎种子：`engine_seed` 为 32 字节、64 位十六进制字符串，由客户端生成并随购买请求透传；trade 写入 `gacha_trade.orders.engine_seed`，gacha/infinite 写入各自订单表，开奖时使用客户端种子。缺失或非法直接拒绝，不再回退。
- 吉祥赏：普通奖使用 `REMAINING_TICKETS` 策略；票号使用 `gashapon_pools.ticket_next` 全局连续分配；`gashapon_buckets` 固定 10 个桶，只负责库存预占，尾部按订单跨桶拆单；特殊奖按 server_v2 的 `LAST / MVP / LUCKY`、`stage_order`、阶段阈值和确定性随机用户加权实现。
- 无限赏：对应 server_v2 `KUJI`（宝箱赏/无限）标准引擎直出，使用 `FIXED_WEIGHT` 单层权重；`infinite_prize_groups` 仅保留为展示/运营分组，不参与开奖。
- 对对碰：使用 server_v2 的 `memory-match/v1/round` 种子派生、SHA256 RNG、UNIFORM/DYNAMIC/EXACT 发牌策略和相同的命定/补牌规则。
- 保留差异：lucky 使用独立的 `gashapon_* / infinite_* / match_*` 表；吉祥赏用分桶做库存预占，server_v2 使用账本 CAS；`infinite_prize_groups` 是 lucky 的运营展示层。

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
  ├─ Kafka 模式：Outbox Dispatcher -> gacha.outbox -> Consumer Group
  └─ DB 模式：直接消费三张 outbox 表
       ├─ 现金/积分 -> assets-rpc Credit
       └─ 实物 -> gacha_play.user_warehouse_items
```

设计约束：

- `gateway` / `admin-gateway` 不直连 MySQL/Redis。
- 不使用 DTM、XA/2PC；发奖 outbox 可选 Kafka（`KAFKA_ENABLED=true`）。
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
- 必填：所有购买请求必须携带 64 位十六进制 seed；缺失或非法返回 400，不再从 `request_id` 派生。
- 外部支付：`createPayment` 把 seed 写入 trade 订单，支付回调/查单确认后 Draw 使用同一 seed，不需要前端再次提交。

### 1.7 outbox 清理

gacha worker 内置清理定时器：

- 启动后立即执行一次，之后每 6 小时执行一次。
- 保留期 30 天，按 `created_at` 分批删除（每批 1000 行），避免长事务锁表。
- 删除范围：
  - 信息类事件：`draw.completed`、`infinite.draw.completed`、`match.final_settled`，无论状态，超过 30 天直接删除；
  - 履约类事件：仅删除 `status IN (2,3)`（DONE / FAILED）且超过 30 天的记录；
  - `PENDING` / `PROCESSING` 的 `prize.grant` / `infinite.prize.grant` / `match.prize.grant` 永不删除，避免丢失未完成发奖。
- 三张 outbox 表都增加 `idx_created (created_at)`，迁移脚本：`test/sql/migrate_outbox_cleanup_index.sql`。

### 1.8 Kafka outbox（可选）

`KAFKA_ENABLED=true` 时，gacha 发奖 outbox 走 Kafka：

```text
三张 outbox 表
  -> Outbox Dispatcher（500ms Claim）
  -> Kafka: gacha.outbox
  -> Consumer Group: gacha-outbox-worker
  -> 发奖
```

- Topic：`gacha.outbox`
- 死信：`gacha.outbox.dlq`
- 消息 key：`tenant_id:aggregate_id`
- 投递失败只增加 `publish_attempts`，不影响业务重试次数 `attempts`
- 业务消费失败最多 5 次，之后 `status=3` + DLQ
- `KAFKA_ENABLED=false` 时自动回退到原来的 DB 轮询 worker

详细配置、部署和排障见 [docs/kafka-outbox.md](docs/kafka-outbox.md)。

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

#### 多 SKU 表（完整商品目录预留）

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

### 2.4 重要：`sku_id` 的当前语义

三种玩法的奖品表和吉仓表都有 `sku_id` 字段，但当前实现中：

```text
后台奖品选择器 -> AdminProductItem.productId -> prize.sku_id -> warehouse.sku_id
```

也就是说，**当前 `sku_id` 存的是 `gacha_catalog.products.id`**，不是 `gacha_catalog.skus.id`。

当前抽奖/发奖链路不会在抽奖时回查商品表，而是使用奖品表里保存的：

- `name`
- `image_url`
- `sku_id`

作为快照。这样即使商品后续改名/换图，历史奖品和吉仓记录仍然保持抽奖时的展示。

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
| 券 | 当前未实现履约，worker 会报错并重试 |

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
| `is_prize` | tinyint | 是否中奖，`0=谢谢参与` |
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

普通奖品（`is_prize=1 AND special_kind=0 AND quantity>0`）会按数量生成固定 10 个分片，例如：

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
| `count` | int | 购买票数，1..100 |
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
| `entries_json` | text | 本次结果 JSON 快照 |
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
| `payload` | text | 事件 JSON |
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
```

钱包同步购买时序（风控在 Reserve 拿到金额后执行）：

```text
小程序
  -> gateway POST /buy (Idempotency-Key, engineSeed)
  -> trade-rpc Buy
       1. 写/查 gacha_trade.orders（mode=1，保存 engine_seed）
       2. base-rpc 资格校验 EvaluatePolicy
       3. gacha-rpc Reserve（拿到订单金额）
            -> 单桶足够时只锁一个桶；所有桶都小于连抽数时跨桶拆单
            -> 扣桶 remaining
            -> 写 gashapon_orders(status=1 RESERVED，保存 engine_seed)
       4. base-rpc 风控 RiskEvaluate(amount_fen)
            -> 命中则释放桶预占，订单 FAILED
       5. assets-rpc Hold
            -> wallet_holds(status=1 HELD)
            -> wallet_ledgers(direction=HOLD)
       6. gacha-rpc Draw
            -> 合并分配器从赏池 ticket_next 分配全局连续票号
            -> drawengine(REMAINING_TICKETS, engine_seed)
            -> 占用 prize_counter 分片
            -> 写 participations / participants
            -> 写 records / awards
            -> 写 outbox prize.grant
            -> gashapon_orders(status=4 DRAWN)
       7. assets-rpc CaptureHold
            -> wallet_holds(status=2 CAPTURED)
            -> wallet_ledgers(direction=CAPTURE)
       8. trade-rpc Grant
            -> gacha_trade.orders(order_status=5 GRANTED)
  -> 返回订单、票号、奖品列表
```

> 钱包冻结使用单条条件 `UPDATE wallet_accounts SET available=available-?, held=held+? WHERE ... AND available >= ?`，避免 `SELECT FOR UPDATE` + `UPDATE` 两次持锁。单用户 500 并发实测 500/500 成功。

**代码入口（点击跳转）**

| 步骤 | 代码 |
|---|---|
| 小程序发起购买 | [services/draw.ts:304](front/mini-app/src/services/draw.ts) · [pages/buy/index.vue:128](front/mini-app/src/pages/buy/index.vue) |
| gateway POST /buy | [routes.go:72](apps/gateway/internal/handler/routes.go) · [buyHandler.go:16](apps/gateway/internal/handler/gacha/buyHandler.go) · [buyLogic.go:30](apps/gateway/internal/logic/gacha/buyLogic.go) |
| trade-rpc Buy | [buyLogic.go:32](apps/trade/internal/logic/buyLogic.go) |
| 1. 写/查 gacha_trade.orders | [store.go Get:53](apps/trade/internal/store/store.go) · [store.go Create:71](apps/trade/internal/store/store.go) |
| 2. base-rpc 资格校验 | [evaluatePolicyLogic.go:29](apps/base/internal/logic/evaluatePolicyLogic.go) · [eligibility_facts.go:14](apps/base/internal/logic/eligibility_facts.go) |
| 3. gacha-rpc Reserve | [reserveLogic.go:28](apps/gacha/internal/logic/reserveLogic.go) · [store/order.go:27](apps/gacha/internal/store/order.go) |
| 3a. 选桶、扣桶剩余 | [reserveBucketAt:158](apps/gacha/internal/store/order.go) |
| 3b. 写 gashapon_orders RESERVED | [order.go:103](apps/gacha/internal/store/order.go) |
| 4. base-rpc 风控 | [riskEvaluateLogic.go:31](apps/base/internal/logic/riskEvaluateLogic.go) · [命中释放预占:131](apps/trade/internal/logic/buyLogic.go) |
| 5. assets-rpc Hold | [holdLogic.go:22](apps/assets/internal/logic/holdLogic.go) · [store.go:74](apps/assets/internal/store/store.go) |
| 5a. wallet_holds HELD / wallet_ledgers HOLD | [wallet_holds:119](apps/assets/internal/store/store.go) · [wallet_ledgers:125](apps/assets/internal/store/store.go) |
| 6. gacha-rpc Draw | [drawLogic.go:27](apps/gacha/internal/logic/drawLogic.go) · [store/draw.go:27](apps/gacha/internal/store/draw.go) |
| 6a. 合并分配全局票号 | [ticket_allocator.go](apps/gacha/internal/store/ticket_allocator.go) · [ensureTicketRange](apps/gacha/internal/store/draw.go) |
| 6b. 权重抽奖 / 占用 prize_counter | [drawRegular:221](apps/gacha/internal/store/draw.go) · [pickPrizeV2:313](apps/gacha/internal/store/draw.go) · [claimPrizeCounter:391](apps/gacha/internal/store/draw.go) |
| 6c. participations / records / awards | [participations:114](apps/gacha/internal/store/draw.go) · [records:120](apps/gacha/internal/store/draw.go) · [awards:128](apps/gacha/internal/store/draw.go) |
| 6d. outbox prize.grant / order DRAWN | [outbox:146](apps/gacha/internal/store/draw.go) · [prize.grant:154](apps/gacha/internal/store/draw.go) · [order DRAWN:134](apps/gacha/internal/store/draw.go) |
| 7. assets-rpc CaptureHold | [captureHoldLogic.go:22](apps/assets/internal/logic/captureHoldLogic.go) · [store.go:199](apps/assets/internal/store/store.go) |
| 7a. wallet_holds CAPTURED / wallet_ledgers CAPTURE | [wallet_holds:231](apps/assets/internal/store/store.go) · [wallet_ledgers:237](apps/assets/internal/store/store.go) |
| 8. trade-rpc Grant | [buyLogic.go:178](apps/trade/internal/logic/buyLogic.go) · [store.Grant:96](apps/trade/internal/store/store.go) |
| 8a. orders GRANTED | [order_status=5:102](apps/trade/internal/store/store.go) |
| 返回订单、票号、奖品列表 | [trade response:172](apps/trade/internal/logic/buyLogic.go) · [gateway response:49](apps/gateway/internal/logic/gacha/buyLogic.go) |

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
- 特别赏按 server_v2 实现：
  - `LUCKY`：按 `stage_order` 排序，在累计票号跨过阶段阈值时，从该阶段票号区间内用确定性随机选出票主；剩余 LUCKY 在终局按参与数加权随机；
  - `LAST`：赏池最后一张票被抽走时，发给当前抽奖用户；
  - `MVP`：终局时按 `gashapon_participants.count DESC, user_id ASC` 取第一名。
- 特别赏直接扣 `gashapon_prizes.remaining`。

### 4.5 发奖与吉仓

Draw 事务只写：

- `gashapon_awards`（grant_status=0）
- `gashapon_outbox_events`（event_type=`prize.grant`）

gacha worker 消费 outbox（Kafka 模式走 `gacha.outbox`，否则每秒扫描 DB）：

| prize_kind | 动作 |
|---|---|
| 0 NONE | 无动作，标记完成 |
| 1 CASH | `assets-rpc Credit` 现金钱包 |
| 2 POINTS | `assets-rpc Credit` 积分钱包 |
| 3 COUPON | 当前未实现，worker 报错并重试 |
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

> 与 server_v2 `KUJI` 对齐后，开奖是单层奖品权重，档位权重不参与抽取。档位只用于后台/前台展示分组，组概率按组内奖品权重汇总计算。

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
| `stock_mode` | tinyint | `1=FINITE`、`2=UNLIMITED` |
| `quantity` | int | 总数量，`UNLIMITED=-1` |
| `remaining` | int | 剩余数量，`UNLIMITED=-1` |
| `is_prize` | tinyint | 是否中奖 |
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

-- 无限库存
(stock_mode=2 AND quantity=-1 AND remaining=-1)
-- 有限库存
OR (stock_mode=1 AND quantity>=0 AND remaining>=0 AND remaining<=quantity)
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
| `count` | int | 抽数，1..100 |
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
4. `stock_mode=2` 时强制 `quantity=-1, remaining=-1`；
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
| 3 COUPON | 当前未实现 |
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

1. `stock_mode=2` 的奖品不扣库存。
2. `stock_mode=1` 的奖品扣库存必须条件更新，不能扣成负数。
3. `prize_kind=5` 必须有 `box_template_id`。
4. 宝箱模板必须 `status=1` 才能抽中/开箱。
5. 同一个 `request_id` 只能生成一组 `infinite_awards`。
6. 吉仓宝箱开箱只能成功一次（`box_open_records` 唯一键）。
7. 开奖是 KUJI 单层奖品权重，`infinite_prize_groups.weight` 不参与抽取。

---

## 6. 对对碰（Memory Match）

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
  └─ 1:N match_outbox_events
```

> 旧表 `match_purchase_intents`、`match_champions`、`match_champion_events`、`match_champion_payouts` 已从 schema、数据库和 `pkg/model_nocache/match` 生成文件中删除。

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
| `host_mode_enabled` | tinyint | 播主/擂主模式开关 |
| `host_min_pairs` | int | 成为擂主最低总碰数 |
| `host_share_bps` | int | 擂主分成比例，万分比 |
| `revenue_base` | int | 1=实付金额，2=单抽标价 |
| `ledger_type` | int | 资金流水类型 |
| `status` | tinyint | 1=启用，0=停用 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

唯一键：

```sql
UNIQUE KEY uk_tenant (tenant_id)
```

> 注意：`host_mode_enabled`、`host_min_pairs`、`host_share_bps`、`revenue_base`、`ledger_type` 等字段是后台预留配置，不属于当前玩家规则页展示的对对碰规则；当前引擎也没有擂主/分成结算。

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
| `config_json` | text | 命定/牌堆/外观/擂主/展示配置 |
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
  "buffChanceBps": 10000
}
```

`buffChanceBps` 是超吉BUFF出现概率的万分比：

- `0` = 本局不出现 BUFF 互动
- `10000` = 必出
- 不配置时默认 `10000`，保持旧行为

#### `match_prizes` 对对碰奖品档位

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint | 主键 |
| `tenant_id` | bigint | 租户 ID |
| `pool_id` | bigint | 赏池 ID |
| `prize_index` | int | 奖品序号 |
| `total_pair_count` | int | 总配对数档位 |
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

> 每个档位对应一个总配对数值；结算时按 `total_pair_count` 精确匹配。没有匹配档位时，结算不产生奖品。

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

#### 已删除的旧表

以下表已从 `script/sqls/04_gacha.sql` 和数据库删除：

- `match_purchase_intents`
- `match_champions`
- `match_champion_events`
- `match_champion_payouts`

当前购买流程是：

1. `assets-rpc Hold`
2. `match-rpc StartSession`
3. `assets-rpc CaptureHold`

不经过任何购买意图表。

#### `match_outbox_events`

结构同其他 outbox：

- `event_type='match.prize.grant'`
- `aggregate_id=request_id`
- `status` 0/1/2/3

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
  "priceFen": 100,
  "roundsPerPurchase": 1,
  "maxPairCount": 3,
  "configJson": "{\"coverImage\":\"https://...\",\"tags\":[\"高达\",\"新品\"],\"secondDestinyEnabled\":false,\"deckStrategy\":0}",
  "prizes": [
    {
      "prizeIndex": 1,
      "totalPairCount": 0,
      "name": "谢谢参与",
      "grade": "N",
      "prizeKind": 0,
      "cashFen": 0,
      "pointsAmount": 0,
      "couponTemplateNo": "",
      "skuId": 0
    },
    {
      "prizeIndex": 4,
      "totalPairCount": 3,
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
- 后端强制 `total_pair_count >= 0`；建议控制在 `0..rounds_per_purchase*max_pair_count` 内
- 同一赏池 `total_pair_count` 不能重复
- 同一赏池 `prize_index` 不能重复
- 同一商品 SKU 是否重复由运营规范约束，后端当前不强制去重

#### 当前运行时说明

`match_global_rules`、`match_deck_templates`、`match_appearance_presets` 是后台配置/配置源，但当前牌局引擎还没有把所有字段接入运行时：

- `StartSession` 会把 `match_pools.config_json` 原样快照到 `match_sessions.rules_json`；
- 发牌固定使用 54 张牌、初始 9 张手牌、2 张成碰；
- `pair_probability_mode`、`initial_hand_count`、`pair_size`、`replenish_count` 等全局规则字段目前主要作为后台预留，尚未全部参与发牌；
- `match_deck_templates` 当前不会按模板 ID 参与 `deckForRound`，牌局引擎直接按种子洗 54 张；
- 用户选择的卡面/卡背写入 `match_user_appearances`，牌局外观快照写入 `match_sessions.appearance_json`；
- 擂主/分成相关的旧表 `match_champions` 系列已删除，当前不提供该能力。

### 6.4 购买与会话

入口：

```text
POST /gacha/api/v1/memory-match/quote              # 报价试算
POST /gacha/api/v1/memory-match/purchase           # 余额/支付宝/微信/银行卡购买
GET  /gacha/api/v1/memory-match/payments/:requestId # 外部支付短轮询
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
| 对碰报价/购买/支付状态路由 | [routes.go:155](apps/gateway/internal/handler/routes.go) · [routes.go:161](apps/gateway/internal/handler/routes.go) · [routes.go:167](apps/gateway/internal/handler/routes.go) |
| 对碰报价 | [matchLogic.go:391](apps/gateway/internal/logic/match/matchLogic.go) |
| 对碰购买 | [matchLogic.go:434](apps/gateway/internal/logic/match/matchLogic.go) |
| 外部支付创建 | [matchLogic.go:652](apps/gateway/internal/logic/match/matchLogic.go) · [assets/payment.go:42](apps/assets/internal/store/payment.go) |
| 支付渠道适配 | [provider.go](apps/assets/internal/payment/provider.go) · [alipay.go](apps/assets/internal/payment/alipay.go) · [wechat.go](apps/assets/internal/payment/wechat.go) |
| 支付单落库 | [createPaymentLogic.go:27](apps/assets/internal/logic/createPaymentLogic.go) |
| 回调验签/入账 | [handlePaymentCallbackLogic.go:27](apps/assets/internal/logic/handlePaymentCallbackLogic.go) · [paymentCallbackHandler.go](apps/gateway/internal/handler/payment/paymentCallbackHandler.go) |
| 外部支付状态/确认 | [matchLogic.go:724](apps/gateway/internal/logic/match/matchLogic.go) · [matchLogic.go:804](apps/gateway/internal/logic/match/matchLogic.go) |
| 支付回调分流 | [paymentCallbackLogic.go:30](apps/gateway/internal/logic/payment/paymentCallbackLogic.go) · [matchLogic.go:843](apps/gateway/internal/logic/match/matchLogic.go) |
| 报价试算 | [quoteCheckoutLogic.go:34](apps/marketing/internal/logic/quoteCheckoutLogic.go) |
| 锁定报价/券 | [lockQuoteLogic.go:33](apps/marketing/internal/logic/lockQuoteLogic.go) |
| 释放报价/券 | [releaseQuoteLogic.go:32](apps/marketing/internal/logic/releaseQuoteLogic.go) |
| 提交报价/核销券 | [commitQuoteLogic.go:32](apps/marketing/internal/logic/commitQuoteLogic.go) |
| 小程序报价 | [memoryMatch.ts:29](front/mini-app/src/services/memoryMatch.ts) |
| 小程序购买 | [memoryMatch.ts:41](front/mini-app/src/services/memoryMatch.ts) |
| 购买页优惠交互 | [memory-match/index.vue:370](front/mini-app/src/pages/memory-match/index.vue) · [memory-match/index.vue:473](front/mini-app/src/pages/memory-match/index.vue) |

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

> 重要：`match_champions`、`match_champion_events`、`match_champion_payouts`、`match_purchase_intents` 都不是上面这套玩家规则的一部分，且已从 schema 和数据库删除，详见 11.3。

#### 当前代码实现与规则对齐情况

当前 `apps/gacha/internal/match/store.go` 已实现：

- 9 种图案 × 6 张 = 54 张牌；
- 选择吉祥卡；
- 初始 9 张；
- 初始牌中每出现一张吉祥卡，吉祥数 +1；
- 两张同图案消除，碰数 +1；
- 消除两张吉祥卡时吉祥数 +1；
- 按总碰数精确匹配 `match_prizes.total_pair_count` 结算；
- 结算后商品进吉仓（worker）。

已按规则页对齐：

1. `ApplyPair` 现在调用 `drawOneCard`，消除两张后只补 **1 张**；
2. 卡桌已有 9 张且无牌可碰时，`ApplyDestinyDraw` 会拒绝补牌，`terminal` 直接判定回合结束；
3. `match_sessions` 增加 `buff_active`、`buff_choice`，选择吉祥卡时提交 buff 选择；两张吉祥卡成碰时，buff 激活状态下吉祥数额外 +1；
4. 起手 9 张且无对子时，`createRound` 会直接标记回合可结算，避免死局。

仍然保留的产品扩展：

- 通过 `rounds_per_purchase` 把一局拆成多个回合，最后按总碰数结算；截图规则描述的是单局持续到无法继续，多回合是当前产品的扩展。
- 超吉 buff 出现概率由池配置 `config_json.buffChanceBps` 控制：`0=不出`，`10000=必出`，未配置默认 `10000`。
- `match_global_rules` 里的部分字段（如 `host_*`）仍只是后台预留，不是当前规则。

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
  当前实现只把 match_sessions.state 置为 4 EXPIRED，不自动结算剩余回合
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
   - 写 `match_awards`（grant_status=0）；
   - 写 `match.prize.grant` outbox；
3. 写 `match_settlements`：
   - `total_pair_count`
   - `result_hash=sha256(reward_json)`
   - `reward_json`
   - `status=1`
4. 更新 `match_records`：
   - `total_pair_count`
   - `status=1 COMPLETED`
5. 写 `match.final_settled` outbox。

worker 发奖：

| prize_kind | 动作 |
|---|---|
| 0 NONE | 无动作 |
| 1 CASH | `assets-rpc Credit` 现金 |
| 2 POINTS | `assets-rpc Credit` 积分 |
| 3 COUPON | 当前未实现 |
| 4 GOODS | 写 `user_warehouse_items`，`source_type='match'`，带 `match_prizes.image_url` |
| 5 BOX | 当前未使用 |

发奖完成后：

- `match_awards.grant_status=1`
- `match_settlements.status=1`
- `match_outbox_events.status=2`

### 6.8 关键不变量

1. 一个 `session_id` 只有一个结算行。
2. 一个 `request_id` 只有一条 `match_records`。
3. `match_prizes.total_pair_count` 在赏池内唯一。
4. 结算按总碰数精确匹配，没有匹配档位就不发奖。
5. 牌局中途不能重复完成同一回合。
6. 商品档位使用 `match_prizes.image_url` 展示/入库；发奖 worker 会把它写入吉仓 `image_url`。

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
2. `trade-rpc CreatePayment` 先 `gacha Reserve` 预占库存；
3. `assets-rpc CreatePayment` 创建 `payment_orders`；
4. 返回 `pay_url` / 二维码参数；
5. 渠道回调写 `payment_callbacks`，或前端短轮询查单；
6. 支付确认后 `trade-rpc ConfirmPayment` -> `Gacha.Draw`（吉祥赏）/ `Infinite.Draw`（无限赏）；外部支付是渠道扣款，不存在钱包 CaptureHold；
7. 失败/超时释放库存和钱包冻结。

真实渠道实现：

- 支付宝 `alipay.trade.precreate/query/refund`，RSA2 签名；回调验签校验 `app_id`、`out_trade_no`、`total_amount`。
- 微信支付 v3 `transactions/native`（默认）/`transactions/jsapi`（传 `OpenID` 时），SHA256-RSA 请求签名；回调按平台公钥验签并用 `ApiV3Key` 解密。
- 无限赏外部支付订单固定 `mode=2`，确认后走 `paymentFlow.syncInfinitePaid` -> `Infinite.Draw`；不会误走吉祥赏 `Gacha.Draw`。
- 外部支付创建可恢复：订单处于 `CREATED/RESERVED` 且支付单尚未创建时，同一个 `request_id` 重试会幂等补跑资格/预占/风控/建支付单；只有确定失败才置 `FAILED`，超时等不确定错误保留状态等待重试。
- `POST /gacha/api/v1/payment/callback/:provider` 支持渠道原始表单/JSON，原始 body 与微信验签头透传 assets-rpc。
- 回调与主动查单都会调用同一套幂等发放逻辑；同一 `request_id` 用 Redis 支付同步锁串行化，重复回调等待后直接读回已发放订单。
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
- 支付回调走 `paymentFlow.confirmPaid`：assets 已验签并落库，不再重复查单。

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
| 渠道接口/密钥解析 | [provider.go](apps/assets/internal/payment/provider.go) |
| 支付宝下单/查单/验签/退款 | [alipay.go](apps/assets/internal/payment/alipay.go) |
| 微信下单/查单/验签/解密/退款 | [wechat.go](apps/assets/internal/payment/wechat.go) |
| 回调入账 | [handlePaymentCallbackLogic.go](apps/assets/internal/logic/handlePaymentCallbackLogic.go) |
| 退款 | [refundLogic.go](apps/assets/internal/logic/refundLogic.go) · [payment.go](apps/assets/internal/store/payment.go) |
| 回调入口/渠道 ACK | [paymentCallbackHandler.go](apps/gateway/internal/handler/payment/paymentCallbackHandler.go) |
| 发放幂等/锁 | [external.go](apps/trade/internal/logic/external.go) · [confirmPaymentLogic.go](apps/trade/internal/logic/confirmPaymentLogic.go) |
| 签名/解密单测 | [provider_test.go](apps/assets/internal/payment/provider_test.go) |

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
- 读取 `eligibility_policies` + `eligibility_policy_versions` + `eligibility_policy_rules`
- 只评估 `status=2 PUBLISHED` 且 `current_version` 指向的版本
- 支持表达式子集：
  - `facts.x >= n`、`<=`、`>`、`<`、`==`、`!=`
  - `has(facts.x, "value")`
  - `facts.x in ["a","b"]`
  - `&&` / `||`
- 事实来源：
  - 基础事实：`user_id`、`box_id`、`scene`
  - `user_level`：`gacha_task.task_member.level`
  - `user_tags`：按等级推导，`level>=1` 含 `member`，`level>=3` 含 `vip`
  - `register_days`：`gacha_identity.user_users.created_at` 到当前时间的天数
  - `risk_score`：该用户未结案风控案件的最大风险分（`status IN (1,2)`）
  - `wallet_balance_fen`：`gacha_assets.wallet_accounts.available`
- 场景下多个策略按“任一策略通过即放行”处理，便于标准准入与 VIP 准入并存
- 策略要求的事实不存在时，跳过该策略并记录日志，避免展示策略阻断交易
- 决策写入 `eligibility_decision_logs`，幂等键 `decision_no='d_'+request_id`
- 拒绝时返回 gRPC `Aborted`，交易订单标记失败

> 事实查询失败只影响对应事实，不阻断交易；缺失事实的策略会被跳过并记录日志。  
> 表达式解析是 CEL 常用子集，不是完整 CEL 引擎；暂不支持的表达式同样按“跳过策略”处理。

#### 风控 `RiskEvaluate`

- 入口：`apps/base/internal/logic/riskEvaluateLogic.go`
- 读取 `risk_rules` 中 `scene` 匹配且 `enabled=1` 的规则
- 事实：`amount_fen`、`user_id`、`box_id`
- 支持操作符：`eq`、`neq`、`gte`、`lte`、`in`
- 命中后：
  - 写 `risk_cases`，`case_no='rk_'+request_id`
  - 写 `risk_case_events`，事件类型 `OPENED`
  - `risk_score`：LOW=30、MEDIUM=60、HIGH=90
  - `action=3 CHALLENGE`、`status=1 OPEN`
  - 返回 gRPC `Aborted`，交易释放预占桶并标记失败
- 种子规则：`rule.amount.high`，`amount_fen >= 80000`（¥800）触发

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
EvaluatePolicy
  -> Gacha.Reserve（拿到订单金额）
  -> RiskEvaluate(amount_fen)
  -> Assets.Hold
  -> Gacha.Draw
  -> Assets.CaptureHold
  -> Trade.Grant
```

因此风控命中时，桶预占会被释放，交易订单为 FAILED。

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
| 3 | COUPON | 未实现 |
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

### 10.1 当前真实样例

`test/sql/seed_catalog_products.sql`：

- 16 个商品，ID `800000016` - `800000031`
- 覆盖迪士尼毛绒、咒术回战徽章、犬夜叉徽章

`test/sql/seed_showcase_pools.sql`：

| 玩法 | ID | 名称 | 价格 | 说明 |
|---|---|---|---|---|
| 吉祥赏 | 1000001 | 星黛露的春日花园 | ¥39 | 100 票，10 桶 |
| 吉祥赏 | 1000002 | 犬夜叉·战国徽章 | ¥19 | 120 票，12 桶 |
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

### 10.3 迁移脚本

| 脚本 | 用途 |
|---|---|
| `test/sql/migrate_match_table_names.sql` | 对对碰旧表名统一为 `match_*` |
| `test/sql/migrate_gashapon_prize_image.sql` | 吉祥赏奖品表增加 `image_url` |
| `test/sql/migrate_gashapon_ticket_next.sql` | 吉祥赏赏池增加全局连续票号 `ticket_next` |
| `test/sql/migrate_engine_seed.sql` | trade/gashapon/infinite 订单增加 `engine_seed` |
| `test/sql/migrate_engine_seed_required.sql` | `engine_seed` 改为必填 |
| `test/sql/migrate_drop_gashapon_legacy.sql` | 删除分桶票号字段和 `gashapon_sequences` |
| `test/sql/migrate_prize_counters.sql` | 普通奖改为 10 个库存分片计数器，增加订单跨桶明细 |
| `test/sql/migrate_outbox_cleanup_index.sql` | 三张 outbox 表增加 `created_at` 清理索引 |
| `test/sql/migrate_match_buff.sql` | 对对碰会话增加 `buff_offered` / `buff_active` / `buff_choice` |
| `test/sql/migrate_match_prize_image.sql` | 对对碰奖品增加 `image_url` |
| `test/sql/drop_match_unused_tables.sql` | 删除对对碰未使用的购买意图/擂主分成历史表 |

---

## 11. 当前边界与已知待办

### 11.1 已实现

- 吉祥赏：创建草稿、奖品、库存分片、分桶库存预占、跨桶拆单、全局连续票号、上架、钱包抽奖、发奖、吉仓、记录、操作历史。
- 无限赏：创建草稿、奖品、宝箱模板、宝箱掉落、上架、KUJI 单层权重抽奖、发奖、宝箱入仓、开箱、记录。
- 对对碰：赏池、奖品档位、钱包购买、选择吉祥卡、配对、回合、按总碰数结算、发奖、记录；后台全局规则/牌堆/外观池目前是配置或预留，不是全部已接入引擎。
- 统一 outbox worker：现金/积分入钱包，商品入吉仓。
- engine_seed 已由客户端生成并透传到 trade/gacha/infinite 订单；所有购买请求必须携带 seed，缺失或非法直接拒绝。
- 资格决策日志已改为批量异步落库，避免 1000 并发购买时每笔都在关键路径等待一次独立提交。

### 11.2 当前限制（通用 / 非对对碰规则）

1. **券履约未实现**
   - `prize_kind=3 COUPON` 是三种玩法通用的奖品类型，不是对对碰规则；
   - 三个 worker 都会报 `coupon grant not implemented`；
   - 种子数据没有券奖品；如果配置券，outbox 会重试并最终 FAILED。

2. **吉祥赏后台创建默认桶数为 1**
   - `PlayPoolCreateForm` 提交时固定 `bucketCount: 1`；
   - 当前种子池是 10/12 桶；
   - 如果要创建多桶池，需要改前端表单或直接调 API。

3. **`sku_id` 目前是商品 ID**
   - 见 2.4；
   - 如果以后接入真正的多 SKU，需要统一改造奖品选择器和仓库写入。

4. **无限赏 `infinite_prize_groups` 仅展示**
   - 档位权重不参与开奖；
   - 开奖统一使用 `infinite_prizes.weight` 单层权重（KUJI）；
   - 组概率在查询时按组内奖品权重汇总展示。

### 11.3 对对碰：规则、表、字段要分开看

**当前玩家规则**（见 6.5）：

- 9 种图案 × 6 张 = 54 张；
- 选吉祥卡；
- 初始 9 张，吉祥卡计吉祥数；
- 两两消除增加碰数，补牌；
- 无牌可碰且无法补牌时结束；
- 按总碰数对应奖档结算；
- 赏品即时展示并进入吉仓；
- 超吉 buff：激活后两张吉祥卡完成 1 碰，吉祥数额外 +1。

以下内容**不是对对碰规则**，只是表结构、字段缺口或旧设计：

| 项 | 实际性质 | 当前状态 |
|---|---|---|
| `match_champions` / `match_champion_events` / `match_champion_payouts` | 原擂主/分成预留表 | 已从 schema、数据库和生成模型删除 |
| `match_global_rules.host_mode_enabled` / `host_min_pairs` / `host_share_bps` / `revenue_base` / `ledger_type` | 后台规则字段 | 仍保留；当前引擎没有读取这些字段做擂主/分成 |
| `match_purchase_intents` | 原购买意图表 | 已从 schema、数据库和生成模型删除 |
| `match_prizes.image_url` | 已补齐的字段 | 已加入表、后台、小程序；商品入吉仓带图 |
| `prize_kind=3 COUPON` | 三种玩法通用的奖品类型 | 当前 worker 未实现券履约 |

判断依据（写文档时按代码审计，不是按规则页猜的）：

1. **券履约未实现**
   - `apps/gacha/internal/worker/worker.go:111-112`：吉祥赏 `case 3` 返回 `coupon grant not implemented`
   - `apps/gacha/internal/worker/worker.go:234-235`：无限赏 `case 3` 同上
   - `apps/gacha/internal/worker/match.go:167-168`：对对碰 `case 3` 同上

2. **擂主/分成表已删除**
   - 删除前表定义在 `script/sqls/04_gacha.sql`
   - 删除前全仓库 `apps/` 下搜索 `match_champions` / `match_champion_events` / `match_champion_payouts` 没有 Go 引用
   - 结算只写 `match_awards`、`match_settlements`、`match.prize.grant`（`apps/gacha/internal/match/store.go:592-609`）
   - worker 只更新 `match_settlements.status`（`apps/gacha/internal/worker/match.go:124-126`）
   - 删除脚本：`test/sql/drop_match_unused_tables.sql`

3. **`match_purchase_intents` 已删除**
   - 删除前表定义在 `script/sqls/04_gacha.sql`
   - 删除前全仓库 `apps/` 下没有对该表的引用
   - 真实购买流程是：
     - `apps/gateway/internal/logic/match/matchLogic.go:412` `AssetsRpc.Hold`
     - `:422` `MatchRpc.StartSession`
     - `:434` `AssetsRpc.CaptureHold`
   - 没有任何一步写 `match_purchase_intents`
   - 删除脚本：`test/sql/drop_match_unused_tables.sql`

**当前引擎与规则页的对齐情况**：

1. 规则页：消除两张后从牌堆再拿 **1 张**；
   当前引擎：已改为 `drawOneCard`，消 2 补 1。
2. 规则页：卡桌 9 个位置占满且无牌可碰时，不能再用吉祥数补牌，游戏结束；
   当前引擎：已改为 9 张时拒绝补牌，`terminal` 直接结束回合。
3. 规则页：超吉 buff 激活后，两张吉祥卡完成 1 碰，吉祥数额外 +1；
   当前引擎：已增加 `buff_offered` / `buff_active` / `buff_choice`，按 `config_json.buffChanceBps` 决定是否出现，成碰时额外 +1。
4. 规则页：一局持续到无法继续；
   当前引擎：仍通过 `rounds_per_purchase` 包装成多回合，最后按总碰数结算。这是当前产品的扩展，不是规则页原文。

> 多回合是产品层保留项；补牌、9格、buff 和商品图片均已按规则/展示需要补齐。

---

## 12. 一页纸链路总结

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

## 13. 相关文件索引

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
| 发奖 worker | `apps/gacha/internal/worker/worker.go`、`match.go` |
| 交易购买 | `apps/trade/internal/logic/buyLogic.go`、`infinite.go`、`createPaymentLogic.go` |
| 种子/重置 | `test/sql/seed_catalog_products.sql`、`seed_showcase_pools.sql`、`seed_real_match.sql`、`reset_pools.sql` |

---

如果后续要扩展，优先按这个顺序改：

1. 先改 SQL（表/字段/约束）；
2. 再改 proto（字段/枚举/RPC）；
3. 再改 gacha/admin-gateway/gateway 的 mapper；
4. 再改后台表单；
5. 最后改小程序展示和 seed；
6. 每一步都跑 `go build ./...`、后台 `type-check`、小程序 `type-check + build:mp-weixin`。
