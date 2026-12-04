# script/model

模型统一用 `gen.sh` 生成；生成后运行 `fix_sql_import.py` 补 `database/sql` 导入。

```bash
python script/model/fix_sql_import.py
```

```bash
# 身份
DB=gacha_identity DIR=../../pkg/model_nocache/gacha_identity CACHE=false \
  bash script/model/gen.sh user_users user_phones user_phone_grams user_third_parties \
  user_profiles user_finance_settings user_payment_bindings user_realname_bindings

# 资产/支付
DB=gacha_assets DIR=../../pkg/model_nocache/gacha_assets CACHE=false \
  bash script/model/gen.sh wallet_accounts wallet_holds wallet_ledgers \
  payment_orders payment_callbacks refunds outbox_events

# 交易
DB=gacha_trade DIR=../../pkg/model_nocache/gacha_trade CACHE=false \
  bash script/model/gen.sh orders order_state_logs outbox_events

# 吉祥赏
DB=gacha_play DIR=../../pkg/model_nocache/gashapon CACHE=false \
  bash script/model/gen.sh gashapon_pools gashapon_prizes \
  gashapon_orders gashapon_participations gashapon_records gashapon_awards gashapon_outbox_events

# 无限赏
DB=gacha_play DIR=../../pkg/model_nocache/infinite CACHE=false \
  bash script/model/gen.sh infinite_pools infinite_prizes infinite_orders \
  infinite_records infinite_awards infinite_outbox_events

# 对对碰
DB=gacha_play DIR=../../pkg/model_nocache/match CACHE=false \
  bash script/model/gen.sh match_pools match_prizes match_purchase_intents \
  match_sessions match_rounds match_records match_awards match_settlements \
  match_champion_payouts match_outbox_events
```

约定：

```text
1. 新表先加到 schema，再跑生成
2. 生成文件不手改
3. gashapon_buckets / gashapon_participants / gashapon_prize_counters / gashapon_order_buckets 热路径用原生 SQL，不生成模型
4. outbox 表按玩法各自生成
5. 目录变更时同步 pkg/model 或 pkg/model_nocache
```
