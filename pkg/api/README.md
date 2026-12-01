# pkg/api

玩家网关 HTTP 契约。

```text
gateway.api
  desc/common.api     公共类型
  desc/identity.api   注册/登录/资料/余额
  desc/gacha.api      赏池/购买/订单/记录
  desc/payment.api    支付回调
```

核心路由：

```text
GET  /gacha/api/v1/pools
GET  /gacha/api/v1/pools/:poolId
POST /gacha/api/v1/buy                 Idempotency-Key 可选
GET  /gacha/api/v1/orders/:requestId
GET  /gacha/api/v1/records
POST /gacha/api/v1/payment/callback/:provider
```

约定：

```text
金额统一 int64 分
userId 从 JWT 取，不接受 body 传入
价格由服务端计算
count 1..100
支付方式：WALLET / ALIPAY / WECHAT / BANK_CARD
```

生成：

```bash
FORCE_GATEWAY_REGENERATE=1 bash script/goctl.sh gateway
```
