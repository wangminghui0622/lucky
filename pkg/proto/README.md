# pkg/proto

RPC 契约，服务与数据库对应：

```text
identity.proto     identity-rpc      gacha_identity
assets.proto       assets-rpc        gacha_assets
trade.proto        trade-rpc         gacha_trade
base.proto         base-rpc          gacha_base
marketing.proto    marketing-rpc     gacha_marketing
task.proto         task-rpc          gacha_task
catalog.proto      catalog-rpc       gacha_catalog
integration.proto  integration-rpc   gacha_thirdparty
ops.proto          ops-rpc           gacha_ops / gacha_report
```

gacha-rpc 一个进程暴露三套玩法服务：

```text
gacha.proto        Gacha       吉祥赏
infinite.proto     Infinite   无限赏
match.proto        Match      对对碰
```

对应表：

```text
gashapon_*            吉祥赏
infinite_*            无限赏
match_*               对对碰
game_sessions         三种玩法的状态事实源
game_session_transitions  状态迁移历史
```

Gacha 服务同时提供后台状态中心 RPC：

```text
ListAdminGameSessions
ListAdminGameSessionTransitions
ResolveAdminGameSession
ResyncAdminGameSession
ListAdminGameModes
```

约定：

```text
1. 字段以 script/sqls 为准
2. 所有业务表带 tenant_id，RPC 从 metadata x-tenant-id 取租户
3. 金额统一 int64 分
4. request_id 作为业务幂等键
5. 生成文件不手改；业务实现放 apps/<service>/internal
```

核心调用链：

```text
gateway -> trade.Buy
  trade -> base 资格/风控
  trade -> gacha.Reserve（吉祥赏）
  trade -> assets.Hold
  trade -> gacha.Draw
  trade -> assets.CaptureHold
  trade -> assets.ReleaseHold / gacha.Release（失败补偿）

无限赏：trade -> assets 支付 -> gacha.Infinite.Draw
对对碰：trade -> assets 支付 -> gacha.Match.StartSession -> 回合操作 -> 结算
券发奖：gacha worker -> marketing.GrantPlayCoupon
```
