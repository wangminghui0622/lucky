// 并发购买压测脚本（Node 18+）
// 用法示例：
// node test/load/concurrency.mjs --url http://127.0.0.1:9310 --path /gacha/api/v1/buy \
//   --body '{"poolId":1000001,"count":1,"paymentMethod":"WALLET"}' --count 20 --concurrency 10 --user 1000002
import crypto from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'

function arg(name, fallback) {
  const i = process.argv.indexOf(`--${name}`)
  return i >= 0 ? process.argv[i + 1] : fallback
}

const baseURL = arg('url', 'http://127.0.0.1:9310')
const apiPath = arg('path', '/gacha/api/v1/buy')
const bodyFile = arg('body-file', '')
const body = bodyFile
  ? JSON.parse(fs.readFileSync(bodyFile, 'utf8'))
  : JSON.parse(arg('body', '{"poolId":1000001,"count":1,"paymentMethod":"WALLET"}'))
const total = Number(arg('count', '10'))
const concurrency = Number(arg('concurrency', '10'))
const userID = Number(arg('user', '1000002'))
const userStart = Number(arg('user-start', '0'))
const tenantID = Number(arg('tenant', '1'))
const secret = arg('secret', process.env.JWT_SECRET || '')
if (!secret) {
  console.error('secret is required: pass --secret or set JWT_SECRET')
  process.exit(1)
}
const sameKey = arg('same-key', '')
const bodySeed = typeof body.engineSeed === 'string' ? body.engineSeed : ''
const fixedSeed = bodySeed || crypto.randomBytes(32).toString('hex')

function b64url(input) {
  return Buffer.from(input).toString('base64url')
}

function jwtFor(uid) {
  const now = Math.floor(Date.now() / 1000)
  const header = b64url(JSON.stringify({ alg: 'HS256', typ: 'JWT' }))
  const payload = b64url(JSON.stringify({ uid, tid: tenantID, iat: now, exp: now + 3600 }))
  const sig = crypto.createHmac('sha256', secret).update(`${header}.${payload}`).digest('base64url')
  return `${header}.${payload}.${sig}`
}

const results = []
let next = 0

async function worker() {
  while (true) {
    const index = next++
    if (index >= total) return
    const requestID = sameKey || crypto.randomUUID()
    const uid = userStart > 0 ? userStart + index : userID
    // 同一 idempotency key 必须复用同一 seed；普通请求每次生成新 seed。
    const requestBody = { ...body, engineSeed: sameKey ? fixedSeed : bodySeed || crypto.randomBytes(32).toString('hex') }
    const started = Date.now()
    try {
      const res = await fetch(`${baseURL}${apiPath}`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${jwtFor(uid)}`,
          'Content-Type': 'application/json',
          'Idempotency-Key': requestID,
        },
        body: JSON.stringify(requestBody),
      })
      const text = await res.text()
      results.push({ index, uid, requestID, status: res.status, durationMs: Date.now() - started, body: text })
    } catch (err) {
      results.push({ index, uid, requestID, status: 0, durationMs: Date.now() - started, error: String(err) })
    }
  }
}

const startedAt = Date.now()
await Promise.all(Array.from({ length: concurrency }, () => worker()))
results.sort((a, b) => a.index - b.index)

const statuses = {}
for (const r of results) statuses[r.status] = (statuses[r.status] || 0) + 1
const summary = {
  baseURL,
  apiPath,
  body,
  total,
  concurrency,
  userID,
  durationMs: Date.now() - startedAt,
  statuses,
  results,
}

const outDir = path.resolve('test/tmp')
fs.mkdirSync(outDir, { recursive: true })
const outFile = path.join(outDir, `concurrency-${Date.now()}.json`)
fs.writeFileSync(outFile, JSON.stringify(summary, null, 2), 'utf8')
console.log(JSON.stringify({ ...summary, results: undefined, outFile }, null, 2))
for (const r of results) {
  console.log(`#${r.index} status=${r.status} duration=${r.durationMs}ms requestId=${r.requestID} body=${r.body || r.error}`)
}
