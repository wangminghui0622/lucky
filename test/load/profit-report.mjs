// 读取 profit_report.tsv，生成 Markdown 收益报表。
import fs from 'node:fs'

const names = {
  1000001: '星黛露的春日花园', 1000002: '犬夜叉·战国徽章', 1000003: '咒术回战·涩谷事变',
  1000004: '达菲与朋友·冬日旅行', 1000005: '玲娜贝儿·甜梦派对', 1000006: '迪士尼经典·毛绒收藏',
  1000007: '犬夜叉·奈落之城', 1000008: '咒术回战·五条悟应援', 1000009: '星黛露·星光游乐园',
  1000010: '全明星·豪华毛绒',
  2000001: '夏日奇遇·现金无限赏', 2000002: '星愿补给·毛绒无限赏', 2000003: '欧气派对·徽章无限赏',
  2000004: '幸运时刻·毛绒无限赏', 2000005: '甜心盲盒·毛绒无限赏', 2000006: '潮玩前线·徽章无限赏',
  2000007: '城市漫游·全品类无限赏', 2000008: '毛绒派对·豪华无限赏', 2000009: '惊喜制造·全品类无限赏',
  2000010: '限定收藏·豪华无限赏',
  3000001: '欧气翻牌', 3000002: '星愿配对', 3000003: '甜蜜碰碰', 3000004: '潮玩连连看',
  3000005: '幸运对对碰', 3000006: '吉运翻翻乐', 3000007: '盲盒派对', 3000008: '好运成双',
  3000009: '惊喜配对', 3000010: '限定收藏',
}

const input = process.argv[2] || 'test/tmp/profit_report.tsv'
const lines = fs.readFileSync(input, 'utf8').trim().split(/\r?\n/).filter(Boolean)
const rows = lines.map((line) => {
  const c = line.split('\t')
  const n = c.map((v, i) => (i >= 3 ? Number(v) : v))
  return {
    mode: c[0], poolId: Number(c[1]), name: names[Number(c[1])] || c[2],
    priceFen: n[3], purchases: n[4], draws: n[5], revenue: n[6],
    goodsUnits: n[7], goodsCost: n[8], pointsCost: n[9], cashCost: n[10],
    kingPaid: n[11], kingPending: n[12], net: n[13], netWithPending: n[14],
  }
})

const yuan = (fen) => (fen / 100).toFixed(2)
const pct = (value, base) => (base > 0 ? ((value / base) * 100).toFixed(1) : '0.0')

const modeTitle = { gashapon: '吉祥赏', infinite: '无限赏', match: '对对碰' }
const out = []
for (const mode of ['gashapon', 'infinite', 'match']) {
  const list = rows.filter((r) => r.mode === mode)
  out.push(`### ${modeTitle[mode]}`)
  out.push('')
  out.push('| 赏池 | 价格(元) | 成功购买/抽数 | 收入(元) | 商品成本(元) | 积分支出(元) | 吉王已结(元) | 吉王待结(元) | 净收益(元) | 毛利率 |')
  out.push('|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|')
  for (const r of list) {
    out.push(`| ${r.poolId} ${r.name} | ${yuan(r.priceFen)} | ${r.purchases}/${r.draws} | ${yuan(r.revenue)} | ${yuan(r.goodsCost)} | ${yuan(r.pointsCost)} | ${yuan(r.kingPaid)} | ${yuan(r.kingPending)} | ${yuan(r.netWithPending)} | ${pct(r.netWithPending, r.revenue)}% |`)
  }
  const sum = list.reduce((a, r) => {
    a.revenue += r.revenue; a.goods += r.goodsCost; a.points += r.pointsCost
    a.kingPaid += r.kingPaid; a.kingPending += r.kingPending
    a.net += r.netWithPending; a.purchases += r.purchases; a.draws += r.draws
    return a
  }, { revenue: 0, goods: 0, points: 0, kingPaid: 0, kingPending: 0, net: 0, purchases: 0, draws: 0 })
  out.push(`| **小计** |  | **${sum.purchases}/${sum.draws}** | **${yuan(sum.revenue)}** | **${yuan(sum.goods)}** | **${yuan(sum.points)}** | **${yuan(sum.kingPaid)}** | **${yuan(sum.kingPending)}** | **${yuan(sum.net)}** | **${pct(sum.net, sum.revenue)}%** |`)
  out.push('')
}

const total = rows.reduce((a, r) => {
  a.revenue += r.revenue; a.goods += r.goodsCost; a.points += r.pointsCost
  a.kingPaid += r.kingPaid; a.kingPending += r.kingPending
  a.net += r.netWithPending; a.purchases += r.purchases; a.draws += r.draws
  return a
}, { revenue: 0, goods: 0, points: 0, kingPaid: 0, kingPending: 0, net: 0, purchases: 0, draws: 0 })
out.push('### 三玩法合计')
out.push('')
out.push('| 成功购买/抽数 | 收入(元) | 商品成本(元) | 积分支出(元) | 吉王已结(元) | 吉王待结(元) | 净收益(元) | 毛利率 |')
out.push('|---:|---:|---:|---:|---:|---:|---:|---:|')
out.push(`| ${total.purchases}/${total.draws} | ${yuan(total.revenue)} | ${yuan(total.goods)} | ${yuan(total.points)} | ${yuan(total.kingPaid)} | ${yuan(total.kingPending)} | ${yuan(total.net)} | ${pct(total.net, total.revenue)}% |`)
out.push('')
out.push('> 口径：收入=实际成功订单/已完成牌局金额；商品成本按 `gacha_catalog.products.cost_amount_minor` 成本价；积分按 `assets` 实际入账分；吉王按 `reward_centi_points`（0.01 吉祥值=1 分）计入，待结为当前任期未结算部分。')

const text = out.join('\n')
fs.writeFileSync('test/tmp/profit_report.md', text, 'utf8')
console.log(text)
