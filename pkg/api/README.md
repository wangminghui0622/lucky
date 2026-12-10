# pkg/api

玩家网关 HTTP 契约。

```text
gateway.api
  desc/types.api   请求/响应类型
  desc/routes.api  路由与 handler 声明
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
count 1..200
支付方式：WALLET / ALIPAY / WECHAT / BANK_CARD
```

生成：

```bash
bash script/goctl.sh gateway
```

`goctl.sh` 只更新 `apps/gateway/internal/handler/routes.go` 和 `apps/gateway/internal/types/types.go`；handler、logic、config 与 main 由业务代码维护。
