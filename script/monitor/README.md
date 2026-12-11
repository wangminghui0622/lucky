# healthcheck.sh

统一健康检查脚本，建议由 cron 每 2 分钟执行一次。

## 检查内容

- 11 个业务进程是否存活
- `admin-gateway` 的 `/console/v2/api/health`
- MySQL 连接
- Redis 连接
- Outbox 投递积压（只统计需要投递 Kafka 的事件）
- 超过 10 分钟仍处于中间态的订单
- 卡住的玩法会话：吉祥赏 RESERVED 超过 30 分钟、对对碰非终态超过 26 小时
- `/home` 磁盘使用率（达到 90% 告警）

## 环境变量

默认读取 `/home/master/workspace/lucky.env`，支持覆盖：

```text
LUCKY_BASE
LUCKY_ENV_FILE
LUCKY_HEALTH_LOG
LUCKY_ALERT_LOG
MYSQL_CONTAINER
REDIS_CONTAINER
ALERT_WEBHOOK
```

MySQL/Redis 容器默认通过 Docker Swarm service label 自动发现。

## 日志

```text
/home/master/workspace/logs/healthcheck.log
/home/master/workspace/logs/alerts.log
```

配置 `ALERT_WEBHOOK` 后，失败时会额外 POST 一条 JSON 告警。

## cron

```bash
(crontab -l 2>/dev/null | grep -v 'monitor/healthcheck.sh'; \
 echo '*/2 * * * * /home/master/workspace/monitor/healthcheck.sh >/dev/null 2>&1') | crontab -
```
