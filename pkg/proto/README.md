# pkg/proto

RPC 契约，服务与数据库一一对应：

```text
identity.proto     identity-rpc      gacha_identity
assets.proto       assets-rpc        gacha_assets
trade.proto        trade-rpc         gacha_trade
gacha.proto        gacha-rpc         gacha_play
base.proto         base-rpc          gacha_base
marketing.proto    marketing-rpc     gacha_marketing
task.proto         task-rpc          gacha_task
catalog.proto      catalog-rpc       gacha_catalog
integration.proto  integration-rpc   gacha_thirdparty
ops.proto          ops-rpc           gacha_ops / gacha_report
```

约定：

```text
1. 字段以 script/sqls 为准
2. 金额统一 int64 分
3. request_id 作为业务幂等键
4. 生成：bash script/goctl.sh <service>
5. 生成文件不手改；业务实现放 apps/<service>/internal
```

核心调用链：

```text
gateway -> trade.Buy
  trade -> gacha.Reserve
  trade -> assets.Hold
  trade -> gacha.Draw
  trade -> assets.CaptureHold
  trade -> assets.ReleaseHold / gacha.Release（失败补偿）
```
