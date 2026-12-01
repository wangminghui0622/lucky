# script/model

模型统一用 `gen.sh` 生成；生成后运行 `fix_sql_import.py` 补 `database/sql` 导入。

```bash
python script/model/fix_sql_import.py
```

```bash
# 身份
DB=gacha_identity DIR=../../pkg/model_nocache/gacha_identity CACHE=false \
  bash script/model/gen.sh user_users user_phones user_phone_grams user_third_parties

# 资产/支付
DB=gacha_assets DIR=../../pkg/model_nocache/gacha_assets CACHE=false \
  bash script/model/gen.sh wallet_accounts wallet_holds wallet_ledgers \
  payment_orders payment_callbacks refunds outbox_events

# 交易
DB=gacha_trade DIR=../../pkg/model_nocache/gacha_trade CACHE=false \
  bash script/model/gen.sh orders order_state_logs outbox_events

# 抽赏
DB=gacha_play DIR=../../pkg/model_nocache/gacha_play CACHE=false \
  bash script/model/gen.sh gacha_pools gacha_prizes gacha_sequences \
  gacha_orders gacha_participations gacha_records gacha_awards outbox_events

# 营销缓存
DB=gacha_marketing DIR=../../pkg/model/gacha_marketing CACHE=true \
  bash script/model/gen.sh coupon_templates campaigns
```

约定：

```text
1. 新表先加到 schema，再跑生成
2. 生成文件不手改
3. gacha_buckets / gacha_participants 不设主键，热路径用原生 SQL 更新
4. outbox_events 每个库各一份，按库生成到对应包
5. 目录变更时同步 pkg/model 或 pkg/model_nocache
```
