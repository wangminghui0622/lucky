# 并发测试

`concurrency.mjs` 用于对网关购买接口发起并发请求。脚本会自动为每个请求生成 64 位十六进制 `engineSeed`；如果 body 里显式传了 `engineSeed`，则使用 body 的值；`--same-key` 重试会复用同一个 seed。

```bash
# 吉祥赏：10 并发，不同 request_id
node test/load/concurrency.mjs \
  --url http://192.168.197.128:9310 \
  --path /gacha/api/v1/buy \
  --body-file test/load/body-gashapon.json \
  --count 10 --concurrency 10 --user 1000002

# 无限赏
node test/load/concurrency.mjs \
  --url http://192.168.197.128:9310 \
  --path /gacha/api/v1/buy \
  --body-file test/load/body-infinite.json \
  --count 10 --concurrency 10 --user 1000002

# 对对碰
node test/load/concurrency.mjs \
  --url http://192.168.197.128:9310 \
  --path /gacha/api/v1/memory-match/purchase \
  --body-file test/load/body-match.json \
  --count 10 --concurrency 10 --user 1000002

# 同一个 Idempotency-Key 的并发重试
node test/load/concurrency.mjs \
  --url http://192.168.197.128:9310 \
  --path /gacha/api/v1/buy \
  --body-file test/load/body-gashapon.json \
  --count 10 --concurrency 10 --user 1000002 \
  --same-key 11111111-2222-4333-8444-555555555555
```

多用户并发用 `--user-start`（第 i 个请求使用 `user-start + i`）：

```bash
node test/load/concurrency.mjs \
  --url http://192.168.197.128:9310 \
  --path /gacha/api/v1/buy \
  --body-file test/load/body-500b.json \
  --count 500 --concurrency 500 --user-start 9000001
```

```bash
# 外部支付创建（支付宝/微信 Mock）
node test/load/concurrency.mjs \
  --url http://192.168.197.128:9310 \
  --path /gacha/api/v1/buy \
  --body-file test/load/body-external.json \
  --count 1000 --concurrency 1000 --user-start 9000001

# 对上一步结果里的订单并发发回调（同一事件 ID 重放 2~3 次）
node test/load/payment-callbacks.mjs \
  --file test/tmp/concurrency-xxx.json \
  --provider alipay --repeat 2 --concurrency 1000
```

`payment-callbacks.mjs` 读取 `concurrency.mjs` 的结果文件，只对 `status=pending` 的订单发送回调。回调重复投递时可能返回 `409 same payment is still syncing, retry`，表示同一支付单正在发放，渠道重试即可；只要每个订单至少一次回调成功，最终只会生成一笔奖品。

外部支付 1000 并发实测：

```text
支付宝 1000 并发：1000/1000 创建支付单成功
支付宝回调 2000 次（每单 2 次）：1742 次 200 + 258 次 409 锁冲突
  -> 1000 笔支付单 PAID、1000 笔奖品、1000 个订单 GRANTED

微信 1000 并发：1000/1000 创建支付单成功
微信回调 3000 次（每单 3 次）：2987 次 200 + 13 次 409 锁冲突
  -> 1000 笔支付单 PAID、1000 笔奖品、1000 个订单 GRANTED
  -> 每单只有 1 条 external payment granted 状态日志
```

重复回调/轮询补偿：若回调发放失败，gateway 返回非 2xx 让渠道重试；前端短轮询 `GET /gacha/api/v1/orders/:requestId` 也会走主动查单并完成发放。

外部支付创建断点恢复：

```text
手工造 order_status=0 且没有 payment_orders 的订单
  -> 同 request_id 调 /buy
  -> 自动补跑资格/预占/风控/CreatePayment
  -> 订单进入 PAYING
  -> 回调后正常出奖
```

吉祥赏和无限赏（mode=2）都已验证。

压测前确认 MySQL 连接上限：

```bash
mysql -e "SET GLOBAL max_connections=1000;"
```

100 并发实测需要 `max_connections >= 500`，否则会出现 `Too many connections`，客户端触发 circuit breaker。

吉祥赏固定使用 10 个库存桶：`gashapon_buckets` 只做库存预占，正常购买走单桶快路径，桶剩余不足本次连抽时按桶号升序跨桶拆单。创建赏池固定 `bucket_count = 10`。

对应对端配置：

- MySQL `max_connections = 1000`
- gateway/trade `Timeout = 60000`
- gacha/assets/marketing `Timeout = 30000`
- 高并发赏池 `bucket_count = 10`（固定）
- 资格决策日志使用 base 内置批量异步写入，避免每笔购买等待独立提交

单用户高并发钱包优化：

- `Assets.Hold` 从 `SELECT ... FOR UPDATE` + `UPDATE` 改为单条条件 `UPDATE ... WHERE available >= ?`，缩短同一 `wallet_accounts` 行的锁持有时间。
- 500 同用户并发可稳定完成 500/500。

## 三玩法收益压测

```bash
# 创建并发布三种玩法各 10 个赏池
go run ./test/tools/seedpools -addr 192.168.197.128:9316

# 每个赏池 200 次购买；吉祥赏/无限赏含 1 次 200 连；对对碰购买后自动打完并结算
node test/load/profit-load.mjs \
  --url http://192.168.197.128:9310 --secret "$JWT_SECRET" \
  --modes gashapon,infinite,match --purchases 200 --concurrency 50

# 生成每个赏池的收入、商品成本、积分、吉王和净收益报表
node test/load/profit-report.mjs test/tmp/profit_report.tsv
```

压测前用 `reset_for_profit_test.sql` 清空订单/赏池并把钱包重置为现金 5,000,000 分。
高并发下网关可能对部分请求返回 `429 service overloaded`；收益报表按实际成功订单统计。

### 生成接近真实的演示数据

```bash
# 先执行 test/sql/reset_for_realistic_data.sql，并重建 30 个赏池
node test/load/seed-realistic.mjs
```

脚本会注册 24 个测试用户、模拟充值，然后按价格档位生成三玩法购买/对对碰完整对局数据。
