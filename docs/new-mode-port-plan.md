# 新玩法接入计划

## 当前基础

以下能力已经完成，可以直接复用：

```text
pkg/utils/statekit                 状态迁移校验
pkg/utils/gamekit                  Engine 契约、SessionStore、迁移历史、玩法元数据
game_sessions                状态事实源
game_session_transitions     状态迁移历史
apps/gacha/internal/engine   现有玩法 Engine 实现
后台状态中心                  会话、卡单、补偿、投影同步
```

新玩法只需要提供：

```text
1. 状态机
2. Engine: Start / Handle / Settle / Snapshot
3. 自己的明细表和后台配置
4. 注册 ModeInfo + Engine
```

## 候选玩法

server_v2 中已有完整实现，可按以下顺序迁移：

| 顺序 | 玩法 | 旧代码 | 复杂度 |
|---|---|---|---|
| 1 | 满车赏 Full Car | `biz/games/box/full_car.go`、`data/games/fullcar/game.go` | 低 |
| 2 | 拼团抽 Group Buy | `biz/games/group_buy/*`、`data/games/group_buy/*` | 中 |
| 3 | 连击链 Combo Chain | `biz/games/combo_chain/*`、`data/games/combo_chain/*` | 中 |
| 4 | 挖宝箱 Dig | 旧 V1 接口与 mini-app `/dig-boxes` | 高 |

建议先做满车赏，因为它只有一个聚合、一个命令、两个状态。

## 满车赏设计

### 状态

```text
1 OPEN       可入座
2 DEPARTED   已发车/已结算
```

状态机：

```text
OPEN -> DEPARTED
```

### 会话快照

```json
{
  "seats": [1001, 0, 0, 0],
  "awards": [
    {"seatIndex": 0, "userId": 1001, "skuId": 0, "tier": 1}
  ]
}
```

### Engine

```text
FullCarEngine
  Start
    - 选择序号最小、有空位且不含当前用户的车
    - 在 game_sessions 创建 OPEN 会话
  Handle("occupy_seat")
    - 指定座位或自动分配空位
    - 校验一人一车一座
    - 写入座次
    - 最后一个座位被占用时结算并迁移到 DEPARTED
  Settle
    - 按奖档和权重抽奖
    - 写发奖记录和 outbox
  Snapshot
    - 返回 game_sessions 快照
```

### 数据

```text
game_sessions(mode='full_car')      状态与座次快照
game_session_transitions            状态迁移历史
full_car_records                    参与记录（可选，先复用 outbox）
full_car_awards                     发奖明细
full_car_pools / config_json        车位数、价格、奖档
```

### 后台

```text
- 玩法注册：gamekit.RegisterMode("full_car", ...)
- 奖池配置：seatCount / priceFen / prizes
- 状态中心自动出现 full_car
```

### 接口

```text
GET  /full-car/:configId
POST /full-car/:configId/buy
GET  /full-car/records
```

与 mini-app 现有 `/full-car` 客户端保持一致。

### 测试

```text
1. 同一用户不能占两个座位
2. 指定座位越界/已占用
3. 自动分配最小空位
4. 最后一座触发结算
5. 并发抢同一座位只有一个成功
6. 结算幂等和投影状态
```

## 后续

满车赏跑通后，按同一模式迁移：

```text
GroupBuyEngine -> ComboChainEngine -> DigEngine
```

每个玩法都应：

```text
- 使用 game_sessions 作为状态事实源
- 使用 gamekit.Engine 契约
- 使用 gamekit.RegisterMode 注册
- 不再复制交易订单状态机
```
