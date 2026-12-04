# test/sql

仅测试环境使用的 SQL。

```text
seed_m1_pool.sql              M1 单池测试数据：10000 票、10 桶、10 个奖品
seed_demo_pool.sql            吉祥赏演示池：5000 票、10 桶、6 LUCKY + 1 SP(300) + 1 C(4700)
seed_catalog_products.sql     真实商品样例：迪士尼毛绒 / 犬夜叉徽章 / 咒术回战徽章
seed_match_admin.sql          对对碰全局规则、牌堆默认数据
seed_real_match.sql           真实对对碰外观池（9 卡面 + 2 卡背）与赏池封面（需先上传图片）
seed_showcase_pools.sql       真实环境 6 个赏池：2 吉祥赏 + 2 无限赏 + 2 对对碰
fix_infinite_grades.sql       无限赏中文赏别、宝箱奖与展示数据修正
migrate_match_table_names.sql 对对碰旧表名统一迁移（幂等，仅旧库需要执行）
migrate_gashapon_prize_image.sql 吉祥赏奖品图片字段迁移（幂等，仅旧库需要执行）
migrate_gashapon_ticket_next.sql 吉祥赏赏池全局票号 ticket_next（旧库需要执行）
migrate_engine_seed.sql        trade/gashapon/infinite 订单 engine_seed 字段（旧库需要执行）
migrate_engine_seed_required.sql engine_seed 改为必填
migrate_drop_gashapon_legacy.sql 删除分桶票号字段和 gashapon_sequences
migrate_prize_counters.sql     吉祥赏普通奖改为 10 个库存分片计数器 + 订单跨桶明细（旧库需要执行）
migrate_outbox_cleanup_index.sql outbox 表增加 created_at 清理索引（旧库需要执行）
migrate_match_buff.sql       对对碰超吉BUFF字段迁移（幂等，仅旧库需要执行）
migrate_match_prize_image.sql 对对碰奖品图片字段迁移（幂等，仅旧库需要执行）
migrate_quote_use_loyalty.sql 报价锁增加“是否使用积分抵扣”标记（仅旧库需要执行）
migrate_payment_metadata.sql  支付单增加业务扩展 JSON 字段（仅旧库需要执行）
migrate_payment_pay_params.sql 支付单增加渠道支付参数 JSON 字段（仅旧库需要执行）
tune_mysql_concurrency.sql    并发压测前持久化 MySQL max_connections
drop_match_unused_tables.sql  删除对对碰未使用的购买意图/擂主分成历史表（仅旧库需要执行）
reset_pools.sql               清空全部赏池、订单、记录（危险操作，先备份）
reset_play_data.sql           重置三玩法游玩数据、吉仓、订单、支付/钱包流水并重置钱包余额（危险操作，先备份）
```

禁止在生产库执行。
