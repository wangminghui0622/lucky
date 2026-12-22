# docs 文档索引

本目录覆盖 Lucky 的架构、玩法、状态机、数据库、Kafka、运维和排障。

## 推荐阅读顺序

### 新接手项目

```text
1. ../README.md                 项目目标、服务、构建
2. architecture.md              服务边界、数据边界、主链路
3. play-details.md              三个玩法的表、字段、流程和接口
4. state-machine.md             订单/会话状态机、状态中心、GameEngine
5. operations.md                部署、健康检查、清理、并发回归
```

### 排查线上问题

```text
1. operations.md                进程、健康检查、日志、告警
2. play-details.md 第 9/10 节    排障 SQL、game_sessions、卡单
3. state-machine.md             状态迁移历史和补偿动作
4. kafka-outbox.md              发奖事件、DLQ、重放
```

### 接新玩法

```text
1. state-machine.md             状态机、SessionStore、GameEngine
2. new-mode-port-plan.md        新玩法迁移顺序和满车赏设计
3. play-details.md              现有玩法的表结构和接入方式
```

## 文档清单

| 文档 | 内容 | 状态 |
|---|---|---|
| [architecture.md](architecture.md) | 服务边界、数据边界、支付/库存/Outbox 主链路 | 当前 |
| [play-details.md](play-details.md) | 三种玩法的表、字段、流程、接口、状态字典、排障 SQL | 当前 |
| [state-machine.md](state-machine.md) | 交易/订单/会话状态机、`game_sessions`、状态中心、GameEngine | 当前 |
| [kernel-saga.md](kernel-saga.md) | 统一状态内核、通用 SAGA 编排与补偿、GORM 保留方案与迁移路线 | 当前 |
| [operations.md](operations.md) | 部署、健康检查、自动过期、并发回归 | 当前 |
| [kafka-outbox.md](kafka-outbox.md) | Outbox、Kafka、消费、DLQ、重放 | 当前 |
| [service-flow.md](service-flow.md) | 核心服务流转图 | 当前 |
| [new-mode-port-plan.md](new-mode-port-plan.md) | 新玩法接入顺序和满车赏设计 | 规划 |
| [design-plan.md](design-plan.md) | 最初设计目标和取舍 | 历史设计稿 |
| [吉祥赏购买详细流程.md](吉祥赏购买详细流程.md) | 吉祥赏逐步流程 | 当前 |
| [无限赏购买详细流程.md](无限赏购买详细流程.md) | 无限赏逐步流程 | 当前 |
| [对对碰购买详细流程.md](对对碰购买详细流程.md) | 对对碰逐步流程和吉王 | 当前 |
| [模拟.md](模拟.md) | 2026-12-12 三玩法 30 池清理、并发压测与每池收益 | 当前 |
| `service-flow.html` / `service-flow-core.html` / `service-flow-core.svg` | 可视化流转图 | 可视化，可能滞后于 Markdown |

## 当前关键事实

```text
状态事实源：game_sessions.state
玩法明细：gashapon_orders / infinite_orders / match_sessions
状态历史：game_session_transitions（保留 180 天）
吉王收益：match_king_states / match_king_reigns / match_king_reward_carry
优惠券发奖：marketing-rpc GrantPlayCoupon
自动过期：未支付吉祥赏、空闲对对碰、到期吉仓盒子
后台状态中心：/console/v2/api/gacha/sessions
```

## 约定

1. 代码行为变化时同步更新对应文档，尤其是表字段、状态码、接口和清理策略。
2. `design-plan.md` 是历史设计稿；当前行为以 `architecture.md`、`play-details.md`、`state-machine.md` 为准。
3. `service-flow*.html/svg` 是可视化辅助，以 Markdown 和代码为准。
4. 金额统一 `int64` 分；`request_id` 是业务幂等键。
5. 排障 SQL 都建议带 `tenant_id`。
