// 支付回调并发压测：读取 concurrency.mjs 的结果文件，对每个成功订单并发发送多次回调。
// 用法：node test/load/payment-callbacks.mjs --file test/tmp/concurrency-xxx.json --provider alipay --repeat 2 --concurrency 1000
import fs from 'node:fs'

function arg(name, def) {
  const i = process.argv.indexOf(`--${name}`)
  return i >= 0 && i + 1 < process.argv.length ? process.argv[i + 1] : def
}

const file = arg('file')
const provider = arg('provider', 'alipay')
const repeat = Number(arg('repeat', '2'))
const concurrency = Number(arg('concurrency', '1000'))
const baseURL = arg('url', 'http://192.168.197.128:9310')

if (!file) {
  console.error('missing --file')
  process.exit(1)
}

const payload = JSON.parse(fs.readFileSync(file, 'utf8'))
const orders = (payload.results || []).filter((r) => {
  if (r.status !== 200) return false
  try {
    const body = typeof r.body === 'string' ? JSON.parse(r.body) : r.body
    return body && body.requestId && body.status === 'pending'
  } catch {
    return false
  }
})

const tasks = []
for (const order of orders) {
  const body = typeof order.body === 'string' ? JSON.parse(order.body) : order.body
  const requestId = body.requestId || order.requestID
  for (let i = 0; i < repeat; i++) {
    tasks.push({ requestId, paymentId: body.paymentId || requestId, eventId: `evt-${requestId}` })
  }
}

const started = Date.now()
let cursor = 0
const statuses = {}
const results = []

async function worker() {
  while (true) {
    const i = cursor++
    if (i >= tasks.length) return
    const t = tasks[i]
    try {
      const res = await fetch(`${baseURL}/gacha/api/v1/payment/callback/${provider}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          requestId: t.requestId,
          paymentId: t.paymentId,
          providerEventId: t.eventId,
          payload: JSON.stringify({ mock: true, provider, requestId: t.requestId }),
        }),
      })
      const text = await res.text()
      statuses[res.status] = (statuses[res.status] || 0) + 1
      if (res.status !== 200) results.push({ requestId: t.requestId, status: res.status, body: text })
    } catch (err) {
      statuses.error = (statuses.error || 0) + 1
      results.push({ requestId: t.requestId, status: 'error', body: String(err) })
    }
  }
}

await Promise.all(Array.from({ length: Math.min(concurrency, tasks.length) }, worker))
console.log(JSON.stringify({
  provider,
  orders: orders.length,
  callbacks: tasks.length,
  repeat,
  concurrency,
  durationMs: Date.now() - started,
  statuses,
  failures: results.slice(0, 20),
}, null, 2))
