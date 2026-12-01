# script/sqls

正式建库/建表 SQL，只放 schema。

执行顺序：

```text
00_databases.sql
01_identity.sql
02_assets.sql
03_trade.sql
04_gacha.sql
05_base.sql
06_marketing.sql
07_task.sql
08_catalog.sql
09_integration.sql
10_ops.sql
11_report.sql
```

核心库：

```text
gacha_identity    identity-rpc
gacha_assets      assets-rpc：钱包、hold、支付、回调、退款、outbox
gacha_trade       trade-rpc：订单状态机、状态流水、outbox
gacha_play        gacha-rpc：赏池、分桶库存、票号、订单、参与、中奖、outbox
gacha_base        base-rpc
gacha_marketing   marketing-rpc
gacha_task        task-rpc
gacha_catalog     catalog-rpc
gacha_thirdparty  integration-rpc
gacha_ops         ops-rpc
gacha_report      reporting
```

约定：

```text
1. 不放测试数据、demo 数据、重置脚本
2. 测试 SQL 放 test/sql
3. 金额统一整数分
4. request_id / event_key 作为幂等键
5. 抽奖热路径只写 gacha_play
6. 新表变更按编号追加或修改对应文件
7. 执行前先备份
```
