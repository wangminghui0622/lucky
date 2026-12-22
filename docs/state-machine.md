# 状态机与玩法接入

> 统一内核与通用 SAGA 的落地及迁移进展见 [kernel-saga.md](kernel-saga.md)。
> 本文保留现有 `statekit` / `gamekit` / `game_sessions` 状态机的实现说明。

现有玩法仍复用轻量状态机：

```text
pkg/utils/statekit
  ├─ State
  ├─ Transition
  ├─ Machine
  └─ Can / Allowed / IsTerminal / Validate
```

状态机只负责“迁移是否合法”，数据库事务、幂等和 side effect 仍由业务层负责。
交易订单与三玩法会话已在同一事务内同步写入统一内核聚合与事件流，见
[kernel-saga.md](kernel-saga.md)；`game_sessions` 仍是状态事实源和后台状态中心投影。

## 1. 交易订单状态机

代码：`apps/trade/internal/store/order_machine.go`

```text
0 CREATED
1 RESERVED
2 PAYING
3 PAID
4 DRAWN
5 GRANTED
6 CLOSED
7 EXPIRED
8 REFUNDED
9 FAILED
```

主链路：

```text
CREATED -> RESERVED -> PAYING -> DRAWN -> GRANTED
```

钱包直购允许：

```text
CREATED -> GRANTED
```

异常分支：

```text
任意未终结状态 -> FAILED / CLOSED / EXPIRED
PAYING / PAID / DRAWN / GRANTED -> REFUNDED
FAILED -> CLOSED / REFUNDED
```

约束：

- 所有状态变更必须经过 `OrderMachine`
- `UPDATE orders ... WHERE order_status = from`
- 更新行数不是 1 就是冲突
- 迁移和业务写入在同一个事务
- 不再使用 `order_status >= X` / `< X` 判断业务语义

工具函数：

```go
store.CanTransitionOrder(from, to)
store.IsOrderFinal(status)
store.IsOrderBeforePaying(status)
store.IsOrderBeforeDrawn(status)
store.IsOrderDrawnOrGranted(status)
store.CanCancelOrder(status)
```

## 2. 对对碰会话状态机

代码：`apps/gacha/internal/match/state_machine.go`

```text
0 AWAITING_DESTINY
1 PLAYING
2 SETTLING
3 COMPLETED
4 EXPIRED
5 AWAITING_SECOND_DESTINY
```

迁移：

```text
AWAITING_DESTINY
  -> PLAYING
  -> AWAITING_SECOND_DESTINY
  -> EXPIRED

AWAITING_SECOND_DESTINY
  -> PLAYING
  -> EXPIRED

PLAYING
  -> PLAYING（下一回合）
  -> SETTLING
  -> COMPLETED
  -> EXPIRED

SETTLING -> COMPLETED
```

当前最后一回合会在同一事务内走：

```text
PLAYING -> SETTLING -> COMPLETED
```

`SETTLING` 表示结算已开始；结算失败整个事务回滚，会话仍停留在 `PLAYING`。

## 3. 吉祥赏/无限赏订单状态机

### 吉祥赏

代码：`apps/gacha/internal/store/order_machine.go`

状态字典与交易订单一致，但吉祥赏订单在创建时直接进入 `RESERVED`：

```text
CREATED -> RESERVED
RESERVED -> PAYING / DRAWN / CLOSED / EXPIRED / FAILED / REFUNDED
PAYING -> PAID / DRAWN / CLOSED / EXPIRED / FAILED / REFUNDED
PAID -> DRAWN / GRANTED / CLOSED / EXPIRED / FAILED / REFUNDED
DRAWN -> GRANTED / REFUNDED
GRANTED -> REFUNDED
```

当前主要路径：

```text
RESERVED -> DRAWN
```

`Reserve` 和 `Release`/`Draw` 现在都会校验迁移。

### 无限赏

代码：`apps/gacha/internal/infinite/order_machine.go`

状态字典与吉祥赏一致。无限赏在一次事务内完成开奖：

```text
RESERVED -> DRAWN
```

订单先以 `RESERVED` 落库，开奖结果和发奖记录写完后，再用条件更新迁移到 `DRAWN`；库存不足等异常会让整个事务回滚，不会留下半成品订单。`GRANTED/CLOSED/EXPIRED/REFUNDED/FAILED` 预留给后续异步履约和补偿流程。

## 4. 通用玩法会话表

迁移：`script/sqls/32_game_sessions.sql`

```sql
CREATE TABLE game_sessions (
  id BIGINT AUTO_INCREMENT,
  tenant_id BIGINT NOT NULL,
  mode VARCHAR(32) NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  user_id BIGINT NOT NULL,
  pool_id BIGINT NOT NULL,
  state INT NOT NULL,
  state_blob MEDIUMTEXT NOT NULL,
  version BIGINT NOT NULL DEFAULT 1,
  created_at DATETIME,
  updated_at DATETIME,
  UNIQUE KEY uk_game_session_request (tenant_id, mode, request_id),
  ...
);
```

约定：

- 公共字段只放查询、并发控制、后台展示需要的
- 玩法自己的数据全部放 `state_blob`
- 每迁移一次 `state`，`version + 1`
- `UPDATE ... WHERE id=? AND state=? AND version=?`
- 业务写入和状态迁移在同一个事务

代码：`pkg/utils/gamekit/session.go`

```go
store := gamekit.NewSessionStore(db)
session, err := store.Create(ctx, gamekit.SessionInput{...})
err = store.Transition(ctx, machine, mode, sessionID, from, to, blob, version)
err = store.TransitionTx(ctx, tx, machine, mode, sessionID, from, to, blob, version)
err = store.TransitionTxWithEvent(ctx, tx, machine, mode, sessionID, from, to, blob, version, "draw", "user")
logs, err := store.ListTransitions(ctx, mode, sessionID, 50)
```

### 迁移历史

迁移：`script/sqls/34_game_session_transitions.sql`

每次经 `SessionStore` 成功迁移都会在同一事务写入一条 `game_session_transitions`：

```text
tenant_id / mode / session_id / request_id
from_state / to_state
event / actor
created_at
```

用途：

- 后台订单详情展示状态迁移历史
- 排查卡在中间状态的会话
- 审计人工补偿/后台操作

`SessionStore.Create` 会写入一条 `from_state=-1` 的 `create` 创建历史；投影类玩法（吉祥赏/无限赏/对对碰）在投影状态真正发生迁移时，通过 `gamekit.RecordTransitionTx` 在同一事务补写 `projection.transition` 历史，操作者为 `gacha`。创建投影本身不写历史，创建时间以 `game_sessions.created_at` 为准。

### 后台状态中心

接口（admin-gateway）：

```text
GET /console/v2/api/gacha/sessions
GET /console/v2/api/gacha/sessions/:sessionId/transitions
```

能力：

- 按 `mode` / `state` / `requestId` / `userId` / `poolId` 筛选
- `stuckOnly` + `stuckMinutes` 筛选超时未更新且未到终态的卡单
- 查看单会话的 `game_session_transitions` 迁移历史
- 受限后台补偿：
  - 吉祥赏：仅允许释放未支付且仍为 `RESERVED` 的订单（`release_unpaid`）
  - 对对碰：仅允许跳过未终结会话（`skip_match`）
  - 无限赏：订单已落最终状态，不提供自动补偿
  - 所有补偿都不自动退款，已支付订单必须走人工退款

接口：

```text
POST /console/v2/api/gacha/sessions/:sessionId/actions
body: {"action":"release_unpaid"|"skip_match"}
```

### 投影同步

```text
POST /console/v2/api/gacha/sessions/:sessionId/resync
```

按业务表中的旧状态对 `game_sessions` 做前向修复：

- `game_sessions.state` 是状态事实源
- 旧表状态与投影一致或落后时返回 `changed=false`，不回退
- 旧表状态领先且迁移合法时才推进投影
- 不改变业务状态，仅用于历史数据修复

代码：

```text
apps/gacha/internal/logic/listAdminGameSessionsLogic.go
apps/admin-gateway/internal/logic/gacha/listGameSessionsLogic.go
front/admin/src/views/gacha/GameSessionCenterView.vue
```

各玩法终态登记在 `pkg/utils/gamekit/session.go` 的 `sessionTerminalStates`；新玩法可以在初始化时调用 `gamekit.RegisterTerminalStates(mode, states...)` 登记或覆盖。

### 玩法元数据

新增玩法时调用：

```go
gamekit.RegisterMode(gamekit.ModeInfo{
    Code: "new_mode", NameZH: "新玩法", NameEN: "New mode",
    InitialState: 0,
    TerminalStates: []int32{3, 4},
    States: []gamekit.ModeState{
        {Code: 0, NameZH: "已创建", NameEN: "Created"},
        // ...
    },
})
```

现有三种玩法在 `apps/gacha/internal/modes/modes.go` 注册。后台接口：

```text
GET /console/v2/api/gacha/session-modes
```

管理页会动态加载玩法名称和状态字典；新增玩法只要在后端注册，不需要再改前端状态常量。

现有玩法的状态事实源进度：

```text
infinite:
  game_sessions.state 为状态事实源
  infinite_orders 保存订单明细和兼容状态
  读路径使用 COALESCE(gs.state, o.status)

gashapon:
  game_sessions.state 为状态事实源
  gashapon_orders 保存订单、票号和履约明细
  读路径使用 COALESCE(gs.state, o.status)

match:
  game_sessions.state 为状态事实源
  match_sessions 保存牌局、回合和结算明细
  读路径使用 COALESCE(gs.state, ms.state)
```

`game_sessions` 是三种现有玩法的状态事实源，业务表继续保存订单、票号、牌局和结算明细；状态中心用于统一查看、卡单筛选和补偿，后续新玩法通过 GameEngine 接入。

## 5. 新增玩法的接入方式

后面新增玩法时，不应复制交易订单状态机。

### 共用

- `orders` 订单状态机
- 资格校验 / 风控
- 库存冻结 / 释放
- outbox / Kafka
- 幂等 / 恢复
- 状态日志
- 后台订单与流水

### 每个玩法只实现

```text
1. 玩法状态图
2. Start：创建玩法会话
3. Handle：处理玩法命令
4. Settle：结算
5. Snapshot：保存玩法状态
6. 后台配置结构
```

推荐统一接口：

```go
type GameEngine interface {
    Mode() string
    Machine() *statekit.Machine
    Start(ctx, input) (SessionID, error)
    Handle(ctx, session, command) (Result, error)
    Settle(ctx, session) (Settlement, error)
    Snapshot(session) (json.RawMessage, error)
}
```

### 现有玩法实现

代码：`apps/gacha/internal/engine/engine.go`

```text
GashaponEngine
  Start  = Reserve（预占）
  Handle = draw（开奖）
  Settle = 返回快照

InfiniteEngine
  Start  = Draw（原子开奖，下单+开奖一次完成）
  Handle = 不支持（原子操作）
  Settle = 返回快照

MatchEngine
  Start  = StartSession
  Handle = select_destiny / apply_pair / destiny_draw /
           complete_round / skip
  Settle = 返回快照
```

引擎在 `ServiceContext` 初始化时注册到 `gamekit.Registry`。现有 RPC 链路不受影响，引擎用于后续统一编排和新玩法复用。

## 6. 自动过期

后台 worker 只处理安全的状态，不会自动退款：

```text
吉祥赏 RESERVED 且未支付、expire_at 已到期
  -> EXPIRED，释放桶容量

对对碰非终态且 24 小时未更新
  -> EXPIRED，沿用 SkipMatch 校验和迁移历史

吉仓盒子到期
  -> EXPIRED
```

已支付订单不会自动过期；需要退款时走人工流程。

## 7. 不要纳入状态机的对象

- 吉王：当前吉王 + 任期历史 + 收益进位，属于账本
- 钱包流水：只增不改
- 奖品库存：库存计数器
- 风控案件：独立案件状态机，可单独接入 `statekit`

## 8. 当前进度

- 已完成：`pkg/utils/statekit`
- 已完成：交易订单状态机接入
- 已完成：对对碰会话状态迁移校验
- 已完成：对对碰 `SETTLING` 状态实际使用
- 已完成：吉祥赏订单状态机
- 已完成：无限赏订单状态机
- 已完成：`pkg/utils/gamekit` 玩法注册接口
- 已完成：通用 `game_sessions` 表和 `SessionStore`
- 已完成：会话状态迁移历史 `game_session_transitions`
- 已完成：吉祥赏/无限赏/对对碰写入 `game_sessions` 状态快照
- 已完成：后台状态中心（会话列表、卡单筛选、迁移历史）
- 已完成：受限后台补偿（未支付吉祥赏释放、对对碰跳过）
- 已完成：投影同步/漂移修复
- 已完成：无限赏状态事实源迁到 `game_sessions`
- 已完成：吉祥赏状态事实源迁到 `game_sessions`
- 已完成：对对碰状态事实源迁到 `game_sessions`
- 已完成：玩法元数据注册（玩法/状态字典动态下发）
- 已完成：GameEngine 具体实现（吉祥赏/无限赏/对对碰适配）
- 已完成：投影玩法补写迁移历史
- 已完成：统一内核与事件流（trade 订单、三玩法会话、assets 冻结/支付、marketing 报价/券/资格）
- 已完成：trade 补偿 SAGA（过期、取消、购买中止、支付后失败退款）
- 已完成：发件箱统一到 `kernel_effects`（旧 outbox 表保留排空）
- 已完成：网关 CORS、管理后台可选 COS 上传
- 待完成：新玩法接入
- 待完成：旧 outbox 排空后的重复状态判断/旧表清理
