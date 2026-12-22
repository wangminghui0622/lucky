# 统一内核与通用 SAGA（保留 GORM）

## 1. 结论

可以保留 GORM，不需要切换 sqlc/纯 SQL。GORM 只是持久化层，统一内核和 SAGA 是
领域建模与一致性编排层；两者不冲突。

本次先在旧项目 `lucky` 增加可复用的基础设施，不破坏现有 `game_sessions`、
`statekit`、`gamekit`、五张 outbox 表和现有业务接口：

- `pkg/utils/kernel`：Aggregate / Command / Event / Effect / Decider / Registry + GORM Store + EffectWorker
- `pkg/utils/saga`：GORM 持久化 SAGA Runner + 步骤重试/逆向补偿/租约恢复
- `script/sqls/38_kernel_saga.sql`：`kernel_aggregates`、`kernel_aggregate_events`、
  `kernel_effects`、`saga_instances` 建表脚本（`gacha_play` / `gacha_trade` / `gacha_assets`）

## 2. 统一内核

核心约束：

1. **决策纯函数化**：`kernel.Decider` 只接收当前聚合快照和命令，返回下一状态、事件和
   副作用。业务不再把“状态迁移 + 事件生成”散落在 handler 中。
2. **聚合是状态事实源**：`kernel_aggregates` 保存 `state`、`state_blob`、`version`；
   更新使用 `WHERE id=? AND version=?` 乐观锁。
3. **事务内落事件**：每次 `ExecuteTx` 在同一 GORM 事务内更新聚合、写
   `kernel_aggregate_events`、写 `kernel_effects`，业务表写入也在调用方同一事务内。
4. **统一异步副作用**：需要发奖、通知、补偿的动作通过 `kernel.Effect` 写入
   `kernel_effects`，由 `kernel.EffectWorker` 按租约领取、幂等重试、失败落死信/失败态。
5. **迁移兼容**：旧 `statekit.Machine` 可以直接在 `Decider.Decide` 中调用；也可实现
   `kernel.TransitionValidator` 让 `GormStore` 在落库前统一校验收敛。

示例（伪代码）：

```go
type OrderDecider struct{}

func (d *OrderDecider) AggregateType() string { return "trade.order" }
func (d *OrderDecider) InitialState() int32   { return 0 }

func (d *OrderDecider) Decide(ctx context.Context, agg kernel.Aggregate, cmd kernel.Command) (kernel.Result, error) {
    // 用已有 statekit / 业务规则校验迁移
    // 生成事件和副作用
    return kernel.Result{
        State: nextStatus,
        Blob:  nextBlob,
        Events: []kernel.Event{{Type: "order.paid", Payload: payload}},
        Effects: []kernel.Effect{{Type: "gacha.draw", Payload: payload}},
    }, nil
}
```

### 2.1 统一发件箱（kernel_effects）

旧项目原本有三张 gacha outbox 表以及 assets/trade 的 `outbox_events`。第四阶段起
新事件统一写入 `kernel_effects`：

- `kernel.EnqueueOutboxTx`：在业务同一事务内写入待投递 Kafka 的事件，使用
  `effect_type = outbox.publish`；每个 `tenant_id + event_key` 对应一个占位聚合
  `outbox.event`，复用唯一键保证幂等；
- `kernel.EnqueueOutboxInfoTx`：只落库审计、不投递 Kafka 的信息类事件，使用
  `effect_type = outbox.info`，创建即完成态；
- `kernel_effects.payload` 统一保存 `OutboxEffect`：
  `{source, eventKey, aggregateId, eventType, payload}`；
- `kernel.ClaimOutboxEffects` 使用租约领取 `outbox.publish`，领取不增加业务重试
  次数；`RetryOutboxEffectPublish` 处理 Kafka 投递失败退避；
- `CompleteOutboxEffect` / `RetryOutboxEffectConsume` / `FailOutboxEffect` 由消费者
  回写消费结果；gacha worker 根据 Kafka envelope 的 `store="kernel_effects"` 自动
  选择回写 `kernel_effects`，旧 envelope 继续回写三张旧 outbox 表；
- `pkg/utils/kafka.StartKernelEffectOutboxDispatcher` 只负责把 `kernel_effects`
  投递到 Kafka：gacha 由消费成功后确认，assets/trade 无服务内消费者，Kafka 投递
  成功即确认；超时租约回收保证至少一次投递；
- `CleanupOutboxEffects` 按保留期清理终态投递事件与信息类事件。

旧 outbox 表保留用于排空历史存量，新事件不再写入；Kafka 只做最终传输通道。

## 3. 通用 SAGA

`pkg/utils/saga` 使用 `saga_instances` 表保存每个实例的状态、步骤进度、尝试次数、
租约和步骤间上下文：

```text
1 RUNNING       执行中
2 COMPLETED     正向步骤全部成功
3 COMPENSATING  正在逆向补偿
4 COMPENSATED   补偿完成
5 FAILED        补偿失败/不可恢复
```

使用方式：

```go
registry := saga.NewRegistry()
registry.MustRegister(saga.Definition{
    Type: "trade.external.order",
    Steps: []saga.Step{
        {
            Name:       "reserve_gacha",
            Execute:    func(ctx context.Context, s *saga.Instance) error { ... },
            Compensate: func(ctx context.Context, s *saga.Instance) error { ... },
        },
        {
            Name:       "create_payment",
            Execute:    func(ctx context.Context, s *saga.Instance) error { ... },
            Compensate: func(ctx context.Context, s *saga.Instance) error { ... },
        },
    },
})
runner := saga.NewRunner(db, registry)
inst, _ := runner.Start(ctx, tenantID, "trade.external.order", requestID, payload)
```

特性：

- `Start` 按 `(tenant_id, saga_type, saga_key)` 幂等创建，重复请求返回同一实例；
- `Advance` 通过 `FOR UPDATE SKIP LOCKED` 领取，执行步骤时升级版本并持有租约；
- 步骤失败按指数退避重试；超过 `MaxAttempts` 或返回 `saga.Permanent(err)` 时自动进入补偿；
- 补偿按已完成步骤逆序执行；补偿本身同样支持重试和租约恢复；
- `RunOnce` 可直接接入现有 `worker/recovery.go` 的 ticker，替换各业务各自维护的恢复扫描。

trade 当前已接入的 SAGA 类型（统一定义在 `apps/trade/internal/logic/compensation.go`，
由 `NewTradeSagaRunner` 注册，同步调用与 worker `RunOnce` 共用）：

| SAGA 类型 | 场景 | 步骤 |
|---|---|---|
| `trade.external.expire` | 外部支付失败/关闭后过期 | 释放冻结/报价/库存 → 订单 EXPIRED |
| `trade.wallet.expire` | 钱包/零现金订单过期 | 释放冻结/报价/库存 → 订单 EXPIRED |
| `trade.order.cancel` | 用户取消订单 | 释放冻结/报价/库存 → 订单 CLOSED |
| `trade.order.abort` | 钱包购买失败中止 | 释放冻结/报价/库存 → 订单 FAILED |
| `trade.order.settle` | 钱包/无限赏/外部支付开奖后结算 | 钱包路径先捕获现金/积分冻结（外部支付跳过）→ 核销报价 → 订单 GRANTED |
| `trade.paid.refund` | 已支付但预占/开奖确定失败 | 释放库存 → 渠道退款 → 释放报价 → 订单 REFUNDED/FAILED |

同步路径会立即推进实例；若下游暂时失败，实例保留为待重试状态并返回可重试错误，
由 worker 的 `RunOnce` 按退避继续完成，避免释放和退款被吞掉。
`CancelOrder` 在实例完成前返回 `Unavailable` 提示客户端重试；退款步骤幂等，
依靠 assets 的 `request_id` 去重。

另外，Lucky 两个网关（`gateway` / `admin-gateway`）已统一接入
`pkg/utils/httpcors` 中间件，支持跨域预检和 `Origin` 回显，供内网不同主机/端口的
管理后台、H5 和小程序直接访问。

## 4. 迁移进展

1. **第一阶段（已完成）**：引入 kernel/saga 包、数据库表、测试和文档；
2. **第二阶段（交易链路，已完成首版接入）**：
   - `apps/trade/internal/store/order_decider.go` 定义 `trade.order` 聚合 Decider，复用
     `OrderMachine` 校验迁移并生成 `trade.order.transition` 事件；
   - `Store.Create/Update/MarkPaying/Grant/Fail` 统一走 `kernel.GormStore`：状态迁移由
     内核决策，聚合版本、事件落 `kernel_aggregates` / `kernel_aggregate_events`，
     `orders` 表保留为查询投影；
   - 历史订单首次操作时通过 `EnsureTx` 从当前 `order_status` 平滑初始化聚合，无需停机；
   - `apps/trade/internal/worker/saga_recovery.go` 将外部支付失败/关闭后的释放与关单
     收敛为 `trade.external.expire` SAGA（release_holds → release_quote → release_gacha →
     expire_order），由 `saga.Runner` 重试和恢复；
   - 后续已把钱包过期、用户取消、钱包购买失败中止、开奖后结算、支付后失败退款统一接入同一套
     trade SAGA 定义；`saga.Runner.Get` 支持同步检查实例状态；
3. **第三阶段（玩法链路，已完成首版接入）**：
   - `pkg/utils/gamekit/kernel.go` 新增 `SessionDecider` / `SessionKernel`，把现有
     `statekit.Machine` 适配为 `kernel.Decider`，每个玩法会话对应一个内核聚合：
     `game.session.gashapon` / `game.session.infinite` / `game.session.match`，
     业务键统一使用 `request_id`；
   - `apps/gacha/internal/store/game_session.go`、`apps/gacha/internal/infinite/game_session.go`、
     `apps/gacha/internal/match/game_session.go` 在更新 `game_sessions` 的同一事务内
     写入 `kernel_aggregates` / `kernel_aggregate_events`，事件类型为
     `game.session.transition`；
   - `game_sessions` 继续作为状态事实源和后台状态中心投影，`game_session_transitions`
     与旧接口保持兼容；管理员 `Resync*Session` 修复投影时通过 `SyncStateTx`
     同步内核聚合，支持历史会话补建聚合；
   - 会话迁移校验复用原 `statekit.Machine`，非法迁移由内核拒绝并回滚整个业务事务；
   - `apps/assets/internal/store/machines.go` 新增钱包冻结单
     （`assets.wallet_hold`：HELD→CAPTURED/RELEASED/EXPIRED）与支付单
     （`assets.payment_order`：CREATED/PAYING/PAID/REFUNDING/REFUNDED 等）状态机；
     `Hold` / `ReleaseHold` / `CaptureHold`、`CreatePayment` / `MarkPaymentPaid` / `Refund`
     在同一事务内写内核聚合和事件流，历史记录首次迁移时自动补建聚合；
   - `apps/marketing/internal/store/quote_state.go` 新增营销报价锁
     （`marketing.quote`：OPEN/LOCKED/USED/RELEASED/EXPIRED，支持释放后重新报价）聚合；
     `QuoteCheckout` / `LockQuote` / `CommitQuote` / `ReleaseQuote` 在同一事务内写
     `kernel_aggregates` / `kernel_aggregate_events`；`38_kernel_saga.sql` 同步为
     `gacha_marketing` 创建内核表；
   - `apps/marketing/internal/store/domain_state.go` 补充用户券
     （`marketing.user_coupon`：AVAILABLE/LOCKED/USED/EXPIRED）和活动宝箱资格
     （`marketing.box_entitlement`：AVAILABLE/LOCKED/USED）状态机，报价锁券/核销/释放
     时同步写内核聚合；
   - `kernel.GormStore.EnsureTx` / `ExecuteTx` 改为“普通读 + `ON CONFLICT DO NOTHING`
     + 冲突时当前读”，避免高并发创建不同聚合时因唯一键间隙锁产生死锁；
4. **第四阶段（副作用统一，已完成首版接入）**：
   - 新增 `pkg/utils/kernel/outbox.go` 与 `pkg/utils/kafka/effect_outbox.go`；
   - gashapon / infinite / match 的发奖与状态事件、assets 的钱包/支付事件、trade
     后续事件统一写入 `kernel_effects`；信息类事件写入 `outbox.info` 不投递 Kafka；
   - gacha consumer 支持 `store="kernel_effects"` 与旧 outbox 双读，按消费结果回写
     `kernel_effects` 状态/重试次数；assets/trade worker 同时运行统一发件箱投递与
     旧表存量排空；
   - 保留旧 outbox 表和 `ClaimKafkaOutboxBatch` 等接口，支持平滑升级与历史数据排空；
5. **第五阶段（收尾，待推进）**：删除遗留的重复状态判断和各自维护的 recovery 代码，保留
   `statekit.Machine` 作为 `Decider` 内的合法迁移校验器；存量旧 outbox 清空后可移除旧表
   与旧 dispatcher。

## 5. 兼容原则

- 不替换 GORM，不强制改现有表名/字段名；
- `game_sessions`、`game_session_transitions` 保留，后台状态中心和现有接口继续可用；
- 现有 `statekit.Machine` 状态图不重写，作为内核 Decider 的迁移校验器复用；
- 所有新表都通过 `CREATE TABLE IF NOT EXISTS` / `LIKE` 创建，支持旧库平滑升级。

## 6. 本地验证

建表脚本需在目标环境执行一次 `script/sqls/38_kernel_saga.sql`（会为 `gacha_play`、
`gacha_trade`、`gacha_assets` 创建四张表）。测试依赖本地 MySQL，按库分别设置
`LUCKY_TEST_MYSQL_DSN`：

```powershell
# 玩法内核/投影
$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_play?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./pkg/utils/kernel ./pkg/utils/gamekit ./apps/gacha/internal/store `
  ./apps/gacha/internal/infinite ./apps/gacha/internal/match ./apps/gacha/internal/engine ./apps/gacha/internal/worker

# 交易内核/SAGA/统一内核测试
$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_trade?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./pkg/utils/kernel ./pkg/utils/saga ./apps/trade/internal/store ./apps/trade/internal/logic ./apps/trade/internal/worker

# assets 统一发件箱
$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_assets?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./apps/assets/internal/store
```

## 7. 扩展业务补齐（相对 server_v2 能力对齐）

1. **管理后台仓储订单**：Gacha 新增 `ListAdminWarehouseOrders`，管理后台新增
   `GET /console/v2/api/warehouse-orders` 与仓储订单页面，状态映射为
   1 在库 / 2 已开箱 / 3 已过期 / 4 已发货。
2. **管理后台支付对账**：执行 `script/sqls/39_payment_reconciliation.sql`；
   Assets 新增渠道明细、缺失问题表与对账 RPC，管理后台新增
   `/reconciliation/provider/daily`、`/lines`、`/finalize` 页面与接口。
3. **吉市（玩家交易市场）**：执行 `script/sqls/40_jishi_market.sql`；
   Trade 新增挂售、报价、成交结算、售后退货、后台关闭与报价区间配置；
   Gacha 新增吉仓商品过户 RPC。Gateway 新增 `/gacha/api/v1/trade/*`，
   管理后台新增 `/console/v2/api/jishi/*` 与吉市订单页面，小程序新增
   `pages/trade/*`、`services/trade.ts` 与底部吉市入口。
4. **小程序充值售后**：管理后台退款单表复用为售后申请来源，Gateway 新增
   `GET/POST /gacha/api/v1/user/after-sales`，小程序新增 `pages/after-sales`。
5. **对对碰外观预设**：执行 `script/sqls/41_match_face_presets.sql`；
   Match RPC 新增面画廊/用户面预设/背预设选择接口，Gateway 新增
   `/memory-match/face-gallery`、`face-groups`、`face-presets*`、`back-presets*`，
   小程序新增 `pages/memory-match/face-presets` 与 `face-preset-create`。
6. **支付宝真实充值流程**：Gateway 新增
   `POST /gacha/api/v1/user/recharge/orders` 与
   `GET /gacha/api/v1/user/recharge/orders/:orderNo`，小程序充值页改为创建支付宝支付单、
   打开支付链接并轮询状态，支付成功后通过 Assets `Credit` 幂等到账；支付回调按
   metadata `biz` 路由到充值/对对碰/交易，Assets `GetPayment` 在回调未达时按 request_id
   节流调用渠道查询同步支付状态。`assets-rpc.yaml` 支持 `PAYMENT_MOCK`、`ALIPAY_APP_ID`、
   `ALIPAY_PRIVATE_KEY`、`ALIPAY_PUBLIC_KEY`、`ALIPAY_NOTIFY_URL`、`ALIPAY_MODE`
   等环境变量覆盖，真实支付宝默认生成 `alipay.trade.wap.pay` 签名跳转链接；旧
   `/user/recharge` 仅保留向后兼容。

新增验证命令：

```powershell
$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_assets?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./apps/assets/internal/store -run TestProviderReconciliationFlow -count=1

$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_trade?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./apps/trade/internal/store -run TestMarketListingOfferSettlementAndReturn -count=1

$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_ops?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./apps/ops/internal/logic -run TestUserAfterSaleFlow -count=1

$env:LUCKY_TEST_MYSQL_DSN='root:we7root@tcp(127.0.0.1:3306)/gacha_play?charset=utf8mb4&parseTime=True&loc=UTC'
go test ./apps/gacha/internal/match -run TestMemoryMatchFacePresetsAndBackSelection -count=1
```

阶段五仍保留旧 outbox 存量排空与旧 dispatcher，待生产存量清零并完成进程级联调后再移除；
当前 `gateway`/`admin-gateway` 已支持 CORS，并已在测试服务器 `192.168.197.128` 部署独立
lucky 实例（RPC/HTTP 端口 9410-9421，管理后台 H5 9474，小程序 H5 9475；与同机
`luckybox` 服务端口和数据完全隔离），真实支付渠道与端到端业务验收仍待执行。
