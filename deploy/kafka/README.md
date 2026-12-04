# Kafka 4.4.0（KRaft，单节点开发环境）

Kafka 4.x 已移除 ZooKeeper，本目录使用官方 `apache/kafka:4.4.0` 的 KRaft 单节点配置。

> 这是本地开发/测试用配置，不是生产高可用方案。
> 生产至少 3 broker，`replication-factor=3`、`min.insync.replicas=2`。

## 启动

```bash
cd deploy/kafka
docker compose up -d
```

`kafka-init` 会自动创建：

```text
gacha.outbox        6 分区
gacha.outbox.dlq    6 分区
assets.outbox       6 分区
assets.outbox.dlq   6 分区
trade.outbox        6 分区
trade.outbox.dlq    6 分区
```

检查：

```bash
docker compose ps
docker exec lucky-kafka /opt/kafka/bin/kafka-topics.sh \
  --bootstrap-server localhost:9092 --describe --topic gacha.outbox
```

## 服务配置

宿主机启动 gacha / assets / trade：

```powershell
$env:KAFKA_BROKERS="127.0.0.1:29092"
go run ./apps/gacha -f pkg/etcs/gacha-rpc.yaml
go run ./apps/assets -f pkg/etcs/assets-rpc.yaml
go run ./apps/trade -f pkg/etcs/trade-rpc.yaml
```

如果服务跑在 Docker 网络里，把地址改成：

```text
KAFKA_BROKERS=kafka:9092
```

## 查看消息

```bash
# gacha 发奖
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic gacha.outbox \
  --from-beginning

# assets 事件
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic assets.outbox \
  --from-beginning

# trade 事件
docker exec -it lucky-kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic trade.outbox \
  --from-beginning
```

## 消费组

```bash
docker exec -it lucky-kafka /opt/kafka/bin/kafka-consumer-groups.sh \
  --bootstrap-server localhost:9092 \
  --describe \
  --group gacha-outbox-worker
```

重点看：

```text
CURRENT-OFFSET
LOG-END-OFFSET
LAG
```

`LAG` 持续增长说明消费者处理不过来或卡住。

## 停止

```bash
docker compose down
```

保留数据：

```bash
docker compose down
```

删除数据（慎用）：

```bash
docker compose down -v
```
