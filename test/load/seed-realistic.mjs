// 生成接近真实的演示数据：注册用户、充值、三玩法购买/对局。
// 依赖：三玩法各 10 个赏池已由 test/tools/seedpools 创建并发布。
import crypto from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'

const baseURL = process.env.LUCKY_BASE_URL || 'http://192.168.197.128:9310'
const api = '/gacha/api/v1'

function mulberry32(seed) {
  let a = seed >>> 0
  return () => {
    a |= 0
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}
const rand = mulberry32(20261216)
const randInt = (n) => Math.floor(rand() * n)
const pick = (arr) => arr[randInt(arr.length)]
const randomSeed = () => crypto.randomBytes(32).toString('hex')

async function postJSON(urlPath, uid, token, requestID, body) {
  const headers = { 'Content-Type': 'application/json' }
  if (token) headers.Authorization = `Bearer ${token}`
  if (requestID) headers['Idempotency-Key'] = requestID
  const res = await fetch(`${baseURL}${urlPath}`, {
    method: 'POST',
    headers,
    body: JSON.stringify(body || {}),
    signal: AbortSignal.timeout(180000),
  })
  const text = await res.text()
  let json = null
  try {
    json = JSON.parse(text)
  } catch {}
  return { status: res.status, text, json }
}

async function getJSON(urlPath, token) {
  const res = await fetch(`${baseURL}${urlPath}`, {
    headers: { Authorization: `Bearer ${token}` },
    signal: AbortSignal.timeout(60000),
  })
  const text = await res.text()
  let json = null
  try {
    json = JSON.parse(text)
  } catch {}
  return { status: res.status, text, json }
}

const userDefs = [
  ['phone_13800138001', '小鹿'], ['phone_13800138002', '阿哲'], ['phone_13800138003', '糖糖'],
  ['phone_13800138004', '北北'], ['phone_13800138005', '木木'], ['phone_13800138006', '七七'],
  ['phone_13800138007', '小满'], ['phone_13800138008', '阿宁'], ['phone_13800138009', '橙子'],
  ['phone_13800138010', '团子'], ['phone_13800138011', '奶盖'], ['phone_13800138012', '阿泽'],
  ['phone_13800138013', '小柚子'], ['phone_13800138014', '南风'], ['phone_13800138015', '晚晚'],
  ['phone_13800138016', '可乐'], ['phone_13800138017', '星星'], ['phone_13800138018', '阿梨'],
  ['phone_13800138019', '小栗'], ['phone_13800138020', '元气'], ['phone_13800138021', '豆豆'],
  ['phone_13800138022', '夏夏'], ['phone_13800138023', '阿青'], ['phone_13800138024', '小禾'],
]
const password = 'Lucky2026'
const rechargeChoices = [50000, 100000, 150000, 200000, 300000, 500000]

async function createUsers() {
  const users = []
  for (const [username, nickname] of userDefs) {
    const reg = await postJSON(`${api}/user/register`, 0, '', crypto.randomUUID(), {
      username, password, nickname,
    })
    if (reg.status !== 200 || !reg.json?.userId) {
      throw new Error(`register ${username} failed: ${reg.status} ${reg.text}`)
    }
    const login = await postJSON(`${api}/user/login`, 0, '', crypto.randomUUID(), {
      username, password,
    })
    if (login.status !== 200 || !login.json?.token) {
      throw new Error(`login ${username} failed: ${login.status} ${login.text}`)
    }
    const amountFen = pick(rechargeChoices)
    const recharge = await postJSON(`${api}/user/recharge`, login.json.userId, login.json.token, crypto.randomUUID(), {
      amountFen,
    })
    if (recharge.status !== 200) {
      throw new Error(`recharge ${username} failed: ${recharge.status} ${recharge.text}`)
    }
    users.push({
      userId: Number(login.json.userId), username, nickname,
      token: login.json.token, rechargeFen: amountFen,
      weight: 1 + randInt(4),
    })
    console.log(`user ${login.json.userId} ${nickname} recharge=${(amountFen / 100).toFixed(2)}`)
  }
  const totalWeight = users.reduce((s, u) => s + u.weight, 0)
  return { users, totalWeight }
}

function pickUser(state) {
  let n = rand() * state.totalWeight
  for (const u of state.users) {
    n -= u.weight
    if (n <= 0) return u
  }
  return state.users[state.users.length - 1]
}

function randomCount() {
  const r = rand()
  if (r < 0.55) return 1
  if (r < 0.80) return 2
  if (r < 0.92) return 3
  if (r < 0.97) return 5
  return 10
}

const gashaponPools = [
  1000001, 1000002, 1000003, 1000004, 1000005,
  1000006, 1000007, 1000008, 1000009, 1000010,
]
const infinitePools = [
  2000001, 2000002, 2000003, 2000004, 2000005,
  2000006, 2000007, 2000008, 2000009, 2000010,
]
const matchPools = [
  3000001, 3000002, 3000003, 3000004, 3000005,
  3000006, 3000007, 3000008, 3000009, 3000010,
]
const gashaponOrders = [22, 20, 18, 16, 14, 12, 10, 9, 7, 6]
const infiniteOrders = [20, 18, 16, 15, 13, 11, 10, 8, 7, 6]
const matchOrders = [18, 17, 15, 13, 12, 10, 8, 7, 8, 6]

async function runPool(mode, poolID, orders, state, summary) {
  let next = 0
  const results = []
  async function worker() {
    while (true) {
      const i = next++
      if (i >= orders) return
      const user = pickUser(state)
      const requestID = crypto.randomUUID()
      if (mode === 'match') {
        const buy = await postJSON(`${api}/memory-match/purchase`, user.userId, user.token, requestID, {
          configId: poolID, paymentMethod: 'WALLET', engineSeed: randomSeed(),
        })
        if (buy.status !== 200 || !buy.json?.sessionId) {
          results.push({ ok: false, status: buy.status, error: buy.text.slice(0, 200) })
          continue
        }
        const play = await playMatchSession(buy.json.sessionId, user)
        results.push({ ok: play.ok, status: buy.status, pairs: play.pairs, error: play.error })
        continue
      }
      const count = randomCount()
      const buy = await postJSON(`${api}/buy`, user.userId, user.token, requestID, {
        poolId: poolID, count, paymentMethod: 'WALLET', engineSeed: randomSeed(),
      })
      results.push({
        ok: buy.status === 200, status: buy.status, count, error: buy.status === 200 ? '' : buy.text.slice(0, 200),
      })
    }
  }
  await Promise.all(Array.from({ length: Math.min(5, orders) }, () => worker()))
  const ok = results.filter((r) => r.ok).length
  const pairs = results.filter((r) => r.ok && typeof r.pairs === 'number').map((r) => r.pairs)
  summary[mode].orders += ok
  summary[mode].failed += results.length - ok
  summary[mode].draws += results.filter((r) => r.ok).reduce((s, r) => s + (r.count || 1), 0)
  if (pairs.length) summary[mode].pairs.push(...pairs)
  console.log(`[${mode}] pool=${poolID} ok=${ok}/${orders}${pairs.length ? ` pairs=${pairs.join(',')}` : ''}`)
}

function allPairs(hand) {
  const byPattern = new Map()
  for (const card of hand || []) {
    const p = Math.floor((card - 1) / 6) + 1
    if (!byPattern.has(p)) byPattern.set(p, [])
    byPattern.get(p).push(card)
  }
  const pairs = []
  for (const cards of byPattern.values()) {
    for (let i = 0; i + 1 < cards.length; i += 2) pairs.push([cards[i], cards[i + 1]])
  }
  return pairs
}

async function playMatchSession(sessionID, user) {
  const base = `${api}/memory-match/sessions/${sessionID}`
  const pattern = 1 + randInt(9)
  const buffChoice = rand() < 0.65 ? pattern : 0
  let r = await postJSON(`${base}/destiny`, user.userId, user.token, crypto.randomUUID(), {
    patternId: pattern, buffChoice,
  })
  if (r.status !== 200) return { ok: false, error: `destiny ${r.status}: ${r.text.slice(0, 160)}` }
  const session = await getJSON(base, user.token)
  if (!session.json) return { ok: false, error: `session ${session.status}: ${session.text.slice(0, 160)}` }
  if (session.json.state === 3) {
    r = await postJSON(`${base}/second-destiny`, user.userId, user.token, crypto.randomUUID(), {
      patternId: 1 + randInt(9),
    })
    if (r.status !== 200) return { ok: false, error: `second destiny ${r.status}: ${r.text.slice(0, 160)}` }
  }
  let roundResp = await getJSON(`${base}/rounds/1`, user.token)
  if (roundResp.status !== 200 || !roundResp.json) {
    return { ok: false, error: `round ${roundResp.status}: ${roundResp.text.slice(0, 160)}` }
  }
  let round = roundResp.json
  for (let step = 0; step < 50; step++) {
    if (round.terminal) break
    const pairs = allPairs(round.handCardIds)
    if (pairs.length) {
      const [a, b] = pick(pairs)
      const pr = await postJSON(`${base}/rounds/1/pair`, user.userId, user.token, crypto.randomUUID(), { cards: [a, b] })
      if (pr.status !== 200 || !pr.json?.round) return { ok: false, error: `pair ${pr.status}: ${pr.text.slice(0, 160)}` }
      round = pr.json.round
      continue
    }
    if ((round.availableDestiny || 0) > 0 && (round.handCardIds || []).length < 9) {
      const dr = await postJSON(`${base}/rounds/1/destiny-draw`, user.userId, user.token, crypto.randomUUID(), {})
      if (dr.status !== 200 || !dr.json?.round) break
      round = dr.json.round
      continue
    }
    break
  }
  const comp = await postJSON(`${base}/rounds/1/complete`, user.userId, user.token, crypto.randomUUID(), {})
  if (comp.status !== 200 || !comp.json) return { ok: false, error: `complete ${comp.status}: ${comp.text.slice(0, 160)}` }
  const pairs = comp.json.settlement ? comp.json.settlement.totalPairCount : round.pairCount
  return { ok: true, pairs }
}

const summary = {
  gashapon: { orders: 0, failed: 0, draws: 0 },
  infinite: { orders: 0, failed: 0, draws: 0 },
  match: { orders: 0, failed: 0, draws: 0, pairs: [] },
}
const startedAt = Date.now()
const state = await createUsers()
for (let i = 0; i < gashaponPools.length; i++) {
  await runPool('gashapon', gashaponPools[i], gashaponOrders[i], state, summary)
}
for (let i = 0; i < infinitePools.length; i++) {
  await runPool('infinite', infinitePools[i], infiniteOrders[i], state, summary)
}
for (let i = 0; i < matchPools.length; i++) {
  await runPool('match', matchPools[i], matchOrders[i], state, summary)
}
const outDir = path.resolve('test/tmp')
fs.mkdirSync(outDir, { recursive: true })
const outFile = path.join(outDir, `realistic-seed-${Date.now()}.json`)
const report = {
  baseURL, durationMs: Date.now() - startedAt,
  users: state.users.map((u) => ({ userId: u.userId, username: u.username, nickname: u.nickname, rechargeFen: u.rechargeFen })),
  summary,
}
fs.writeFileSync(outFile, JSON.stringify(report, null, 2), 'utf8')
const pairCounts = {}
for (const p of summary.match.pairs) pairCounts[p] = (pairCounts[p] || 0) + 1
console.log(JSON.stringify({ durationMs: report.durationMs, summary: { ...summary, match: { ...summary.match, pairs: pairCounts } }, outFile }, null, 2))
