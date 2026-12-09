<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onReachBottom, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as gashaponApi from '@/services/gashapon'
import * as userApi from '@/services/user'
import { ApiError } from '@/services/api'
import { useAuthStore } from '@/store/authStore'
import { acceptDrawAgreement, hasAcceptedDrawAgreement } from '@/utils/storage'
import { formatMoney, formatUnix } from '@/utils/format'
import { randomSeedHex, randomUUID } from '@/utils/id'

import type {
  DigPrizeItem,
  GashaponDetailResponse,
  GashaponEntryOutcome,
  GashaponRecordItem,
  GashaponSpecialPrizeItem,
} from '@/services/types'

const { t } = useI18n()
const auth = useAuthStore()

// 与后端一致：吉祥赏没有列表端点，默认进入 1 号许愿机；支持 ?configId= 预览指定池。
const configId = ref(1)

const phase = ref<'idle' | 'submitting' | 'polling' | 'revealing' | 'done'>('idle')
const activeTab = ref<'prizes' | 'records'>('prizes')
const detail = ref<GashaponDetailResponse | null>(null)
const selectedCount = ref<number | null>(null)
const fireMode = ref(false)
const paySheetOpen = ref(false)
const payCount = ref(1)
const payMethod = ref<'WALLET' | 'ALIPAY' | 'WECHAT'>('WALLET')
const payAgreed = ref(false)
const paySkipAnimation = ref(false)
const paySubmitting = ref(false)
let skipNextReveal = false

const payMethods = [
  { value: 'WALLET' as const, label: '余额', icon: '¥', iconClass: 'wallet' },
  { value: 'ALIPAY' as const, label: '支付宝', icon: '支', iconClass: 'alipay' },
]
const record = ref<GashaponRecordItem | null>(null)
const records = ref<GashaponRecordItem[]>([])
const failed = ref(false)
const sentBefore = ref(new Map<number, number>())
const PRIZE_PAGE_SIZE = 60
const visiblePrizeCount = ref(PRIZE_PAGE_SIZE)

let pollTimer: ReturnType<typeof setInterval> | null = null

// 同一次购买在结果确认前复用同一个幂等键；只有成功/明确失败/参数变化后才换新键。
let purchaseKey = ''
let purchaseSeed = ''
let purchaseKeyCount = 0
let purchaseKeyUsed = false

interface PrizeCardView {
  key: string
  badge: string
  name: string
  imageUrl: string
  meta: string
  count: string
  special: boolean
}

const isSettled = computed(() => detail.value?.status === 2)
const remaining = computed(() => detail.value?.remainingTickets ?? 0)
const total = computed(() => detail.value?.totalTickets ?? 0)
const progressPercent = computed(() => {
  if (total.value <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((remaining.value / total.value) * 100)))
})
const luckyHero = computed(() =>
  (detail.value?.specialPrizes ?? []).find((p) => p.specialKind === 'LUCKY' && p.imageUrl) ??
  (detail.value?.specialPrizes ?? []).find((p) => p.specialKind === 'LUCKY'),
)
const prizeImageMap = computed(() => {
  const map = new Map<number, string>()
  for (const prize of detail.value?.specialPrizes ?? []) {
    if (prize.imageUrl) map.set(prize.prizeIndex, prize.imageUrl)
  }
  for (const prize of detail.value?.prizes ?? []) {
    if (prize.imageUrl) map.set(prize.prizeIndex, prize.imageUrl)
  }
  return map
})

function entryImage(entry: GashaponEntryOutcome): string {
  return entry.imageUrl || prizeImageMap.value.get(Number(entry.prizeIndex ?? -1)) || ''
}

function entryBadge(entry: GashaponEntryOutcome): string {
  const prizeIndex = Number(entry.prizeIndex ?? -1)
  const special = (detail.value?.specialPrizes ?? []).find((p) => p.prizeIndex === prizeIndex)
  if (special) return specialBadge(special)
  const regular = (detail.value?.prizes ?? []).find((p) => p.prizeIndex === prizeIndex)
  if (regular?.prizeGrade) return gradeBadge(regular.prizeGrade)
  if (entry.grade) return gradeBadge(entry.grade)
  return entry.isPrize ? '赏品' : '谢谢参与'
}

const heroImage = computed(
  () =>
    detail.value?.coverImage ||
    luckyHero.value?.imageUrl ||
    (detail.value?.specialPrizes ?? []).find((p) => p.imageUrl)?.imageUrl ||
    (detail.value?.prizes ?? []).find((p) => p.imageUrl)?.imageUrl ||
    '/static/art/gashapon.png',
)
const heroTag = computed(() => {
  const p = luckyHero.value
  if (!p) return ''
  if (p.specialKind === 'LUCKY' && p.stageOrder > 0) return `阶段${p.stageOrder}`
  return specialBadge(p)
})
const specialWon = computed(() =>
  (detail.value?.specialPrizes ?? []).filter((p) => (sentBefore.value.get(p.prizeIndex) ?? 0) < p.sent),
)
const resultPrizes = computed(() => (record.value?.entries ?? []).filter((entry) => entry.isPrize))
interface ResultPrizeGroup {
  entry: GashaponEntryOutcome
  count: number
}
// 200 抽时同一赏品会重复很多次；按赏品聚合展示，避免一次渲染 200 张卡片。
const resultPrizeGroups = computed<ResultPrizeGroup[]>(() => {
  const groups = new Map<string, ResultPrizeGroup>()
  for (const entry of resultPrizes.value) {
    const key = `${entry.prizeIndex}|${entry.name}|${entry.imageUrl ?? ''}|${entry.grade ?? ''}`
    const group = groups.get(key)
    if (group) {
      group.count++
    } else {
      groups.set(key, { entry, count: 1 })
    }
  }
  return [...groups.values()]
})
const resultHasPrize = computed(() => resultPrizeGroups.value.length > 0)

interface FeedRowView {
  key: string
  nickname: string
  avatar: string
  badge: string
  name: string
  image: string
}

const feedRows = computed<FeedRowView[]>(() => {
  const rows: FeedRowView[] = []
  for (const item of records.value) {
    const nickname = item.userNickname || maskName(auth.user?.nickname)
    const avatar = item.userAvatar || '/static/art/avatar.png'
    for (let i = 0; i < item.entries.length; i++) {
      const entry = item.entries[i]
      if (!entry.isPrize) continue
      rows.push({
        key: `${item.recordId}-${i}`,
        nickname,
        avatar,
        badge: entryBadge(entry),
        name: entry.name,
        image: entryImage(entry),
      })
    }
  }
  return rows
})

function maskName(name?: string): string {
  const chars = Array.from((name ?? '').trim())
  if (!chars.length) return '匿名用户'
  if (chars.length === 1) return `${chars[0]}***`
  return `${chars[0]}***${chars[chars.length - 1]}`
}
const countOptions = computed(() => {
  const base = fireMode.value ? [20, 30, 100, 200] : [1, 3, 10, 50]
  const opts = base.map((n) => ({
    label: t('gashapon.countUnit', { n }),
    value: n,
    disabled: n > remaining.value,
  }))
  const allLimit = fireMode.value ? 200 : 100
  if (remaining.value > 0 && remaining.value <= allLimit && !base.includes(remaining.value)) {
    opts.push({
      label: t('gashapon.allRemaining', { n: remaining.value }),
      value: remaining.value,
      disabled: false,
    })
  }
  return opts
})
const payAmount = computed(() => Number(detail.value?.price ?? 0) * payCount.value)
const payAmountText = computed(() =>
  Number.isInteger(payAmount.value) ? String(payAmount.value) : payAmount.value.toFixed(2),
)
const walletBalance = computed(() => Number(auth.balance || 0))
const canUseWallet = computed(() => walletBalance.value >= payAmount.value)
// 普通赏按赏别从高到低展示；未配置的赏别排在有配置的赏别之后。
const gradeOrder = ['SP', 'SSR', 'UR', 'SS', 'SR', 'S', 'A', 'B', 'C', 'D', 'E', 'N']
function gradeRank(grade?: string): number {
  const index = gradeOrder.indexOf((grade || '').trim().toUpperCase())
  return index >= 0 ? index : gradeOrder.length
}

// 小概率保留 3 位有效小数，避免 1/3000 显示成 0.03%。
function formatProbability(pct: number): string {
  if (!Number.isFinite(pct)) return '0.00'
  return pct > 0 && pct < 1 ? String(Number(pct.toFixed(3))) : pct.toFixed(2)
}

const prizeCards = computed<PrizeCardView[]>(() => {
  const cards: PrizeCardView[] = []
  // 特别赏在上：Lucky 各阶段 -> Last -> MVP。
  const specialPrizes = (detail.value?.specialPrizes ?? [])
    .slice()
    .sort((a, b) => a.prizeIndex - b.prizeIndex)
  for (const p of specialPrizes) {
    const name = p.name || p.prize.itemName || prizeText(p.prize)
    let meta = kindText(p.specialKind)
    if (p.specialKind === 'LUCKY') {
      if ((p.stageStart ?? 0) > 0 && (p.stageEnd ?? 0) > 0) {
        meta = t('gashapon.stageRange', { start: p.stageStart, end: p.stageEnd })
      } else if (p.stageOrder > 0) {
        meta = t('gashapon.stageText', { n: p.stageOrder })
      }
    }
    cards.push({
      key: `s-${p.prizeIndex}`,
      badge: specialBadge(p),
      name,
      imageUrl: p.imageUrl || '',
      meta,
      count: p.quantity > 0 ? String(p.quantity) : '',
      special: true,
    })
  }
  // 普通赏按 SP -> A -> B -> C 排列，C 赏在最后。
  const regularPrizes = (detail.value?.prizes ?? [])
    .filter((item) => item.isPrize)
    .slice()
    .sort(
      (a, b) =>
        gradeRank(a.prizeGrade) - gradeRank(b.prizeGrade) || a.prizeIndex - b.prizeIndex,
    )
  for (const p of regularPrizes) {
    const pct = total.value > 0 ? (p.quantity / total.value) * 100 : 0
    cards.push({
      key: `p-${p.prizeIndex}`,
      badge: gradeBadge(p.prizeGrade || '普通'),
      name: p.name || p.prize.itemName || prizeText(p.prize),
      imageUrl: p.imageUrl || '',
      meta: t('gashapon.probability', { value: formatProbability(pct) }),
      count: '',
      special: false,
    })
  }
  return cards
})

const visiblePrizeCards = computed(() => prizeCards.value.slice(0, visiblePrizeCount.value))
const hasMorePrizes = computed(() => visiblePrizeCount.value < prizeCards.value.length)

function gradeBadge(grade?: string): string {
  const g = (grade || '普通').trim()
  return g.endsWith('赏') ? g : `${g}赏`
}

function specialBadge(p: GashaponSpecialPrizeItem): string {
  if (p.prizeGrade) return gradeBadge(p.prizeGrade)
  if (p.specialKind === 'LUCKY') return 'Lucky赏'
  return kindText(p.specialKind)
}

function kindBadge(kind: string): string {
  if (kind === 'LAST') return '🏆'
  if (kind === 'MVP') return '👑'
  return '🍀'
}

function kindText(kind: string): string {
  if (kind === 'LAST') return t('gashapon.kindLast')
  if (kind === 'MVP') return t('gashapon.kindMvp')
  return t('gashapon.kindLucky')
}

function prizeText(p: DigPrizeItem): string {
  if (p.kind === 1) return t('gashapon.prizeCash', { amount: formatMoney(p.amount) })
  if (p.kind === 2) return t('gashapon.prizePoints', { n: p.points })
  if (p.kind === 5) return t('gashapon.prizeGoods', { name: p.itemName || '奖品' })
  return t('gashapon.prizeCoupon', { name: p.couponName || p.couponTemplateNo })
}

function specialLine(p: GashaponSpecialPrizeItem): string {
  const stage = p.specialKind === 'LUCKY' && p.stageOrder > 0 ? ` · ${t('gashapon.stageText', { n: p.stageOrder })}` : ''
  return `${kindText(p.specialKind)}${stage} · ${prizeText(p.prize)}`
}

function specialPercent(p: GashaponSpecialPrizeItem): number {
  return p.quantity > 0 ? Math.round((p.sent / p.quantity) * 100) : 0
}

async function loadDetail() {
  visiblePrizeCount.value = PRIZE_PAGE_SIZE
  try {
    detail.value = await gashaponApi.getGashapon(configId.value)
  } catch (err) {
    detail.value = null
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  }
}

async function loadRecords() {
  try {
    records.value = (
      await gashaponApi.listGashaponRecords({
        page: 1,
        pageSize: 20,
        poolId: configId.value,
        scope: 'public',
      })
    ).items
  } catch {
    // 记录列表失败不阻塞主流程
  }
}

async function refreshProfile() {
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 401 由适配器统一处理
  }
}

async function refreshAll() {
  await Promise.allSettled([loadDetail(), loadRecords(), refreshProfile()])
  selectedCount.value = null
}

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function resetPurchaseKey() {
  purchaseKey = ''
  purchaseSeed = ''
  purchaseKeyCount = 0
  purchaseKeyUsed = false
}

function finishWithRecord(item: GashaponRecordItem | null) {
  stopPoll()
  if (skipNextReveal) {
    skipNextReveal = false
    record.value = item
    failed.value = false
    phase.value = 'done'
    void refreshAll()
    return
  }
  phase.value = 'revealing'
  setTimeout(async () => {
    record.value = item
    failed.value = false
    phase.value = 'done'
    await refreshAll()
  }, 1600)
}

async function showRecordByRequest(requestId: string): Promise<boolean> {
  const existing = await gashaponApi.listGashaponRecords({ requestId })
  if (existing.items.length === 0) return false
  finishWithRecord(existing.items[0] ?? null)
  return true
}

// 点击购买前先确认同一个幂等键是否已经落单，避免网络超时后重复下单。
async function resolveExistingPurchase(key: string): Promise<'handled' | 'missing' | 'error'> {
  try {
    const order = await gashaponApi.getGashaponOrder(key)
    if (order.status === 'success') {
      if (await showRecordByRequest(key)) {
        resetPurchaseKey()
      } else {
        startPoll(key)
      }
      return 'handled'
    }
    if (order.status === 'pending') {
      startPoll(key)
      return 'handled'
    }
    // failed / refunded / 已关闭：本次购买已确定失败，换新键后才能重新购买。
    resetPurchaseKey()
    record.value = null
    failed.value = true
    phase.value = 'done'
    void refreshAll()
    return 'handled'
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 404) {
      return 'missing'
    }
    phase.value = 'idle'
    uni.showModal({ title: t('gashapon.failTitle'), content: (err as Error).message, showCancel: false })
    return 'error'
  }
}

function startPoll(requestId: string) {
  stopPoll()
  phase.value = 'polling'
  let tries = 0
  pollTimer = setInterval(async () => {
    tries += 1
    try {
      const order = await gashaponApi.getGashaponOrder(requestId)
      if (order.status === 'success') {
        const existing = await gashaponApi.listGashaponRecords({ requestId })
        if (existing.items.length > 0) {
          resetPurchaseKey()
          finishWithRecord(existing.items[0] ?? null)
          return
        }
      } else if (order.status === 'failed' || order.status === 'refunded') {
        stopPoll()
        resetPurchaseKey()
        record.value = null
        failed.value = true
        phase.value = 'done'
        void refreshAll()
        return
      }
    } catch {
      // 订单尚未落库或网络抖动：继续轮询
    }
    if (tries >= 30) {
      stopPoll()
      record.value = null
      failed.value = true
      phase.value = 'done'
      void refreshAll()
      // 保留幂等键：下次点击先查单，确认结果后再决定是否新购。
    }
  }, 1000)
}

function openPaySheet(count: number) {
  if (phase.value !== 'idle' || isSettled.value || count > remaining.value) return
  selectedCount.value = count
  payCount.value = count
  payAgreed.value = hasAcceptedDrawAgreement(auth.user?.userId)
  paySkipAnimation.value = false
  payMethod.value = canUseWallet.value ? 'WALLET' : 'ALIPAY'
  paySheetOpen.value = true
}

function onCountTap(n: number) {
  if (phase.value !== 'idle' || isSettled.value || n > remaining.value) return
  openPaySheet(n)
}

function toggleFireMode() {
  fireMode.value = !fireMode.value
  selectedCount.value = null
  paySheetOpen.value = false
}

function onKnobClick() {
  if (phase.value !== 'idle' || isSettled.value || remaining.value <= 0) return
  openPaySheet(selectedCount.value ?? 1)
}

async function buy(count = selectedCount.value ?? 0, method = payMethod.value, skip = paySkipAnimation.value) {
  if (count < 1) return
  selectedCount.value = count
  skipNextReveal = skip
  sentBefore.value = new Map((detail.value?.specialPrizes ?? []).map((p) => [p.prizeIndex, p.sent]))
  phase.value = 'submitting'
  try {
    if (!purchaseKey) {
      purchaseKey = randomUUID()
      purchaseSeed = randomSeedHex()
      purchaseKeyCount = count
      purchaseKeyUsed = false
    }
    if (purchaseKeyUsed) {
      // 上一次请求结果未知：先按同一个 key 查单，避免重复下单。
      const resolved = await resolveExistingPurchase(purchaseKey)
      if (resolved !== 'missing') return
      if (purchaseKeyCount !== count) {
        purchaseKey = randomUUID()
        purchaseSeed = randomSeedHex()
        purchaseKeyCount = count
      }
    } else if (purchaseKeyCount !== count) {
      purchaseKey = randomUUID()
      purchaseSeed = randomSeedHex()
      purchaseKeyCount = count
    }

    purchaseKeyUsed = true
    const res = await gashaponApi.gashaponBuy(configId.value, count, purchaseKey, purchaseSeed, method)
    if (res.status === 'success') {
      if (await showRecordByRequest(res.requestId)) {
        resetPurchaseKey()
      } else {
        startPoll(res.requestId)
      }
      return
    }
    if (res.status === 'failed' || res.status === 'refunded') {
      resetPurchaseKey()
      record.value = null
      failed.value = true
      phase.value = 'done'
      void refreshAll()
      return
    }
    if (res.payment?.payUrl) {
      openPayUrl(res.payment.payUrl)
    }
    startPoll(res.requestId)
  } catch (err) {
    phase.value = 'idle'
    uni.showModal({ title: t('gashapon.failTitle'), content: (err as Error).message, showCancel: false })
  }
}

function openPayUrl(url: string) {
  if (!url) return
  // #ifdef H5
  window.open(url, '_blank')
  // #endif
  // #ifndef H5
  uni.setClipboardData({
    data: url,
    success: () => uni.showToast({ title: '支付链接已复制', icon: 'none' }),
  })
  // #endif
}

function closePaySheet() {
  if (!paySubmitting.value) paySheetOpen.value = false
}

function showCouponTip() {
  uni.showToast({ title: '暂无可用优惠券', icon: 'none' })
}

function showLoyaltyTip() {
  uni.showToast({ title: '吉祥值不足，暂时无法抵扣', icon: 'none' })
}

async function confirmPay() {
  if (paySubmitting.value) return
  if (!payAgreed.value) {
    uni.showToast({ title: '请先勾选已满18岁并同意相关协议', icon: 'none' })
    return
  }
  if (payMethod.value === 'WALLET' && !canUseWallet.value) {
    uni.showToast({ title: '余额不足，请选择其他支付方式', icon: 'none' })
    return
  }
  acceptDrawAgreement(auth.user?.userId)
  paySubmitting.value = true
  paySheetOpen.value = false
  try {
    await buy(payCount.value, payMethod.value, paySkipAnimation.value)
  } finally {
    paySubmitting.value = false
  }
}

function onRefresh() {
  void refreshAll()
  uni.showToast({ title: t('gashapon.refresh'), icon: 'none' })
}

function showRules() {
  uni.showModal({
    title: t('gashapon.ruleTitle'),
    content: t('gashapon.rulesText'),
    showCancel: false,
    confirmText: t('common.confirm'),
  })
}

function backToDraw() {
  phase.value = 'idle'
  record.value = null
  failed.value = false
  void refreshAll()
}

function drawAgain() {
  const count = record.value?.count ?? selectedCount.value ?? 1
  backToDraw()
  openPaySheet(count)
}

onLoad(async (query) => {
  let raw = Number(query?.configId ?? query?.poolId ?? 0)
  // #ifdef H5
  if (!raw && typeof window !== 'undefined') {
    const match = window.location.hash.match(/[?&]configId=(\d+)/)
    if (match) raw = Number(match[1])
  }
  // #endif
  if (Number.isFinite(raw) && raw > 0) {
    configId.value = raw
  } else {
    const pools = await gashaponApi.listPlayPools('gashapon').catch(() => [])
    if (pools.length > 0) configId.value = pools[pools.length - 1].poolId
  }
  await loadDetail()
  await Promise.allSettled([loadRecords(), refreshProfile()])
})
onUnload(stopPoll)
onReachBottom(() => {
  if (activeTab.value !== 'prizes' || !hasMorePrizes.value) return
  visiblePrizeCount.value += PRIZE_PAGE_SIZE
})
</script>

<template>
  <view class="gashapon-page">
    <view class="top-area">
    <view class="shipping-bar">
      <text class="shipping-icon">🔔</text>
      <text class="shipping-text">{{ t('gashapon.shippingTip') }}</text>
    </view>

    <template v-if="detail">
      <view class="machine-card">
        <view class="machine-head">
          <view class="machine-title">{{ detail.name }}</view>
          <view class="machine-stats">
            <view class="stat-pill">单价 {{ formatMoney(detail.price) }}/抽</view>
            <view class="stat-pill">共{{ detail.totalTickets }}抽</view>
          </view>
        </view>

        <view class="machine-body">
          <view class="gauge gauge-left">
            <view class="gauge-fill" :style="{ height: progressPercent + '%' }"></view>
          </view>
          <view class="machine-stage">
            <image v-if="heroImage" class="hero-image" :src="heroImage" mode="aspectFill" />
            <view v-else class="hero-placeholder">🎁</view>
            <view class="stage-glow"></view>
            <view v-if="heroTag" class="hero-tag">{{ heroTag }}</view>
          </view>
          <view class="gauge gauge-right">
            <view class="gauge-fill" :style="{ height: progressPercent + '%' }"></view>
          </view>
          <view class="gauge-label gauge-label-left">{{ progressPercent }}%</view>
          <view class="gauge-label gauge-label-right">{{ progressPercent }}%</view>
        </view>

        <view class="machine-foot">
          <view class="remaining-box">剩<text class="remaining-num">{{ detail.remainingTickets }}</text>抽</view>
          <view class="knob" :class="{ disabled: isSettled || remaining <= 0 }" @click="onKnobClick">
            <view class="knob-inner">抽</view>
          </view>
        </view>
        <view class="play-hint" @click="onKnobClick">{{ t('gashapon.clickToPlay') }}</view>
      </view>

      <view class="side-actions">
        <view class="side-btn" @click="showRules">{{ t('gashapon.rules') }}</view>
        <view class="side-btn" @click="onRefresh">{{ t('gashapon.refresh') }}</view>
      </view>

      <view class="tab-bar">
        <view class="tab" :class="{ active: activeTab === 'prizes' }" @click="activeTab = 'prizes'">
          {{ t('gashapon.overviewTab') }}
        </view>
        <view class="tab" :class="{ active: activeTab === 'records' }" @click="activeTab = 'records'">
          {{ t('gashapon.records') }}
        </view>
      </view>
    </template>
    </view>

    <template v-if="detail">
      <view v-if="activeTab === 'prizes'" class="prize-grid">
        <view v-for="card in visiblePrizeCards" :key="card.key" class="prize-card">
          <view class="prize-image-wrap">
            <image v-if="card.imageUrl" class="prize-image" :src="card.imageUrl" mode="aspectFill" />
            <view v-else class="prize-placeholder">{{ card.special ? '🍀' : '🎁' }}</view>
            <view class="grade-tag">{{ card.badge }}</view>
            <view v-if="card.count" class="qty-tag">×{{ card.count }}</view>
          </view>
          <view class="prize-name">{{ card.name }}</view>
          <view class="prize-meta">{{ card.meta }}</view>
        </view>
        <view v-if="prizeCards.length === 0" class="empty-panel">{{ t('gashapon.empty') }}</view>
      </view>

      <view v-else class="records-panel">
        <view v-if="feedRows.length > 0" class="feed-card">
          <view v-for="row in feedRows" :key="row.key" class="feed-row">
            <view class="feed-head">
              <image class="feed-avatar" :src="row.avatar" mode="aspectFill" />
              <text class="feed-user">{{ row.nickname }}</text>
              <text class="feed-badge">{{ row.badge }}</text>
            </view>
            <view class="feed-divider" />
            <view class="feed-body">
              <text class="feed-name">{{ row.name }}</text>
              <view class="feed-side">
                <text class="feed-count">×1</text>
                <image v-if="row.image" class="feed-thumb" :src="row.image" mode="aspectFill" />
                <view v-else class="feed-thumb feed-thumb-empty">🎁</view>
              </view>
            </view>
          </view>
        </view>
        <view v-else class="empty-panel">{{ t('gashapon.recordEmpty') }}</view>
      </view>

      <view class="draw-bar">
        <view class="fire-toggle" :class="{ active: fireMode }" @click="toggleFireMode">
          <text>{{ fireMode ? t('gashapon.normalMode') : t('gashapon.fireMode') }}</text>
          <view class="route-arrow">
            <view class="route-row">
              <view class="route-bar" />
              <view class="route-head right" />
            </view>
            <view class="route-row">
              <view class="route-head left" />
              <view class="route-bar" />
            </view>
          </view>
        </view>
        <view class="draw-counts">
          <view
            v-for="(opt, index) in countOptions"
            :key="opt.value"
            class="count-chip"
            :class="{
              selected: selectedCount === opt.value,
              disabled: opt.disabled || phase !== 'idle' || isSettled,
              hot: index === countOptions.length - 1,
            }"
            @click="onCountTap(opt.value)"
          >
            {{ opt.label }}
          </view>
        </view>
      </view>

      <view v-if="phase !== 'idle'" class="phase-mask" :class="{ 'win-mask': phase === 'done' }">
        <view v-if="phase !== 'done'" class="phase-card">
          <view class="phase-egg" :class="{ shake: phase !== 'submitting' }">🥚</view>
          <view class="phase-text">
            {{
              phase === 'submitting'
                ? t('gashapon.submitting')
                : phase === 'polling'
                  ? t('gashapon.submitted')
                  : t('gashapon.revealing')
            }}
          </view>
          <view v-if="phase !== 'revealing'" class="spinner"></view>
        </view>

        <view v-else class="win-card" @click.stop>
          <template v-if="record">
            <view class="win-banner">
              <text class="win-banner-text">{{ resultHasPrize ? '恭喜您抽中' : '谢谢参与' }}</text>
            </view>

            <view class="win-subtitle">
              <view class="win-subtitle-line" />
              <text>{{ resultHasPrize ? '赏品已自动放入吉仓' : '本次未抽中赏品' }}</text>
              <view class="win-subtitle-line flip" />
            </view>

            <view v-if="resultHasPrize" class="win-prizes" :class="{ single: resultPrizeGroups.length === 1 }">
              <view v-for="(group, i) in resultPrizeGroups" :key="i" class="win-prize">
                <view class="win-prize-media">
                  <image
                    v-if="entryImage(group.entry)"
                    class="win-prize-image"
                    :src="entryImage(group.entry)"
                    mode="aspectFit"
                  />
                  <text v-else class="win-prize-fallback">🎁</text>
                  <view class="win-prize-badge">{{ entryBadge(group.entry) }}</view>
                  <view v-if="group.count > 1" class="win-prize-count">×{{ group.count }}</view>
                </view>
                <text class="win-prize-name">{{ group.entry.name }}</text>
              </view>
            </view>

            <view v-if="specialWon.length > 0" class="special-won">
              <view class="special-won-title">✨ {{ t('gashapon.specialTriggered') }}</view>
              <view v-for="p in specialWon" :key="p.prizeIndex" class="special-won-row">
                <text>{{ kindBadge(p.specialKind) }}</text>
                <text>{{ specialLine(p) }}</text>
                <view class="special-progress">
                  <view class="special-progress-fill" :style="{ width: specialPercent(p) + '%' }"></view>
                </view>
              </view>
            </view>
            <view v-if="isSettled" class="settled-tip">{{ t('gashapon.settledTip') }}</view>

            <view class="win-actions">
              <view class="win-btn primary" @click="backToDraw">确定</view>
              <view v-if="!isSettled" class="win-btn" @click="drawAgain">再来一次</view>
            </view>
          </template>

          <template v-else-if="failed">
            <view class="win-banner">
              <text class="win-banner-text">购买失败</text>
            </view>
            <view class="win-subtitle">
              <view class="win-subtitle-line" />
              <text>{{ t('gashapon.failText') }}</text>
              <view class="win-subtitle-line flip" />
            </view>
            <view class="win-actions single">
              <view class="win-btn primary" @click="backToDraw">确定</view>
            </view>
          </template>
        </view>
      </view>

      <view v-if="paySheetOpen" class="pay-mask" @click="closePaySheet">
        <view class="pay-sheet" @click.stop>
          <view class="pay-close" @click="closePaySheet">
            <uni-icons type="closeempty" size="20" color="#cfd8cc" />
          </view>
          <view class="pay-amount">¥{{ payAmountText }}</view>
          <view class="pay-hint">⚠ 请核对支付信息无误后再支付</view>

          <view class="pay-row" @click="showCouponTip">
            <text class="pay-label">优惠券</text>
            <view class="pay-value">暂无优惠券 <text class="pay-arrow">›</text></view>
          </view>
          <view class="pay-row">
            <text class="pay-label">吉祥值抵扣</text>
            <view class="pay-loyalty" @click="showLoyaltyTip">
              <text>0吉祥值</text>
              <view class="pay-switch"><view class="pay-switch-knob" /></view>
            </view>
          </view>

          <view class="pay-methods">
            <view
              v-for="m in payMethods"
              :key="m.value"
              class="pay-method"
              :class="{ selected: payMethod === m.value }"
              @click="payMethod = m.value"
            >
              <view class="pay-method-icon" :class="m.iconClass">{{ m.icon }}</view>
              <text class="pay-method-label">{{ m.label }}</text>
              <text v-if="m.value === 'WALLET'" class="pay-method-balance">
                （¥{{ walletBalance.toFixed(2) }}）
              </text>
              <view class="pay-radio" :class="{ checked: payMethod === m.value }">
                <view v-if="payMethod === m.value" class="pay-radio-dot" />
              </view>
            </view>
          </view>

          <view class="pay-option" @click="paySkipAnimation = !paySkipAnimation">
            <view class="pay-check" :class="{ checked: paySkipAnimation }">
              <text v-if="paySkipAnimation">✓</text>
            </view>
            <text>跳过抽赏动画（内存较小的机型建议勾选）</text>
          </view>
          <view class="pay-option" @click="payAgreed = !payAgreed">
            <view class="pay-check" :class="{ checked: payAgreed }">
              <text v-if="payAgreed">✓</text>
            </view>
            <text>我已满18岁，已阅读并同意《用户协议》《消费者权益保障措施说明》</text>
          </view>

          <view class="pay-confirm" :class="{ disabled: !payAgreed || paySubmitting }" @click="confirmPay">
            确认信息并支付
          </view>
        </view>
      </view>
    </template>

    <view v-else class="empty-panel page-empty">{{ t('gashapon.empty') }}</view>
  </view>
</template>

<style scoped lang="scss">
$neon: #b6ff3b;
$neon-soft: rgba(182, 255, 59, 0.45);
$orange: #ff9f1a;
$bg: #050906;

.gashapon-page {
  position: relative;
  min-height: 100vh;
  padding: 20rpx 24rpx 240rpx;
  background:
    radial-gradient(circle at 50% 0%, rgba(34, 110, 62, 0.55), transparent 46%),
    radial-gradient(circle at 0% 40%, rgba(13, 74, 39, 0.35), transparent 40%),
    $bg;
  color: #ecf8e3;
}

// 上方区域固定：滚动时只让下面的奖品/记录滚动
.top-area {
  position: sticky;
  top: 0;
  /* #ifdef H5 */
  top: var(--window-top, 0px);
  /* #endif */
  z-index: 10;
  margin: -20rpx -24rpx 0;
  padding: 20rpx 24rpx 12rpx;
  background:
    radial-gradient(circle at 50% 0%, rgba(34, 110, 62, 0.55), transparent 46%),
    $bg;
  box-shadow: 0 16rpx 30rpx rgba(0, 0, 0, 0.45);
}

.shipping-bar {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-bottom: 18rpx;
  padding: 14rpx 20rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.24);
  border-radius: 999rpx;
  background: rgba(20, 52, 28, 0.55);
  color: #dfffd2;
  font-size: 24rpx;

  .shipping-icon {
    font-size: 26rpx;
  }

  .shipping-text {
    flex: 1;
    min-width: 0;
  }
}

.machine-card {
  position: relative;
  margin-right: 58rpx;
  padding: 26rpx 22rpx 30rpx;
  border: 2rpx solid rgba(182, 255, 59, 0.42);
  border-radius: 36rpx;
  background:
    linear-gradient(160deg, rgba(28, 86, 52, 0.92), rgba(6, 24, 14, 0.97) 62%),
    #07120b;
  box-shadow:
    0 0 40rpx rgba(61, 255, 128, 0.18),
    inset 0 0 60rpx rgba(46, 255, 123, 0.08);

  &::before {
    content: '';
    position: absolute;
    inset: 10rpx;
    border: 1rpx solid rgba(182, 255, 59, 0.16);
    border-radius: 28rpx;
    pointer-events: none;
  }
}

.machine-head {
  position: relative;
  z-index: 1;
  text-align: center;

  .machine-title {
    overflow: hidden;
    color: $neon;
    font-size: 34rpx;
    font-weight: 700;
    text-overflow: ellipsis;
    text-shadow: 0 0 18rpx rgba(182, 255, 59, 0.55);
    white-space: nowrap;
  }

  .machine-stats {
    display: flex;
    justify-content: center;
    gap: 14rpx;
    margin-top: 14rpx;

    .stat-pill {
      padding: 6rpx 18rpx;
      border: 1rpx solid rgba(182, 255, 59, 0.45);
      border-radius: 999rpx;
      background: rgba(15, 38, 23, 0.8);
      color: #eaffd9;
      font-size: 22rpx;
    }
  }
}

.machine-body {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18rpx;
  margin-top: 24rpx;
  padding: 0 34rpx;

  .machine-stage {
    position: relative;
    flex: 1;
    height: 380rpx;
    overflow: hidden;
    border: 3rpx solid rgba(182, 255, 59, 0.6);
    border-radius: 26rpx;
    background: radial-gradient(circle at 50% 40%, #154523, #06140c 72%);
    box-shadow:
      0 0 28rpx rgba(71, 255, 136, 0.35),
      inset 0 0 36rpx rgba(7, 20, 12, 0.8);
  }

  .hero-image,
  .hero-placeholder {
    width: 100%;
    height: 100%;
  }

  .hero-image {
    display: block;
  }

  .hero-placeholder {
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 150rpx;
  }

  .stage-glow {
    position: absolute;
    inset: auto 0 0;
    height: 45%;
    background: linear-gradient(180deg, transparent, rgba(0, 0, 0, 0.32));
    pointer-events: none;
  }

  .hero-tag {
    position: absolute;
    left: 18rpx;
    bottom: 18rpx;
    padding: 8rpx 18rpx;
    border-radius: 999rpx;
    background: linear-gradient(90deg, rgba(255, 159, 26, 0.92), rgba(255, 214, 92, 0.92));
    color: #251300;
    font-size: 22rpx;
    font-weight: 700;
  }

  .gauge {
    position: relative;
    width: 22rpx;
    height: 300rpx;
    overflow: hidden;
    border: 1rpx solid rgba(182, 255, 59, 0.4);
    border-radius: 999rpx;
    background: rgba(4, 12, 7, 0.7);

    .gauge-fill {
      position: absolute;
      right: 0;
      bottom: 0;
      left: 0;
      background:
        repeating-linear-gradient(180deg, rgba(0, 0, 0, 0.2) 0 4rpx, transparent 4rpx 11rpx),
        linear-gradient(180deg, #f8ffb0, $neon 35%, #24e676);
      box-shadow: 0 0 18rpx rgba(182, 255, 59, 0.8);
      transition: height 0.45s ease;
    }
  }

  .gauge-label {
    position: absolute;
    top: 50%;
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
    background: rgba(26, 58, 32, 0.85);
    color: $neon;
    font-size: 20rpx;
    transform: translateY(-50%);
  }

  .gauge-label-left {
    left: 0;
  }

  .gauge-label-right {
    right: 0;
  }
}

.machine-foot {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 18rpx 30rpx 0;

  .remaining-box {
    padding: 12rpx 22rpx;
    border: 2rpx solid rgba(182, 255, 59, 0.6);
    border-radius: 14rpx;
    background: rgba(5, 16, 9, 0.9);
    color: #eaffd9;
    font-size: 24rpx;
    box-shadow: inset 0 0 18rpx rgba(182, 255, 59, 0.12);

    .remaining-num {
      margin: 0 6rpx;
      color: $neon;
      font-size: 34rpx;
      font-weight: 700;
    }
  }

  .knob {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 150rpx;
    height: 150rpx;
    border: 8rpx solid rgba(255, 192, 82, 0.55);
    border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #ffd778, $orange 45%, #e06b08 100%);
    box-shadow:
      0 10rpx 0 #a94e04,
      0 0 34rpx rgba(255, 159, 26, 0.55);
    transition: transform 0.12s ease;

    &:active {
      transform: translateY(6rpx) scale(0.97);
    }

    &.disabled {
      opacity: 0.45;
    }

    .knob-inner {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 92rpx;
      height: 92rpx;
      border: 4rpx solid rgba(255, 246, 196, 0.7);
      border-radius: 50%;
      color: #3a1700;
      font-size: 38rpx;
      font-weight: 800;
    }
  }
}

.play-hint {
  margin: 10rpx 40rpx 0 0;
  color: rgba(234, 255, 217, 0.65);
  font-size: 22rpx;
  text-align: right;
}

.side-actions {
  position: absolute;
  top: 540rpx;
  right: 0;
  display: flex;
  flex-direction: column;
  gap: 12rpx;
  z-index: 2;

  .side-btn {
    width: 64rpx;
    padding: 16rpx 10rpx;
    border: 1rpx solid rgba(182, 255, 59, 0.38);
    border-right: none;
    border-radius: 16rpx 0 0 16rpx;
    background: rgba(11, 32, 18, 0.92);
    color: $neon;
    font-size: 20rpx;
    line-height: 1.35;
    text-align: center;
    writing-mode: vertical-rl;
  }
}

.tab-bar {
  display: flex;
  justify-content: center;
  gap: 70rpx;
  margin: 28rpx 0 18rpx;

  .tab {
    position: relative;
    padding: 10rpx 26rpx 12rpx;
    border-radius: 999rpx;
    color: rgba(222, 255, 205, 0.55);
    font-size: 28rpx;
    font-weight: 600;

    &.active {
      background: linear-gradient(90deg, #d8ff9a, $neon 60%, #4dff9b);
      box-shadow: 0 0 22rpx rgba(182, 255, 59, 0.42);
      color: #071007;
    }
  }
}

.prize-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  padding-bottom: 20rpx;

  .prize-card {
    box-sizing: border-box;
    width: calc(33.333% - 8rpx);
    padding: 10rpx;
    border: 2rpx solid rgba(255, 255, 255, 0.72);
    border-radius: 18rpx;
    background: linear-gradient(160deg, rgba(21, 42, 26, 0.9), rgba(7, 17, 10, 0.94));
    box-shadow:
      0 0 0 1rpx rgba(182, 255, 59, 0.18),
      0 8rpx 18rpx rgba(0, 0, 0, 0.24);
  }

  .prize-image-wrap {
    position: relative;
    height: 190rpx;
    overflow: hidden;
    border-radius: 12rpx;
    background: radial-gradient(circle at 50% 35%, #1d512d, #07110b 78%);
  }

  .prize-image,
  .prize-placeholder {
    width: 100%;
    height: 100%;
  }

  .prize-placeholder {
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 80rpx;
  }

  .grade-tag {
    position: absolute;
    top: 8rpx;
    left: 8rpx;
    padding: 4rpx 10rpx;
    border-radius: 8rpx;
    background: linear-gradient(90deg, rgba(255, 159, 26, 0.95), rgba(255, 210, 90, 0.95));
    color: #2a1600;
    font-size: 18rpx;
    font-weight: 700;
  }

  .qty-tag {
    position: absolute;
    top: 8rpx;
    right: 8rpx;
    padding: 2rpx 8rpx;
    border-radius: 8rpx;
    background: rgba(0, 0, 0, 0.55);
    color: $neon;
    font-size: 18rpx;
  }

  .prize-name {
    display: -webkit-box;
    overflow: hidden;
    margin-top: 10rpx;
    color: #f1ffe8;
    font-size: 22rpx;
    line-height: 1.3;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .prize-meta {
    overflow: hidden;
    margin-top: 4rpx;
    color: rgba(214, 235, 202, 0.62);
    font-size: 18rpx;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.records-panel {
  min-height: 300rpx;
  padding: 0;
}

.feed-card {
  padding: 6rpx 28rpx;
  border: 2rpx solid rgba(125, 255, 77, 0.32);
  border-radius: 28rpx;
  background: linear-gradient(180deg, rgba(10, 42, 22, 0.96), rgba(4, 14, 8, 0.96));
  box-shadow: inset 0 0 30rpx rgba(63, 255, 90, 0.06);
}

.feed-row {
  padding: 22rpx 0;
  border-bottom: 1rpx dashed rgba(182, 255, 59, 0.22);
}

.feed-row:last-child {
  border-bottom: 0;
}

.feed-head {
  display: flex;
  align-items: center;
  gap: 12rpx;
}

.feed-avatar {
  width: 44rpx;
  height: 44rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.4);
  border-radius: 50%;
  background: #0a1a0e;
}

.feed-user {
  color: #eaffd9;
  font-size: 24rpx;
}

.feed-badge {
  margin-left: 4rpx;
  padding: 4rpx 14rpx;
  border-radius: 6rpx;
  background: linear-gradient(90deg, #ffe08a, #ffb84d);
  color: #2a1700;
  font-size: 20rpx;
  font-weight: 700;
}

.feed-divider {
  margin: 16rpx 0;
  border-top: 1rpx dashed rgba(182, 255, 59, 0.22);
}

.feed-body {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.feed-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: #f2ffe8;
  font-size: 28rpx;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.feed-side {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 12rpx;
}

.feed-count {
  color: rgba(214, 235, 202, 0.7);
  font-size: 22rpx;
}

.feed-thumb {
  width: 64rpx;
  height: 64rpx;
  border-radius: 10rpx;
  background: #0a1a0e;
}

.feed-thumb-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 34rpx;
}

.empty-panel {
  width: 100%;
  padding: 80rpx 20rpx;
  color: rgba(214, 235, 202, 0.55);
  font-size: 26rpx;
  text-align: center;
}

.page-empty {
  margin-top: 120rpx;
}

.draw-bar {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 16rpx 22rpx calc(16rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid rgba(182, 255, 59, 0.22);
  background: rgba(4, 11, 6, 0.96);
  box-shadow: 0 -12rpx 40rpx rgba(0, 0, 0, 0.5);

  .fire-toggle {
    position: absolute;
    top: -70rpx;
    right: 22rpx;
    display: flex;
    align-items: center;
    gap: 6rpx;
    padding: 12rpx 24rpx;
    border-radius: 999rpx;
    background: linear-gradient(135deg, #d6ff73, #58e95f);
    color: #0b210e;
    font-size: 24rpx;
    font-weight: 700;
    box-shadow: 0 0 20rpx rgba(82, 255, 100, 0.35);

    &.active {
      color: #2a1600;
      background: linear-gradient(135deg, #ffe08a, #ff9f1a);
      box-shadow: 0 0 20rpx rgba(255, 159, 26, 0.4);
    }

    .route-arrow {
      display: flex;
      flex-direction: column;
      justify-content: center;
      gap: 3rpx;
      width: 28rpx;
      height: 20rpx;
    }

    .route-row {
      display: flex;
      align-items: center;
      height: 6rpx;
    }

    .route-bar {
      flex: 1;
      height: 2rpx;
      background: currentColor;
    }

    .route-head {
      width: 0;
      height: 0;
      border-top: 4rpx solid transparent;
      border-bottom: 4rpx solid transparent;
    }

    .route-head.right {
      border-left: 6rpx solid currentColor;
    }

    .route-head.left {
      border-right: 6rpx solid currentColor;
    }
  }

  .draw-counts {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: 8rpx;
    min-width: 0;
  }

  .count-chip {
    display: flex;
    flex: 1 1 0;
    align-items: center;
    justify-content: center;
    box-sizing: border-box;
    min-width: 0;
    height: 82rpx;
    padding: 0 6rpx;
    border: 2rpx solid rgba(223, 255, 170, 0.8);
    border-radius: 999rpx;
    background: radial-gradient(circle at 30% 20%, #f0ffc0, #b9ff58 38%, #4de85e 100%);
    color: #0d2a12;
    font-size: 26rpx;
    font-weight: 700;
    white-space: nowrap;
    box-shadow:
      inset 0 -8rpx 12rpx rgba(22, 120, 44, 0.35),
      0 0 18rpx rgba(63, 255, 90, 0.32);

    &.hot {
      color: #fff;
      background: radial-gradient(circle at 30% 20%, #fff2b0, #ffb232 38%, #ff7a18 100%);
      border-color: rgba(255, 226, 150, 0.9);
      box-shadow:
        inset 0 -8rpx 12rpx rgba(170, 72, 0, 0.32),
        0 0 22rpx rgba(255, 150, 40, 0.42);
    }

    &.selected {
      border-color: #fff;
      box-shadow:
        0 0 0 4rpx rgba(255, 255, 255, 0.9),
        0 0 22rpx rgba(255, 220, 120, 0.55);
    }

    &.disabled {
      opacity: 0.35;
    }
  }

}

.phase-mask {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  background: rgba(2, 7, 4, 0.82);

  &.win-mask {
    background: rgba(2, 7, 4, 0.55);
  }
}

.phase-card {
  width: 100%;
  max-width: 520rpx;
  padding: 48rpx 30rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.4);
  border-radius: 28rpx;
  background: linear-gradient(160deg, #102a19, #06100a);
  text-align: center;

  .phase-egg {
    margin-bottom: 20rpx;
    font-size: 110rpx;
  }

  .shake {
    animation: shake 0.5s infinite;
  }

  .phase-text {
    color: #eaffd9;
    font-size: 28rpx;
  }

  .spinner {
    width: 44rpx;
    height: 44rpx;
    margin: 24rpx auto 0;
    border: 4rpx solid rgba(182, 255, 59, 0.2);
    border-top-color: $neon;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }
}

.win-card {
  width: 100%;
  max-width: 680rpx;
  max-height: 86vh;
  overflow-y: auto;
  padding: 0 26rpx 30rpx;
  border: 3rpx solid rgba(125, 255, 77, 0.75);
  border-radius: 34rpx;
  background: linear-gradient(180deg, #0b2413 0%, #06120a 72%);
  box-shadow:
    0 0 0 2rpx rgba(125, 255, 77, 0.18),
    0 0 42rpx rgba(63, 255, 90, 0.38),
    inset 0 0 36rpx rgba(63, 255, 90, 0.08);
  text-align: center;
  animation: win-pop 0.26s ease-out;
}

.win-banner {
  margin: 0 -26rpx;
  padding: 22rpx 26rpx 20rpx;
  border-radius: 30rpx 30rpx 0 0;
  background: linear-gradient(180deg, #2be06a, #0e8f3f);
}

.win-banner-text {
  display: block;
  padding: 14rpx 32rpx;
  border: 2rpx solid #9dff6b;
  border-radius: 12rpx;
  background: #041008;
  color: #f4ffe9;
  font-size: 40rpx;
  font-weight: 900;
  letter-spacing: 4rpx;
  text-shadow: 0 0 18rpx rgba(157, 255, 107, 0.65);
}

.win-subtitle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16rpx;
  margin: 24rpx 0 26rpx;
  color: #e6ffd9;
  font-size: 26rpx;
}

.win-subtitle-line {
  position: relative;
  width: 64rpx;
  height: 2rpx;
  background: linear-gradient(90deg, transparent, #7dff4d);

  &.flip {
    transform: scaleX(-1);
  }

  &::after {
    content: '';
    position: absolute;
    top: 50%;
    right: 0;
    width: 10rpx;
    height: 10rpx;
    border-top: 2rpx solid #7dff4d;
    border-right: 2rpx solid #7dff4d;
    transform: translateY(-50%) rotate(45deg);
  }
}

.win-prizes {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-bottom: 22rpx;

  &.single {
    justify-content: center;

    .win-prize {
      width: 340rpx;
    }

    .win-prize-media {
      height: 380rpx;
    }
  }
}

.win-prize {
  width: calc((100% - 32rpx) / 3);
  min-width: 0;
}

.win-prize-media {
  position: relative;
  width: 100%;
  height: 200rpx;
  overflow: hidden;
  border: 2rpx solid rgba(157, 255, 107, 0.65);
  border-radius: 16rpx;
  background: linear-gradient(180deg, #f8fbf2, #e2f2d2);
  box-shadow: inset 0 0 18rpx rgba(0, 0, 0, 0.06);
}

.win-prize-image {
  box-sizing: border-box;
  width: 100%;
  height: 100%;
  padding: 10rpx;
}

.win-prize-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-size: 70rpx;
}

.win-prize-badge {
  position: absolute;
  left: 0;
  bottom: 0;
  padding: 6rpx 18rpx;
  border-radius: 0 14rpx 0 14rpx;
  background: linear-gradient(90deg, #d8ff9a, #7dff4d);
  color: #061007;
  font-size: 24rpx;
  font-weight: 800;
}

.win-prize-count {
  position: absolute;
  right: 8rpx;
  bottom: 8rpx;
  padding: 4rpx 10rpx;
  color: #061007;
  font-size: 22rpx;
  font-weight: 900;
  line-height: 1;
  background: linear-gradient(180deg, #fff3bf, #f3d27a);
  border: 2rpx solid rgba(255, 255, 255, 0.6);
  border-radius: 999rpx;
  box-shadow: 0 4rpx 10rpx rgba(0, 0, 0, 0.25);
}

.win-prize-name {
  display: block;
  margin-top: 10rpx;
  overflow: hidden;
  color: #eaffd9;
  font-size: 22rpx;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.special-won {
  margin: 4rpx 0 22rpx;
  padding: 16rpx;
  border: 1rpx dashed rgba(255, 159, 26, 0.6);
  border-radius: 14rpx;
  background: rgba(255, 159, 26, 0.06);
  text-align: left;
}

.special-won-title {
  margin-bottom: 10rpx;
  color: $orange;
  font-size: 24rpx;
  font-weight: 600;
}

.special-won-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10rpx;
  padding: 6rpx 0;
  color: #f1ffe8;
  font-size: 22rpx;
}

.special-progress {
  flex-basis: 100%;
  height: 8rpx;
  overflow: hidden;
  border-radius: 999rpx;
  background: rgba(182, 255, 59, 0.14);
}

.special-progress-fill {
  height: 100%;
  background: linear-gradient(90deg, $neon, #4dff9b);
}

.settled-tip {
  margin-bottom: 18rpx;
  color: rgba(234, 255, 217, 0.7);
  font-size: 24rpx;
}

.win-actions {
  display: flex;
  gap: 18rpx;
  margin-top: 8rpx;

  &.single {
    justify-content: center;

    .win-btn {
      flex: 0 0 70%;
    }
  }
}

.win-btn {
  flex: 1;
  padding: 20rpx 0;
  border: 2rpx solid transparent;
  border-radius: 999rpx;
  background: linear-gradient(95deg, #c7ff7a, #58f07a 60%, #2fd96a);
  color: #041007;
  font-size: 30rpx;
  font-weight: 800;
  box-shadow: 0 0 18rpx rgba(88, 240, 122, 0.3);

  &.primary {
    background: linear-gradient(95deg, #f2ffb0, #c7ff5a 55%, #8dff4d);
    box-shadow: 0 0 22rpx rgba(182, 255, 59, 0.42);
  }
}

@keyframes win-pop {
  from {
    opacity: 0;
    transform: scale(0.88);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}

/* 支付弹层 */
.pay-mask {
  position: fixed;
  inset: 0;
  z-index: 30;
  display: flex;
  align-items: flex-end;
  background: rgba(0, 0, 0, 0.62);
}

.pay-sheet {
  position: relative;
  box-sizing: border-box;
  width: 100%;
  max-height: 90vh;
  overflow-y: auto;
  padding: 34rpx 32rpx calc(34rpx + env(safe-area-inset-bottom));
  border-radius: 36rpx 36rpx 0 0;
  background: #1f2326;
  color: #f4f8f2;
}

.pay-close {
  position: absolute;
  top: 24rpx;
  right: 26rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 64rpx;
  height: 64rpx;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.08);
}

.pay-amount {
  margin-top: 8rpx;
  text-align: center;
  color: #fff;
  font-size: 72rpx;
  font-weight: 800;
}

.pay-hint {
  margin: 10rpx 0 30rpx;
  text-align: center;
  color: #c7cec4;
  font-size: 24rpx;
}

.pay-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 0;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.08);
}

.pay-label {
  font-size: 28rpx;
  color: #e8eee4;
}

.pay-value {
  font-size: 26rpx;
  color: #aab4a7;
}

.pay-arrow {
  margin-left: 8rpx;
  font-size: 32rpx;
}

.pay-loyalty {
  display: flex;
  align-items: center;
  gap: 16rpx;
  color: #aab4a7;
  font-size: 26rpx;
}

.pay-switch {
  box-sizing: border-box;
  width: 74rpx;
  height: 42rpx;
  padding: 4rpx;
  border-radius: 999rpx;
  background: rgba(255, 255, 255, 0.14);
}

.pay-switch-knob {
  width: 34rpx;
  height: 34rpx;
  border-radius: 50%;
  background: #fff;
}

.pay-methods {
  margin: 23rpx 0 12rpx;
  overflow: hidden;
  border-radius: 22rpx;
  background: rgba(255, 255, 255, 0.06);
}

.pay-method {
  display: flex;
  align-items: center;
  gap: 16rpx;
  padding: 24rpx 22rpx;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.06);
}

.pay-method:last-child {
  border-bottom: none;
}

.pay-method-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 58rpx;
  height: 58rpx;
  border-radius: 50%;
  font-size: 28rpx;
  font-weight: 800;
}

.pay-method-icon.wallet {
  background: #f5c542;
  color: #5a4300;
}

.pay-method-icon.alipay {
  background: #1677ff;
  color: #fff;
}

.pay-method-icon.wechat {
  background: #21c15e;
  color: #fff;
}

.pay-method-label {
  font-size: 30rpx;
  font-weight: 600;
}

.pay-method-balance {
  color: #aab4a7;
  font-size: 24rpx;
}

.pay-radio {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40rpx;
  height: 40rpx;
  margin-left: auto;
  border: 2rpx solid rgba(200, 255, 122, 0.4);
  border-radius: 50%;
}

.pay-radio.checked {
  border-color: #b6ff3b;
  background: #b6ff3b;
}

.pay-radio-dot {
  width: 18rpx;
  height: 18rpx;
  border-radius: 50%;
  background: #1a2412;
}

.pay-option {
  display: flex;
  align-items: flex-start;
  gap: 14rpx;
  margin-top: 24rpx;
  color: #c7cec4;
  font-size: 24rpx;
  line-height: 1.5;
}

.pay-check {
  box-sizing: border-box;
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 36rpx;
  height: 36rpx;
  border: 2rpx solid rgba(200, 255, 122, 0.4);
  border-radius: 50%;
  color: #18210f;
  font-size: 24rpx;
  font-weight: 800;
}

.pay-check.checked {
  border-color: #b6ff3b;
  background: #b6ff3b;
}

.pay-confirm {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 92rpx;
  margin-top: 30rpx;
  border-radius: 999rpx;
  background: linear-gradient(90deg, #d8ff9a, #b6ff3b 60%, #4dff9b);
  color: #071007;
  font-size: 32rpx;
  font-weight: 800;
}

.pay-confirm.disabled {
  opacity: 0.5;
  filter: grayscale(1);
  pointer-events: none;
}

@keyframes shake {
  0% { transform: rotate(-8deg); }
  50% { transform: rotate(8deg); }
  100% { transform: rotate(-8deg); }
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
