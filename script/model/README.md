# script/model

模型统一用 `gen.sh` 生成。

```bash
# 身份
DB=gacha_identity DIR=../../pkg/model_nocache/gacha_identity CACHE=false \
  bash script/model/gen.sh user_users user_phones user_phone_grams user_third_parties

# 资产/支付
DB=gacha_money DIR=../../pkg/model_nocache/gacha_assets CACHE=false \
  bash script/model/gen.sh wallet_accounts wallet_holds wallet_ledgers payment_orders payment_refunds

# 扭蛋
DB=gacha_play DIR=../../pkg/model_nocache/gacha_play CACHE=false \
  bash script/model/gen.sh gashapon_records gashapon_state

# 营销缓存
DB=gacha_marketing DIR=../../pkg/model/gacha_marketing CACHE=true \
  bash script/model/gen.sh coupon_templates campaigns
```

约定：

```text
1. 不生成 dtm_barrier
2. 新表先加到 schema，再跑生成
3. 生成文件不手改
4. 目录变更时同步 pkg/model 或 pkg/model_nocache
```
