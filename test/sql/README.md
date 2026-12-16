# test/sql

仅测试环境使用的 SQL。

```text
seed_m1_pool.sql              M1 单池测试数据：10000 票、10 桶、10 个奖品
seed_demo_pool.sql            吉祥赏演示池：5000 票、10 桶、6 LUCKY + 1 SP(300) + 1 C(4700)
seed_catalog_products.sql     真实商品样例：迪士尼毛绒 / 犬夜叉徽章 / 咒术回战徽章
seed_match_admin.sql          对对碰全局规则、牌堆默认数据
seed_real_match.sql           真实对对碰外观池（9 卡面 + 2 卡背）与赏池封面（需先上传图片）
seed_showcase_pools.sql       真实环境 6 个赏池：2 吉祥赏 + 2 无限赏 + 2 对对碰
tune_mysql_concurrency.sql    并发压测前持久化 MySQL max_connections
reset_pools.sql               清空全部赏池、订单、记录（危险操作，先备份）
reset_play_data.sql           重置三玩法游玩数据、吉仓、订单、支付/钱包流水并重置钱包余额（危险操作，先备份）
reset_for_profit_test.sql     清空三玩法赏池/订单/吉王/状态机数据，重建固定赏池 ID 区间并重置钱包（危险操作，先备份）
reset_for_realistic_data.sql  清理三玩法/交易/钱包/用户/营销/后台/报表数据，用于重新生成真实演示数据（危险操作，先备份）
```

禁止在生产库执行。
