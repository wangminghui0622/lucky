<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onLoad, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as couponApi from '@/services/coupon'
import * as memoryMatchApi from '@/services/memoryMatch'
import * as userApi from '@/services/user'
import { useAuthStore } from '@/store/authStore'
import { acceptDrawAgreement, hasAcceptedDrawAgreement } from '@/utils/storage'
import { formatMoney, formatUnix } from '@/utils/format'
import { randomUUID } from '@/utils/id'

import type {
  CouponItem,
  DigPrizeItem,
  MemoryMatchBackPreset,
  MemoryMatchConfigResponse,
  MemoryMatchFacePreset,
  MemoryMatchKingReign,
  MemoryMatchKingStatus,
  MemoryMatchQuoteResponse,
  MemoryMatchRecordItem,
  MemoryMatchRoundActionResponse,
  MemoryMatchRoundResponse,
  MemoryMatchSessionResponse,
  MemoryMatchSettlementView,
} from '@/services/types'

// 记忆翻牌：购买牌局 → 命运选择 → 配对牌局 → 终局结算（web MemoryMatch 页同流程；
// localStorage 断点续玩换 uni storage；a-modal 结算换弹层视图；img 换 image）
const { t } = useI18n()
const auth = useAuthStore()

// 默认兼容 1 号命运牌局；从主题列表进入时通过 ?configId= 指定后台配置的奖池。
const DEFAULT_CONFIG_ID = 1
const configId = ref(DEFAULT_CONFIG_ID)

function storageKey(): string {
  return `mm_session_${configId.value}`
}

// 会话状态：2 待选命运 / 3 待选第二命运 / 4 游玩中 / 6 已完成 / 7 已过期
const STATE_AWAITING_DESTINY = 2
const STATE_AWAITING_SECOND = 3
const STATE_PLAYING = 4
const STATE_COMPLETED = 6

const config = ref<MemoryMatchConfigResponse | null>(null)
const session = ref<MemoryMatchSessionResponse | null>(null)
const round = ref<MemoryMatchRoundResponse | null>(null)
const buying = ref(false)
const acting = ref(false)
const autoPlaying = ref(false)

// 支付报价：余额 + 优惠券/吉祥值抵扣（券与吉祥值互斥）
const coupons = ref<CouponItem[]>([])
const couponModalOpen = ref(false)
const paySheetOpen = ref(false)
const payAgreed = ref(false)
const paySkipAnimation = ref(false)
const selectedCouponId = ref(0)
const useLoyaltyOffset = ref(false)
const quote = ref<MemoryMatchQuoteResponse | null>(null)
const quoteLoading = ref(false)
const quoteError = ref('')
let quoteRequestId = ''
let quoteSeq = 0

// 支付方式：余额 / 支付宝 / 微信。外部支付创建支付单后由短轮询确认。
const paymentMethod = ref('WALLET')
const paymentMethods = [
  { value: 'WALLET', labelKey: 'memoryMatch.payBalance' },
  { value: 'ALIPAY', labelKey: 'memoryMatch.payAlipay' },
  { value: 'WECHAT', labelKey: 'memoryMatch.payWechat' },
]
const sheetPayMethods = paymentMethods.filter((m) => m.value !== 'WECHAT')
const paymentPending = ref(false)
const pendingPayUrl = ref('')
const pendingPayParams = ref('')
let pendingRequestId = ''
let paymentPollTimer: ReturnType<typeof setInterval> | null = null
// 手牌选中（最多 pairSize 张）
const selectedCards = ref<number[]>([])
const settlement = ref<MemoryMatchSettlementView | null>(null)
const settlementOpen = ref(false)
const buffSelecting = ref(false)
const buffPendingPatternId = ref(0)
const buffOptions = ref<number[]>([])
const buffRevealOpen = ref(false)
const buffRevealPattern = ref(0)
const buffRevealSuccess = ref(false)
let buffRevealTimer: ReturnType<typeof setTimeout> | null = null
const destinyRevealOpen = ref(false)
const destinyRevealCard = ref(0)
const destinyRevealLucky = ref(false)
const destinySelectedPatternId = ref(0)
const destinyPicking = ref(false)
const autoCompleteError = ref(false)
let autoCompleting = false

// 主题页弹层
const faceModalOpen = ref(false)
const backModalOpen = ref(false)
const prizeModalOpen = ref(false)
const championModalOpen = ref(false)
const kingHistory = ref<MemoryMatchKingReign[]>([])
const kingHistoryLoading = ref(false)
const kingHistoryError = ref('')
let kingClockTimer: ReturnType<typeof setInterval> | null = null
let kingLoadSeq = 0
const kingNow = ref(Math.floor(Date.now() / 1000))
const recordsOpen = ref(false)
const recordsLoading = ref(false)
const recordsLoadingMore = ref(false)
const recordsError = ref('')
const matchRecords = ref<MemoryMatchRecordItem[]>([])
const recordsPage = ref(1)
const recordsTotal = ref(0)

// 外观选择（0=默认；购买前 PUT 持久化）
const facePresetId = ref(0)
const backPresetId = ref(0)

const inPlay = computed(
  () =>
    session.value !== null &&
    (session.value.state === STATE_AWAITING_DESTINY ||
      session.value.state === STATE_AWAITING_SECOND ||
      session.value.state === STATE_PLAYING),
)

// 当前玩法几张成碰（配置优先，回合快照兜底）
const pairSize = computed(() => Math.max(2, Number(config.value?.config.pairSize || round.value?.pairSize || 2)))

// 3x3 牌桌：手牌按顺序填入 9 个格子，空位保留牌桌底纹
const boardSlots = computed(() => {
  const hand = round.value?.handCardIds ?? []
  return Array.from({ length: 9 }, (_, i) => ({ key: `slot-${i}`, card: hand[i] ?? 0 }))
})

// 页面展示模式：购买前预览 / 选吉祥卡 / 牌局
const displayMode = computed<'preview' | 'destiny' | 'board' | 'loading'>(() => {
  if (session.value?.state === STATE_AWAITING_DESTINY || session.value?.state === STATE_AWAITING_SECOND) {
    return 'destiny'
  }
  if (inPlay.value) {
    return round.value ? 'board' : 'loading'
  }
  return 'preview'
})

const couponOptions = computed(() => [
  { id: 0, name: t('buy.noCoupon') },
  ...coupons.value.map((c) => ({ id: c.id, name: c.name })),
])
const selectedCoupon = computed(() => coupons.value.find((c) => c.id === selectedCouponId.value) ?? null)
const payableText = computed(() => (quote.value ? formatMoney(fenToYuan(quote.value.payableFen)) : '—'))
const sheetPayableText = computed(() => payableText.value.replace(/\.00$/, ''))
const grossText = computed(() =>
  quote.value ? formatMoney(fenToYuan(quote.value.grossFen)) : formatMoney(config.value?.config.purchasePrice ?? '0.00'),
)
const canPay = computed(() => {
  if (!quote.value) return false
  return Number(auth.balance || 0) >= Number(fenToYuan(quote.value.cashFen))
})

function fenToYuan(fen: number): string {
  return (Number(fen || 0) / 100).toFixed(2)
}

// 当前生效的牌背预设（会话携带 or 默认 back1）
const activeBackPreset = computed<MemoryMatchBackPreset | null>(() => {
  const presets = config.value?.config.backPresets ?? []
  if (presets.length === 0) return null
  const bid =
    session.value?.backPresetId ||
    backPresetId.value ||
    config.value?.config.defaultBackPresetId ||
    presets[0]?.presetId
  return presets.find((p) => p.presetId === bid) ?? presets[0] ?? null
})

const heroImage = computed(() => {
  return (
    activeBackPreset.value?.faceBackgroundImageUrl ||
    activeBackPreset.value?.backImageUrl ||
    faceOfPattern(1)?.imageUrl ||
    ''
  )
})

// 标题下方轮播：展示赏池里配置了图片的奖品，左右滑动/箭头切换。
const heroImages = computed(() =>
  (config.value?.config.entries ?? [])
    .map((entry) => entryImage(entry))
    .filter((url): url is string => !!url),
)
const heroIndex = ref(0)

function onHeroChange(e: { detail: { current: number } }) {
  heroIndex.value = e.detail.current
}

function prevHero() {
  const total = heroImages.value.length
  if (total <= 1) return
  heroIndex.value = (heroIndex.value - 1 + total) % total
}

function nextHero() {
  const total = heroImages.value.length
  if (total <= 1) return
  heroIndex.value = (heroIndex.value + 1) % total
}

watch(heroImages, (imgs) => {
  if (heroIndex.value >= imgs.length) heroIndex.value = 0
})

const luckyPreviewPatternId = ref(0)
const luckyPatternId = computed(
  () =>
    luckyPreviewPatternId.value ||
    session.value?.destinyPatternId ||
    round.value?.destinyPatternId ||
    0,
)
// 未选择吉祥卡时展示牌背；首次选中后才展示对应卡面。
const luckyCardImage = computed(() => {
  const patternId = luckyPatternId.value
  if (patternId > 0) return faceOfPattern(patternId)?.imageUrl || ''
  return previewCardImage.value
})
// 未开局时九宫格展示牌背（默认 back1），不是卡面图案。
const previewCardImage = computed(() => activeBackPreset.value?.backImageUrl || activeBackPreset.value?.faceBackgroundImageUrl || '')

const displayDestiny = computed(() => (displayMode.value === 'board' ? round.value?.availableDestiny ?? 0 : 0))
const displayPairs = computed(() => (displayMode.value === 'board' ? round.value?.pairCount ?? 0 : 0))

const hasPairInHand = computed(() => {
  const hand = round.value?.handCardIds ?? []
  const size = pairSize.value
  const counts = new Map<number, number>()
  for (const card of hand) {
    const pattern = patternOfCard(card)
    const next = (counts.get(pattern) ?? 0) + 1
    if (next >= size) return true
    counts.set(pattern, next)
  }
  return false
})

const canDestinyDraw = computed(() => {
  const current = round.value
  if (!current || current.terminal) return false
  return (
    current.availableDestiny > 0 &&
    !hasPairInHand.value &&
    current.handCardIds.length < 9 &&
    current.drawPosition < 54
  )
})

const roundStatusText = computed(() => {
  const current = round.value
  if (!current) return t('memoryMatch.pairHint')
  if (autoCompleteError.value) return t('memoryMatch.roundAutoFailed')
  if (!current.terminal) {
    if (hasPairInHand.value) return t('memoryMatch.pairHint')
    if (autoPlaying.value) return t('memoryMatch.autoDestinyDraw')
    if (canDestinyDraw.value) return '没有可碰的牌，点击「吉祥碰」消耗 1 个吉祥数补牌'
    return t('memoryMatch.pairHint')
  }
  if (current.pairCount >= current.maxPairCount) {
    return t('memoryMatch.roundMaxPairs', { n: current.maxPairCount })
  }
  return t('memoryMatch.roundTerminal')
})



// 当前生效的正面预设（会话携带 or 默认）
const activeFacePreset = computed<MemoryMatchFacePreset | null>(() => {
  const presets = config.value?.config.facePresets ?? []
  if (presets.length === 0) return null
  const sid = session.value?.facePresetId ?? config.value?.config.defaultFacePresetId ?? presets[0]?.presetId
  return presets.find((p) => p.presetId === sid) ?? presets[0] ?? null
})

const backPresetName = computed(() => {
  const presets = config.value?.config.backPresets ?? []
  const bid = session.value?.backPresetId ?? config.value?.config.defaultBackPresetId ?? 0
  return presets.find((p) => p.presetId === bid)?.name ?? ''
})

// 卡 1..54 → 图案 1..9（后端引擎 PatternOfCard 同款：9 图案 × 各 6 张）
function patternOfCard(card: number): number {
  return Math.floor((card - 1) / 6) + 1
}

function faceOfPattern(patternId: number) {
  return activeFacePreset.value?.faces.find((f) => f.patternId === patternId)
}

function patternOptions() {
  // 命运选择盘：按正面预设展示 9 图案
  if (!activeFacePreset.value) {
    return Array.from({ length: 9 }, (_, i) => ({ patternId: i + 1, name: String(i + 1), imageUrl: '' }))
  }
  return activeFacePreset.value.faces
}

const buffBackImage = computed(
  () => activeBackPreset.value?.backImageUrl || activeBackPreset.value?.faceBackgroundImageUrl || '',
)

const buffRevealImage = computed(() => faceOfPattern(buffRevealPattern.value)?.imageUrl || '')

function shuffleBuffOptions(): number[] {
  const ids = patternOptions().map((p) => p.patternId)
  for (let i = ids.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[ids[i], ids[j]] = [ids[j], ids[i]]
  }
  return ids
}

function prizeText(p: DigPrizeItem): string {
  if (p.kind === 1) return t('memoryMatch.prizeCash', { amount: formatMoney(p.amount) })
  if (p.kind === 2) return t('memoryMatch.prizePoints', { n: p.points })
  if (p.kind === 5) return t('memoryMatch.prizeGoods', { name: p.itemName || '赏品' })
  if (p.kind === 3) return t('memoryMatch.prizeCoupon', { name: p.couponName || p.couponTemplateNo })
  return t('memoryMatch.noPrize')
}

function entryPrizeText(p: DigPrizeItem): string {
  if (p.kind === 0) return t('memoryMatch.noPrize')
  return prizeText(p)
}

const entryWeightTotal = computed(() =>
  (config.value?.config.entries ?? []).reduce((sum, e) => sum + entryAllocationWeight(e), 0),
)

// 与后端 memorymatch_lock 一致：只按有奖档剩余库存分配目标，
// 0 库存不参与，-1 不限量按 1 份权重，无奖档固定 0。
function entryAllocationWeight(e: { remaining?: number; prize?: { kind?: number } }): number {
  if (Number(e.prize?.kind ?? 0) === 0) return 0
  const remaining = Number(e.remaining ?? -1)
  if (remaining === 0) return 0
  if (remaining < 0) return 1
  return remaining
}

function entryProbability(e: { remaining?: number; prize?: { kind?: number } }): string {
  const total = entryWeightTotal.value
  const weight = entryAllocationWeight(e)
  if (total <= 0 || weight <= 0) return '0.00'
  return ((weight / total) * 100).toFixed(2)
}

function entryImage(e: { imageUrl?: string }): string {
  const url = (e.imageUrl ?? '').trim()
  // 只展示可直接访问的绝对地址；非绝对地址的 /covers/... 占位图在真机会 404。
  return /^https?:\/\//i.test(url) ? url : ''
}

const king = computed<MemoryMatchKingStatus | null>(() => config.value?.king ?? null)

function kingDisplayName(item?: MemoryMatchKingStatus | MemoryMatchKingReign | null): string {
  if (!item) return t('memoryMatch.kingEmptyName')
  if (item.userNickname) return item.userNickname
  if (item.userId > 0) return `***${String(item.userId).slice(-4)}`
  return t('memoryMatch.kingEmptyName')
}

function kingAvatar(item?: MemoryMatchKingStatus | MemoryMatchKingReign | null): string {
  const url = (item?.avatarUrl ?? '').trim()
  return /^https?:\/\//i.test(url) ? url : '/static/art/avatar.png'
}

function kingDurationText(startedAt: number, endedAt = 0): string {
  const start = Number(startedAt) || 0
  if (start <= 0) return '--'
  const end = Number(endedAt) > 0 ? Number(endedAt) : kingNow.value
  const seconds = Math.max(0, end - start)
  if (seconds < 60) return t('memoryMatch.kingDurationJustNow')
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return t('memoryMatch.kingDurationMinute', { n: minutes })
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return t('memoryMatch.kingDurationHour', { n: hours })
  const days = Math.floor(hours / 24)
  const rest = hours % 24
  return rest > 0
    ? t('memoryMatch.kingDurationDayHour', { d: days, h: rest })
    : t('memoryMatch.kingDurationDay', { n: days })
}

const settlementEntry = computed(() => {
  const prize = settlement.value?.prize
  if (!prize) return null
  return (
    (config.value?.config.entries ?? []).find(
      (entry) =>
        entry.prize.kind === prize.kind &&
        entry.prize.skuId === prize.skuId &&
        entry.prize.itemName === prize.itemName,
    ) ?? null
  )
})

const settlementImage = computed(() => settlementEntry.value?.imageUrl || '')
const settlementPrizeText = computed(() => {
  const prize = settlement.value?.prize
  if (!prize || prize.kind === 0) return ''
  return entryPrizeText(prize)
})
const settlementTitle = computed(() => '恭喜您抽到')
const settlementBottomText = computed(() =>
  settlement.value?.prize.kind === 5 ? '赏品已自动放入吉仓' : '奖励已自动发放',
)
const settlementEmoji = computed(() => {
  switch (settlement.value?.prize.kind) {
    case 1:
      return '💰'
    case 2:
      return '🪙'
    case 3:
      return '🎟️'
    default:
      return '🎁'
  }
})

// ── 读取 ──

async function loadConfig() {
  try {
    config.value = await memoryMatchApi.getMemoryMatchConfig(configId.value)
    if (config.value.config.name) {
      uni.setNavigationBarTitle({ title: config.value.config.name })
    }
    const app = config.value.appearance
    facePresetId.value = app.facePresetId
    backPresetId.value = app.backPresetId
  } catch (err) {
    // 刷新失败时保留当前配置，避免页面从已有内容变成空白。
    if (!config.value) config.value = null
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  }
}

async function refreshProfile() {
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 401 由适配器统一处理
  }
}

// 中断续玩开关（全局规则 resumeEnabled）；关闭时不落本地断点，也不恢复已有会话。
function resumeAllowed(): boolean {
  return config.value?.config.resumeEnabled !== false
}

function saveSessionId(sessionId: number) {
  if (!resumeAllowed()) return
  try {
    uni.setStorageSync(storageKey(), String(sessionId))
  } catch {
    // 存储不可用：忽略，仅失去断点续玩
  }
}

function clearSessionId() {
  try {
    uni.removeStorageSync(storageKey())
  } catch {
    // 同上
  }
}

async function loadSession(sessionId: number): Promise<boolean> {
  try {
    const s = await memoryMatchApi.getMemoryMatchSession(sessionId)
    if (s.state === STATE_COMPLETED) {
      // 已完成：直接展示结算
      session.value = s
      settlement.value = s.settlement ?? null
      settlementOpen.value = true
      clearSessionId()
      return true
    }
    if (s.state !== STATE_AWAITING_DESTINY && s.state !== STATE_AWAITING_SECOND && s.state !== STATE_PLAYING) {
      // 过期/未知状态：当作无会话
      clearSessionId()
      return false
    }
    if (s.state === STATE_AWAITING_DESTINY || s.state === STATE_AWAITING_SECOND) {
      destinySelectedPatternId.value = 0
    }
    session.value = s
    saveSessionId(sessionId)
    if (s.state === STATE_PLAYING && s.currentRound > 0) {
      await loadRound(sessionId, s.currentRound)
    }
    return true
  } catch {
    clearSessionId()
    return false
  }
}

async function loadRound(sessionId: number, roundNo: number) {
  try {
    round.value = await memoryMatchApi.getMemoryMatchRound(sessionId, roundNo)
  } catch (err) {
    round.value = null
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  }
}

// ── 购买 ──

async function loadCoupons() {
  try {
    const res = await couponApi.listUserCoupons()
    const priceFen = Math.round(Number(config.value?.config.purchasePrice || 0) * 100)
    coupons.value = (res.list ?? []).filter(
      (c) => c.usable && (Number(c.minGross) <= 0 || Number(c.minGross) <= priceFen),
    )
  } catch {
    coupons.value = []
  }
}

async function refreshQuote() {
  if (!config.value) return
  const seq = ++quoteSeq
  quoteLoading.value = true
  quoteError.value = ''
  quoteRequestId = randomUUID()
  try {
    const res = await memoryMatchApi.quoteMemoryMatch(
      {
        configId: configId.value,
        userCouponId: selectedCouponId.value || undefined,
        useLoyaltyOffset: useLoyaltyOffset.value,
      },
      quoteRequestId,
    )
    if (seq !== quoteSeq) return
    quote.value = res
  } catch (err) {
    if (seq !== quoteSeq) return
    quote.value = null
    quoteError.value = (err as Error).message
  } finally {
    if (seq === quoteSeq) quoteLoading.value = false
  }
}

function pickCoupon(id: number) {
  selectedCouponId.value = id
  if (id > 0) useLoyaltyOffset.value = false
  couponModalOpen.value = false
  quote.value = null
  void refreshQuote()
}

function onLoyaltyToggle(e: any) {
  const enabled = !!e.detail.value
  if (enabled && (!quote.value || Number(quote.value.loyaltyPointBalance) <= 0)) {
    useLoyaltyOffset.value = false
    uni.showToast({ title: '吉祥值不足，暂时无法抵扣', icon: 'none' })
    return
  }
  useLoyaltyOffset.value = enabled
  if (enabled) selectedCouponId.value = 0
  quote.value = null
  void refreshQuote()
}

function goRecharge() {
  uni.navigateTo({ url: '/pages/recharge/index' })
}

function selectFacePreset(id: number) {
  // web:521 锁定项 disabled = 非默认且未拥有；mini 类名仅置灰，行为层镜像
  const owned = config.value?.appearance.ownedFacePresetIds ?? []
  if (buying.value) return
  if (id !== config.value?.config.defaultFacePresetId && !owned.includes(id)) return
  facePresetId.value = id
}

function selectBackPreset(id: number) {
  if (buying.value) return
  backPresetId.value = id
}

function stopPaymentPoll() {
  if (paymentPollTimer) {
    clearInterval(paymentPollTimer)
    paymentPollTimer = null
  }
}

async function finishPurchase(res: { sessionId: number }) {
  selectedCouponId.value = 0
  useLoyaltyOffset.value = false
  quote.value = null
  quoteRequestId = ''
  paymentPending.value = false
  pendingPayUrl.value = ''
  pendingPayParams.value = ''
  await loadSession(res.sessionId)
  await Promise.allSettled([loadConfig(), refreshProfile(), loadCoupons()])
  void refreshQuote()
}

function startPaymentPoll(requestId: string) {
  stopPaymentPoll()
  paymentPending.value = true
  let tries = 0
  paymentPollTimer = setInterval(async () => {
    tries += 1
    try {
      const res = await memoryMatchApi.getMemoryMatchPayment(requestId)
      if (res.status === 'success' && res.sessionId > 0) {
        stopPaymentPoll()
        await finishPurchase(res)
        return
      }
      if (res.status === 'failed') {
        stopPaymentPoll()
        paymentPending.value = false
        uni.showToast({ title: t('memoryMatch.payFailed'), icon: 'none' })
        void refreshQuote()
        return
      }
    } catch {
      // 支付单刚创建时可能 404/网络抖动，继续轮询。
    }
    if (tries >= 120) {
      stopPaymentPoll()
      paymentPending.value = false
      uni.showToast({ title: t('memoryMatch.payFailed'), icon: 'none' })
    }
  }, 1000)
}

async function refreshPaymentStatus() {
  if (!pendingRequestId) return
  try {
    const res = await memoryMatchApi.getMemoryMatchPayment(pendingRequestId)
    if (res.status === 'success' && res.sessionId > 0) {
      stopPaymentPoll()
      await finishPurchase(res)
      return
    }
    if (res.status === 'failed') {
      stopPaymentPoll()
      paymentPending.value = false
      uni.showToast({ title: t('memoryMatch.payFailed'), icon: 'none' })
      void refreshQuote()
      return
    }
    uni.showToast({ title: t('memoryMatch.payPending'), icon: 'none' })
  } catch (err) {
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  }
}

function openPayUrl() {
  // 微信小程序：优先使用后端返回的 prepay 参数调 wx.requestPayment。
  // #ifdef MP-WEIXIN
  if (paymentMethod.value === 'WECHAT' && pendingPayParams.value) {
    try {
      const p = JSON.parse(pendingPayParams.value)
      uni.requestPayment({
        provider: 'wxpay',
        timeStamp: p.timeStamp,
        nonceStr: p.nonceStr,
        package: p.package,
        signType: p.signType,
        paySign: p.paySign,
        success: () => void refreshPaymentStatus(),
        fail: () => uni.showToast({ title: t('memoryMatch.payFailed'), icon: 'none' }),
      })
      return
    } catch {
      // 参数解析失败时继续走 payUrl/复制链接兜底。
    }
  }
  // #endif
  if (!pendingPayUrl.value) return
  // #ifdef H5
  window.open(pendingPayUrl.value, '_blank')
  // #endif
  // #ifndef H5
  uni.setClipboardData({
    data: pendingPayUrl.value,
    success: () => uni.showToast({ title: t('memoryMatch.payCopied'), icon: 'none' }),
  })
  // #endif
}

async function openPaySheet() {
  if (buying.value) return
  if (quoteLoading.value) {
    uni.showToast({ title: t('buy.quoteLoading'), icon: 'none' })
    return
  }
  if (!quote.value) {
    await refreshQuote()
    if (!quote.value) {
      if (quoteError.value) uni.showToast({ title: quoteError.value, icon: 'none' })
      return
    }
  }
  if (paymentMethod.value === 'WECHAT') paymentMethod.value = 'WALLET'
  payAgreed.value = hasAcceptedDrawAgreement(auth.user?.userId)
  paySkipAnimation.value = false
  paySheetOpen.value = true
}

function closePaySheet() {
  if (!buying.value) paySheetOpen.value = false
}

async function confirmStart() {
  if (buying.value || !quote.value) return
  if (!payAgreed.value) {
    uni.showToast({ title: '请先勾选已满18岁并同意相关协议', icon: 'none' })
    return
  }
  // 余额支付才检查余额；支付宝/微信走外部支付，不要求钱包余额。
  if (paymentMethod.value === 'WALLET' && !canPay.value) {
    uni.showModal({
      title: t('buy.insufficient'),
      content: t('buy.insufficientText', {
        balance: formatMoney(Number(auth.balance || 0).toFixed(2)),
        price: formatMoney(fenToYuan(quote.value.cashFen)),
      }),
      confirmText: t('mine.recharge'),
      cancelText: t('common.cancel'),
      success: (res) => {
        if (res.confirm) goRecharge()
      },
    })
    return
  }
  acceptDrawAgreement(auth.user?.userId)
  paySheetOpen.value = false
  await buy()
}

async function buy() {
  if (buying.value || !quote.value) return
  buying.value = true
  luckyPreviewPatternId.value = 0
  try {
    // 先持久化外观选择，再携带同值购买（后端 Lock 分支校验）
    await memoryMatchApi.setMemoryMatchAppearance(configId.value, facePresetId.value, backPresetId.value)
    // 报价与购买共用同一个幂等键：后端复用已有报价，重试不会重复扣款
    const key = quoteRequestId || randomUUID()
    const res = await memoryMatchApi.purchaseMemoryMatch(
      {
        configId: configId.value,
        facePresetId: facePresetId.value,
        backPresetId: backPresetId.value,
        userCouponId: selectedCouponId.value || undefined,
        useLoyaltyOffset: useLoyaltyOffset.value,
        paymentMethod: paymentMethod.value,
      },
      key,
    )
    if (res.status === 'pending') {
      pendingRequestId = key
      pendingPayUrl.value = res.payUrl ?? ''
      pendingPayParams.value = res.payParams ?? ''
      startPaymentPoll(key)
      return
    }
    await finishPurchase(res)
  } catch (err) {
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  } finally {
    buying.value = false
  }
}

// ── 命运 ──

async function pickDestiny(patternId: number, second: boolean) {
  if (acting.value || destinyPicking.value || !session.value) return
  destinyPicking.value = true
  destinySelectedPatternId.value = patternId
  if (!second) luckyPreviewPatternId.value = patternId
  try {
    // 先让选中勾选/其他卡变暗的动画显示出来，再进入下一步
    await delay(700)
    if (second) {
      await submitDestiny(patternId, 0, true)
      return
    }
    // 池配置 buffChanceBps 决定本局是否出现超吉BUFF互动
    if (!session.value.buffOffered) {
      await submitDestiny(patternId, 0, false)
      return
    }
    buffPendingPatternId.value = patternId
    buffOptions.value = shuffleBuffOptions()
    // 选完吉祥卡后进入超吉BUFF互动，必须选择一张同款吉祥卡
    buffSelecting.value = true
  } finally {
    destinyPicking.value = false
  }
}

function stopBuffRevealTimer() {
  if (buffRevealTimer) {
    clearTimeout(buffRevealTimer)
    buffRevealTimer = null
  }
}

function chooseBuff(patternId: number) {
  if (buffRevealOpen.value) return
  buffRevealPattern.value = patternId
  buffRevealSuccess.value = patternId === buffPendingPatternId.value
  buffRevealOpen.value = true
  stopBuffRevealTimer()
  buffRevealTimer = setTimeout(() => {
    void finishBuffReveal()
  }, 1800)
}

async function finishBuffReveal() {
  if (!buffRevealOpen.value) return
  stopBuffRevealTimer()
  const buffPattern = buffRevealPattern.value
  const destinyPattern = buffPendingPatternId.value
  buffRevealOpen.value = false
  buffSelecting.value = false
  if (!destinyPattern) return
  await submitDestiny(destinyPattern, buffPattern, false)
}

async function submitDestiny(patternId: number, buffChoice: number, second: boolean) {
  if (acting.value || !session.value) return
  acting.value = true
  try {
    if (second) {
      await memoryMatchApi.selectMemoryMatchSecondDestiny(session.value.sessionId, patternId)
    } else {
      const res = await memoryMatchApi.selectMemoryMatchDestiny(session.value.sessionId, patternId, buffChoice)
      if (res.buffActive) {
        uni.showToast({ title: '超吉BUFF已激活', icon: 'none' })
      }
    }
    await loadSession(session.value.sessionId)
  } catch (err) {
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  } finally {
    acting.value = false
  }
}

// ── 页面跳转 ──

function openRules() {
  uni.navigateTo({ url: '/pages/memory-match/rules' })
}

function openBuff() {
  uni.navigateTo({ url: '/pages/memory-match/buff' })
}

function maskNickname(value?: string): string {
  const name = (value ?? '').trim()
  if (!name) return '玩家'
  if (name.length <= 1) return name
  if (name.length === 2) return `${name[0]}***`
  return `${name[0]}***${name[name.length - 1]}`
}

function recordPrizeName(record: MemoryMatchRecordItem): string {
  const award = (record.awards ?? []).find((item) => Number(item.prizeKind) !== 0)
  return award?.name || record.poolName || '赏品'
}

async function loadMatchRecords(reset: boolean) {
  if (reset) {
    recordsLoading.value = true
    recordsError.value = ''
    recordsPage.value = 1
  } else {
    recordsLoadingMore.value = true
  }
  try {
    const res = await memoryMatchApi.listMemoryMatchRecords(recordsPage.value, 20)
    const list = res.list ?? []
    matchRecords.value = reset ? list : [...matchRecords.value, ...list]
    recordsTotal.value = res.total
  } catch (err) {
    recordsError.value = (err as Error).message
  } finally {
    recordsLoading.value = false
    recordsLoadingMore.value = false
  }
}

function openRecords() {
  recordsOpen.value = true
  void loadMatchRecords(true)
}

function closeRecords() {
  recordsOpen.value = false
}

function onRecordsScrollToLower() {
  if (recordsLoading.value || recordsLoadingMore.value) return
  if (matchRecords.value.length >= recordsTotal.value) return
  recordsPage.value += 1
  void loadMatchRecords(false)
}

function openFacePicker() {
  uni.navigateTo({ url: `/pages/memory-match/face-presets?configId=${configId.value}` })
}

function openBackPicker() {
  uni.navigateTo({ url: `/pages/memory-match/face-presets?mode=back&configId=${configId.value}` })
}

async function openPrizes() {
  // 每次打开赏品列表都拉取最新已发布配置，后台改价/改库存后无需重进页面。
  await loadConfig()
  prizeModalOpen.value = true
}

async function openChampion() {
  championModalOpen.value = true
  kingNow.value = Math.floor(Date.now() / 1000)
  if (kingClockTimer) clearInterval(kingClockTimer)
  kingClockTimer = setInterval(() => {
    kingNow.value = Math.floor(Date.now() / 1000)
  }, 30000)
  await loadKingData()
}

async function loadKingData() {
  if (!configId.value) return
  const seq = ++kingLoadSeq
  kingHistoryLoading.value = true
  kingHistoryError.value = ''
  try {
    const [status, history] = await Promise.all([
      memoryMatchApi.getMemoryMatchKing(configId.value),
      memoryMatchApi.listMemoryMatchKingHistory(configId.value, 1, 30),
    ])
    if (seq !== kingLoadSeq) return
    if (config.value) config.value.king = status
    kingHistory.value = history.list ?? []
  } catch (err) {
    if (seq !== kingLoadSeq) return
    kingHistoryError.value = (err as Error).message || t('memoryMatch.kingLoadFailed')
  } finally {
    if (seq === kingLoadSeq) kingHistoryLoading.value = false
  }
}

function closeChampion() {
  championModalOpen.value = false
  kingLoadSeq++
  if (kingClockTimer) {
    clearInterval(kingClockTimer)
    kingClockTimer = null
  }
}

function chooseFacePreset(id: number) {
  selectFacePreset(id)
  if (facePresetId.value === id) faceModalOpen.value = false
}

function chooseBackPreset(id: number) {
  selectBackPreset(id)
  if (backPresetId.value === id) backModalOpen.value = false
}

// ── 牌局 ──

function findAutoMatch(hand: number[]): number[] | null {
  const size = pairSize.value
  const groups = new Map<number, number[]>()
  for (const card of hand) {
    const pattern = patternOfCard(card)
    const group = groups.get(pattern) ?? []
    group.push(card)
    if (group.length >= size) {
      return group.slice(0, size)
    }
    groups.set(pattern, group)
  }
  return null
}

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

async function onAutoPair() {
  if (acting.value || autoPlaying.value || !session.value || !round.value || round.value.terminal) return
  const activeSession = session.value
  autoPlaying.value = true
  acting.value = true
  try {
    let paired = 0
    let draws = 0
    for (let step = 0; step < 200; step++) {
      const current: MemoryMatchRoundResponse | null = round.value
      if (!current || current.terminal) break
      const match = findAutoMatch(current.handCardIds)
      if (match) {
        // 先把这一组高亮出来，让玩家看清；再提交消除并短暂停顿
        selectedCards.value = match
        await delay(480)
        const res: MemoryMatchRoundActionResponse = await memoryMatchApi.applyMemoryMatchPair(
          activeSession.sessionId,
          current.roundNo,
          match,
        )
        round.value = res.round
        paired++
        selectedCards.value = []
        await delay(220)
        continue
      }
      // 没有可碰的牌时，自动消耗 1 个吉祥数补牌；补牌后继续找碰。
      if (!canDestinyDraw.value) break
      await performDestinyDraw(650)
      draws++
      await delay(120)
    }
    if (paired === 0 && draws === 0) {
      uni.showToast({ title: t('memoryMatch.autoPairNone'), icon: 'none' })
    }
    selectedCards.value = []
  } catch (err) {
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  } finally {
    acting.value = false
    autoPlaying.value = false
  }
}

function onCellClick(card: number) {
  if (card > 0) onCardClick(card)
}

function onCardClick(card: number) {
  if (acting.value || !round.value) return
  if (round.value.terminal) {
    uni.showToast({ title: roundStatusText.value, icon: 'none' })
    return
  }
  if (selectedCards.value.includes(card)) {
    selectedCards.value = selectedCards.value.filter((c) => c !== card)
    return
  }
  if (selectedCards.value.length >= pairSize.value) return
  const next = [...selectedCards.value, card]
  if (next.length === pairSize.value) {
    const firstPattern = patternOfCard(next[0] ?? 0)
    if (!next.every((item) => patternOfCard(item) === firstPattern)) {
      selectedCards.value = []
      uni.showToast({ title: t('memoryMatch.pairMismatch'), icon: 'none' })
      return
    }
    selectedCards.value = next
    // 人工选牌也先停留一拍，让两张牌的选中特效完整播放后再消除。
    void applyPair(next, 480)
    return
  }
  selectedCards.value = next
}

async function applyPair(cards: number[], holdMs = 0) {
  if (!session.value || !round.value) return
  acting.value = true
  try {
    if (holdMs > 0) await delay(holdMs)
    const res = await memoryMatchApi.applyMemoryMatchPair(
      session.value.sessionId,
      round.value.roundNo,
      cards,
    )
    round.value = res.round
  } catch (err) {
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  } finally {
    selectedCards.value = []
    acting.value = false
  }
}

async function performDestinyDraw(revealMs: number) {
  if (!session.value || !round.value) return
  const current = round.value
  const oldHand = new Set(current.handCardIds)
  const res = await memoryMatchApi.applyMemoryMatchDestinyDraw(session.value.sessionId, current.roundNo)
  round.value = res.round
  const newCard = res.round.handCardIds.find((card) => !oldHand.has(card))
  if (newCard) {
    destinyRevealCard.value = newCard
    destinyRevealLucky.value = patternOfCard(newCard) === luckyPatternId.value
    destinyRevealOpen.value = true
    try {
      await delay(revealMs)
    } finally {
      destinyRevealOpen.value = false
    }
  }
}

async function onDestinyDraw() {
  if (acting.value || !session.value || !round.value) return
  const current = round.value
  if (current.terminal || current.availableDestiny <= 0) return
  if (hasPairInHand.value) {
    uni.showToast({ title: t('memoryMatch.destinyNeedPair'), icon: 'none' })
    return
  }
  if (current.handCardIds.length >= 9) {
    uni.showToast({ title: t('memoryMatch.destinyHandFull'), icon: 'none' })
    return
  }
  if (current.drawPosition >= 54) {
    uni.showToast({ title: t('memoryMatch.destinyDeckEmpty'), icon: 'none' })
    return
  }
  acting.value = true
  try {
    await performDestinyDraw(900)
  } catch (err) {
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  } finally {
    destinyRevealOpen.value = false
    acting.value = false
  }
}

async function onComplete(): Promise<boolean> {
  if (acting.value || !session.value || !round.value) return false
  if (!round.value.terminal) return false // web:458 非终局禁用完成
  acting.value = true
  autoCompleteError.value = false
  try {
    const res = await memoryMatchApi.completeMemoryMatchRound(session.value.sessionId, round.value.roundNo)
    round.value = res.round
    if (res.settlement) {
      await finishWithSettlement(res.settlement)
      return true
    }
    await loadSession(session.value.sessionId)
    if (session.value?.state === STATE_PLAYING && session.value.currentRound > 0) {
      await loadRound(session.value.sessionId, session.value.currentRound)
    }
    return true
  } catch (err) {
    autoCompleteError.value = true
    uni.showToast({ title: (err as Error).message, icon: 'none' })
    return false
  } finally {
    acting.value = false
  }
}

// 回合自然结束（无牌可碰 / 吉祥数用完 / 达到最大碰数）后自动完成回合并开奖。
async function maybeAutoComplete() {
  if (autoCompleting || acting.value || autoPlaying.value || destinyRevealOpen.value) return
  if (!session.value || !round.value?.terminal || displayMode.value !== 'board') return
  autoCompleting = true
  try {
    await delay(700)
    if (!session.value || !round.value?.terminal || acting.value || autoPlaying.value || destinyRevealOpen.value) return
    await onComplete()
  } finally {
    autoCompleting = false
  }
}

watch(
  () =>
    [
      round.value?.terminal,
      round.value?.roundNo,
      acting.value,
      autoPlaying.value,
      displayMode.value,
      destinyRevealOpen.value,
    ] as const,
  () => {
    void maybeAutoComplete()
  },
  { flush: 'post' },
)

function onSkipClick() {
  if (!session.value || acting.value) return // web:463 请求进行中禁用跳过
  uni.showModal({
    title: t('memoryMatch.skipTitle'),
    content: t('memoryMatch.skipText'),
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
    success: async (res) => {
      if (!res.confirm || !session.value) return
      try {
        const r = await memoryMatchApi.skipMemoryMatch(session.value.sessionId)
        await finishWithSettlement(r.settlement ?? null)
      } catch (err) {
        uni.showToast({ title: (err as Error).message, icon: 'none' })
      }
    },
  })
}

async function finishWithSettlement(s: MemoryMatchSettlementView | null) {
  settlement.value = s
  settlementOpen.value = true
  session.value = null
  round.value = null
  clearSessionId()
  // 结算可能换擂主：刷新擂主展示
  await Promise.allSettled([loadConfig(), refreshProfile()])
}

function closeSettlement() {
  settlementOpen.value = false
  settlement.value = null
  void loadConfig()
}

// 遮罩关闭只收起弹层（web a-modal 点遮罩仅关弹窗，不清 settlement 不重拉配置；「再玩一次」才走 closeSettlement）
function onSettlementMask() {
  settlementOpen.value = false
}

// ── 生命周期 ──

onLoad(async (query?: Record<string, string | undefined>) => {
  // #ifdef H5
  document.body.classList.add('mm-page-lock')
  // #endif
  const queryId = Number(query?.configId)
  if (Number.isFinite(queryId) && queryId > 0) {
    configId.value = queryId
  }
  await loadConfig()
  await refreshProfile()
  await loadCoupons()
  void refreshQuote()
  if (!resumeAllowed()) {
    clearSessionId()
    return
  }
  // 断点续玩：上次会话未完成则直接回到牌局
  try {
    const saved = uni.getStorageSync(storageKey())
    if (saved) {
      await loadSession(Number(saved))
    }
  } catch {
    // storage 不可用：忽略
  }
})

onUnload(() => {
  // #ifdef H5
  document.body.classList.remove('mm-page-lock')
  // #endif
  stopPaymentPoll()
  stopBuffRevealTimer()
  kingLoadSeq++
  if (kingClockTimer) {
    clearInterval(kingClockTimer)
    kingClockTimer = null
  }
})
</script>

<template>
  <view class="mm-page">
    <template v-if="config">
      <!-- 主题英雄区 + 左右入口 -->
      <view class="hero-wrap">
        <view class="hero-ring"></view>
        <view class="hero-platform"></view>
        <swiper
          v-if="heroImages.length"
          class="hero-swiper"
          :current="heroIndex"
          :duration="450"
          :circular="heroImages.length > 1"
          @change="onHeroChange"
        >
          <swiper-item v-for="(img, idx) in heroImages" :key="`hero-${idx}`">
            <image :src="img" class="hero-product-img" mode="aspectFit" />
          </swiper-item>
        </swiper>
        <image v-else-if="heroImage" :src="heroImage" class="hero-img" mode="aspectFit" />
        <view v-else class="hero-fallback">🥷</view>
        <template v-if="heroImages.length > 1">
          <view class="hero-arrow left" @click.stop="prevHero">‹</view>
          <view class="hero-arrow right" @click.stop="nextHero">›</view>
        </template>

        <view class="side-rail left">
          <view class="side-btn" @click="openFacePicker">
            <text class="side-icon">🎴</text>
            <text class="side-text">卡面预设</text>
          </view>
          <view class="side-btn" @click="openBackPicker">
            <text class="side-icon">🃏</text>
            <text class="side-text">卡背预设</text>
          </view>
          <view class="side-btn gold" @click="openChampion">
            <text class="side-icon">🏆</text>
            <text class="side-text">吉王领域</text>
          </view>
        </view>

        <view class="side-rail right">
          <view class="side-btn" @click="openRules">
            <text class="side-icon">📜</text>
            <text class="side-text">抽赏规则</text>
          </view>
          <view class="side-btn" @click="openPrizes">
            <text class="side-icon">🎁</text>
            <text class="side-text">赏品列表</text>
          </view>
          <view class="side-btn" @click="openRecords">
            <text class="side-icon">🧾</text>
            <text class="side-text">抽赏记录</text>
          </view>
        </view>
      </view>

      <!-- 吉祥卡 / 吉祥数 / 当前碰数 -->
      <view class="stat-row">
        <view class="stat-card lucky-card">
          <view class="lucky-img-wrap">
            <image v-if="luckyCardImage" :src="luckyCardImage" class="lucky-img" mode="aspectFill" />
            <text v-else class="lucky-glyph">吉</text>
          </view>
          <text class="stat-caption">吉祥卡</text>
        </view>
        <view class="stat-card">
          <text class="stat-label">吉祥数</text>
          <text class="stat-value">{{ displayDestiny }}</text>
          <view
            class="stat-action"
            :class="{
              disabled: displayMode !== 'board' || !canDestinyDraw || acting,
              ready: displayMode === 'board' && canDestinyDraw && !acting,
            }"
            @click="onDestinyDraw"
          >
            吉祥碰
          </view>
        </view>
        <view class="stat-card">
          <text class="stat-label">当前碰数</text>
          <text class="stat-value">{{ displayPairs }}</text>
          <view
            class="stat-action gold"
            :class="{ disabled: displayMode !== 'board' || acting || autoPlaying || !round || round.terminal }"
            @click="onAutoPair"
          >
            {{ autoPlaying ? '碰牌中' : '开启自动碰' }}
          </view>
        </view>
      </view>

      <view v-if="session?.buffActive && displayMode === 'board'" class="buff-active">
        ⚡ 超吉BUFF已激活：两张吉祥卡完成 1 碰，吉祥数额外 +1
      </view>

      <view v-if="buffSelecting" class="buff-page-head">
        <template v-if="!buffRevealOpen">
          <view class="destiny-title buff-page-title">
            选择同款吉祥卡
            <text class="buff-modal-accent">触发超吉BUFF</text>
          </view>
        </template>
        <template v-else>
          <view class="buff-inline-title" :class="{ success: buffRevealSuccess }">
            {{ buffRevealSuccess ? '恭喜您，触发超吉BUFF成功' : '很遗憾，没有触发超吉BUFF' }}
          </view>
          <view class="buff-inline-sub">即将进入牌局...</view>
        </template>
      </view>
      <view v-else-if="displayMode === 'destiny'" class="destiny-title">
        {{ session?.state === STATE_AWAITING_SECOND ? '选择另一款吉祥卡' : '选择一款吉祥卡' }}
      </view>

      <!-- 3x3 牌桌 -->
      <view class="card-grid">
        <template v-if="displayMode === 'preview'">
          <view v-for="i in 9" :key="`preview-${i}`" class="card-cell preview">
            <image v-if="previewCardImage" :src="previewCardImage" class="card-img" mode="aspectFill" />
            <text v-else class="card-glyph">{{ i }}</text>
          </view>
        </template>

        <template v-else-if="buffSelecting">
          <view
            v-for="patternId in buffOptions"
            :key="`buff-page-${patternId}`"
            class="card-cell buff-cell"
            :class="{
              revealed: buffRevealOpen && buffRevealPattern === patternId,
              dimmed: buffRevealOpen && buffRevealPattern !== patternId,
              disabled: buffRevealOpen,
            }"
            @click="chooseBuff(patternId)"
          >
            <image
              v-if="buffRevealOpen && buffRevealPattern === patternId && buffRevealImage"
              :src="buffRevealImage"
              class="card-img"
              mode="aspectFill"
            />
            <image v-else-if="buffBackImage" :src="buffBackImage" class="card-img" mode="aspectFill" />
            <text v-else class="card-glyph">?</text>
            <view
              v-if="buffRevealOpen && buffRevealPattern === patternId"
              class="buff-card-check"
            >✓</view>
          </view>
        </template>

        <template v-else-if="displayMode === 'destiny'">
          <view
            v-for="p in patternOptions()"
            :key="`destiny-${p.patternId}`"
            class="card-cell destiny"
            :class="{
              disabled: acting || destinyPicking,
              selected: destinySelectedPatternId === p.patternId,
              dimmed: destinySelectedPatternId > 0 && destinySelectedPatternId !== p.patternId,
            }"
            @click="pickDestiny(p.patternId, session?.state === STATE_AWAITING_SECOND)"
          >
            <image
              v-if="destinySelectedPatternId > 0 && destinySelectedPatternId !== p.patternId && buffBackImage"
              :src="buffBackImage"
              class="card-img"
              mode="aspectFill"
            />
            <image v-else-if="p.imageUrl" :src="p.imageUrl" class="card-img" mode="aspectFill" />
            <text v-else class="card-glyph">{{ p.patternId }}</text>
            <view v-if="destinySelectedPatternId === p.patternId" class="destiny-bright" />
            <text
              v-if="destinySelectedPatternId === 0 || destinySelectedPatternId === p.patternId"
              class="destiny-name"
            >{{ p.name }}</text>
            <view v-if="destinySelectedPatternId === p.patternId" class="destiny-selected-stamp">已选</view>
            <view v-if="destinySelectedPatternId === p.patternId" class="destiny-check">✓</view>
          </view>
        </template>

        <template v-else-if="displayMode === 'board'">
          <view
            v-for="slot in boardSlots"
            :key="slot.key"
            class="card-cell"
            :class="{
              filled: slot.card > 0,
              selected: slot.card > 0 && selectedCards.includes(slot.card),
              drawn: destinyRevealOpen && slot.card > 0 && slot.card === destinyRevealCard,
              lucky: destinyRevealOpen && slot.card === destinyRevealCard && destinyRevealLucky,
            }"
            @click="onCellClick(slot.card)"
          >
            <image
              v-if="slot.card > 0 && faceOfPattern(patternOfCard(slot.card))?.imageUrl"
              :src="faceOfPattern(patternOfCard(slot.card))!.imageUrl"
              class="card-img"
              mode="aspectFill"
            />
            <text v-else-if="slot.card > 0" class="card-glyph">{{ patternOfCard(slot.card) }}</text>
            <view v-else class="card-empty"></view>
            <view
              v-if="destinyRevealOpen && slot.card > 0 && slot.card === destinyRevealCard"
              class="drawn-badge"
              :class="{ lucky: destinyRevealLucky }"
            >
              {{ destinyRevealLucky ? '吉祥碰 +1' : '补牌' }}
            </view>
          </view>
        </template>

        <template v-else>
          <view v-for="i in 9" :key="`loading-${i}`" class="card-cell loading"></view>
        </template>
      </view>

      <view v-if="displayMode === 'board'" class="hint">
        {{ roundStatusText }}
      </view>

      <!-- 底部仅保留购买入口与开奖失败重试 -->
      <view v-if="displayMode === 'preview'" class="bottom-area">
        <view class="start-btn" :class="{ disabled: buying }" @click="openPaySheet">
          {{ t('memoryMatch.startGame') }}
        </view>
      </view>
      <view v-else-if="displayMode === 'board' && autoCompleteError" class="bottom-area">
        <view class="game-actions">
          <view class="game-btn" @click="onComplete">重新开奖</view>
        </view>
      </view>

      <view v-if="paySheetOpen" class="mm-pay-mask" @click="closePaySheet">
        <view class="mm-pay-sheet" @click.stop>
          <view class="mm-pay-close" @click="closePaySheet">×</view>
          <view class="mm-pay-amount">{{ quoteLoading ? '报价中...' : sheetPayableText }}</view>
          <view class="mm-pay-hint">⚠ 请核对支付信息无误后再支付</view>

          <view class="mm-sheet-row" @click="!buying && !quoteLoading && (couponModalOpen = true)">
            <text>优惠券</text>
            <view class="mm-sheet-value">{{ selectedCoupon ? selectedCoupon.name : '暂无优惠券' }} ›</view>
          </view>
          <view class="mm-sheet-row">
            <text>吉祥值抵扣</text>
            <view class="mm-sheet-loyalty">
              <text>{{ quote ? quote.loyaltyPointBalance : 0 }}吉祥值</text>
              <switch
                :checked="useLoyaltyOffset"
                :disabled="buying || quoteLoading || selectedCouponId > 0"
                color="#b6ff3b"
                @change="onLoyaltyToggle"
              />
            </view>
          </view>

          <view class="mm-sheet-methods">
            <view
              v-for="m in sheetPayMethods"
              :key="m.value"
              class="mm-sheet-method"
              :class="{ selected: paymentMethod === m.value }"
              @click="paymentMethod = m.value"
            >
              <view class="mm-sheet-icon" :class="m.value.toLowerCase()">{{ m.value === 'WALLET' ? '¥' : '支' }}</view>
              <text class="mm-sheet-method-label">{{ m.value === 'WALLET' ? '余额' : '支付宝' }}</text>
              <text v-if="m.value === 'WALLET'" class="mm-sheet-balance">
                （¥{{ Number(auth.balance || 0).toFixed(2) }}）
              </text>
              <view class="mm-sheet-radio" :class="{ checked: paymentMethod === m.value }">
                <view v-if="paymentMethod === m.value" class="mm-sheet-radio-dot" />
              </view>
            </view>
          </view>

          <view v-if="quoteError" class="quote-error">{{ quoteError }}</view>

          <view class="mm-sheet-option" @click="paySkipAnimation = !paySkipAnimation">
            <view class="mm-sheet-check" :class="{ checked: paySkipAnimation }">
              <text v-if="paySkipAnimation">✓</text>
            </view>
            <text>跳过抽赏动画（内存较小的机型建议勾选）</text>
          </view>
          <view class="mm-sheet-option" @click="payAgreed = !payAgreed">
            <view class="mm-sheet-check" :class="{ checked: payAgreed }">
              <text v-if="payAgreed">✓</text>
            </view>
            <text>我已满18岁，已阅读并同意《用户协议》《消费者权益保障措施说明》</text>
          </view>

          <view class="mm-sheet-confirm" :class="{ disabled: !payAgreed || buying || quoteLoading }" @click="confirmStart">
            确认信息并支付
          </view>
        </view>
      </view>


      <!-- 回合进度 -->
      <view v-if="displayMode === 'board' && session" class="rounds-strip">
        <view
          v-for="r in session.rounds"
          :key="r.roundNo"
          class="round-dot"
          :class="{ active: r.state === 2, done: r.state === 3, skipped: r.state === 4 }"
        >
          {{ r.roundNo }}
        </view>
      </view>

      <!-- 卡面预设弹层 -->
      <view v-if="faceModalOpen" class="mm-modal-mask" @click="faceModalOpen = false">
        <view class="mm-modal" @click.stop>
          <view class="mm-modal-head">
            <text class="mm-modal-title">卡面预设</text>
            <text class="mm-modal-close" @click="faceModalOpen = false">×</text>
          </view>
          <view class="preset-grid">
            <view
              v-for="p in config.config.facePresets"
              :key="p.presetId"
              class="preset-tile"
              :class="{
                selected: facePresetId === p.presetId,
                disabled: buying || (p.presetId !== config.config.defaultFacePresetId && !config.appearance.ownedFacePresetIds.includes(p.presetId)),
              }"
              @click="chooseFacePreset(p.presetId)"
            >
              <image v-if="p.faces[0]?.imageUrl" :src="p.faces[0]!.imageUrl" class="preset-img" mode="aspectFill" />
              <text class="preset-name">{{ p.name }}</text>
              <text v-if="p.presetId !== config.config.defaultFacePresetId && !config.appearance.ownedFacePresetIds.includes(p.presetId)" class="preset-lock">🔒</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 卡背预设弹层 -->
      <view v-if="backModalOpen" class="mm-modal-mask" @click="backModalOpen = false">
        <view class="mm-modal" @click.stop>
          <view class="mm-modal-head">
            <text class="mm-modal-title">卡背预设</text>
            <text class="mm-modal-close" @click="backModalOpen = false">×</text>
          </view>
          <view class="preset-grid">
            <view
              v-for="p in config.config.backPresets"
              :key="p.presetId"
              class="preset-tile"
              :class="{ selected: backPresetId === p.presetId, disabled: buying }"
              @click="chooseBackPreset(p.presetId)"
            >
              <image v-if="p.backImageUrl" :src="p.backImageUrl" class="preset-img" mode="aspectFill" />
              <text class="preset-name">{{ p.name }}</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 赏品列表弹层 -->
      <view v-if="prizeModalOpen" class="mm-modal-mask" @click="prizeModalOpen = false">
        <view class="mm-modal prize-modal" @click.stop>
          <view class="mm-modal-head prize-modal-head">
            <text class="mm-modal-title prize-modal-title">赏品列表</text>
            <text class="mm-modal-close prize-modal-close" @click="prizeModalOpen = false">×</text>
          </view>
          <scroll-view scroll-y enhanced :show-scrollbar="false" class="prize-scroll">
            <view class="prize-grid">
              <view v-for="e in config.config.entries" :key="e.entryId" class="prize-card">
              <view class="prize-card-media">
                <image v-if="entryImage(e)" :src="entryImage(e)" class="prize-card-img" mode="aspectFit" />
                <view v-else class="prize-card-fallback">{{ (e.name || '赏').slice(0, 1) }}</view>
                <view class="prize-ribbon">碰碰赏</view>
              </view>
              <view class="prize-pair-pill">
                <text class="prize-pair-num">{{ e.totalPairCount }}</text>
                <text>碰获得</text>
              </view>
              <text class="prize-prob">概率：{{ entryProbability(e) }}%</text>
            </view>
          </view>
          </scroll-view>
        </view>
      </view>

      <!-- 抽赏记录弹层 -->
      <view v-if="recordsOpen" class="mm-modal-mask records-mask" @click="closeRecords">
        <view class="records-modal" @click.stop>
          <view class="records-head">
            <view class="records-title-line">
              <view class="records-title-ornament" />
              <text class="records-title">抽赏记录</text>
              <view class="records-title-ornament right" />
            </view>
            <text class="records-close" @click="closeRecords">×</text>
          </view>
          <scroll-view
            scroll-y
            enhanced
            :show-scrollbar="false"
            class="records-scroll"
            @scrolltolower="onRecordsScrollToLower"
          >
            <view v-if="recordsLoading" class="records-state">加载中...</view>
            <view v-else-if="recordsError" class="records-state">{{ recordsError }}</view>
            <view v-else-if="!matchRecords.length" class="records-state">暂无抽赏记录</view>
            <view v-else class="records-list">
              <view v-for="record in matchRecords" :key="record.requestId" class="records-row">
                <view class="records-media">
                  <image
                    v-if="record.awards[0]?.imageUrl"
                    :src="record.awards[0]?.imageUrl"
                    class="records-image"
                    mode="aspectFit"
                  />
                  <view v-else class="records-image records-image-empty">🎁</view>
                </view>
                <view class="records-info">
                  <text class="records-name">{{ recordPrizeName(record) }}</text>
                  <view class="records-user">
                    <image class="records-avatar" src="/static/art/avatar.png" mode="aspectFill" />
                    <text>{{ maskNickname(auth.user?.nickname || auth.user?.username) }}</text>
                  </view>
                </view>
                <view class="records-pair">
                  <view class="records-pair-line">
                    <text class="records-pair-num">{{ record.totalPairCount }}</text>
                    <text class="records-pair-unit">碰</text>
                  </view>
                  <text class="records-time">{{ formatUnix(record.createdAt) }}</text>
                </view>
              </view>
            </view>
            <view v-if="recordsLoadingMore" class="records-state">加载中...</view>
            <view v-else-if="matchRecords.length && matchRecords.length >= recordsTotal" class="records-state records-end">
              没有更多了
            </view>
          </scroll-view>
        </view>
      </view>

      <!-- 吉王领域弹层 -->
      <view v-if="championModalOpen" class="mm-modal-mask king-mask" @click="closeChampion">
        <view class="mm-modal king-modal" @click.stop>
          <view class="king-head">
            <view class="king-head-title">
              <text class="king-title-crown">♛</text>
              <text class="king-title">吉王领域</text>
            </view>
            <text class="king-subtitle">{{ t('memoryMatch.kingSubtitle') }}</text>
            <text class="mm-modal-close king-close" @click="closeChampion">×</text>
          </view>

          <scroll-view scroll-y enhanced :show-scrollbar="false" class="king-scroll">
            <view class="king-current" :class="{ empty: !king?.exists }">
              <view class="king-crown-badge">👑</view>
              <view class="king-avatar-ring">
                <image class="king-avatar" :src="kingAvatar(king)" mode="aspectFill" />
              </view>
              <view class="king-current-main">
                <text class="king-current-name">{{ kingDisplayName(king) }}</text>
                <text v-if="king?.exists" class="king-current-time">
                  {{ t('memoryMatch.kingOccupiedFor', { duration: kingDurationText(king.startedAt) }) }}
                </text>
                <text v-else class="king-current-time">{{ t('memoryMatch.kingEmptyHint') }}</text>
              </view>
              <view v-if="king?.exists" class="king-current-reward">
                <text class="king-reward-num">{{ king.pendingReward }}</text>
                <text class="king-reward-unit">{{ t('memoryMatch.kingFortuneUnit') }}</text>
              </view>
            </view>

            <view class="king-metrics">
              <view class="king-metric">
                <text class="king-metric-value">{{ king?.drawCount ?? 0 }}</text>
                <text class="king-metric-label">{{ t('memoryMatch.kingDrawCount') }}</text>
              </view>
              <view class="king-metric">
                <text class="king-metric-value">{{ king?.rewardPerDraw || config?.config.kingRewardPoints || '1.39' }}</text>
                <text class="king-metric-label">{{ t('memoryMatch.kingPerDraw') }}</text>
              </view>
              <view class="king-metric">
                <text class="king-metric-value">{{ king?.totalDraws ?? 0 }}</text>
                <text class="king-metric-label">{{ t('memoryMatch.kingTotalDraws') }}</text>
              </view>
            </view>

            <view class="king-rule">
              <text class="king-rule-line">{{ t('memoryMatch.kingRuleLine1') }}</text>
              <text class="king-rule-line">{{ t('memoryMatch.kingRuleLine2') }}</text>
            </view>

            <view class="king-history-head">
              <text class="king-history-title">{{ t('memoryMatch.kingHistoryTitle') }}</text>
              <text class="king-history-count">{{ t('memoryMatch.kingHistoryCount', { n: kingHistory.length }) }}</text>
            </view>

            <view v-if="kingHistoryLoading" class="king-state">{{ t('memoryMatch.kingLoading') }}</view>
            <view v-else-if="kingHistoryError" class="king-state">{{ kingHistoryError }}</view>
            <view v-else-if="!kingHistory.length" class="king-state">{{ t('memoryMatch.kingHistoryEmpty') }}</view>
            <view
              v-for="(reign, index) in kingHistory"
              :key="`${reign.userId}-${reign.startDraw}-${index}`"
              class="king-row"
              :class="{ active: reign.active }"
            >
              <view class="king-row-rank" :class="`rank-${index + 1}`">{{ index + 1 }}</view>
              <image class="king-row-avatar" :src="kingAvatar(reign)" mode="aspectFill" />
              <view class="king-row-main">
                <view class="king-row-top">
                  <text class="king-row-name">{{ kingDisplayName(reign) }}</text>
                  <text v-if="reign.active" class="king-row-badge">{{ t('memoryMatch.kingCurrentBadge') }}</text>
                </view>
                <text class="king-row-meta">
                  {{ t('memoryMatch.kingRowMeta', {
                    duration: kingDurationText(reign.startedAt, reign.endedAt),
                    n: reign.drawCount,
                  }) }}
                </text>
              </view>
              <view class="king-row-earn">
                <text class="king-row-earn-num">+{{ reign.rewardPoints }}</text>
                <text class="king-row-earn-unit">{{ t('memoryMatch.kingFortuneUnit') }}</text>
              </view>
            </view>
          </scroll-view>
        </view>
      </view>

      <view v-if="paymentPending" class="mm-modal-mask">
        <view class="mm-modal pay-modal" @click.stop>
          <view class="mm-modal-head">
            <text class="mm-modal-title">{{ t('memoryMatch.payPending') }}</text>
          </view>
          <view class="pay-pending-amount">{{ payableText }}</view>
          <view class="pay-pending-hint">{{ t('memoryMatch.payHint') }}</view>
          <view class="start-btn pay-pending-btn" @click="openPayUrl">{{ t('memoryMatch.payOpen') }}</view>
          <view class="btn-plain" @click="refreshPaymentStatus">{{ t('memoryMatch.payRefresh') }}</view>
        </view>
      </view>

      <view v-if="couponModalOpen" class="mm-modal-mask" @click="couponModalOpen = false">
        <view class="mm-modal coupon-modal" @click.stop>
          <view class="mm-modal-head">
            <text class="mm-modal-title">{{ t('coupon.title') }}</text>
            <text class="mm-modal-close" @click="couponModalOpen = false">×</text>
          </view>
          <view
            v-for="opt in couponOptions"
            :key="`coupon-${opt.id}`"
            class="coupon-option"
            :class="{ active: opt.id === selectedCouponId }"
            @click="pickCoupon(opt.id)"
          >
            <text>{{ opt.name }}</text>
            <text v-if="opt.id === selectedCouponId" class="coupon-check">✓</text>
          </view>
        </view>
      </view>

      <view v-if="settlementOpen" class="settle-mask" @click="onSettlementMask">
        <view class="settle-shell" @click.stop>
          <view class="settle-frame">
            <view class="settle-title-banner">{{ settlementTitle }}</view>
            <view class="settle-inner">
              <image
                v-if="settlementImage"
                class="settle-prize-image"
                :src="settlementImage"
                mode="aspectFit"
              />
              <view v-else class="settle-prize-fallback">{{ settlementEmoji }}</view>
              <text v-if="settlementPrizeText" class="settle-prize-label">{{ settlementPrizeText }}</text>
              <view v-if="settlement" class="settle-pairs">×{{ settlement.totalPairCount }} 碰</view>
            </view>
            <view class="settle-bottom-banner">{{ settlementBottomText }}</view>
          </view>
          <view class="settle-confirm" @click="closeSettlement">确认</view>
        </view>
      </view>
    </template>

    <view v-else class="empty-state">
      <view class="spinner"></view>
      <text>{{ t('memoryMatch.empty') }}</text>
    </view>
  </view>
</template>


<style scoped lang="scss">
$gold: #f3d27a;
$gold-dark: #b07a2a;
$green: #38e08e;
$ink: #eaf5ed;
$muted: #8fb39d;

.mm-page {
  box-sizing: border-box;
  height: 100vh;
  min-height: 100vh;
  overflow-y: auto;
  padding: calc(env(safe-area-inset-top) + 12rpx) 0 calc(32rpx + env(safe-area-inset-bottom));
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
    width: 0;
    height: 0;
  }
  background:
    radial-gradient(circle at 50% 0%, rgba(28, 104, 58, 0.55), transparent 45%),
    radial-gradient(circle at 10% 35%, rgba(24, 80, 44, 0.35), transparent 45%),
    linear-gradient(180deg, #071a0f 0%, #04110a 55%, #020805 100%);
  color: $ink;
}

.hero-wrap {
  position: relative;
  height: 380rpx;
  margin: 4rpx 0 10rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.hero-ring {
  position: absolute;
  width: 360rpx;
  height: 360rpx;
  border-radius: 50%;
  border: 2rpx solid rgba(76, 255, 160, 0.18);
  box-shadow: 0 0 80rpx rgba(56, 224, 142, 0.18), inset 0 0 60rpx rgba(56, 224, 142, 0.12);
}

.hero-platform {
  position: absolute;
  bottom: 18rpx;
  width: 300rpx;
  height: 46rpx;
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(80, 255, 170, 0.35), transparent 70%);
  filter: blur(4rpx);
}

.hero-img {
  position: relative;
  z-index: 1;
  width: 300rpx;
  height: 330rpx;
}

.hero-swiper {
  position: relative;
  z-index: 3;
  width: 480rpx;
  height: 320rpx;
}

.hero-arrow {
  position: absolute;
  top: 50%;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 54rpx;
  height: 86rpx;
  color: rgba(225, 255, 235, 0.55);
  font-size: 76rpx;
  font-weight: 300;
  line-height: 1;
  text-shadow: 0 0 18rpx rgba(80, 255, 140, 0.45);
  transform: translateY(-50%);
}

.hero-arrow.left {
  left: 140rpx;
}

.hero-arrow.right {
  right: 140rpx;
}

.hero-product-img {
  width: 100%;
  height: 100%;
}

.hero-fallback {
  position: relative;
  z-index: 1;
  font-size: 160rpx;
}

.side-rail {
  position: absolute;
  top: 10rpx;
  bottom: 10rpx;
  width: 132rpx;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  z-index: 3;

  &.left {
    left: 18rpx;
  }

  &.right {
    right: 18rpx;
  }
}

.side-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4rpx;
  min-height: 92rpx;
  padding: 8rpx 4rpx;
  border-radius: 14rpx;
  border: 1rpx solid rgba(243, 210, 122, 0.35);
  background: linear-gradient(180deg, rgba(18, 58, 34, 0.92), rgba(6, 22, 13, 0.94));
  box-shadow: 0 8rpx 18rpx rgba(0, 0, 0, 0.35);
  color: #cfe9d8;

  &.gold {
    border-color: rgba(243, 210, 122, 0.7);
    background: linear-gradient(180deg, rgba(92, 66, 18, 0.9), rgba(28, 20, 6, 0.94));
    color: $gold;
  }
}

.side-icon {
  font-size: 30rpx;
  line-height: 1.1;
}

.side-text {
  font-size: 19rpx;
  line-height: 1.2;
  text-align: center;
}

.stat-row {
  display: flex;
  gap: 12rpx;
  margin: 4rpx 24rpx 16rpx;
}

.stat-card {
  position: relative;
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 14rpx 8rpx;
  border-radius: 12rpx;
  border: 2rpx solid rgba(243, 210, 122, 0.7);
  background: linear-gradient(180deg, rgba(14, 46, 27, 0.95), rgba(5, 18, 11, 0.96));
  box-shadow: inset 0 0 24rpx rgba(0, 0, 0, 0.5);
}

.lucky-card {
  flex: 0 0 172rpx;
}

.lucky-img-wrap {
  width: 116rpx;
  height: 116rpx;
  border-radius: 8rpx;
  overflow: hidden;
  border: 1rpx solid rgba(243, 210, 122, 0.5);
  background: #0b2416;
  display: flex;
  align-items: center;
  justify-content: center;
}

.lucky-img {
  width: 100%;
  height: 100%;
}

.lucky-glyph {
  font-size: 54rpx;
  font-weight: 900;
  color: $gold;
}

.stat-caption {
  margin-top: 8rpx;
  font-size: 21rpx;
  color: #d7c08a;
}

.stat-label {
  font-size: 22rpx;
  letter-spacing: 2rpx;
  color: #a9c9b6;
}

.stat-value {
  margin: 4rpx 0 10rpx;
  font-size: 56rpx;
  font-weight: 900;
  line-height: 1;
  color: #ffffff;
  text-shadow: 0 0 18rpx rgba(56, 224, 142, 0.35);
}

.stat-action {
  min-width: 110rpx;
  padding: 8rpx 18rpx;
  border-radius: 8rpx;
  border: 1rpx solid rgba(190, 205, 198, 0.4);
  background: rgba(255, 255, 255, 0.06);
  color: #d7e3dc;
  font-size: 22rpx;
  text-align: center;

  &.gold {
    border-color: rgba(243, 210, 122, 0.65);
    background: linear-gradient(180deg, rgba(74, 54, 12, 0.8), rgba(30, 22, 6, 0.85));
    color: $gold;
  }

  &.ready {
    color: #eaffd9;
    background: linear-gradient(180deg, #2f7a3c, #1d5a2b);
    border-color: #8dff6a;
    box-shadow: 0 0 18rpx rgba(141, 255, 106, 0.6);
    animation: destiny-ready 1.2s ease-in-out infinite;
  }

  &.disabled {
    opacity: 0.4;
  }
}

.card-grid {
  display: flex;
  flex-wrap: wrap;
  margin: 0 20rpx;
}

.card-cell {
  position: relative;
  box-sizing: border-box;
  width: calc(33.333% - 10rpx);
  height: 206rpx;
  margin: 5rpx;
  border-radius: 12rpx;
  overflow: hidden;
  border: 2rpx solid rgba(201, 151, 58, 0.75);
  background: linear-gradient(180deg, #123a24, #07180f);
  box-shadow: inset 0 0 22rpx rgba(0, 0, 0, 0.55), 0 8rpx 18rpx rgba(0, 0, 0, 0.25);

  &.filled {
    border-color: rgba(243, 210, 122, 0.85);
  }

  &.drawn {
    z-index: 5;
    border-color: #8dff6a;
    box-shadow:
      0 0 0 4rpx rgba(141, 255, 106, 0.6),
      0 0 36rpx rgba(141, 255, 106, 0.92),
      inset 0 0 24rpx rgba(141, 255, 106, 0.35);
    animation: drawn-card-in 0.32s ease-out;
  }

  &.drawn.lucky {
    border-color: #ffe28a;
    box-shadow:
      0 0 0 4rpx rgba(255, 226, 138, 0.7),
      0 0 40rpx rgba(243, 210, 122, 0.95),
      inset 0 0 26rpx rgba(243, 210, 122, 0.38);
  }

  &.selected {
    border-color: #ffe28a;
    box-shadow: 0 0 0 3rpx rgba(255, 226, 138, 0.35), 0 0 30rpx rgba(255, 210, 90, 0.45);
    transform: translateY(-3rpx);
    animation: pair-pulse 0.48s ease-in-out;
  }

  &.destiny {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;

    &.selected {
      z-index: 6;
      opacity: 1;
      border-color: #eaffb0;
      border-width: 4rpx;
      box-shadow:
        0 0 0 6rpx rgba(199, 255, 106, 0.95),
        0 0 48rpx rgba(141, 255, 106, 1),
        0 0 96rpx rgba(141, 255, 106, 0.72),
        inset 0 0 38rpx rgba(199, 255, 106, 0.55);
      transform: scale(1.06) translateY(-4rpx);
      animation: destiny-selected-glow 1.15s ease-in-out infinite;

      .card-img {
        filter: brightness(1.52) saturate(1.38) contrast(1.12);
      }

      .destiny-name {
        color: #f4ffd9;
        background: rgba(12, 48, 24, 0.92);
      }
    }

    &.dimmed {
      opacity: 0.55;
      transform: scale(0.94);

      .card-img {
        filter: brightness(0.72) saturate(0.75);
      }
    }
  }

  &.disabled {
    opacity: 0.55;
  }

  &.loading {
    opacity: 0.45;
  }
}

.card-img {
  position: relative;
  z-index: 0;
  display: block;
  width: 100%;
  height: 100%;
}

.card-glyph {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 64rpx;
  font-weight: 900;
  color: $green;
}

.card-empty {
  width: 100%;
  height: 100%;
  background:
    radial-gradient(circle at 50% 40%, rgba(46, 130, 80, 0.18), transparent 60%),
    repeating-linear-gradient(45deg, rgba(255, 255, 255, 0.015) 0 8rpx, transparent 8rpx 16rpx);
}

.drawn-badge {
  position: absolute;
  top: 8rpx;
  left: 50%;
  z-index: 6;
  padding: 2rpx 12rpx;
  transform: translateX(-50%);
  color: #041007;
  font-size: 16rpx;
  font-weight: 900;
  white-space: nowrap;
  background: linear-gradient(180deg, #eaffd0, #8dff6a);
  border-radius: 999rpx;
  box-shadow: 0 0 14rpx rgba(141, 255, 106, 0.9);

  &.lucky {
    color: #3a2600;
    background: linear-gradient(180deg, #fff1b8, #f3c14a);
    box-shadow: 0 0 16rpx rgba(243, 210, 122, 0.95);
  }
}

.buff-page-head {
  padding: 18rpx 24rpx 4rpx;
  text-align: center;
}

.buff-page-title {
  margin: 0;
}

.card-cell.buff-cell {
  border-color: rgba(243, 210, 122, 0.65);
  background: linear-gradient(180deg, #123a24, #07180f);

  .card-img {
    width: 100%;
    height: 100%;
  }

  &.revealed {
    z-index: 5;
    opacity: 1;
    border-color: #c7ff6a;
    box-shadow:
      0 0 0 4rpx rgba(199, 255, 106, 0.55),
      0 0 34rpx rgba(141, 255, 106, 0.9);
    transform: scale(1.04);
  }

  &.dimmed {
    opacity: 0.55;
    pointer-events: none;

    .card-img {
      filter: brightness(0.55) saturate(0.7);
    }
  }

  &.disabled {
    pointer-events: none;
  }
}

.destiny-name {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 3;
  padding: 6rpx 0;
  background: rgba(2, 10, 6, 0.72);
  color: #d9e9df;
  font-size: 18rpx;
  text-align: center;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.destiny-bright {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
  background:
    radial-gradient(circle at 50% 30%, rgba(255, 255, 255, 0.56), transparent 60%),
    linear-gradient(180deg, rgba(199, 255, 106, 0.42), rgba(199, 255, 106, 0.08) 52%, transparent 76%);
  box-shadow:
    inset 0 0 0 4rpx rgba(234, 255, 176, 0.78),
    inset 0 0 38rpx rgba(199, 255, 106, 0.52);
}

.destiny-dim {
  position: absolute;
  inset: 0;
  z-index: 4;
  background:
    radial-gradient(circle at 50% 40%, rgba(2, 8, 4, 0.58), rgba(2, 8, 4, 0.82) 72%),
    rgba(2, 8, 4, 0.34);
}

.destiny-selected-stamp {
  position: absolute;
  top: 8rpx;
  left: 50%;
  z-index: 5;
  padding: 2rpx 14rpx;
  transform: translateX(-50%);
  color: #07180f;
  font-size: 18rpx;
  font-weight: 900;
  letter-spacing: 2rpx;
  background: linear-gradient(180deg, #eaffb0, #8dff6a);
  border-radius: 999rpx;
  box-shadow: 0 0 18rpx rgba(141, 255, 106, 0.9);
}

.destiny-check {
  position: absolute;
  right: 8rpx;
  bottom: 34rpx;
  z-index: 3;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40rpx;
  height: 40rpx;
  color: #041007;
  font-size: 28rpx;
  font-weight: 900;
  background: linear-gradient(180deg, #b8ff5a, #2be06a);
  border-radius: 50%;
  box-shadow: 0 0 14rpx rgba(141, 255, 106, 0.75);
}

.destiny-title {
  margin: 18rpx 24rpx 8rpx;
  color: #ffe7a6;
  font-size: 30rpx;
  font-weight: 800;
  text-align: center;
  letter-spacing: 2rpx;
  text-shadow: 0 0 16rpx rgba(243, 210, 122, 0.35);
}

.hint {
  margin: 12rpx 24rpx 0;
  text-align: center;
  font-size: 22rpx;
  line-height: 1.5;
  color: $muted;
}

@keyframes destiny-select-pulse {
  0% {
    transform: scale(1);
  }
  50% {
    transform: scale(1.04) translateY(-2rpx);
  }
  100% {
    transform: scale(1) translateY(-2rpx);
  }
}

@keyframes destiny-selected-glow {
  0%,
  100% {
    box-shadow:
      0 0 0 6rpx rgba(199, 255, 106, 0.9),
      0 0 40rpx rgba(141, 255, 106, 0.92),
      0 0 82rpx rgba(141, 255, 106, 0.58),
      inset 0 0 34rpx rgba(199, 255, 106, 0.46);
  }
  50% {
    box-shadow:
      0 0 0 8rpx rgba(234, 255, 176, 1),
      0 0 62rpx rgba(141, 255, 106, 1),
      0 0 120rpx rgba(141, 255, 106, 0.82),
      inset 0 0 46rpx rgba(199, 255, 106, 0.7);
  }
}

@keyframes destiny-ready {
  0%,
  100% {
    box-shadow: 0 0 12rpx rgba(141, 255, 106, 0.35);
  }
  50% {
    box-shadow: 0 0 26rpx rgba(141, 255, 106, 0.8);
  }
}

@keyframes drawn-card-in {
  from {
    opacity: 0.2;
    transform: scale(0.72) translateY(20rpx);
  }
  to {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}

.bottom-area {
  margin: 18rpx 32rpx 0;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.pay-panel {
  width: 100%;
  margin-bottom: 16rpx;
  padding: 18rpx 22rpx;
  border-radius: 20rpx;
  background: rgba(0, 0, 0, 0.28);
  border: 1rpx solid rgba(247, 201, 72, 0.28);
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}

.pay-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 26rpx;
  color: rgba(255, 255, 255, 0.78);
}

.pay-row.discount {
  color: #7dff9d;
}

.pay-row.total {
  padding-top: 10rpx;
  border-top: 1rpx solid rgba(255, 255, 255, 0.12);
  color: #fff;
  font-weight: 700;
}

.payable-value {
  color: $gold;
  font-size: 32rpx;
}

.pay-pick {
  color: $gold;
  font-size: 26rpx;
}

.pay-method-title {
  margin-top: 6rpx;
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.55);
}

.pay-methods {
  display: flex;
  flex-direction: column;
  gap: 10rpx;
}

.pay-method {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 14rpx 16rpx;
  border-radius: 14rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.12);
  color: rgba(255, 255, 255, 0.8);
  font-size: 26rpx;
}

.pay-method.active {
  border-color: rgba(247, 201, 72, 0.7);
  color: $gold;
  background: rgba(247, 201, 72, 0.08);
}

.pay-method-radio {
  font-size: 22rpx;
}

.pay-modal {
  max-width: 560rpx;
  margin: 0 auto;
  text-align: center;
}

.pay-pending-amount {
  margin: 16rpx 0 10rpx;
  color: $gold;
  font-size: 56rpx;
  font-weight: 800;
}

.pay-pending-hint {
  margin-bottom: 24rpx;
  color: rgba(255, 255, 255, 0.6);
  font-size: 24rpx;
}

.pay-pending-btn {
  margin-bottom: 12rpx;
}

.quote-error {
  color: #ff8a8a;
  font-size: 22rpx;
}

.coupon-modal {
  max-width: 560rpx;
  margin: 0 auto;
}

.coupon-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22rpx 8rpx;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.08);
  color: rgba(255, 255, 255, 0.8);
  font-size: 26rpx;
}

.coupon-option.active {
  color: $gold;
  font-weight: 700;
}

.coupon-check {
  color: $gold;
}

.start-btn {
  width: 100%;
  line-height: 92rpx;
  border-radius: 999rpx;
  border: 2rpx solid rgba(170, 255, 200, 0.5);
  background: linear-gradient(135deg, #7dff9d 0%, #1ecf7a 45%, #0b8f56 100%);
  box-shadow: 0 10rpx 28rpx rgba(31, 207, 122, 0.4), inset 0 2rpx 0 rgba(255, 255, 255, 0.45);
  color: #06301c;
  font-size: 38rpx;
  font-weight: 900;
  letter-spacing: 12rpx;
  text-align: center;
  text-indent: 12rpx;

  &.disabled {
    opacity: 0.5;
  }
}

.game-actions {
  width: 100%;
  display: flex;
  gap: 12rpx;
}

.game-btn {
  flex: 1;
  line-height: 78rpx;
  border-radius: 12rpx;
  border: 1rpx solid rgba(243, 210, 122, 0.45);
  background: linear-gradient(180deg, rgba(20, 66, 39, 0.95), rgba(6, 24, 14, 0.95));
  color: #d9f0e2;
  font-size: 24rpx;
  text-align: center;

  &.disabled {
    opacity: 0.35;
  }
}

.rounds-strip {
  display: flex;
  justify-content: center;
  gap: 16rpx;
  margin-top: 18rpx;
}

.round-dot {
  width: 46rpx;
  height: 46rpx;
  line-height: 46rpx;
  border-radius: 50%;
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  background: rgba(255, 255, 255, 0.04);
  color: #aabfb2;
  font-size: 20rpx;
  text-align: center;

  &.active {
    border-color: rgba(56, 224, 142, 0.7);
    color: $green;
  }

  &.done {
    border-color: rgba(243, 210, 122, 0.7);
    color: $gold;
  }

  &.skipped {
    opacity: 0.45;
  }
}

.mm-pay-mask {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 90;
  display: flex;
  align-items: flex-end;
  background: rgba(0, 0, 0, 0.62);
}

.mm-pay-sheet {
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

.mm-pay-close {
  position: absolute;
  top: 24rpx;
  right: 26rpx;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 64rpx;
  height: 64rpx;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.08);
  color: #cfd8cc;
  font-size: 40rpx;
  line-height: 1;
}

.mm-pay-amount {
  margin-top: 8rpx;
  text-align: center;
  color: #fff;
  font-size: 72rpx;
  font-weight: 800;
}

.mm-pay-hint {
  margin: 10rpx 0 30rpx;
  text-align: center;
  color: #c7cec4;
  font-size: 24rpx;
}

.mm-sheet-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 0;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.08);
  color: #e8eee4;
  font-size: 28rpx;
}

.mm-sheet-value {
  color: #aab4a7;
  font-size: 26rpx;
}

.mm-sheet-loyalty {
  display: flex;
  align-items: center;
  gap: 16rpx;
  color: #aab4a7;
  font-size: 26rpx;
}

.mm-sheet-methods {
  margin: 23rpx 0 12rpx;
  overflow: hidden;
  border-radius: 22rpx;
  background: rgba(255, 255, 255, 0.06);
}

.mm-sheet-method {
  display: flex;
  align-items: center;
  gap: 16rpx;
  padding: 24rpx 22rpx;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.06);
}

.mm-sheet-method:last-child {
  border-bottom: none;
}

.mm-sheet-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 58rpx;
  height: 58rpx;
  border-radius: 50%;
  font-size: 28rpx;
  font-weight: 800;
}

.mm-sheet-icon.wallet {
  background: #f5c542;
  color: #5a4300;
}

.mm-sheet-icon.alipay {
  background: #1677ff;
  color: #fff;
}

.mm-sheet-method-label {
  font-size: 30rpx;
  font-weight: 600;
}

.mm-sheet-balance {
  color: #aab4a7;
  font-size: 24rpx;
}

.mm-sheet-radio {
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

.mm-sheet-radio.checked {
  border-color: #b6ff3b;
  background: #b6ff3b;
}

.mm-sheet-radio-dot {
  width: 18rpx;
  height: 18rpx;
  border-radius: 50%;
  background: #1a2412;
}

.mm-sheet-option {
  display: flex;
  align-items: flex-start;
  gap: 14rpx;
  margin-top: 24rpx;
  color: #c7cec4;
  font-size: 24rpx;
  line-height: 1.5;
}

.mm-sheet-check {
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

.mm-sheet-check.checked {
  border-color: #b6ff3b;
  background: #b6ff3b;
}

.mm-sheet-confirm {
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

.mm-sheet-confirm.disabled {
  opacity: 0.5;
  filter: grayscale(1);
  pointer-events: none;
}

.mm-modal-mask {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  background: rgba(0, 0, 0, 0.62);
}

.mm-modal {
  box-sizing: border-box;
  width: 100%;
  max-height: 80vh;
  overflow-y: auto;
  padding: 28rpx;
  border-radius: 22rpx;
  border: 2rpx solid rgba(243, 210, 122, 0.65);
  background: linear-gradient(165deg, #102a1a 0%, #06120b 100%);
  box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.55), inset 0 0 40rpx rgba(43, 160, 94, 0.12);
  color: $ink;
}

.mm-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20rpx;
}

.mm-modal-title {
  font-size: 30rpx;
  font-weight: 800;
  color: $gold;
  letter-spacing: 2rpx;
}

.mm-modal-close {
  width: 52rpx;
  height: 52rpx;
  line-height: 48rpx;
  text-align: center;
  border-radius: 50%;
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  color: #cfe0d6;
  font-size: 34rpx;
}

.prize-modal {
  display: flex;
  flex-direction: column;
  max-width: 760rpx;
  max-height: 84vh;
  overflow: hidden;
  padding: 18rpx 16rpx 24rpx;
  color: #1e2a23;
  background:
    linear-gradient(150deg, #dbe2e4 0%, #8b9798 42%, #d8dfe1 50%, #73807f 100%);
  border: 4rpx solid #485553;
  border-radius: 28rpx;
  box-shadow:
    inset 0 0 0 6rpx #2b3533,
    0 26rpx 80rpx rgba(0, 0, 0, 0.65);
}

.prize-scroll {
  flex: 1;
  min-height: 0;
  height: 68vh;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
    width: 0;
    height: 0;
  }

  :deep(.uni-scroll-view) {
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
      width: 0;
      height: 0;
    }
  }
}

.prize-modal-head {
  position: relative;
  justify-content: center;
  margin: 4rpx 6rpx 18rpx;
}

.prize-modal-title {
  box-sizing: border-box;
  display: block;
  width: 100%;
  padding: 12rpx 20rpx;
  color: #f7ffe9;
  font-size: 42rpx;
  font-weight: 900;
  letter-spacing: 6rpx;
  text-align: center;
  text-shadow: 0 2rpx 0 rgba(0, 0, 0, 0.2);
  background: linear-gradient(180deg, #9bea73 0%, #4fae3c 58%, #2d7c25 100%);
  border: 3rpx solid #d7ffc0;
  border-radius: 14rpx;
  box-shadow: 0 4rpx 0 #1f5a19, inset 0 0 20rpx rgba(255, 255, 255, 0.38);
}

.prize-modal-close {
  position: absolute;
  top: 8rpx;
  right: 12rpx;
  z-index: 3;
  width: 56rpx;
  height: 56rpx;
  line-height: 52rpx;
  color: #fff;
  background: linear-gradient(180deg, #ff8b8b, #d93838);
  border: 2rpx solid #ffe0e0;
  box-shadow: 0 3rpx 0 #8e1d1d;
}

.records-mask {
  padding: 28rpx;
  background: rgba(2, 8, 4, 0.66);
}

.records-modal {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 740rpx;
  max-height: 84vh;
  overflow: hidden;
  padding: 24rpx 22rpx 18rpx;
  color: #1e3326;
  background:
    linear-gradient(180deg, rgba(255, 253, 243, 0.98), rgba(239, 232, 211, 0.98)),
    repeating-linear-gradient(0deg, rgba(66, 91, 70, 0.03) 0 2rpx, transparent 2rpx 6rpx);
  border: 3rpx solid #d8c9a2;
  border-radius: 26rpx;
  box-shadow:
    0 26rpx 80rpx rgba(0, 0, 0, 0.62),
    inset 0 0 0 3rpx rgba(255, 255, 255, 0.7);
}

.records-head {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4rpx 0 20rpx;
}

.records-title-line {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16rpx;
}

.records-title {
  color: #1c6a35;
  font-size: 40rpx;
  font-weight: 900;
  letter-spacing: 8rpx;
  text-shadow: 0 2rpx 0 rgba(255, 255, 255, 0.75);
}

.records-title-ornament {
  position: relative;
  width: 54rpx;
  height: 3rpx;
  background: linear-gradient(90deg, transparent, #b99a56);
  border-radius: 999rpx;

  &::after {
    position: absolute;
    top: 50%;
    right: -4rpx;
    width: 8rpx;
    height: 8rpx;
    content: '';
    background: #b99a56;
    transform: translateY(-50%) rotate(45deg);
  }

  &.right {
    background: linear-gradient(90deg, #b99a56, transparent);

    &::after {
      right: auto;
      left: -4rpx;
    }
  }
}

.records-close {
  position: absolute;
  top: 50%;
  right: 0;
  width: 48rpx;
  height: 48rpx;
  line-height: 44rpx;
  transform: translateY(-50%);
  color: #52635a;
  font-size: 40rpx;
  text-align: center;
  border: 1rpx solid rgba(82, 99, 90, 0.28);
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.55);
}

.records-scroll {
  height: 68vh;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
    width: 0;
    height: 0;
  }

  :deep(.uni-scroll-view) {
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
      width: 0;
      height: 0;
    }
  }
}

.records-list {
  padding: 0 2rpx 12rpx;
}

.records-row {
  display: flex;
  align-items: center;
  padding: 18rpx 4rpx;
  border-bottom: 1rpx solid rgba(53, 82, 61, 0.12);

  &:last-child {
    border-bottom: 0;
  }
}

.records-media {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 146rpx;
  height: 126rpx;
}

.records-image {
  width: 100%;
  height: 100%;
}

.records-image-empty {
  font-size: 62rpx;
}

.records-info {
  flex: 1;
  min-width: 0;
  padding: 0 14rpx;
}

.records-name {
  display: block;
  overflow: hidden;
  color: #203127;
  font-size: 28rpx;
  font-weight: 700;
  line-height: 1.4;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.records-user {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-top: 14rpx;
  color: #6f7d73;
  font-size: 22rpx;
}

.records-avatar {
  width: 36rpx;
  height: 36rpx;
  background: #dfe6e0;
  border-radius: 50%;
}

.records-pair {
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: flex-end;
  width: 180rpx;
}

.records-pair-line {
  display: flex;
  align-items: baseline;
  gap: 8rpx;
}

.records-pair-num {
  color: #2d9c47;
  font-size: 64rpx;
  font-weight: 900;
  font-style: italic;
  line-height: 1;
  text-shadow: 0 2rpx 0 rgba(255, 255, 255, 0.8);
}

.records-pair-unit {
  color: #2d9c47;
  font-size: 22rpx;
  font-weight: 700;
}

.records-time {
  margin-top: 12rpx;
  color: #8b958e;
  font-size: 18rpx;
  white-space: nowrap;
}

.records-state {
  padding: 42rpx 0;
  color: #7c8a80;
  font-size: 24rpx;
  text-align: center;
}

.records-end {
  padding-top: 16rpx;
}

.prize-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18rpx 14rpx;
  padding: 18rpx 14rpx;
  background: linear-gradient(180deg, #f2f5f2, #dfe6e1);
  border: 4rpx solid #3f8b4f;
  border-radius: 18rpx;
  box-shadow:
    inset 0 0 0 2rpx #cfe0d2,
    inset 0 0 24rpx rgba(48, 104, 63, 0.08);
}

.prize-card {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  padding: 8rpx 8rpx 12rpx;
  background: linear-gradient(180deg, #ffffff 0%, #eef2ee 100%);
  border: 4rpx solid #c6cec8;
  border-radius: 16rpx;
  box-shadow: inset 0 0 0 2rpx rgba(255, 255, 255, 0.8), 0 3rpx 0 rgba(0, 0, 0, 0.08);
}

.prize-card-media {
  position: relative;
  width: 100%;
  height: 196rpx;
  overflow: hidden;
  background:
    repeating-linear-gradient(0deg, rgba(255, 255, 255, 0.035) 0 2rpx, transparent 2rpx 8rpx),
    radial-gradient(circle at 50% 35%, #4a9a58 0%, #1e5a2c 72%);
  border: 2rpx solid #d7e2db;
  border-radius: 12rpx;
}

.prize-card-img {
  display: block;
  width: 100%;
  height: 100%;
}

.prize-card-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  color: #eaffdd;
  font-size: 70rpx;
  font-weight: 900;
  text-shadow: 0 4rpx 0 rgba(0, 0, 0, 0.25);
}

.prize-ribbon {
  position: absolute;
  bottom: 8rpx;
  left: -2rpx;
  padding: 2rpx 10rpx;
  color: #fff;
  font-size: 20rpx;
  font-weight: 800;
  background: linear-gradient(180deg, #ff8fce, #e63c8f);
  border: 2rpx solid #ffd2e9;
  border-radius: 4rpx;
  box-shadow: 0 2rpx 0 rgba(120, 0, 60, 0.35);
}

.prize-pair-pill {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6rpx;
  margin: 12rpx 2rpx 0;
  padding: 4rpx 0;
  color: #f2f8f3;
  font-size: 22rpx;
  font-weight: 700;
  background: linear-gradient(180deg, #3a493f, #1b241d);
  border: 2rpx solid #eaffdd;
  border-radius: 6rpx;
  box-shadow: 0 2rpx 0 rgba(0, 0, 0, 0.22);
}

.prize-pair-num {
  color: #8ee06a;
  font-size: 26rpx;
  font-weight: 900;
}

.prize-prob {
  margin-top: 8rpx;
  color: #334238;
  font-size: 21rpx;
  text-align: center;
}

.preset-grid {
  display: flex;
  flex-wrap: wrap;
  margin: 0 -6rpx;
}

.preset-tile {
  position: relative;
  box-sizing: border-box;
  width: calc(50% - 12rpx);
  margin: 6rpx;
  padding: 12rpx;
  border-radius: 12rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.03);

  &.selected {
    border-color: $gold;
    box-shadow: 0 0 0 2rpx rgba(243, 210, 122, 0.28);
  }

  &.disabled {
    opacity: 0.4;
  }
}

.preset-img {
  width: 100%;
  height: 150rpx;
  border-radius: 8rpx;
  background: #07180f;
}

.preset-name {
  display: block;
  margin-top: 8rpx;
  font-size: 22rpx;
  text-align: center;
  color: #d7e7dd;
}

.preset-lock {
  position: absolute;
  top: 8rpx;
  right: 10rpx;
  font-size: 22rpx;
}

.buff-active {
  margin: 0 24rpx 16rpx;
  padding: 14rpx 20rpx;
  color: #ffe7a6;
  font-size: 24rpx;
  line-height: 1.5;
  background: linear-gradient(90deg, rgba(243, 210, 122, 0.18), rgba(56, 224, 142, 0.08));
  border: 1rpx solid rgba(243, 210, 122, 0.45);
  border-radius: 14rpx;
}

.buff-modal-title {
  margin-bottom: 8rpx;
  color: #ffe7a6;
  font-size: 30rpx;
  font-weight: 800;
  text-align: center;
  letter-spacing: 1rpx;
}

.buff-modal-accent {
  margin-left: 10rpx;
  color: #8dff6a;
  text-shadow: 0 0 16rpx rgba(141, 255, 106, 0.45);
}

.buff-inline-title {
  margin: 2rpx 0 20rpx;
  color: #b9c8be;
  font-size: 28rpx;
  font-weight: 800;
  line-height: 1.5;
  text-align: center;
}

.buff-inline-title.success {
  color: #8dff6a;
  text-shadow: 0 0 20rpx rgba(141, 255, 106, 0.55);
}

.buff-inline-sub {
  margin-top: 18rpx;
  color: #8a9a8f;
  font-size: 22rpx;
  text-align: center;
}

.buff-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12rpx;
}

.buff-card {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 150rpx;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.05);
  border: 1rpx solid rgba(243, 210, 122, 0.3);
  border-radius: 14rpx;

  &.revealed {
    z-index: 3;
    border: 3rpx solid #c7ff6a;
    box-shadow:
      0 0 0 4rpx rgba(199, 255, 106, 0.55),
      0 0 34rpx rgba(141, 255, 106, 0.9);
    transform: scale(1.06);
    animation: buff-card-pop 0.28s ease-out;
  }

  &.dimmed {
    opacity: 0.24;
    transform: scale(0.94);

    .buff-card-img {
      filter: brightness(0.45) saturate(0.4);
    }
  }

  &.disabled {
    pointer-events: none;
  }
}

.buff-card-img {
  width: 100%;
  height: 100%;
}

.buff-card-check {
  position: absolute;
  right: 6rpx;
  bottom: 6rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34rpx;
  height: 34rpx;
  color: #041007;
  font-size: 22rpx;
  font-weight: 900;
  background: linear-gradient(180deg, #eaffb0, #8dff6a);
  border-radius: 50%;
  box-shadow: 0 0 14rpx rgba(141, 255, 106, 0.9);
}

@keyframes buff-card-pop {
  from {
    opacity: 0.3;
    transform: scale(0.86);
  }
  to {
    opacity: 1;
    transform: scale(1.06);
  }
}

.buff-card-glyph {
  color: $gold;
  font-size: 42rpx;
  font-weight: 800;
}

.buff-card-name {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  padding: 4rpx 6rpx;
  overflow: hidden;
  color: #fff;
  font-size: 18rpx;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: rgba(0, 0, 0, 0.55);
}

.king-mask {
  background:
    radial-gradient(circle at 50% 18%, rgba(243, 210, 122, 0.16), transparent 42%),
    rgba(0, 0, 0, 0.78);
}

.king-modal {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 720rpx;
  max-height: 86vh;
  overflow: hidden;
  padding: 0;
  border: 3rpx solid rgba(243, 210, 122, 0.82);
  border-radius: 26rpx;
  background:
    repeating-linear-gradient(0deg, rgba(255, 255, 255, 0.018) 0 2rpx, transparent 2rpx 7rpx),
    linear-gradient(160deg, #10291b 0%, #07130c 58%, #0b1d12 100%);
  box-shadow:
    0 26rpx 80rpx rgba(0, 0, 0, 0.7),
    inset 0 0 0 2rpx rgba(243, 210, 122, 0.14),
    inset 0 0 60rpx rgba(43, 160, 94, 0.14);
  color: $ink;
}

.king-head {
  box-sizing: border-box;
  position: relative;
  flex: none;
  width: 100%;
  padding: 26rpx 96rpx 18rpx;
  text-align: center;
  background:
    radial-gradient(ellipse at 50% 0%, rgba(243, 210, 122, 0.2), transparent 70%),
    linear-gradient(180deg, rgba(26, 70, 42, 0.75), rgba(7, 19, 12, 0));
  border-bottom: 1rpx solid rgba(243, 210, 122, 0.2);
}

.king-head-title {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10rpx;
}

.king-title-crown {
  color: #f7dc8f;
  font-size: 34rpx;
  text-shadow: 0 0 14rpx rgba(243, 210, 122, 0.7);
}

.king-title {
  color: #f7e4a8;
  font-size: 40rpx;
  font-weight: 900;
  letter-spacing: 8rpx;
  text-shadow: 0 2rpx 0 rgba(0, 0, 0, 0.4), 0 0 18rpx rgba(243, 210, 122, 0.35);
}

.king-subtitle {
  display: block;
  margin-top: 8rpx;
  color: rgba(185, 215, 198, 0.72);
  font-size: 20rpx;
  letter-spacing: 2rpx;
}

.king-close {
  position: absolute;
  top: 22rpx;
  right: 24rpx;
}

.king-scroll {
  box-sizing: border-box;
  flex: 1;
  width: 100%;
  min-height: 0;
  height: 64vh;
  padding: 22rpx 24rpx 30rpx;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
    width: 0;
    height: 0;
  }

  :deep(.uni-scroll-view) {
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
      width: 0;
      height: 0;
    }
  }
}

.king-current {
  box-sizing: border-box;
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
  gap: 18rpx;
  overflow: hidden;
  padding: 24rpx 20rpx;
  background:
    linear-gradient(120deg, rgba(243, 210, 122, 0.18), transparent 42%),
    linear-gradient(180deg, #153a24 0%, #0a1d11 100%);
  border: 2rpx solid rgba(243, 210, 122, 0.55);
  border-radius: 18rpx;
  box-shadow: inset 0 0 26rpx rgba(243, 210, 122, 0.08);
}

.king-current.empty {
  border-style: dashed;
  border-color: rgba(185, 215, 198, 0.28);
  background: linear-gradient(180deg, #0f2517 0%, #08140d 100%);
}

.king-crown-badge {
  position: absolute;
  top: 8rpx;
  right: 14rpx;
  font-size: 32rpx;
  opacity: 0.9;
  filter: drop-shadow(0 0 10rpx rgba(243, 210, 122, 0.55));
}

.king-avatar-ring {
  flex: none;
  width: 104rpx;
  height: 104rpx;
  padding: 4rpx;
  background: linear-gradient(145deg, #ffe7a6, #b8892e 60%, #6e4d12);
  border-radius: 50%;
  box-shadow: 0 0 20rpx rgba(243, 210, 122, 0.35);
}

.king-avatar {
  width: 96rpx;
  height: 96rpx;
  border-radius: 50%;
  background: #0d1c12;
}

.king-current-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.king-current-name {
  overflow: hidden;
  color: #f8ecc8;
  font-size: 28rpx;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.king-current-time {
  color: rgba(185, 215, 198, 0.75);
  font-size: 20rpx;
}

.king-current-reward {
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  color: #f7dc8f;
}

.king-reward-num {
  font-size: 34rpx;
  font-weight: 900;
  line-height: 1;
  text-shadow: 0 0 16rpx rgba(243, 210, 122, 0.4);
}

.king-reward-unit {
  margin-top: 6rpx;
  font-size: 18rpx;
  color: rgba(247, 220, 143, 0.7);
}

.king-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12rpx;
  margin-top: 18rpx;
}

.king-metric {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6rpx;
  padding: 16rpx 8rpx;
  background: rgba(11, 31, 19, 0.86);
  border: 1rpx solid rgba(243, 210, 122, 0.22);
  border-radius: 12rpx;
}

.king-metric-value {
  color: #f7dc8f;
  font-size: 30rpx;
  font-weight: 900;
}

.king-metric-label {
  color: rgba(185, 215, 198, 0.7);
  font-size: 18rpx;
}

.king-rule {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  width: 100%;
  gap: 6rpx;
  margin-top: 18rpx;
  padding: 16rpx 18rpx;
  background: rgba(4, 12, 7, 0.5);
  border-left: 4rpx solid rgba(243, 210, 122, 0.6);
  border-radius: 0 10rpx 10rpx 0;
}

.king-rule-line {
  color: rgba(185, 215, 198, 0.78);
  font-size: 20rpx;
  line-height: 1.55;
}

.king-history-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin: 26rpx 4rpx 14rpx;
}

.king-history-title {
  color: #f7e4a8;
  font-size: 26rpx;
  font-weight: 800;
  letter-spacing: 2rpx;
}

.king-history-count {
  color: rgba(185, 215, 198, 0.55);
  font-size: 18rpx;
}

.king-state {
  padding: 40rpx 0;
  color: rgba(185, 215, 198, 0.6);
  font-size: 22rpx;
  text-align: center;
}

.king-row {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  width: 100%;
  gap: 14rpx;
  margin-bottom: 12rpx;
  padding: 16rpx;
  background: linear-gradient(180deg, rgba(16, 41, 27, 0.92), rgba(7, 19, 12, 0.92));
  border: 1rpx solid rgba(185, 215, 198, 0.14);
  border-radius: 14rpx;
}

.king-row.active {
  border-color: rgba(243, 210, 122, 0.6);
  box-shadow: inset 0 0 24rpx rgba(243, 210, 122, 0.08);
}

.king-row-rank {
  flex: none;
  width: 36rpx;
  height: 36rpx;
  color: rgba(185, 215, 198, 0.65);
  font-size: 20rpx;
  font-style: italic;
  font-weight: 800;
  line-height: 36rpx;
  text-align: center;
}

.king-row-rank.rank-1 {
  color: #ffe08a;
  text-shadow: 0 0 12rpx rgba(243, 210, 122, 0.6);
}

.king-row-rank.rank-2 {
  color: #d9e4ea;
}

.king-row-rank.rank-3 {
  color: #d9a06b;
}

.king-row-avatar {
  flex: none;
  width: 64rpx;
  height: 64rpx;
  border: 2rpx solid rgba(243, 210, 122, 0.35);
  border-radius: 50%;
  background: #0d1c12;
}

.king-row-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}

.king-row-top {
  display: flex;
  align-items: center;
  gap: 10rpx;
}

.king-row-name {
  overflow: hidden;
  color: #e9f3ec;
  font-size: 24rpx;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.king-row-badge {
  flex: none;
  padding: 2rpx 8rpx;
  color: #3a2a05;
  font-size: 16rpx;
  font-weight: 800;
  background: linear-gradient(180deg, #ffe7a6, #c99a3a);
  border-radius: 6rpx;
}

.king-row-meta {
  color: rgba(185, 215, 198, 0.6);
  font-size: 18rpx;
}

.king-row-earn {
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
}

.king-row-earn-num {
  color: #f7dc8f;
  font-size: 26rpx;
  font-weight: 900;
}

.king-row-earn-unit {
  margin-top: 2rpx;
  color: rgba(247, 220, 143, 0.55);
  font-size: 16rpx;
}

.settle-mask {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60rpx 40rpx;
  background: rgba(0, 0, 0, 0.72);
}

.settle-shell {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  max-width: 660rpx;
}

.settle-frame {
  position: relative;
  box-sizing: border-box;
  width: 100%;
  padding: 46rpx 26rpx 42rpx;
  border: 4rpx solid #f7f2df;
  border-radius: 38rpx;
  background: linear-gradient(180deg, #f4efd9, #d8cfb3);
  box-shadow: 0 24rpx 60rpx rgba(0, 0, 0, 0.55);
}

.settle-title-banner {
  position: absolute;
  top: -30rpx;
  left: 50%;
  z-index: 2;
  padding: 16rpx 52rpx;
  transform: translateX(-50%);
  border: 3rpx solid #b8ff9a;
  border-radius: 14rpx;
  background: linear-gradient(180deg, #5cff7a, #1dbb4a);
  color: #fff;
  font-size: 40rpx;
  font-weight: 900;
  white-space: nowrap;
  text-shadow: 0 0 12rpx rgba(255, 255, 255, 0.55);
  box-shadow: 0 0 26rpx rgba(92, 255, 122, 0.65);
}

.settle-inner {
  position: relative;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 560rpx;
  padding: 24rpx;
  overflow: hidden;
  border: 2rpx solid rgba(255, 255, 255, 0.16);
  border-radius: 26rpx;
  background:
    radial-gradient(circle at 50% 40%, rgba(42, 112, 63, 0.5), transparent 60%),
    linear-gradient(180deg, #0e2a16, #041008);
}

.settle-prize-image {
  width: 90%;
  height: 460rpx;
}

.settle-prize-fallback {
  font-size: 150rpx;
  line-height: 1;
}

.settle-prize-label {
  margin-top: 18rpx;
  padding: 0 16rpx;
  color: #eaffd9;
  font-size: 26rpx;
  font-weight: 600;
  text-align: center;
}

.settle-pairs {
  position: absolute;
  top: 18rpx;
  right: 18rpx;
  padding: 4rpx 16rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.35);
  border-radius: 999rpx;
  background: rgba(4, 16, 8, 0.65);
  color: #b6ff3b;
  font-size: 22rpx;
  font-weight: 700;
}

.settle-bottom-banner {
  position: absolute;
  bottom: -28rpx;
  left: 50%;
  z-index: 2;
  padding: 12rpx 32rpx;
  transform: translateX(-50%);
  border: 2rpx solid #9dff6b;
  border-radius: 10rpx;
  background: linear-gradient(180deg, #2be06a, #0e8f3f);
  color: #fff;
  font-size: 26rpx;
  font-weight: 700;
  white-space: nowrap;
  box-shadow: 0 0 22rpx rgba(43, 224, 106, 0.5);
}

.settle-confirm {
  width: 70%;
  margin-top: 54rpx;
  padding: 22rpx 0;
  border: 2rpx solid rgba(255, 255, 255, 0.25);
  border-radius: 999rpx;
  background: linear-gradient(180deg, #b8ff5a, #2be06a 60%, #0e9f43);
  color: #041007;
  font-size: 34rpx;
  font-weight: 900;
  letter-spacing: 6rpx;
  text-align: center;
  box-shadow:
    0 0 28rpx rgba(92, 255, 122, 0.6),
    inset 0 -6rpx 10rpx rgba(0, 0, 0, 0.18);
}

.empty-state {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16rpx;
  color: $muted;
  font-size: 24rpx;
}

.spinner {
  width: 48rpx;
  height: 48rpx;
  border: 4rpx solid rgba(255, 255, 255, 0.12);
  border-top-color: $green;
  border-radius: 50%;
  animation: mm-spin 0.8s linear infinite;
}

@keyframes pair-pulse {
  0% {
    transform: scale(1);
  }
  50% {
    transform: scale(1.05) translateY(-3rpx);
  }
  100% {
    transform: scale(1) translateY(-3rpx);
  }
}

@keyframes mm-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>

<style lang="scss">
/* #ifndef H5 */
page {
  height: 100%;
  overflow: hidden;
}
/* #endif */

/* #ifdef H5 */
body.mm-page-lock {
  overflow: hidden !important;
  scrollbar-width: none;
}

body.mm-page-lock::-webkit-scrollbar {
  display: none;
  width: 0;
  height: 0;
}
/* #endif */
</style>
