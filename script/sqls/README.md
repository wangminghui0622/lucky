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
12_export_task.sql
13_wallet_reset.sql
14_stored_refunds.sql
15_customer_admin_orders.sql
16_item_flows.sql
17_user_bag.sql
18_match_admin.sql
19_codex.sql
20_pool_history.sql
21_match_real_pools.sql
22_gacha_infinite_product_images.sql
23_match_max_pairs_14.sql
24_match_champion_min_14.sql
25_match_king.sql
26_identity_avatar.sql
27_match_king_config_numbers.sql
28_match_king_state_by_pool.sql
29_gashapon_draw_200.sql
30_risk_amount_200_draws.sql
31_gashapon_json_mediumtext.sql
32_game_sessions.sql
33_game_sessions_backfill.sql
34_game_session_transitions.sql
35_game_session_transitions_created_index.sql
36_drop_legacy_champion_tables.sql
37_index_cleanup.sql
38_kernel_saga.sql
39_payment_reconciliation.sql
40_jishi_market.sql
41_match_face_presets.sql
```

核心库：

```text
gacha_identity    identity-rpc
gacha_assets      assets-rpc：钱包、hold、支付、回调、退款、outbox
gacha_trade       trade-rpc：订单状态机、状态流水、outbox
gacha_play        gacha-rpc：
                    gashapon_*  吉祥赏
                    infinite_*  无限赏
                    match_*     对对碰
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
1. 所有业务表带 tenant_id
2. 一种玩法一批表，不共用玩法表
3. 金额统一整数分
4. request_id / event_key 作为幂等键
5. 玩法 ID 分段：
   吉祥赏 1000001-1999999
   无限赏 2000001-2999999
   对对碰 3000001-3999999
6. 新表变更按编号追加或修改对应文件
7. 执行前先备份
```
