# 并发测试

`concurrency.mjs` 用于对网关购买接口发起并发请求。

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

吉祥赏高并发还依赖桶数量：500 并发用 10 个桶时 Reserve 行锁竞争会触发 15s deadline；改成 100 个桶后 500 并发全部通过。生产高并发赏池建议 `bucket_count >= 64`。

1000 并发实测：

```text
吉祥赏 1000 并发（1000 个不同用户）：1000/1000 成功
单用户 500 并发（同一用户、不同 request_id）：500/500 成功
  -> 钱包 available 扣减 50000 分，held=0，无超卖/无重复扣款
无限赏 1000 并发：1000/1000 成功
对对碰 1000 并发：1000/1000 成功
```

对应对端配置：

- MySQL `max_connections = 1000`
- gateway/trade `Timeout = 60000`
- gacha/assets/marketing `Timeout = 30000`
- 高并发赏池 `bucket_count = 100`

单用户高并发钱包优化：

- `Assets.Hold` 从 `SELECT ... FOR UPDATE` + `UPDATE` 改为单条条件 `UPDATE ... WHERE available >= ?`，缩短同一 `wallet_accounts` 行的锁持有时间。
- 500 同用户并发实测从原来的 382 成功/118 超时提升到 500/500 成功。
