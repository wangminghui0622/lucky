// 三玩法并发购买压测：吉祥赏 / 无限赏 / 对对碰（购买后自动跳过并结算）。
// 仅用于测试环境。
import crypto from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'

function arg(name, fallback) {
  const i = process.argv.indexOf(`--${name}`)
  return i >= 0 ? process.argv[i + 1] : fallback
}

const baseURL = arg('url', 'http://192.168.197.128:9310')
const tenantID = Number(arg('tenant', '1'))
const secret = arg('secret', process.env.JWT_SECRET || '')
const userStart = Number(arg('user-start', '9000001'))
const purchases = Number(arg('purchases', '200'))
const concurrency = Number(arg('concurrency', '50'))
const flatCount = process.argv.includes('--flat')
const modes = arg('modes', 'gashapon,infinite,match').split(',').map((s) => s.trim()).filter(Boolean)
const onlyPools = arg('pools', '').split(',').map((s) => Number(s.trim())).filter((n) => n > 0)
if (!secret) {
  console.error('secret is required: pass --secret or set JWT_SECRET')
  process.exit(1)
}

const pools = {
  gashapon: [
    { id: 1000001, price: 590, stock: 1000 },
    { id: 1000002, price: 690, stock: 1200 },
    { id: 1000003, price: 990, stock: 1500 },
    { id: 1000004, price: 1290, stock: 2000 },
    { id: 1000005, price: 1590, stock: 2000 },
    { id: 1000006, price: 1990, stock: 2500 },
    { id: 1000007, price: 2390, stock: 3000 },
    { id: 1000008, price: 2990, stock: 3000 },
    { id: 1000009, price: 3590, stock: 4000 },
    { id: 1000010, price: 3990, stock: 5000 },
  ],
  infinite: [
    { id: 2000001, price: 590, stock: 1500 },
    { id: 2000002, price: 690, stock: 1600 },
    { id: 2000003, price: 990, stock: 1800 },
    { id: 2000004, price: 990, stock: 2000 },
    { id: 2000005, price: 1290, stock: 2000 },
    { id: 2000006, price: 1590, stock: 2200 },
    { id: 2000007, price: 1990, stock: 2500 },
    { id: 2000008, price: 2390, stock: 2800 },
    { id: 2000009, price: 2990, stock: 3000 },
    { id: 2000010, price: 3990, stock: 3200 },
  ],
  match: [
    { id: 3000001, price: 990 },
    { id: 3000002, price: 990 },
    { id: 3000003, price: 1990 },
    { id: 3000004, price: 1990 },
    { id: 3000005, price: 2990 },
    { id: 3000006, price: 2990 },
    { id: 3000007, price: 4990 },
    { id: 3000008, price: 4990 },
    { id: 3000009, price: 1290 },
    { id: 3000010, price: 2390 },
  ],
}

function b64url(buf) {
  return Buffer.from(buf).toString('base64url')
}
function jwtFor(uid) {
  const now = Math.floor(Date.now() / 1000)
  const header = b64url(JSON.stringify({ alg: 'HS256', typ: 'JWT' }))
  const payload = b64url(JSON.stringify({ uid, tid: tenantID, iat: now, exp: now + 7200 }))
  const sig = crypto.createHmac('sha256', secret).update(`${header}.${payload}`).digest('base64url')
  return `${header}.${payload}.${sig}`
}
function randomSeed() {
  return crypto.randomBytes(32).toString('hex')
}
async function requestJSON(url, uid, requestID, method, body) {
  const headers = { Authorization: `Bearer ${jwtFor(uid)}` }
  if (method === 'POST') {
    headers['Content-Type'] = 'application/json'
    headers['Idempotency-Key'] = requestID
  }
  const res = await fetch(url, {
    method,
    headers,
    body: method === 'POST' ? JSON.stringify(body || {}) : undefined,
    signal: AbortSignal.timeout(180000),
  })
  const text = await res.text()
  let json = null
  try {
    json = JSON.parse(text)
  } catch {}
  return { status: res.status, text, json }
}
function postJSON(url, uid, requestID, body) {
  return requestJSON(url, uid, requestID, 'POST', body)
}
function getJSON(url, uid) {
  return requestJSON(url, uid, '', 'GET')
}
function findPair(hand) {
  const seen = new Map()
  for (const card of hand || []) {
    const pattern = Math.floor((card - 1) / 6) + 1
    if (seen.has(pattern)) return [seen.get(pattern), card]
    seen.set(pattern, card)
  }
  return null
}
async function playMatchSession(sessionId, uid) {
  const api = `${baseURL}/gacha/api/v1/memory-match/sessions/${sessionId}`
  let r = await postJSON(`${api}/destiny`, uid, crypto.randomUUID(), { patternId: 1, buffChoice: 1 })
  if (r.status !== 200) return { ok: false, error: `destiny ${r.status}: ${r.text.slice(0, 200)}` }
  const session = await getJSON(api, uid)
  if (!session.json) return { ok: false, error: `session ${session.status}: ${session.text.slice(0, 200)}` }
  if (session.json.state === 3) {
    r = await postJSON(`${api}/second-destiny`, uid, crypto.randomUUID(), { patternId: 2 })
    if (r.status !== 200) return { ok: false, error: `second destiny ${r.status}: ${r.text.slice(0, 200)}` }
  }
  let roundResp = await getJSON(`${api}/rounds/1`, uid)
  if (roundResp.status !== 200 || !roundResp.json) {
    return { ok: false, error: `get round ${roundResp.status}: ${roundResp.text.slice(0, 200)}` }
  }
  let round = roundResp.json
  for (let step = 0; step < 40; step++) {
    if (round.terminal) break
    const pair = findPair(round.handCardIds)
    if (pair) {
      const pr = await postJSON(`${api}/rounds/1/pair`, uid, crypto.randomUUID(), { cards: pair })
      if (pr.status !== 200 || !pr.json || !pr.json.round) {
        return { ok: false, error: `pair ${pr.status}: ${pr.text.slice(0, 200)}` }
      }
      round = pr.json.round
      continue
    }
    if ((round.availableDestiny || 0) > 0 && (round.handCardIds || []).length < 9) {
      const dr = await postJSON(`${api}/rounds/1/destiny-draw`, uid, crypto.randomUUID(), {})
      if (dr.status !== 200 || !dr.json || !dr.json.round) break
      round = dr.json.round
      continue
    }
    break
  }
  const comp = await postJSON(`${api}/rounds/1/complete`, uid, crypto.randomUUID(), {})
  if (comp.status !== 200 || !comp.json) {
    return { ok: false, error: `complete ${comp.status}: ${comp.text.slice(0, 200)}` }
  }
  return {
    ok: true,
    pairs: comp.json.settlement ? comp.json.settlement.totalPairCount : round.pairCount,
    sessionState: comp.json.sessionState,
  }
}

async function runPool(mode, pool, userOffset) {
  const startedAt = Date.now()
  const results = new Array(purchases)
  let next = 0
  async function worker() {
    while (true) {
      const i = next++
      if (i >= purchases) return
      // 每个赏池轮换用户，避免同一个用户在所有赏池都承担 200 连的大额订单。
      const uid = userStart + ((i + userOffset) % purchases)
      const requestID = crypto.randomUUID()
      const seed = randomSeed()
      const taskStart = Date.now()
      let record
      if (mode === 'match') {
        const body = { configId: pool.id, paymentMethod: 'WALLET', engineSeed: seed }
        try {
          const buy = await postJSON(`${baseURL}/gacha/api/v1/memory-match/purchase`, uid, requestID, body)
          record = { i, uid, requestID, buyStatus: buy.status, playStatus: 0, pairs: 0, draws: 0, durationMs: 0, error: '' }
          if (buy.status === 200 && buy.json && buy.json.sessionId > 0) {
            const play = await playMatchSession(buy.json.sessionId, uid)
            if (play.ok) {
              record.playStatus = 200
              record.pairs = play.pairs
              record.draws = 1
            } else {
              record.playStatus = -1
              record.error = play.error
            }
          } else if (buy.status !== 200) {
            record.error = buy.text.slice(0, 300)
          }
        } catch (err) {
          record = { i, uid, requestID, buyStatus: 0, playStatus: 0, pairs: 0, draws: 0, durationMs: 0, error: String(err) }
        }
      } else {
        const count = flatCount ? 1 : i === 0 ? 200 : i < 10 ? 10 : 1 + (i % 3)
        const body = { poolId: pool.id, count, paymentMethod: 'WALLET', engineSeed: seed }
        try {
          const buy = await postJSON(`${baseURL}/gacha/api/v1/buy`, uid, requestID, body)
          record = {
            i, uid, requestID, buyStatus: buy.status, count,
            draws: buy.status === 200 ? count : 0,
            durationMs: 0, error: buy.status === 200 ? '' : buy.text.slice(0, 300),
          }
        } catch (err) {
          record = { i, uid, requestID, buyStatus: 0, count, draws: 0, durationMs: 0, error: String(err) }
        }
      }
      record.durationMs = Date.now() - taskStart
      results[i] = record
    }
  }
  await Promise.all(Array.from({ length: Math.min(concurrency, purchases) }, () => worker()))

  const statuses = {}
  let success = 0
  let draws = 0
  let maxDuration = 0
  for (const r of results) {
    statuses[r.buyStatus] = (statuses[r.buyStatus] || 0) + 1
    if (r.buyStatus === 200 && (mode !== 'match' || r.playStatus === 200)) success++
    draws += r.draws
    if (r.durationMs > maxDuration) maxDuration = r.durationMs
  }
  const summary = {
    mode, poolId: pool.id, priceFen: pool.price, purchases, concurrency,
    success, draws, statuses, durationMs: Date.now() - startedAt, maxDurationMs: maxDuration,
    errors: results.filter((r) => r.error).slice(0, 20).map((r) => ({ uid: r.uid, buy: r.buyStatus, play: r.playStatus, error: r.error })),
    results,
  }
  console.log(`[${mode}] pool=${pool.id} success=${success}/${purchases} draws=${draws} statuses=${JSON.stringify(statuses)} time=${summary.durationMs}ms max=${maxDuration}ms`)
  if (summary.errors.length) {
    for (const e of summary.errors) console.log(`  error uid=${e.uid} buy=${e.buy} play=${e.play} ${e.error}`)
  }
  return summary
}

const all = []
const startedAt = Date.now()
for (const mode of modes) {
  if (!pools[mode]) {
    console.error(`unknown mode ${mode}`)
    process.exit(1)
  }
  for (const pool of pools[mode]) {
    if (onlyPools.length && !onlyPools.includes(pool.id)) continue
    all.push(await runPool(mode, pool, (all.length * 17) % 200))
  }
}
const outDir = path.resolve('test/tmp')
fs.mkdirSync(outDir, { recursive: true })
const outFile = path.join(outDir, `profit-load-${Date.now()}.json`)
fs.writeFileSync(outFile, JSON.stringify({ baseURL, tenantID, userStart, purchases, concurrency, modes, durationMs: Date.now() - startedAt, pools: all }, null, 2), 'utf8')
console.log(`done total=${Date.now() - startedAt}ms file=${outFile}`)
