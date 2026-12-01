# apps

后端服务目录。

```text
apps/
  gateway/
  admin-gateway/
  identity/
  catalog/
  base/
  marketing/
  assets/
  trade/
  gacha/
  task/
  ops/
  integration/
```

约定：

```text
1. 服务由 script/goctl.sh 生成骨架
2. 生成文件不手改
3. 业务实现放 apps/<service>/internal
4. 配置统一放 pkg/etcs
5. 通用工具放 pkg/utils
6. 前端在 front/
7. gateway / admin-gateway 只做 HTTP、鉴权、路由和 RPC 调用，不直接连 MySQL/Redis
```

对应关系：

```text
assets       <- assets.proto
gacha        <- gacha.proto + infinite.proto + match.proto
integration  <- integration.proto
```
