# pkg/api_admin

管理控制台 HTTP 契约（前缀 `/console/v2/api`）。

```text
gateway.api
  desc/common.api        公共类型/分页/健康检查
  desc/session.api       控制台会话
  desc/authorization.api 角色/权限
  desc/pool.api          赏池管理
  desc/catalog.api       商品目录
  desc/campaign.api      活动
  desc/eligibility.api   资格策略
  desc/risk.api          风控案件
  desc/promotion.api     营销
  desc/assets.api        支付路由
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
FORCE_GATEWAY_REGENERATE=1 bash script/goctl.sh admin-gateway
```
