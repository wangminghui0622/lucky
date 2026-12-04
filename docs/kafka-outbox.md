# Kafka Outbox 发奖链路

> 适用服务：`gacha-rpc`
>
> Kafka：`apache/kafka:4.4.0`（KRaft，无 ZooKeeper）
>
> Go client：`github.com/IBM/sarama v1.60.1`
>
> 部署文件：`deploy/kafka/docker-compose.yml`

---

## 1. 为什么加 Kafka

加 Kafka 之前，gacha 的 outbox 是“数据库当队列”：

```text
Draw 本地事务
  -> 写奖品
  -> 写 outbox

gacha worker 每 1 秒扫库
  -> Claim outbox
  -> 调 assets / warehouse 发奖
  -> 更新 outbox
```

问题：

- 所有实例都扫同一张表；
- 发奖和抽奖共用 MySQL；
- 没有真正的消费组分片；
- 积压时只能靠加 worker；
- 失败消息没有独立死信通道。

加 Kafka 后：

```text
Draw 本地事务
  -> 写奖品
  -> 写 outbox（事实源）

Outbox Dispatcher
  -> Claim outbox
  -> 投递 Kafka
  -> 标记 published

Kafka Consumer Group
  -> 消费 gacha.outbox
  -> 发奖
  -> 更新 outbox DONE
  -> 失败写回 outbox 重试
```

**MySQL 仍然是事实源，Kafka 只是传输层。**
即使 Kafka 挂了，outbox 还在，Kafka 恢复后会继续投递。

---

## 2. 总体链路

```text
gacha Draw / Infinite Draw / Match settle
  │
  ├─ 本地事务写业务数据
  └─ 同一事务写 outbox
        │
        ▼
  gashapon_outbox_events
  infinite_outbox_events
  match_outbox_events
        │
        │ Outbox Dispatcher（500ms 批量 Claim）
        ▼
  Kafka topic: gacha.outbox
        │
        │ key = tenant_id:aggregate_id
        ▼
  Consumer Group: gacha-outbox-worker
        │
        ├─ 成功：outbox status=2
        ├─ 业务失败：outbox status=0 + next_at
        └─ 达到上限：outbox status=3 + DLQ
```

---

## 3. 消息格式

统一 envelope：

```json
{
  "source": "gashapon",
  "eventId": 12345,
  "tenantId": 1,
  "eventKey": "prize.grant:req-1:1",
  "aggregateId": "req-1",
  "eventType": "prize.grant",
  "attempts": 0,
  "payload": {
    "RequestID": "req-1",
    "Unit": 1,
    "PrizeIndex": 4
  }
}
```

字段说明：

| 字段 | 说明 |
|---|---|
| `source` | `gashapon` / `infinite` / `match` |
| `eventId` | 对应 outbox 表主键 |
| `tenantId` | 租户 |
| `eventKey` | outbox 幂等键 |
| `aggregateId` | 订单号 / 会话号 |
| `eventType` | `prize.grant` / `infinite.prize.grant` / `match.prize.grant` |
| `attempts` | 业务消费失败次数 |
| `payload` | 原 outbox payload，原样透传 |

Kafka headers：

```text
source
event_type
tenant_id
event_id
```

分区 key：

```text
tenant_id:aggregate_id
```

同一订单/会话的消息进入同一分区，保证局部顺序。

---

## 4. Topic

| Topic | 用途 | 分区 |
|---|---|---|
| `gacha.outbox` | 履约事件 | 6（开发） |
| `gacha.outbox.dlq` | 死信 | 6 |

生产建议：

```text
分区数 >= 消费者实例数
replication-factor = 3
min.insync.replicas = 2
retention.ms = 7 天
```

分区数只能增加不能减少，初始不要太小。

启动时 `EnsureTopics` 会幂等创建主 topic 和 DLQ topic。生产环境把 `ReplicationFactor` 改为 3，并至少部署 3 个 broker。

---

## 5. Outbox 字段

三张 outbox 表新增：

```sql
publish_attempts int NOT NULL DEFAULT 0
```

含义：

```text
attempts          业务消费失败次数
publish_attempts  Kafka 投递失败次数
```

为什么要分开：

- Kafka 短暂不可用时，不应该把业务消息打成死信；
- 业务消费失败才应该计入 `attempts`；
- 投递成功后 `publish_attempts` 清零。

状态：

```text
0 PENDING      待投递/待重试
1 PROCESSING   已 Claim 或已投递，等待消费者完成
2 DONE         已完成
3 FAILED       业务重试达到上限，进入死信
```

三张表同时增加：

```sql
KEY idx_tenant_type_status_next (tenant_id, event_type, status, next_at)
KEY idx_type_status_next        (event_type, status, next_at)
```

避免 `draw.completed` 等状态一直为 PENDING 的信息类事件拖慢履约事件的扫描；Kafka Dispatcher 不按 tenant 分组，直接跨租户批量 Claim。

---

## 6. 失败与重试

### 6.1 Kafka 投递失败

```text
Dispatcher 投递失败
  -> publish_attempts + 1
  -> status=0
  -> next_at = now + backoff
  -> 不进入死信
```

退避：

```text
attempts^2 秒，最大 60 秒
```

Kafka 恢复后自动继续。

### 6.2 业务消费失败

消费者处理失败：

```text
attempts + 1
  -> 未达到 5 次：status=0 + next_at
  -> 达到 5 次：status=3 + DLQ
```

注意：消费者先把失败写回 MySQL，再提交 Kafka offset。
这样不会阻塞分区，后续由 Dispatcher 重新投递。

### 6.3 消费者崩溃

```text
outbox status=1
  -> 5 分钟没有更新
  -> ClaimKafkaOutboxBatch 自动重置为 status=0
  -> 重新投递
```

at-least-once，消费端必须幂等。

### 6.4 幂等键

沿用原有幂等键：

```text
gashapon：grant:<request_id>:<unit>
infinite：infinite-grant:<request_id>:<unit>
match：match-grant:<request_id>:<prize_index>
商品：source_key = <play>:<request_id>:<unit>
```

重复投递不会重复发奖。

---

## 7. 代码位置

| 文件 | 作用 |
|---|---|
| `pkg/utils/kafka/config.go` | Kafka 配置、Brokers 解析 |
| `pkg/utils/kafka/kafka.go` | Producer / Consumer Group / EnsureTopics |
| `apps/gacha/internal/store/kafka_outbox.go` | 三张 outbox 表的通用 Claim/重试/完成 |
| `apps/gacha/internal/worker/kafka.go` | Dispatcher、消息 envelope、消费者 |
| `apps/gacha/internal/worker/outbox_ops.go` | DB / Kafka 两种 outbox 操作适配 |
| `apps/gacha/internal/worker/worker.go` | 启动 Kafka 或 DB 模式 |
| `apps/gacha/internal/worker/match.go` | 对对碰发奖复用 |

---

## 8. 配置

`pkg/etcs/gacha-rpc.yaml`：

```yaml
Kafka:
  Enabled: ${KAFKA_ENABLED}
  Brokers: ${KAFKA_BROKERS}
  Topic: gacha.outbox
  DLQTopic: gacha.outbox.dlq
  ConsumerGroup: gacha-outbox-worker
  ClientID: gacha-rpc
  Partitions: 6
  ReplicationFactor: 1
```

环境变量：

```text
KAFKA_ENABLED=true
KAFKA_BROKERS=127.0.0.1:29092
```

`KAFKA_BROKERS` 使用逗号分隔：

```text
KAFKA_BROKERS=127.0.0.1:29092,127.0.0.1:29093
```

对应 YAML：

```yaml
Kafka:
  Brokers: 127.0.0.1:29092,127.0.0.1:29093
```

### 开关行为

```text
Kafka.Enabled=true   -> Kafka Dispatcher + Consumer Group
Kafka.Enabled=false  -> 原 DB 轮询 worker
```

两种模式共用履约逻辑，不会同时运行，避免重复消费。

---

## 9. 运维

### 9.1 查看消费积压

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-consumer-groups.sh \
  --bootstrap-server localhost:9092 \
  --describe \
  --group gacha-outbox-worker
```

关注：

```text
LAG
```

### 9.2 查看死信

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic gacha.outbox.dlq \
  --from-beginning
```

### 9.3 重放死信

从 DLQ 读出消息后，把对应 outbox 行重置：

```sql
UPDATE gachapon_outbox_events
SET status=0, attempts=0, next_at=NOW(), last_error=''
WHERE tenant_id=? AND id=?;
```

Dispatcher 会重新投递。

### 9.4 监控指标建议

```text
kafka_consumer_lag
outbox_pending_total
outbox_oldest_age_seconds
outbox_dead_total
kafka_publish_failed_total
kafka_consume_failed_total
```

当前版本先以日志和 Kafka 自带工具为主，后续可接 Prometheus。

---

## 10. 迁移步骤

已有库执行：

```sql
source script/sqls/21_kafka_outbox.sql;
```

然后：

```text
1. 启动 Kafka
2. 确认 topic 已创建
3. 设置 KAFKA_ENABLED=true
4. 重启 gacha-rpc
5. 观察 outbox status 和 consumer lag
```

回滚：

```text
KAFKA_ENABLED=false
重启 gacha-rpc
```

未完成的 outbox 会被原 DB worker 继续处理。

---

## 11. 与 server_v2 的对应关系

| server_v2 | lucky |
|---|---|
| `gacha_draw_saga` | `gashapon_orders` / `infinite_orders` / `match_sessions` |
| `SagaRecovery` | outbox Claim + `publish_attempts` / `attempts` |
| Outbox Dispatcher | `apps/gacha/internal/worker/kafka.go` |
| Kafka topic | `gacha.outbox` |
| DLQ | `gacha.outbox.dlq` |
| Consumer Group | `gacha-outbox-worker` |

lucky 目前没有把整个购买状态机迁到 Saga 表；本次只把**发奖 outbox** 升级为 Kafka 传输。
购买主链路仍然是 trade 的本地事务 + 幂等重试。

`assets-rpc` 和 `trade-rpc` 的 outbox 表本次没有接入 Kafka；它们目前不是发奖热路径。后续如果要接支付事件、通知、报表等消费者，可以直接复用 `pkg/utils/kafka`。
