# 运行与安全配置

## 密钥

服务启动所需环境变量统一放在服务器的 `/home/master/workspace/lucky.env`，文件权限为 `600`，不要提交到仓库。

必需变量：

```text
MYSQL_HOST
MYSQL_PORT
MYSQL_USER
MYSQL_PASSWORD
MYSQL_ROOT_PASSWORD
REDIS_HOST
REDIS_PORT
REDIS_PASSWORD
ETCD_ENDPOINTS
KAFKA_BROKERS
JWT_SECRET
INITIAL_ADMIN_PASSWORD
ADMIN_TOKEN
```

网关和管理端不再使用代码内置的 JWT 默认值；`JWT_SECRET` 缺失时服务会直接启动失败。

MySQL 业务连接使用最小权限账号 `lucky_app`，只授予 `gacha_*` 库的 `SELECT/INSERT/UPDATE/DELETE`。

管理端管理员密码单独保存在服务器的 `/home/master/workspace/lucky-admin-credentials.txt`，权限 `600`。

## 启动与重启

全量重启使用：

```bash
/home/master/workspace/restart_all_secure.sh
```

脚本会自动加载 `lucky.env`，按依赖顺序启动：

```text
identity -> assets -> catalog -> base -> gacha -> marketing -> task -> trade -> ops -> gateway -> admin-gateway
```

历史的单服务重启脚本已归档到 `/home/master/workspace/archive/20261207-pre-security/`，不要继续使用，避免旧密钥覆盖当前配置。

## 跨域

两个 REST 网关均已接入 `pkg/utils/httpcors`：

- 自动回显请求 `Origin`，允许携带 Cookie/Authorization；
- 自动应答 `OPTIONS` 预检（204），并放行 `X-Tenant-Id`、`X-Admin-Token`、
  `Idempotency-Key` 等前端自定义请求头；
- 内网其他机器访问管理后台（9374）或 H5（9375）时，可直接跨域调用 9310/9321。

## 图片上传（COS / 本地磁盘）

管理后台 `POST /console/v2/api/upload` 支持腾讯云 COS，环境变量与 server_v2 保持一致：

```text
COS_ENABLED=true
COS_ENDPOINT=https://<bucket>.cos.ap-guangzhou.myqcloud.com
COS_SECRET_ID=...
COS_SECRET_KEY=...
COS_PUBLIC_BASE_URL=https://<bucket>.cos.ap-guangzhou.myqcloud.com   # 可选
COS_DIR=gacha                                                        # 默认目录，可选
```

- `COS_ENABLED=true` 且 endpoint/密钥齐全时上传到 COS，返回公网 URL 和 objectKey；
- 未配置或 `COS_ENABLED=false` 时回退本地 `Upload.Dir`，返回
  `/console/v2/api/uploads/<name>`，兼容旧部署；
- 单文件大小受 `Upload.MaxBytes` 限制（默认 10MB），仅允许图片扩展名。

## 健康检查

脚本：

```text
script/monitor/healthcheck.sh
```

服务器部署路径：

```text
/home/master/workspace/monitor/healthcheck.sh
```

cron 每 2 分钟执行一次，检查：

- 11 个业务进程
- 管理端健康接口
- MySQL / Redis 连通性
- Outbox 投递积压（仅统计需要投递 Kafka 的事件）
- 超过 10 分钟仍处于中间态的订单
- 磁盘使用率

日志：

```text
/home/master/workspace/logs/healthcheck.log
/home/master/workspace/logs/alerts.log
```

设置 `ALERT_WEBHOOK` 后，失败时额外发送 JSON webhook。

## 自动过期与清理

`gacha` worker 每 30 秒处理一次过期数据：

```text
吉祥赏：RESERVED 且未支付、expire_at 到期的订单 -> EXPIRED，并释放桶容量
对对碰：非终态且 24 小时未更新的会话 -> EXPIRED
吉仓：到期的宝箱 -> EXPIRED
```

已支付订单不会自动过期，退款仍走人工流程。

迁移历史 `game_session_transitions` 保留 180 天，由 worker 每 6 小时清理一次。

## 并发回归

并发、超卖、幂等和死锁回归：

```bash
LUCKY_TEST_MYSQL_DSN='user:pass@tcp(127.0.0.1:3306)/gacha_play?charset=utf8mb4&parseTime=True&loc=Local' \
  bash script/test/concurrency.sh
```

脚本会执行 `go vet`、`go test -race -count=3`，并重点跑 5 轮并发用例。

`-race` 需要 Linux + CGO + gcc；Windows 本地默认 `CGO_ENABLED=0` 无法启用竞态检测，发布前应在 Linux CI/测试机执行一次。

## Outbox 投递

业务事务提交后通过 `NotifyOutbox` 唤醒本地 Dispatcher，正常路径无需等待轮询。  
Dispatcher 同时保留 5 秒 ticker，用于漏通知、进程崩溃、多实例未收到通知和外部直接写 outbox 的兜底。

## 慢查询

MySQL 已开启：

```text
slow_query_log = ON
long_query_time = 1
log_output = FILE
```

配置通过 `SET PERSIST` 写入，重启后仍然生效。

查看当前日志文件：

```bash
docker exec gacha-infra_mysql.1.l523be6msqq2up2nxted0k2mv \
  mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "SHOW VARIABLES LIKE 'slow_query_log_file';"
```

查看最近慢 SQL：

```bash
docker exec gacha-infra_mysql.1.l523be6msqq2up2nxted0k2mv \
  sh -c 'tail -n 100 /var/lib/mysql/*-slow.log'
```

## 索引

已补充：

- `gacha_trade.orders (order_status, updated_at)`
- `gacha_trade.orders (tenant_id, mode, payment_status, order_status, pool_id, amount_fen)`
- `gacha_play.gashapon_outbox_events (status, next_at, tenant_id)`
- `gacha_play.infinite_outbox_events (status, next_at, tenant_id)`
- `gacha_play.match_outbox_events (status, next_at, tenant_id)`
- `gacha_play.match_sessions (tenant_id, pool_id, purchased_rounds)`
- `gacha_ops.admin_item_flows / admin_recharge_orders / admin_refund_orders / admin_shipment_orders (tenant_id, created_at, id)`
- `gacha_ops.reporting_metric_bucket` 的维度查询索引
- `gacha_base.risk_decision_logs (tenant_id, id)`
- `gacha_base.risk_cases (tenant_id, created_at, case_no)`
- `gacha_marketing.coupon_ledger (tenant_id, id)`

后续根据慢查询日志和真实数据量继续评估，不建议在数据量很小时继续堆索引。

## 仍未基础设施化的部分

- Redis 仍使用容器启动参数中的密码，轮换需要更新 Docker Swarm 服务。
- MySQL root 密码仍由容器环境变量提供，业务进程已不再使用 root。
- MySQL/Redis/Kafka/etcd 端口仍由 Docker 暴露在宿主机所有网卡。
- 服务间 TLS 尚未启用。

以上属于基础设施层改造，需要维护窗口和证书/密钥管理方案。
