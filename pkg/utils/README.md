# pkg/utils

后端通用工具统一放在这里。

```text
dbx/        MySQL / gorm 连接
redisx/     Redis 连接
tenantctx/  租户上下文与 gRPC 拦截器
publicid/   对外用户 ID 编解码
numcrypt/   数字 ID 可逆混淆
errorx/     错误码与 HTTP/gRPC 映射
validate/   通用参数校验
idgen/      requestId / 雪花 / 序列
httpx/      JSON 响应、错误输出
outbox/     outbox 读写与 worker 通用逻辑
statekit/   通用状态机内核
gamekit/    玩法会话、迁移历史、GameEngine 契约
```

约定：

```text
1. 不依赖具体业务服务
2. 不引用 apps/ 下的包
3. 服务私有逻辑放 apps/<service>/internal
4. 只有被两个以上服务复用的代码才下沉到 pkg/utils
```

前端：

```text
front/admin/src/utils
front/mini-app/src/utils
```

跨端共享的少量纯函数再放：

```text
front/shared/utils
```
