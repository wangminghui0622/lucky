# pkg/api_admin

管理控制台 HTTP 契约（前缀 `/console/v2/api`）。

```text
gateway.api
  desc/types.api   请求/响应类型
  desc/routes.api  路由与 handler 声明
```

赏池管理：

```text
POST /console/v2/api/gacha/pools
GET  /console/v2/api/gacha/pools
GET  /console/v2/api/gacha/pools/:poolId
PUT  /console/v2/api/gacha/pools/:poolId
POST /console/v2/api/gacha/pools/:poolId/publish
POST /console/v2/api/gacha/pools/:poolId/retire
POST /console/v2/api/gacha/pools/:poolId/void
```

约定：

```text
金额统一 int64 分
operatorId 从会话取
赏池只在 DRAFT 状态允许编辑
发布后奖品和票数不可变
```

生成：

```bash
bash script/goctl.sh admin-gateway
```

`goctl.sh` 只更新 `apps/admin-gateway/internal/handler/routes.go` 和 `apps/admin-gateway/internal/types/types.go`；handler、logic、config 与 main 由业务代码维护。
