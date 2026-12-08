<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as drawApi from '@/services/draw'
import * as userApi from '@/services/user'
import { ApiError } from '@/services/api'
import { useAuthStore } from '@/store/authStore'
import { formatMoney } from '@/utils/format'
import { randomSeedHex, randomUUID } from '@/utils/id'

import type { BoxDetailResponse, DrawRecordItem } from '@/services/types'

// 购买页：确认（报价/券/吉祥值）→ 提交 SAGA → 轮询记录 → 开奖动画 → 揭晓
// 与 web Buy 页同流程；弹窗改 uni.showModal，券选择改 picker，开关改原生 switch

const { t } = useI18n()
const auth = useAuthStore()

const boxId = ref(0)

// 阶段：idle 确认购买 / submitting 提交中 / polling 轮询 / drawing 开奖动画 / done 结果
const phase = ref<'idle' | 'submitting' | 'polling' | 'drawing' | 'done'>('idle')
const detail = ref<BoxDetailResponse | null>(null)
const loadError = ref('')
const record = ref<DrawRecordItem | null>(null)
const failed = ref(false)
const orderNo = ref('')

// 幂等键：同一笔购买重试复用；结果确认后再次购买换新键
let idempotencyKey = randomUUID()
let engineSeed = randomSeedHex()
let purchaseKeyCount = 0
let purchaseKeyUsed = false
let pollTimer: ReturnType<typeof setInterval> | null = null

const resultIsPrize = computed(() => record.value?.isPrize ?? false)
const count = ref(1)
const normalCountOptions = [1, 3, 10, 50]
const fireCountOptions = [20, 30, 100, 200]
const fireMode = ref(false)
const countOptions = computed(() => (fireMode.value ? fireCountOptions : normalCountOptions))

function toggleFireMode() {
  fireMode.value = !fireMode.value
  count.value = fireMode.value ? fireCountOptions[0] : normalCountOptions[0]
}

const payable = computed(() => {
  const price = Number(detail.value?.price ?? 0)
  return (price * count.value).toFixed(2)
})
const canPay = computed(
  () => !!detail.value && !detail.value.soldOut && Number(auth.balance || 0) >= Number(payable.value || 0),
)

function selectCount(value: number) {
  if (phase.value !== 'idle') return
  count.value = value
}

async function loadDetail() {
  try {
    detail.value = await drawApi.boxDetail(boxId.value)
  } catch (err) {
    loadError.value = (err as Error).message
  }
}

// 模板导航（uni 全局不在模板类型检查内，统一收敛为方法）
function goWarehouse() {
  uni.navigateTo({ url: '/pages/warehouse/index' })
}

function goRecords() {
  uni.navigateTo({ url: '/pages/records/index' })
}

function goRecharge() {
  uni.navigateTo({ url: '/pages/recharge/index' })
}

function goBackBoxes() {
  uni.switchTab({ url: '/pages/index/index' })
}

function goBackDetail() {
  uni.navigateBack()
}

// 刷新余额（开奖成功后余额已变化）
async function refreshProfile() {
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 忽略：401 由适配器统一处理
  }
}

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

// 轮询订单状态：成功后再取记录，失败立即结束，避免同一个失败单号卡住重试
function resetPurchaseKey() {
  idempotencyKey = randomUUID()
  engineSeed = randomSeedHex()
  purchaseKeyCount = 0
  purchaseKeyUsed = false
}

function finishWithRecord(item: DrawRecordItem | null) {
  stopPoll()
  phase.value = 'drawing'
  // 开奖动画 2.5s 后揭晓（体验节奏）
  setTimeout(() => {
    record.value = item
    if (record.value?.orderNo) orderNo.value = record.value.orderNo
    failed.value = false
    phase.value = 'done'
    void refreshProfile()
  }, 2500)
}

// 同 Key 重试前先查单：已经落单就展示/轮询，确认无单才允许再次提交
async function resolveExistingPurchase(key: string): Promise<'handled' | 'missing' | 'error'> {
  try {
    const order = await drawApi.getDrawOrderStatus(key)
    if (order.status === 'success') {
      const existing = await drawApi.getRecordByRequestId(key)
      if (existing.list.length > 0) {
        finishWithRecord(existing.list[0] ?? null)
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
    resetPurchaseKey()
    record.value = null
    failed.value = true
    phase.value = 'done'
    void refreshProfile()
    return 'handled'
  } catch (err) {
    if (err instanceof ApiError && err.statusCode === 404) {
      return 'missing'
    }
    phase.value = 'idle'
    uni.showModal({ title: t('buy.failTitle'), content: (err as Error).message, showCancel: false })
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
      const order = await drawApi.getDrawOrderStatus(requestId)
      if (order.status === 'success') {
        const res = await drawApi.getRecordByRequestId(requestId)
        if (res.list.length > 0) {
          resetPurchaseKey()
          finishWithRecord(res.list[0] ?? null)
          return
        }
      } else if (order.status === 'failed' || order.status === 'refunded') {
        stopPoll()
        resetPurchaseKey()
        record.value = null
        failed.value = true
        phase.value = 'done'
        void refreshProfile()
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
      void refreshProfile()
      // 保留幂等键：下次点击先查单，确认结果后再决定是否新购。
    }
  }, 1000)
}

async function buy() {
  if (!detail.value) return
  const countNow = count.value
  phase.value = 'submitting'
  try {
    if (purchaseKeyUsed) {
      // 上一次请求结果未知：先按同一个 key 查单，避免重复下单。
      const resolved = await resolveExistingPurchase(idempotencyKey)
      if (resolved !== 'missing') return
      if (purchaseKeyCount !== countNow) resetPurchaseKey()
    } else if (purchaseKeyCount !== countNow) {
      resetPurchaseKey()
    }
    purchaseKeyCount = countNow
    purchaseKeyUsed = true
    const res = await drawApi.buyBox(boxId.value, idempotencyKey, countNow, engineSeed)
    // status=pending：SAGA 已提交异步开奖；success：同 Key 重试命中已有单号
    if (res.orderNo) orderNo.value = res.orderNo
    if (res.status === 'success') {
      const existing = await drawApi.getRecordByRequestId(res.requestId)
      if (existing.list.length > 0) {
        finishWithRecord(existing.list[0] ?? null)
        resetPurchaseKey()
        return
      }
    }
    if (res.status === 'failed' || res.status === 'refunded') {
      resetPurchaseKey()
      record.value = null
      failed.value = true
      phase.value = 'done'
      void refreshProfile()
      return
    }
    startPoll(res.requestId)
  } catch (err) {
    phase.value = 'idle'
    uni.showModal({ title: t('buy.failTitle'), content: (err as Error).message, showCancel: false })
  }
}

function onBuyClick() {
  if (!detail.value) return
  if (detail.value.soldOut) {
    uni.showToast({ title: t('box.soldOut'), icon: 'none' })
    return
  }
  if (!canPay.value) {
    uni.showModal({
      title: t('buy.insufficient'),
      content: t('buy.insufficientText', { balance: formatMoney(auth.balance), price: formatMoney(payable.value) }),
      confirmText: t('mine.recharge'),
      cancelText: t('common.cancel'),
      success: (res) => {
        if (res.confirm) goRecharge()
      },
    })
    return
  }
  uni.showModal({
    title: t('buy.confirmTitle'),
    content: t('buy.confirmText', { price: formatMoney(payable.value), box: detail.value.boxName }),
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
    success: (res) => {
      if (res.confirm) void buy()
    },
  })
}

function drawAgain() {
  // 已成功开奖后再抽是新的购买，换新幂等键；失败重试沿用原键
  if (record.value) resetPurchaseKey()
  void buy()
}

onLoad((query) => {
  boxId.value = Number(query?.boxId ?? 0)
  const initialCount = Number(query?.count ?? 1)
  fireMode.value = fireCountOptions.includes(initialCount)
  if (initialCount > 0) count.value = initialCount
  void loadDetail()
  void refreshProfile()
})
onUnload(stopPoll)
</script>

<template>
  <view class="buy-page">
    <view v-if="loadError" class="error-text">
      {{ loadError }}
    </view>

    <template v-else-if="detail">
      <!-- 确认购买 -->
      <view v-if="phase === 'idle'" class="gacha-card buy-card">
        <view class="buy-box-name">{{ detail.boxName }}</view>
        <view class="buy-line">{{ t('buy.balance') }}：<text class="money">{{ formatMoney(auth.balance) }}</text></view>

        <view class="count-row">
          <text class="count-label">{{ t('buy.countLabel') }}</text>
          <view class="count-chips">
            <view
              v-for="option in countOptions"
              :key="option"
              class="count-chip"
              :class="{ active: count === option }"
              @click="selectCount(option)"
            >{{ option }}</view>
          </view>
          <view class="count-mode" :class="{ active: fireMode }" @click="toggleFireMode">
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
        </view>

        <view class="quote-card">
          <view class="quote-row">
            <text>{{ t('buy.gross') }}</text>
            <text>{{ formatMoney(payable) }}</text>
          </view>
          <view class="quote-row payable">
            <text>{{ t('buy.payable') }}</text>
            <text class="money payable-value">{{ formatMoney(payable) }}</text>
          </view>
        </view>

        <view v-if="!canPay" class="balance-tip insufficient">
          {{ detail.soldOut ? t('box.soldOut') : t('buy.insufficientText', { balance: formatMoney(auth.balance), price: formatMoney(payable) }) }}
        </view>

        <view class="btn-primary" :class="{ disabled: !canPay }" @click="onBuyClick">
          {{ t('box.buy') }}
        </view>
        <view class="btn-plain" @click="goBackDetail">{{ t('box.probability') }}</view>
      </view>

      <!-- 提交/轮询/开奖动画 -->
      <view
        v-else-if="phase === 'submitting' || phase === 'polling' || phase === 'drawing'"
        class="gacha-card buy-card center"
      >
        <view class="box-emoji" :class="{ shake: phase !== 'submitting' }">
          {{ phase === 'submitting' ? '📦' : '🎁' }}
        </view>
        <view class="buy-status">
          {{
            phase === 'submitting' ? t('buy.submitting') : phase === 'polling' ? t('buy.submitted') : t('buy.drawing')
          }}
        </view>
        <view v-if="orderNo" class="buy-order">{{ t('buy.orderNo') }}：{{ orderNo }}</view>
        <view v-if="phase !== 'drawing'" class="spinner"></view>
      </view>

      <!-- 结果揭晓 -->
      <view v-else class="gacha-card buy-card center">
        <template v-if="record">
          <view class="result-emoji">{{ resultIsPrize ? '🎉' : '🍀' }}</view>
          <view class="result-title">{{ resultIsPrize ? t('buy.winTitle') : t('buy.thanksTitle') }}</view>
          <view v-if="record.rewards?.length" class="result-rewards">
            <view
              v-for="(reward, index) in record.rewards"
              :key="`reward-${index}`"
              class="result-reward"
              :class="{ thanks: !reward.isPrize }"
            >{{ reward.isPrize ? reward.name : t('records.thanks') }}</view>
          </view>
          <view v-else-if="resultIsPrize" class="result-prize">{{ record.entryName }}</view>
          <view v-else class="result-thanks">{{ t('buy.thanksText') }}</view>
          <view v-if="record?.orderNo" class="result-order">{{ t('buy.orderNo') }}：{{ record.orderNo }}</view>
          <view class="result-actions">
            <view v-if="resultIsPrize" class="btn-primary" @click="goWarehouse">
              {{ t('buy.goWarehouse') }}
            </view>
            <view class="btn-plain" @click="goRecords">{{ t('buy.goRecords') }}</view>
            <view class="btn-plain" @click="goBackDetail">{{ t('buy.drawAgain') }}</view>
          </view>
        </template>
        <template v-else-if="failed">
          <view class="result-emoji">😢</view>
          <view class="result-title">{{ t('buy.failTitle') }}</view>
          <view class="result-thanks">{{ t('buy.failText') }}</view>
          <view class="result-actions">
            <view class="btn-plain" @click="goRecharge">{{ t('user.recharge') }}</view>
            <view class="btn-primary" @click="drawAgain">{{ t('buy.drawAgain') }}</view>
            <view class="btn-plain" @click="goBackBoxes">{{ t('buy.backBoxes') }}</view>
          </view>
        </template>
      </view>
    </template>
  </view>
</template>

<style scoped lang="scss">
.buy-card {
  .buy-box-name {
    font-size: 40rpx;
    font-weight: 700;
    margin-bottom: 16rpx;
  }

  .buy-line {
    margin-bottom: 12rpx;
    font-size: 28rpx;
  }

  .count-row {
    display: flex;
    align-items: center;
    gap: 20rpx;
    margin: 18rpx 0 6rpx;
  }

  .count-label {
    font-size: 26rpx;
    color: var(--color-text-secondary);
  }

  .count-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 12rpx;
  }

  .count-chip {
    min-width: 72rpx;
    padding: 8rpx 18rpx;
    text-align: center;
    border-radius: 999rpx;
    border: 1rpx solid var(--color-border);
    font-size: 26rpx;
    color: var(--color-text);

    &.active {
      border-color: transparent;
      background: var(--color-accent);
      color: #0b1208;
      font-weight: 600;
    }
  }

  .count-mode {
    display: flex;
    align-items: center;
    gap: 4rpx;
    margin-left: auto;
    padding: 8rpx 16rpx;
    border-radius: 999rpx;
    background: rgba(182, 255, 59, 0.12);
    color: var(--color-accent);
    font-size: 24rpx;
    font-weight: 600;

    &.active {
      background: rgba(255, 159, 26, 0.16);
      color: #ff9f1a;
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
}

.result-rewards {
  display: flex;
  flex-direction: column;
  gap: 10rpx;
  width: 100%;
  margin: 16rpx 0 8rpx;

  .result-reward {
    padding: 12rpx 18rpx;
    border-radius: 10rpx;
    background: rgba(182, 255, 59, 0.1);
    font-size: 27rpx;
    font-weight: 600;
    text-align: center;

    &.thanks {
      background: var(--color-bg);
      color: var(--color-text-secondary);
      font-weight: 400;
    }
  }
}

// 报价面板（M10）
.quote-card {
  background: var(--color-bg);
  border-radius: 12rpx;
  padding: 20rpx 24rpx;
  margin: 20rpx 0;

  .quote-row {
    display: flex;
    justify-content: space-between;
    font-size: 26rpx;
    padding: 4rpx 0;

    &.discount {
      color: var(--color-danger);
    }

    &.payable {
      font-size: 30rpx;
      font-weight: 600;
      border-top: 1rpx dashed var(--color-border);
      margin-top: 8rpx;
      padding-top: 12rpx;
    }

    &.sub {
      color: var(--color-text-secondary);
      font-size: 24rpx;
    }
  }

  .payable-value {
    color: var(--color-accent);
    font-size: 36rpx;
  }

  .quote-empty {
    text-align: center;
    color: var(--color-text-secondary);
    font-size: 24rpx;
  }

  .quote-error {
    margin: 8rpx 0;
    font-size: 24rpx;
  }
}

.balance-tip {
  margin-bottom: 20rpx;
  font-size: 25rpx;
  color: var(--color-text-secondary);

  &.insufficient {
    color: var(--color-danger);
  }
}

.discount-options {
  margin-bottom: 20rpx;

  .coupon-picker {
    border: 1rpx solid var(--color-border);
    border-radius: 12rpx;
    padding: 16rpx 20rpx;
    font-size: 28rpx;
    color: var(--color-text);

    &.disabled {
      color: var(--color-text-secondary);
      background: var(--color-bg);
    }
  }

  .loyalty-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 26rpx;
    margin-top: 16rpx;
  }
}

.center {
  text-align: center;

  .box-emoji {
    font-size: 128rpx;
    margin-bottom: 24rpx;
  }

  // 开奖抖动动画（纯 CSS，规范 06 第 9 条）
  .shake {
    animation: shake 0.5s infinite;
  }

  .buy-status {
    font-size: 30rpx;
    margin-bottom: 16rpx;
  }

  .buy-order {
    font-size: 24rpx;
    color: var(--color-text-secondary);
    margin-bottom: 16rpx;
  }

  .spinner {
    width: 48rpx;
    height: 48rpx;
    margin: 0 auto;
    border: 4rpx solid var(--color-border);
    border-top-color: var(--color-primary);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }
}

@keyframes shake {
  0% { transform: rotate(-8deg); }
  50% { transform: rotate(8deg); }
  100% { transform: rotate(-8deg); }
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.result-emoji {
  font-size: 128rpx;
  margin-bottom: 16rpx;
}

.result-title {
  font-size: 44rpx;
  font-weight: 700;
  margin-bottom: 16rpx;
}

.result-prize {
  font-size: 36rpx;
  color: var(--color-accent);
  font-weight: 600;
  margin-bottom: 32rpx;
}

.result-thanks {
  font-size: 26rpx;
  color: var(--color-text-secondary);
  margin-bottom: 32rpx;
}

.result-order {
  font-size: 24rpx;
  color: var(--color-text-secondary);
  margin: -16rpx 0 28rpx;
}

.result-actions {
  display: flex;
  flex-direction: column;
  gap: 16rpx;

  .btn-plain {
    margin-top: 0;
  }
}
</style>
