<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onLoad, onShareAppMessage, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as drawApi from '@/services/draw'
import * as userApi from '@/services/user'
import { ApiError } from '@/services/api'
import { useAuthStore } from '@/store/authStore'
import { acceptDrawAgreement, hasAcceptedDrawAgreement } from '@/utils/storage'
import { formatMoney, formatUnix } from '@/utils/format'
import { randomSeedHex, randomUUID } from '@/utils/id'
import { launchExternalPayment } from '@/utils/payment'

import type { BoxDetailResponse, DrawRecordItem } from '@/services/types'

const { t } = useI18n()
const auth = useAuthStore()

const boxId = ref(0)
const loading = ref(true)
const detail = ref<BoxDetailResponse | null>(null)
const error = ref('')
const activeTab = ref<'prizes' | 'records'>('prizes')
const records = ref<DrawRecordItem[]>([])
const recordsLoading = ref(false)
const recordGrade = ref('')
const fireMode = ref(false)
const drawCountOptions = computed(() => (fireMode.value ? [20, 30, 100, 200] : [1, 3, 10, 50]))

const paySheetOpen = ref(false)
const payCount = ref(1)
type PaymentMethodKey = 'WALLET' | 'ALIPAY' | 'WECHAT'
const paymentMethod = ref<PaymentMethodKey>('WALLET')
const paymentMethodTouched = ref(false)
const payAgreed = ref(false)
const paySkipAnimation = ref(false)
const paying = ref(false)
const purchasePhase = ref<'idle' | 'submitting' | 'polling' | 'done'>('idle')
const purchaseRecord = ref<DrawRecordItem | null>(null)
const purchaseFailed = ref(false)
const purchaseOrderNo = ref('')
const resultOpen = ref(false)
let idempotencyKey = randomUUID()
let engineSeed = randomSeedHex()
let purchaseKeyCount = 0
let purchaseKeyUsed = false
let pollTimer: ReturnType<typeof setInterval> | null = null
let skipNextReveal = false

const payAmount = computed(() => Number(detail.value?.price ?? 0) * payCount.value)
const payAmountText = computed(() =>
  Number.isInteger(payAmount.value) ? String(payAmount.value) : payAmount.value.toFixed(2),
)
const walletBalance = computed(() => Number(auth.balance || 0))
const canUseWallet = computed(() => walletBalance.value >= payAmount.value)
const payMethods = [
  { value: 'WALLET' as const, label: '余额', icon: '¥', iconClass: 'wallet' },
  { value: 'ALIPAY' as const, label: '支付宝', icon: '支', iconClass: 'alipay' },
  { value: 'WECHAT' as const, label: '微信支付', icon: '微', iconClass: 'wechat' },
]

let defaultExternalMethod: PaymentMethodKey = 'ALIPAY'
// #ifdef MP-WEIXIN
defaultExternalMethod = 'WECHAT'
// #endif

watch(
  canUseWallet,
  (ok) => {
    if (!paymentMethodTouched.value) paymentMethod.value = ok ? 'WALLET' : defaultExternalMethod
  },
  { immediate: true },
)

const cover = computed(() => detail.value?.coverImage || detail.value?.coverThumb || '')

const gradeRank: Record<string, number> = {
  宝箱赏: 0,
  超神款: 1,
  欧皇款: 2,
}

const gradeGroups = computed(() => {
  const map = new Map<string, { grade: string; probability: number; count: number }>()
  for (const entry of detail.value?.entries ?? []) {
    if (!entry.isPrize) continue
    const grade = entry.prizeGrade?.trim() || '欧皇款'
    const p = Number.parseFloat(entry.probability.replace('%', '')) || 0
    const item = map.get(grade) ?? { grade, probability: 0, count: 0 }
    item.probability += p
    item.count += 1
    map.set(grade, item)
  }
  return [...map.values()].sort((a, b) => {
    const ar = gradeRank[a.grade] ?? 9
    const br = gradeRank[b.grade] ?? 9
    return ar - br || b.probability - a.probability
  })
})

const sortedEntries = computed(() =>
  [...(detail.value?.entries ?? [])].sort((a, b) => {
    const ar = gradeRank[a.prizeGrade?.trim() || '欧皇款'] ?? 9
    const br = gradeRank[b.prizeGrade?.trim() || '欧皇款'] ?? 9
    return ar - br
  }),
)

const recordGrades = computed(() => gradeGroups.value.map((group) => group.grade))
watch(
  recordGrades,
  (grades) => {
    if (!grades.length) {
      recordGrade.value = ''
      return
    }
    if (!grades.includes(recordGrade.value)) recordGrade.value = grades[0]
  },
  { immediate: true },
)

interface RecordCardView {
  key: string
  drawNo: number
  grade: string
  name: string
  image: string
  nickname: string
  createdAt: number
}

const recordCards = computed<RecordCardView[]>(() => {
  const cards: RecordCardView[] = []
  for (const record of records.value) {
    const nickname = record.userNickname || maskName(auth.user?.nickname)
    const rewards = record.rewards ?? []
    for (let i = 0; i < rewards.length; i++) {
      const reward = rewards[i]
      if (!reward.isPrize) continue
      cards.push({
        key: `${record.requestId}-${i}`,
        drawNo: Number(record.drawNo ?? 0),
        grade: reward.grade?.trim() || gradeForPrize(reward.prizeIndex),
        name: reward.name,
        image: imageForPrize(reward.prizeIndex),
        nickname,
        createdAt: record.createdAt,
      })
    }
  }
  return cards
})

const visibleRecordCards = computed(() =>
  recordGrade.value ? recordCards.value.filter((card) => card.grade === recordGrade.value) : recordCards.value,
)

interface BoxResultPrizeView {
  key: string
  name: string
  grade: string
  image: string
}

const resultPrizes = computed<BoxResultPrizeView[]>(() => {
  const record = purchaseRecord.value
  if (!record) return []
  return (record.rewards ?? [])
    .filter((reward) => reward.isPrize)
    .map((reward, index) => ({
      key: `${record.requestId}-${index}`,
      name: reward.name,
      grade: reward.grade?.trim() || gradeForPrize(reward.prizeIndex),
      image: imageForPrize(reward.prizeIndex),
    }))
})

const resultHasPrize = computed(() => resultPrizes.value.length > 0)

watch(
  recordCards,
  (cards) => {
    if (!cards.length) return
    if (cards.some((card) => card.grade === recordGrade.value)) return
    const firstWithCards = recordGrades.value.find((grade) => cards.some((card) => card.grade === grade))
    if (firstWithCards) recordGrade.value = firstWithCards
  },
  { immediate: true },
)

const totalDraws = computed(() => Number(detail.value?.totalDraws ?? 0))
const sinceLastBox = computed(() => Number(detail.value?.sinceLastBox ?? 0))
const sinceLastSuper = computed(() => Number(detail.value?.sinceLastSuper ?? 0))

function gradeClass(grade?: string): string {
  switch (grade) {
    case '宝箱赏': return 'grade-box'
    case '超神款': return 'grade-super'
    default: return 'grade-normal'
  }
}

function maskName(name?: string): string {
  const chars = Array.from((name ?? '').trim())
  if (!chars.length) return '匿名用户'
  if (chars.length === 1) return `${chars[0]}***`
  return `${chars[0]}***${chars[chars.length - 1]}`
}

function imageForPrize(prizeIndex?: number): string {
  if (prizeIndex == null) return ''
  return detail.value?.entries.find((entry) => entry.entryId === prizeIndex)?.imageUrl || ''
}

function gradeForPrize(prizeIndex?: number): string {
  if (prizeIndex == null) return ''
  return detail.value?.entries.find((entry) => entry.entryId === prizeIndex)?.prizeGrade?.trim() || ''
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    detail.value = await drawApi.boxDetail(boxId.value)
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

async function loadRecords() {
  if (recordsLoading.value) return
  recordsLoading.value = true
  try {
    const res = await drawApi.listInfiniteRecords(boxId.value, 1, 50, 'public')
    // “中奖记录”只展示真正有奖品的记录。
    records.value = (res.list ?? []).filter((item) => item.isPrize)
  } catch {
    records.value = []
  } finally {
    recordsLoading.value = false
  }
}

function switchTab(tab: 'prizes' | 'records') {
  activeTab.value = tab
  if (tab === 'records' && records.value.length === 0) void loadRecords()
}

function toggleFireMode() {
  fireMode.value = !fireMode.value
}

function goBack() {
  uni.navigateBack()
}

function refresh() {
  void load()
  uni.showToast({ title: '已刷新', icon: 'none' })
}

function openRules() {
  uni.showModal({
    title: '抽赏规则',
    content: '奖品按权重随机抽取，概率以奖品概览为准。每抽必得一件奖品，抽中后可前往吉仓查看。',
    showCancel: false,
    confirmText: '知道了',
  })
}

function resetPurchaseKey() {
  idempotencyKey = randomUUID()
  engineSeed = randomSeedHex()
  purchaseKeyCount = 0
  purchaseKeyUsed = false
}

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function openPaySheet(count: number) {
  if (!detail.value || detail.value.soldOut) {
    uni.showToast({ title: t('box.soldOut'), icon: 'none' })
    return
  }
  if (paying.value || purchasePhase.value !== 'idle') return
  payCount.value = count
  payAgreed.value = hasAcceptedDrawAgreement(auth.user?.userId)
  paySkipAnimation.value = false
  paymentMethodTouched.value = false
  paymentMethod.value = canUseWallet.value ? 'WALLET' : defaultExternalMethod
  paySheetOpen.value = true
}

function closePaySheet() {
  if (!paying.value) paySheetOpen.value = false
}

function showLoyaltyTip() {
  uni.showToast({ title: '吉祥值不足，暂时无法抵扣', icon: 'none' })
}

async function refreshProfile() {
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 401 由请求适配器统一处理
  }
}

function finishWithRecord(item: DrawRecordItem | null) {
  stopPoll()
  resetPurchaseKey()
  purchaseRecord.value = item
  purchaseFailed.value = false
  resultOpen.value = true
  purchasePhase.value = 'done'
  paying.value = false
  void load()
  void loadRecords()
  void refreshProfile()
}

function failPurchase() {
  stopPoll()
  resetPurchaseKey()
  purchaseRecord.value = null
  purchaseFailed.value = true
  resultOpen.value = true
  purchasePhase.value = 'done'
  paying.value = false
  void load()
  void loadRecords()
  void refreshProfile()
}

async function resolveExistingPurchase(key: string): Promise<'handled' | 'missing' | 'error'> {
  try {
    const order = await drawApi.getDrawOrderStatus(key)
    if (order.status === 'success') {
      const existing = await drawApi.getRecordByRequestId(key)
      if (existing.list.length > 0) {
        finishWithRecord(existing.list[0] ?? null)
      } else {
        startPoll(key)
      }
      return 'handled'
    }
    if (order.status === 'pending') {
      startPoll(key)
      return 'handled'
    }
    failPurchase()
    return 'handled'
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 404) {
      return 'missing'
    }
    purchasePhase.value = 'idle'
    paying.value = false
    uni.showModal({ title: '购买失败', content: (err as Error).message, showCancel: false })
    return 'error'
  }
}

function startPoll(requestId: string) {
  stopPoll()
  purchasePhase.value = 'polling'
  let tries = 0
  pollTimer = setInterval(async () => {
    tries += 1
    try {
      const order = await drawApi.getDrawOrderStatus(requestId)
      if (order.status === 'success') {
        const res = await drawApi.getRecordByRequestId(requestId)
        if (res.list.length > 0) {
          finishWithRecord(res.list[0] ?? null)
          return
        }
      } else if (order.status === 'failed' || order.status === 'refunded') {
        failPurchase()
        return
      }
    } catch {
      // 订单尚未落库或网络抖动：继续轮询
    }
    if (tries >= 120) {
      failPurchase()
    }
  }, 1000)
}

async function buy() {
  if (paying.value || !detail.value) return
  const count = payCount.value
  paying.value = true
  skipNextReveal = paySkipAnimation.value
  purchasePhase.value = 'submitting'
  purchaseOrderNo.value = ''
  try {
    if (purchaseKeyUsed) {
      // 上一次请求结果未知：先按同一个 key 查单，避免重复下单。
      const resolved = await resolveExistingPurchase(idempotencyKey)
      if (resolved !== 'missing') return
      if (purchaseKeyCount !== count) resetPurchaseKey()
    } else if (purchaseKeyCount !== count) {
      resetPurchaseKey()
    }
    purchaseKeyCount = count
    purchaseKeyUsed = true
    const res = await drawApi.buyBox(boxId.value, idempotencyKey, count, engineSeed, paymentMethod.value)
    if (res.orderNo) purchaseOrderNo.value = res.orderNo
    if (res.status === 'success') {
      const existing = await drawApi.getRecordByRequestId(res.requestId)
      if (existing.list.length > 0) {
        finishWithRecord(existing.list[0] ?? null)
        return
      }
    }
    if (res.status === 'failed' || res.status === 'refunded') {
      failPurchase()
      return
    }
    if (res.payment) {
      launchExternalPayment(res.payment, { copiedText: '支付链接已复制' })
    }
    startPoll(res.requestId)
  } catch (err) {
    purchasePhase.value = 'idle'
    paying.value = false
    uni.showModal({ title: '购买失败', content: (err as Error).message, showCancel: false })
  }
}

async function confirmPay() {
  if (paying.value || !detail.value) return
  if (!payAgreed.value) {
    uni.showToast({ title: '请先勾选已满18岁并同意相关协议', icon: 'none' })
    return
  }
  if (paymentMethod.value === 'WALLET' && !canUseWallet.value) {
    uni.showToast({ title: '余额不足，请选择其他支付方式', icon: 'none' })
    return
  }
  acceptDrawAgreement(auth.user?.userId)
  paySheetOpen.value = false
  await buy()
}

function closeResult() {
  resultOpen.value = false
  purchasePhase.value = 'idle'
}

function resultAgain() {
  const count = purchaseRecord.value?.count ?? payCount.value ?? 1
  closeResult()
  openPaySheet(count)
}

onLoad((query) => {
  boxId.value = Number(query?.boxId ?? 0)
  void load()
  void refreshProfile()
})
onUnload(stopPoll)

onShareAppMessage(() => ({
  title: detail.value?.boxName || '无限赏',
  path: `/pages/box-detail/index?boxId=${boxId.value}`,
}))
</script>

<template>
  <view class="infinite-page">
    <view class="top-area">
    <view class="top-bar">
      <view class="round-btn" @click="goBack">‹</view>
      <text class="top-title">{{ detail?.boxName || '无限赏' }}</text>
      <button class="round-btn share-btn" open-type="share">↗</button>
    </view>


    <template v-if="detail">
      <view class="hero">
        <view class="hero-halo" />
        <image v-if="cover" class="hero-image" :src="cover" mode="aspectFit" />
        <view v-else class="hero-image hero-empty">吉</view>
        <view class="hero-arrows">
          <text>‹‹‹</text>
          <text>›››</text>
        </view>
        <view class="side-actions">
          <view class="side-tab" @click="openRules">抽赏规则</view>
          <view class="side-tab" @click="refresh">刷新</view>
        </view>
      </view>

      <view class="stats-row">
        <view class="stats-lines">
          <text>距上一次出宝箱赏已过{{ sinceLastBox }}抽</text>
          <text>距上一次出超神款已过{{ sinceLastSuper }}抽</text>
        </view>
        <text class="stats-total">此箱已抽：<text class="stats-orange">{{ totalDraws }}</text>抽</text>
      </view>

      <view class="tab-row">
        <view class="tab-item" :class="{ active: activeTab === 'prizes' }" @click="switchTab('prizes')">
          奖品概览
        </view>
        <view class="tab-item" :class="{ active: activeTab === 'records' }" @click="switchTab('records')">
          中奖记录
        </view>
      </view>
      </template>
    </view>

    <view v-if="loading" class="page-state">{{ t('common.loading') }}</view>
    <view v-else-if="error" class="page-state error-text">{{ error }}</view>
    <view v-else-if="!detail" class="page-state">{{ t('common.empty') }}</view>

    <template v-if="detail">

      <view v-if="activeTab === 'prizes'" class="prize-panel">
        <view v-if="gradeGroups.length" class="grade-head">
          <view v-for="group in gradeGroups" :key="group.grade" class="grade-head-item" :class="gradeClass(group.grade)">
            <text class="grade-head-name">{{ group.grade }}</text>
            <text class="grade-head-prob">{{ group.probability.toFixed(2) }}%</text>
          </view>
        </view>

        <view class="prize-grid">
          <view v-for="entry in sortedEntries" :key="entry.entryId" class="prize-card">
            <view class="prize-image-wrap">
              <image v-if="entry.imageUrl" class="prize-image" :src="entry.imageUrl" mode="aspectFill" />
              <view v-else class="prize-image prize-image-empty">吉</view>
              <text v-if="entry.prizeGrade" class="prize-grade" :class="gradeClass(entry.prizeGrade)">
                {{ entry.prizeGrade }}
              </text>
            </view>
            <text class="prize-name">{{ entry.name }}</text>
            <text class="prize-price">单抽价：<text class="prize-price-num">{{ formatMoney(detail.price) }}</text></text>
          </view>
        </view>
        <view v-if="!detail.entries.length" class="page-state">{{ t('common.empty') }}</view>
      </view>

      <view v-else class="record-panel">
        <view v-if="recordsLoading" class="page-state">{{ t('common.loading') }}</view>
        <template v-else>
          <view v-if="recordGrades.length" class="record-grade-tabs">
            <view
              v-for="grade in recordGrades"
              :key="grade"
              class="record-grade-tab"
              :class="{ active: recordGrade === grade }"
              @click="recordGrade = grade"
            >
              {{ grade }}
            </view>
          </view>

          <view v-if="visibleRecordCards.length" class="record-list">
            <view v-for="card in visibleRecordCards" :key="card.key" class="record-card">
              <view v-if="card.drawNo > 0" class="record-draw">第{{ card.drawNo }}抽</view>
              <view class="record-card-main">
                <view class="record-card-media">
                  <image v-if="card.image" class="record-card-image" :src="card.image" mode="aspectFill" />
                  <view v-else class="record-card-image record-card-image-empty">🎁</view>
                  <text v-if="card.grade" class="record-card-grade" :class="gradeClass(card.grade)">{{ card.grade }}</text>
                </view>
                <view class="record-card-info">
                  <text class="record-card-name">{{ card.name }}</text>
                  <view class="record-card-user">
                    <image class="record-card-avatar" src="/static/art/avatar.png" mode="aspectFill" />
                    <text>{{ card.nickname }}</text>
                  </view>
                </view>
                <text class="record-card-time">{{ formatUnix(card.createdAt) }}</text>
              </view>
            </view>
          </view>
          <view v-else class="page-state">暂无中奖记录</view>
        </template>
      </view>

      <view class="bottom-space" />
      <view class="bottom-bar">
        <view class="all-btn" :class="{ active: fireMode }" @click="toggleFireMode">
          <text>{{ fireMode ? '返回' : '火力全开' }}</text>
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
        <view class="draw-buttons">
          <view
            v-for="count in drawCountOptions"
            :key="count"
            class="draw-btn"
            :class="{ hot: count === drawCountOptions[drawCountOptions.length - 1] }"
            @click="openPaySheet(count)"
          >
            {{ count }}抽
          </view>
        </view>
      </view>
    </template>
      <view v-if="paySheetOpen" class="box-pay-mask" @click="closePaySheet">
        <view class="box-pay-sheet" @click.stop>
          <view class="box-pay-close" @click="closePaySheet">×</view>
          <view class="box-pay-amount">¥{{ payAmountText }}</view>
          <view class="box-pay-count">共 {{ payCount }} 抽</view>
          <view class="box-pay-hint">⚠ 请核对支付信息无误后再支付</view>

          <view class="box-sheet-row">
            <text>优惠券</text>
            <text class="box-sheet-value">暂无优惠券 ›</text>
          </view>
          <view class="box-sheet-row">
            <text>吉祥值抵扣</text>
            <view class="box-sheet-loyalty" @click="showLoyaltyTip">
              <text>0吉祥值</text>
              <view class="box-sheet-switch"><view class="box-sheet-knob" /></view>
            </view>
          </view>

          <view class="box-sheet-methods">
            <view
              v-for="m in payMethods"
              :key="m.value"
              class="box-sheet-method"
              :class="{ selected: paymentMethod === m.value }"
              @click="paymentMethod = m.value; paymentMethodTouched = true"
            >
              <view class="box-sheet-icon" :class="m.iconClass">{{ m.icon }}</view>
              <text class="box-sheet-method-label">{{ m.label }}</text>
              <text v-if="m.value === 'WALLET'" class="box-sheet-balance">
                （¥{{ walletBalance.toFixed(2) }}）
              </text>
              <view class="box-sheet-radio" :class="{ checked: paymentMethod === m.value }">
                <view v-if="paymentMethod === m.value" class="box-sheet-radio-dot" />
              </view>
            </view>
          </view>

          <view class="box-sheet-option" @click="paySkipAnimation = !paySkipAnimation">
            <view class="box-sheet-check" :class="{ checked: paySkipAnimation }">
              <text v-if="paySkipAnimation">✓</text>
            </view>
            <text>跳过抽赏动画（内存较小的机型建议勾选）</text>
          </view>
          <view class="box-sheet-option" @click="payAgreed = !payAgreed">
            <view class="box-sheet-check" :class="{ checked: payAgreed }">
              <text v-if="payAgreed">✓</text>
            </view>
            <text>我已满18岁，已阅读并同意《用户协议》《消费者权益保障措施说明》</text>
          </view>

          <view class="box-sheet-confirm" :class="{ disabled: !payAgreed || paying }" @click="confirmPay">
            确认信息并支付
          </view>
        </view>
      </view>

      <view v-if="purchasePhase === 'submitting' || purchasePhase === 'polling'" class="box-purchase-mask">
        <view class="box-purchase-card">
          <view class="box-purchase-spinner" />
          <text>{{ purchasePhase === 'submitting' ? '提交支付...' : '等待开奖...' }}</text>
          <text v-if="purchaseOrderNo" class="box-purchase-order">订单：{{ purchaseOrderNo }}</text>
        </view>
      </view>

      <view v-if="resultOpen" class="box-result-mask" @click="closeResult">
        <view class="box-win-card" @click.stop>
          <view class="box-win-banner">
            <text class="box-win-banner-text">
              {{ purchaseFailed ? '购买失败' : resultHasPrize ? '恭喜您抽中' : '谢谢参与' }}
            </text>
          </view>

          <view class="box-win-subtitle">
            <view class="box-win-subtitle-line" />
            <text>
              {{
                purchaseFailed
                  ? '本次未能完成，请稍后重试'
                  : resultHasPrize
                    ? '赏品已自动放入吉仓'
                    : '本次未抽中赏品'
              }}
            </text>
            <view class="box-win-subtitle-line flip" />
          </view>

          <template v-if="purchaseRecord && resultHasPrize">
            <view class="box-win-prizes" :class="{ single: resultPrizes.length === 1 }">
              <view v-for="prize in resultPrizes" :key="prize.key" class="box-win-prize">
                <view class="box-win-prize-media">
                  <image v-if="prize.image" class="box-win-prize-image" :src="prize.image" mode="aspectFit" />
                  <view v-else class="box-win-prize-image box-win-prize-empty">🎁</view>
                  <text v-if="prize.grade" class="box-win-prize-badge" :class="gradeClass(prize.grade)">
                    {{ prize.grade }}
                  </text>
                </view>
                <text class="box-win-prize-name">{{ prize.name }}</text>
              </view>
            </view>
            <view class="box-win-actions">
              <view class="box-win-btn primary" @click="closeResult">确定</view>
              <view v-if="!detail?.soldOut" class="box-win-btn" @click="resultAgain">再来一次</view>
            </view>
          </template>

          <view v-else class="box-win-actions single">
            <view class="box-win-btn primary" @click="closeResult">确定</view>
          </view>
        </view>
      </view>


  </view>
</template>

<style scoped lang="scss">
.top-area {
  position: sticky;
  top: 0;
  z-index: 10;
  margin: 0 -20rpx;
  padding: 0 20rpx;
  background: #020704;
  box-shadow: 0 12rpx 28rpx rgba(0, 0, 0, 0.35);
}

.infinite-page {
  min-height: 100vh;
  padding: 0 20rpx 220rpx;
  color: #eafff0;
  background-color: #020704;
  background-image:
    radial-gradient(circle at 50% 12%, rgba(41, 255, 102, 0.28), transparent 42%),
    linear-gradient(rgba(64, 255, 118, 0.06) 1rpx, transparent 1rpx),
    linear-gradient(90deg, rgba(64, 255, 118, 0.06) 1rpx, transparent 1rpx);
  background-size: auto, 46rpx 46rpx, 46rpx 46rpx;
  box-sizing: border-box;
}

.page-state {
  padding: 80rpx 0;
  text-align: center;
  color: rgba(220, 255, 230, 0.62);
  font-size: 26rpx;
}

.error-text {
  color: #ff8a8a;
}

.top-bar {
  position: relative;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100rpx;
  padding: 12rpx 8rpx 0;
}

.round-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 68rpx;
  height: 68rpx;
  padding: 0;
  color: #061006;
  font-size: 48rpx;
  line-height: 1;
  background: linear-gradient(145deg, #b9ff45, #47e85c);
  border: none;
  border-radius: 50%;
  box-shadow: 0 0 24rpx rgba(71, 232, 92, 0.45);
}

.share-btn {
  font-size: 38rpx;
}

.top-title {
  max-width: 60%;
  overflow: hidden;
  font-size: 36rpx;
  font-weight: 700;
  color: #f4fff5;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hero {
  position: relative;
  height: 560rpx;
  margin-top: 6rpx;
  overflow: hidden;
}

.hero-halo {
  position: absolute;
  top: 40rpx;
  left: 50%;
  width: 520rpx;
  height: 420rpx;
  background: radial-gradient(ellipse, rgba(73, 255, 115, 0.32) 0%, rgba(17, 120, 48, 0.12) 45%, transparent 70%);
  border-radius: 50%;
  transform: translateX(-50%);
}

.hero-image {
  position: absolute;
  top: 20rpx;
  left: 50%;
  width: 76%;
  height: 500rpx;
  transform: translateX(-50%);
  filter: drop-shadow(0 20rpx 28rpx rgba(0, 0, 0, 0.65));
}

.hero-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgba(126, 255, 142, 0.4);
  font-size: 160rpx;
}

.hero-arrows {
  position: absolute;
  right: 34rpx;
  bottom: 36rpx;
  left: 34rpx;
  display: flex;
  justify-content: space-between;
  color: rgba(120, 255, 142, 0.34);
  font-size: 48rpx;
  letter-spacing: 4rpx;
}

.side-actions {
  position: absolute;
  top: 120rpx;
  right: -4rpx;
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}

.side-tab {
  width: 44rpx;
  padding: 12rpx 8rpx;
  color: #baff46;
  font-size: 22rpx;
  line-height: 1.2;
  text-align: center;
  background: rgba(4, 20, 8, 0.82);
  border: 1rpx solid rgba(121, 255, 140, 0.55);
  border-radius: 8rpx 0 0 8rpx;
  writing-mode: vertical-rl;
}

.stats-row {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 12rpx;
  margin: 2rpx 8rpx 18rpx;
}

.stats-lines {
  display: flex;
  flex-direction: column;
  gap: 4rpx;
  color: #78ff8f;
  font-size: 24rpx;
  font-weight: 700;
  text-shadow: 0 0 14rpx rgba(74, 255, 107, 0.55);
}

.stats-total {
  flex-shrink: 0;
  color: #eafff0;
  font-size: 22rpx;
}

.stats-orange {
  color: #ff9d2e;
  font-size: 28rpx;
  font-weight: 700;
}

.tab-row {
  display: flex;
  gap: 8rpx;
  margin-bottom: 0;
}

.tab-item {
  flex: 1;
  padding: 20rpx 0;
  color: rgba(220, 255, 230, 0.58);
  font-size: 30rpx;
  font-weight: 600;
  text-align: center;
  background: rgba(3, 16, 7, 0.72);
  border: 2rpx solid rgba(88, 210, 110, 0.22);
  border-bottom: none;
  border-radius: 16rpx 16rpx 0 0;
}

.tab-item.active {
  color: #0b210e;
  background: linear-gradient(180deg, #ecffb5, #a9f75d);
  border-color: transparent;
}

.prize-panel {
  position: relative;
  padding: 22rpx 18rpx 26rpx;
  background: linear-gradient(160deg, rgba(17, 68, 31, 0.96), rgba(3, 18, 8, 0.98) 42%, rgba(8, 38, 16, 0.98));
  border: 3rpx solid rgba(94, 255, 118, 0.75);
  border-radius: 0 0 26rpx 26rpx;
  box-shadow: inset 0 0 32rpx rgba(69, 255, 104, 0.15), 0 0 34rpx rgba(42, 255, 82, 0.18);
}

.grade-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-around;
  gap: 8rpx;
  padding: 8rpx 0 18rpx;
}

.grade-head-item {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  gap: 4rpx;
}

.grade-head-name {
  font-size: 24rpx;
  font-weight: 700;
}

.grade-head-prob {
  font-size: 24rpx;
  font-weight: 600;
}

.grade-box .grade-head-name,
.grade-box .grade-head-prob {
  color: #ffd166;
}

.grade-super .grade-head-name,
.grade-super .grade-head-prob {
  color: #d78bff;
}

.grade-normal .grade-head-name,
.grade-normal .grade-head-prob {
  color: #ff9d2e;
}

.prize-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16rpx;
}

.prize-card {
  display: flex;
  flex-direction: column;
  gap: 8rpx;
  min-width: 0;
  padding: 10rpx;
  background: rgba(2, 12, 6, 0.7);
  border: 2rpx solid rgba(98, 255, 124, 0.24);
  border-radius: 14rpx;
}

.prize-image-wrap {
  position: relative;
  width: 100%;
  height: 250rpx;
  overflow: hidden;
  background: #08180d;
  border: 2rpx solid rgba(160, 255, 178, 0.55);
  border-radius: 12rpx;
}

.prize-image {
  width: 100%;
  height: 100%;
}

.prize-image-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgba(100, 255, 125, 0.35);
  font-size: 64rpx;
}

.prize-grade {
  position: absolute;
  bottom: 0;
  left: 0;
  padding: 4rpx 12rpx;
  color: #fff;
  font-size: 20rpx;
  font-weight: 700;
  border-radius: 0 10rpx 0 10rpx;
}

.grade-box .prize-grade,
.prize-grade.grade-box {
  background: #c28b00;
}

.prize-grade.grade-super {
  background: #8e44c9;
}

.prize-grade.grade-normal {
  background: #d87912;
}

.prize-name {
  overflow: hidden;
  color: #f0fff3;
  font-size: 24rpx;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.prize-price {
  color: rgba(220, 255, 230, 0.72);
  font-size: 22rpx;
}

.prize-price-num {
  color: #ff6b45;
  font-weight: 700;
}

.record-panel {
  padding: 10rpx 18rpx 28rpx;
  background: rgba(4, 22, 10, 0.9);
  border: 3rpx solid rgba(94, 255, 118, 0.62);
  border-radius: 0 0 26rpx 26rpx;
}

.record-grade-tabs {
  display: flex;
  justify-content: space-around;
  padding: 8rpx 0 0;
  border-bottom: 1rpx solid rgba(100, 255, 120, 0.16);
}

.record-grade-tab {
  padding: 10rpx 8rpx 14rpx;
  color: rgba(234, 255, 217, 0.72);
  font-size: 28rpx;
  font-weight: 600;
}

.record-grade-tab.active {
  color: #ffe07a;
  border-bottom: 4rpx solid #ffcf4a;
  text-shadow: 0 0 12rpx rgba(255, 207, 74, 0.5);
}

.record-list {
  display: flex;
  flex-direction: column;
  gap: 26rpx;
  padding-top: 18rpx;
}

.record-card {
  position: relative;
  padding: 22rpx 20rpx 20rpx;
  border: 2rpx solid rgba(94, 255, 118, 0.35);
  border-radius: 20rpx;
  background: linear-gradient(160deg, rgba(13, 44, 22, 0.98), rgba(4, 14, 8, 0.98));
  box-shadow: inset 0 0 24rpx rgba(63, 255, 90, 0.06);
}

.record-draw {
  position: absolute;
  top: -14rpx;
  left: 16rpx;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
  background: linear-gradient(90deg, #ff6b4a, #e43b1f);
  color: #fff;
  font-size: 20rpx;
  font-weight: 700;
  box-shadow: 0 0 12rpx rgba(255, 90, 60, 0.4);
}

.record-card-main {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.record-card-media {
  position: relative;
  flex-shrink: 0;
  width: 132rpx;
  height: 132rpx;
  overflow: hidden;
  border: 1rpx solid rgba(182, 255, 59, 0.3);
  border-radius: 14rpx;
  background: #0a1a0e;
}

.record-card-image {
  width: 100%;
  height: 100%;
}

.record-card-image-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 56rpx;
}

.record-card-grade {
  position: absolute;
  left: 0;
  bottom: 0;
  padding: 4rpx 12rpx;
  border-radius: 0 10rpx 0 10rpx;
  color: #041018;
  font-size: 20rpx;
  font-weight: 800;

  &.grade-box {
    background: linear-gradient(90deg, #9fe7ff, #4dbbff);
  }

  &.grade-super {
    background: linear-gradient(90deg, #e6b8ff, #a45bff);
    color: #fff;
  }

  &.grade-normal {
    background: linear-gradient(90deg, #ffd98f, #ff9f1a);
    color: #2a1500;
  }
}

.record-card-info {
  flex: 1;
  min-width: 0;
}

.record-card-name {
  display: block;
  overflow: hidden;
  color: #f2ffe8;
  font-size: 28rpx;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.record-card-user {
  display: flex;
  align-items: center;
  gap: 8rpx;
  margin-top: 16rpx;
  color: rgba(214, 235, 202, 0.76);
  font-size: 22rpx;
}

.record-card-avatar {
  width: 36rpx;
  height: 36rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.35);
  border-radius: 50%;
  background: #0a1a0e;
}

.record-card-time {
  flex-shrink: 0;
  color: rgba(125, 255, 77, 0.8);
  font-size: 20rpx;
  font-family: monospace;
}

.bottom-space {
  height: 16rpx;
}

.bottom-bar {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 9;
  padding: 18rpx 22rpx calc(18rpx + env(safe-area-inset-bottom));
  background: linear-gradient(180deg, rgba(2, 12, 6, 0.72), rgba(2, 8, 4, 0.98) 32%);
}

.all-btn {
  position: absolute;
  top: -70rpx;
  right: 22rpx;
  display: flex;
  align-items: center;
  gap: 6rpx;
  padding: 12rpx 24rpx;
  color: #0b210e;
  font-size: 24rpx;
  font-weight: 700;
  background: linear-gradient(135deg, #d6ff73, #58e95f);
  border-radius: 999rpx;
  box-shadow: 0 0 20rpx rgba(82, 255, 100, 0.35);
}

.all-btn.active {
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

.draw-buttons {
  display: flex;
  gap: 12rpx;
}

.draw-btn {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  height: 82rpx;
  color: #0d2a12;
  font-size: 30rpx;
  font-weight: 700;
  background: radial-gradient(circle at 30% 20%, #f0ffc0, #b9ff58 38%, #4de85e 100%);
  border: 2rpx solid rgba(223, 255, 170, 0.8);
  border-radius: 999rpx;
  box-shadow: inset 0 -8rpx 12rpx rgba(22, 120, 44, 0.35), 0 0 18rpx rgba(63, 255, 90, 0.32);
}

.draw-btn.hot {
  color: #fff;
  background: radial-gradient(circle at 30% 20%, #fff2b0, #ffb232 38%, #ff7a18 100%);
  border-color: rgba(255, 226, 150, 0.9);
  box-shadow: inset 0 -8rpx 12rpx rgba(170, 72, 0, 0.32), 0 0 22rpx rgba(255, 150, 40, 0.42);
}

/* 支付弹层 */
.box-pay-mask {
  position: fixed;
  inset: 0;
  z-index: 90;
  display: flex;
  align-items: flex-end;
  background: rgba(0, 0, 0, 0.62);
}

.box-pay-sheet {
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

.box-pay-close {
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
  color: #cfd8cc;
  font-size: 40rpx;
  line-height: 1;
}

.box-pay-amount {
  margin-top: 8rpx;
  text-align: center;
  color: #fff;
  font-size: 72rpx;
  font-weight: 800;
}

.box-pay-count {
  text-align: center;
  color: #aab4a7;
  font-size: 24rpx;
}

.box-pay-hint {
  margin: 10rpx 0 30rpx;
  text-align: center;
  color: #c7cec4;
  font-size: 24rpx;
}

.box-sheet-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 0;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.08);
  color: #e8eee4;
  font-size: 28rpx;
}

.box-sheet-value {
  color: #aab4a7;
  font-size: 26rpx;
}

.box-sheet-loyalty {
  display: flex;
  align-items: center;
  gap: 16rpx;
  color: #aab4a7;
  font-size: 26rpx;
}

.box-sheet-switch {
  box-sizing: border-box;
  width: 74rpx;
  height: 42rpx;
  padding: 4rpx;
  border-radius: 999rpx;
  background: rgba(255, 255, 255, 0.14);
}

.box-sheet-knob {
  width: 34rpx;
  height: 34rpx;
  border-radius: 50%;
  background: #fff;
}

.box-sheet-methods {
  margin: 23rpx 0 12rpx;
  overflow: hidden;
  border-radius: 22rpx;
  background: rgba(255, 255, 255, 0.06);
}

.box-sheet-method {
  display: flex;
  align-items: center;
  gap: 16rpx;
  padding: 24rpx 22rpx;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.06);
}

.box-sheet-method:last-child {
  border-bottom: none;
}

.box-sheet-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 58rpx;
  height: 58rpx;
  border-radius: 50%;
  font-size: 28rpx;
  font-weight: 800;
}

.box-sheet-icon.wallet {
  background: #f5c542;
  color: #5a4300;
}

.box-sheet-icon.alipay {
  background: #1677ff;
  color: #fff;
}

.box-sheet-icon.wechat {
  background: #07c160;
  color: #fff;
}

.box-sheet-method-label {
  font-size: 30rpx;
  font-weight: 600;
}

.box-sheet-balance {
  color: #aab4a7;
  font-size: 24rpx;
}

.box-sheet-radio {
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

.box-sheet-radio.checked {
  border-color: #b6ff3b;
  background: #b6ff3b;
}

.box-sheet-radio-dot {
  width: 18rpx;
  height: 18rpx;
  border-radius: 50%;
  background: #1a2412;
}

.box-sheet-option {
  display: flex;
  align-items: flex-start;
  gap: 14rpx;
  margin-top: 24rpx;
  color: #c7cec4;
  font-size: 24rpx;
  line-height: 1.5;
}

.box-sheet-check {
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

.box-sheet-check.checked {
  border-color: #b6ff3b;
  background: #b6ff3b;
}

.box-sheet-confirm {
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

.box-sheet-confirm.disabled {
  opacity: 0.5;
  filter: grayscale(1);
  pointer-events: none;
}

.box-purchase-mask {
  position: fixed;
  inset: 0;
  z-index: 95;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.55);
}

.box-purchase-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16rpx;
  padding: 36rpx 44rpx;
  border-radius: 24rpx;
  background: #1f2326;
  color: #f4f8f2;
  font-size: 26rpx;
}

.box-purchase-spinner {
  width: 42rpx;
  height: 42rpx;
  border: 4rpx solid rgba(255, 255, 255, 0.2);
  border-top-color: #b6ff3b;
  border-radius: 50%;
  animation: box-spin 0.8s linear infinite;
}

.box-purchase-order {
  color: #aab4a7;
  font-size: 22rpx;
}

.box-result-mask {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  background: rgba(0, 0, 0, 0.66);
}

.box-win-card {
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
  animation: box-win-pop 0.26s ease-out;
}

.box-win-banner {
  margin: 0 -26rpx;
  padding: 22rpx 26rpx 20rpx;
  border-radius: 30rpx 30rpx 0 0;
  background: linear-gradient(180deg, #2be06a, #0e8f3f);
}

.box-win-banner-text {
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

.box-win-subtitle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16rpx;
  margin: 24rpx 0 26rpx;
  color: #e6ffd9;
  font-size: 26rpx;
}

.box-win-subtitle-line {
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

.box-win-prizes {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-bottom: 22rpx;

  &.single {
    justify-content: center;

    .box-win-prize {
      width: 340rpx;
    }

    .box-win-prize-media {
      height: 380rpx;
    }
  }
}

.box-win-prize {
  width: calc((100% - 32rpx) / 3);
  min-width: 0;
}

.box-win-prize-media {
  position: relative;
  width: 100%;
  height: 200rpx;
  overflow: hidden;
  border: 2rpx solid rgba(157, 255, 107, 0.65);
  border-radius: 16rpx;
  background: linear-gradient(180deg, #f8fbf2, #e2f2d2);
  box-shadow: inset 0 0 18rpx rgba(0, 0, 0, 0.06);
}

.box-win-prize-image {
  box-sizing: border-box;
  width: 100%;
  height: 100%;
  padding: 10rpx;
}

.box-win-prize-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 70rpx;
}

.box-win-prize-badge {
  position: absolute;
  left: 0;
  bottom: 0;
  padding: 6rpx 18rpx;
  border-radius: 0 14rpx 0 14rpx;
  color: #041018;
  font-size: 24rpx;
  font-weight: 800;

  &.grade-box {
    background: linear-gradient(90deg, #9fe7ff, #4dbbff);
  }

  &.grade-super {
    background: linear-gradient(90deg, #e6b8ff, #a45bff);
    color: #fff;
  }

  &.grade-normal {
    background: linear-gradient(90deg, #ffd98f, #ff9f1a);
    color: #2a1500;
  }
}

.box-win-prize-name {
  display: block;
  margin-top: 10rpx;
  overflow: hidden;
  color: #eaffd9;
  font-size: 22rpx;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.box-win-actions {
  display: flex;
  gap: 18rpx;
  margin-top: 8rpx;

  &.single {
    justify-content: center;

    .box-win-btn {
      flex: 0 0 70%;
    }
  }
}

.box-win-btn {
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

@keyframes box-win-pop {
  from {
    opacity: 0;
    transform: scale(0.88);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}

@keyframes box-spin {
  to { transform: rotate(360deg); }
}
</style>
