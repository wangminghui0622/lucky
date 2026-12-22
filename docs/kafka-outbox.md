# Kafka Outbox 事件链路

> 适用服务：`gacha-rpc`、`assets-rpc`、`trade-rpc`
>
> Kafka：`apache/kafka:4.4.0`（KRaft，无 ZooKeeper）
>
> Go client：`github.com/IBM/sarama v1.60.1`
>
> 部署文件：`deploy/kafka/docker-compose.yml`

---

## 1. 设计

MySQL 仍然是事实源，Kafka 只负责传输：

```text
业务本地事务
  -> 写业务数据
  -> 同一事务写 outbox

Outbox Dispatcher
  -> Claim outbox
  -> 投递 Kafka
  -> 更新 outbox 状态
```

当前接入（第四阶段起新事件统一写 `kernel_effects`，旧表保留用于排空存量）：

| 服务 | 新发件箱 | 存量 outbox | Kafka | 消费方 |
|---|---|---|---|---|
| gacha-rpc | `kernel_effects` (`outbox.publish` / `outbox.info`) | `gashapon_outbox_events` / `infinite_outbox_events` / `match_outbox_events` | `gacha.outbox` | `gacha-outbox-worker` |
| assets-rpc | `kernel_effects` (`outbox.publish`) | `outbox_events` | `assets.outbox` | 外部消费者（支付/通知/报表） |
| trade-rpc | `kernel_effects` (`outbox.publish`) | `outbox_events` | `trade.outbox` | 外部消费者（订单/对账） |

统一发件箱写入同一业务事务的 `kernel_effects`（`effect_type=outbox.publish`），
payload 为 `kernel.OutboxEffect` 包装；信息类事件写 `outbox.info` 只落库审计。
Kafka envelope 新增 `store="kernel_effects"` 标记，gacha 消费者据此把完成/重试/死信
状态回写 `kernel_effects`；旧消息没有该字段，继续回写旧 outbox 表。
Kafka 只做最终传输通道，投递失败按退避重试，不丢事件。

Dispatcher 的唤醒方式：

```text
业务事务提交
  -> NotifyOutbox（本地 best-effort 通知）
  -> Dispatcher 立即 Claim
  -> 投递 Kafka

5 秒 ticker
  -> 兜底处理漏通知、进程崩溃、其他实例写入、外部直接写 outbox
```

通知只降低延迟，不承担可靠性；可靠性仍由 MySQL outbox、`FOR UPDATE SKIP LOCKED`、PROCESSING 超时回收和 Kafka at-least-once 保证。

---

## 2. Topic

| Topic | 用途 | 分区（开发） |
|---|---|---|
| `gacha.outbox` | 奖品履约事件 | 6 |
| `gacha.outbox.dlq` | 履约死信 | 6 |
| `assets.outbox` | 钱包 / 支付事件 | 6 |
| `assets.outbox.dlq` | assets 非法消息 | 6 |
| `trade.outbox` | 订单事件 | 6 |
| `trade.outbox.dlq` | trade 非法消息 | 6 |

生产建议：

```text
分区数 >= 消费者实例数
replication-factor = 3
min.insync.replicas = 2
retention.ms = 7 天
```

服务启动时 `EnsureTopics` 会幂等创建各自的 topic 和 DLQ topic。

---

## 3. 链路

### 3.1 gacha 发奖

```text
Draw / Infinite Draw / Match settle
  -> 本地事务写奖品 + outbox
  -> Outbox Dispatcher
  -> gacha.outbox
  -> gacha-outbox-worker
  -> 发奖
  -> outbox DONE
```

发奖类型：

- 现金/积分：`assets.Credit`
- 商品/宝箱：写 `user_warehouse_items`
- 券：`marketing.GrantPlayCoupon`
- 吉王收益：`match.king.reward` 入吉祥值钱包

失败：

- 投递失败：只增加 `publish_attempts`，退避重试；
- 业务消费失败：`attempts + 1`，最多 5 次；
- 达到上限：`status=3` 并写 `gacha.outbox.dlq`。

### 3.2 assets / trade 事件

```text
本地事务写业务数据 + outbox
  -> Outbox Dispatcher
  -> assets.outbox / trade.outbox
  -> 标记 DONE
```

assets / trade 当前没有服务内消费者，事件用于支付状态同步、通知、报表、对账等下游系统。
下游消费者必须按 `eventId` / `eventKey` 幂等。

---

## 4. 消息格式

统一 envelope：

```json
{
  "source": "gashapon",
  "eventId": 12345,
  "tenantId": 1,
  "eventKey": "prize.grant:req-1:1",
  "aggregateId": "req-1",
  "eventType": "prize.grant",
  "payload": {
    "RequestID": "req-1",
    "Unit": 1,
    "PrizeIndex": 4
  }
}
```

`source`：

```text
gashapon / infinite / match
assets
trade
```

Kafka key：

```text
tenant_id:aggregate_id
```

Kafka headers：

```text
source
event_type
tenant_id
event_id
```

---

## 5. Outbox 字段

五张 outbox 表都有：

```sql
publish_attempts int NOT NULL DEFAULT 0
```

含义：

```text
attempts          业务消费失败次数（gacha）
publish_attempts  Kafka 投递失败次数
```

状态：

```text
0 PENDING      待投递/待重试
1 PROCESSING   已 Claim 或已投递，等待完成
2 DONE         已完成
3 FAILED       非法消息或业务重试达到上限
```

索引：

```sql
-- gacha 三张表
KEY idx_tenant_type_status_next (tenant_id, event_type, status, next_at)
KEY idx_type_status_next        (event_type, status, next_at)

-- assets / trade
KEY idx_status_next (status, next_at)
```

避免信息类事件和积压数据拖慢扫描；gacha Dispatcher 不按 tenant 分组，直接跨租户批量 Claim。

---

## 6. 重试与恢复

### 6.1 投递失败

```text
Dispatcher 投递失败
  -> publish_attempts + 1
  -> status=0
  -> next_at = now + attempts^2 秒（最大 60 秒）
```

Kafka 恢复后自动继续。

### 6.2 gacha 业务消费失败

```text
attempts + 1
  -> 未达到 5 次：status=0 + next_at
  -> 达到 5 次：status=3 + DLQ
```

消费者先把失败写回 MySQL，再提交 Kafka offset，避免阻塞分区。

### 6.3 进程崩溃

```text
outbox status=1 且 5 分钟未更新
  -> Dispatcher 重置为 status=0
  -> 重新投递
```

at-least-once，消费端必须幂等。

### 6.4 assets / trade 非法消息

```text
payload 不是合法 JSON
  -> 原消息写 DLQ
  -> outbox status=3
```

---

## 7. 代码位置

| 文件 | 作用 |
|---|---|
| `pkg/utils/kafka/config.go` | Kafka 配置、Brokers 解析 |
| `pkg/utils/kafka/kafka.go` | Producer / Consumer Group / EnsureTopics |
| `pkg/utils/kafka/outbox.go` | assets / trade 通用 Outbox Dispatcher |
| `pkg/utils/kafka/notify.go` | outbox 本地唤醒通道 |
| `apps/gacha/internal/store/kafka_outbox.go` | gacha 三张 outbox 的 Claim/重试/完成 |
| `apps/gacha/internal/worker/kafka.go` | gacha Dispatcher、消费者、DLQ |
| `apps/gacha/internal/worker/outbox_ops.go` | gacha 履约重试适配 |
| `apps/assets/internal/worker/outbox.go` | assets outbox 投递 |
| `apps/trade/internal/worker/outbox.go` | trade outbox 投递 |

---

## 8. 配置

三个服务都必填：

```text
KAFKA_BROKERS=127.0.0.1:29092
```

### gacha-rpc

```yaml
Kafka:
  Brokers: "${KAFKA_BROKERS}"
  Topic: gacha.outbox
  DLQTopic: gacha.outbox.dlq
  ConsumerGroup: gacha-outbox-worker
  ClientID: gacha-rpc
  Partitions: 6
  ReplicationFactor: 1
```

### assets-rpc

```yaml
Kafka:
  Brokers: "${KAFKA_BROKERS}"
  Topic: assets.outbox
  DLQTopic: assets.outbox.dlq
  ClientID: assets-rpc
  Partitions: 6
  ReplicationFactor: 1
```

### trade-rpc

```yaml
Kafka:
  Brokers: "${KAFKA_BROKERS}"
  Topic: trade.outbox
  DLQTopic: trade.outbox.dlq
  ClientID: trade-rpc
  Partitions: 6
  ReplicationFactor: 1
```

生产环境把 `ReplicationFactor` 改为 3，并至少部署 3 个 broker。

---

## 9. 运维

### 9.1 gacha 消费积压

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-consumer-groups.sh \
  --bootstrap-server localhost:9092 \
  --describe \
  --group gacha-outbox-worker
```

关注 `LAG`。

### 9.2 查看 assets / trade 事件

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic assets.outbox \
  --from-beginning
```

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic trade.outbox \
  --from-beginning
```

### 9.3 死信与重放

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic gacha.outbox.dlq \
  --from-beginning
```

重放 gacha 死信：

```sql
UPDATE gachapon_outbox_events
SET status=0, attempts=0, next_at=NOW(), last_error=''
WHERE tenant_id=? AND id=?;
```

assets / trade 的 `status=3` 消息可按同样方式重置对应 outbox 行。

---

## 10. 说明

- 当前是单节点 KRaft 开发配置；生产至少 3 broker。
- gacha 的 `draw.completed`、`infinite.draw.completed`、`match.final_settled` 信息类事件只做 DB 清理，不发 Kafka。
- gacha 消费 `prize.grant` / `infinite.prize.grant` / `match.prize.grant` / `match.king.reward`；券奖品在 worker 内调 `marketing-rpc GrantPlayCoupon`。
- `match.champion.payout` 为旧冠军历史事件，已下线并只做安全消费。
- assets / trade 只负责发布，不负责消费；下游系统按 `eventId` / `eventKey` 幂等消费。
