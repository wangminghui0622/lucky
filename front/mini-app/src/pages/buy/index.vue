<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onLoad, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as drawApi from '@/services/draw'
import * as userApi from '@/services/user'
import { ApiError } from '@/services/api'
import { useAuthStore } from '@/store/authStore'
import { acceptDrawAgreement, hasAcceptedDrawAgreement } from '@/utils/storage'
import { formatMoney } from '@/utils/format'
import { randomSeedHex, randomUUID } from '@/utils/id'
import { launchExternalPayment } from '@/utils/payment'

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

const payable = computed(() => {
  const price = Number(detail.value?.price ?? 0)
  return (price * count.value).toFixed(2)
})
const payableText = computed(() => {
  const value = Number(payable.value)
  return Number.isInteger(value) ? String(value) : value.toFixed(2)
})
const canPay = computed(
  () => !!detail.value && !detail.value.soldOut && Number(auth.balance || 0) >= Number(payable.value || 0),
)
type PaymentMethodKey = 'WALLET' | 'ALIPAY' | 'WECHAT'
const paymentMethod = ref<PaymentMethodKey>('WALLET')
const paymentMethodTouched = ref(false)
const payAgreed = ref(false)
const paySkipAnimation = ref(false)
let skipNextReveal = false
const walletBalance = computed(() => Number(auth.balance || 0))
const payMethods = [
  { value: 'WALLET' as const, label: '余额', icon: '¥', iconClass: 'wallet' },
  { value: 'ALIPAY' as const, label: '支付宝', icon: '支', iconClass: 'alipay' },
  { value: 'WECHAT' as const, label: '微信支付', icon: '微', iconClass: 'wechat' },
]

let defaultExternalMethod: PaymentMethodKey = 'ALIPAY'
// #ifdef MP-WEIXIN
defaultExternalMethod = 'WECHAT'
// #endif

function selectPaymentMethod(value: PaymentMethodKey) {
  paymentMethodTouched.value = true
  paymentMethod.value = value
}

watch(canPay, (ok) => {
  if (paymentMethodTouched.value) return
  paymentMethod.value = ok ? 'WALLET' : defaultExternalMethod
}, { immediate: true })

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
  if (skipNextReveal) {
    skipNextReveal = false
    record.value = item
    if (record.value?.orderNo) orderNo.value = record.value.orderNo
    failed.value = false
    phase.value = 'done'
    void refreshProfile()
    return
  }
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
  skipNextReveal = paySkipAnimation.value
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
    const res = await drawApi.buyBox(boxId.value, idempotencyKey, countNow, engineSeed, paymentMethod.value)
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
    if (res.payment) {
      launchExternalPayment(res.payment, { copiedText: '支付链接已复制' })
    }
    startPoll(res.requestId)
  } catch (err) {
    phase.value = 'idle'
    uni.showModal({ title: t('buy.failTitle'), content: (err as Error).message, showCancel: false })
  }
}

function showCouponTip() {
  uni.showToast({ title: '暂无可用优惠券', icon: 'none' })
}

function confirmPay() {
  if (!detail.value) return
  if (detail.value.soldOut) {
    uni.showToast({ title: t('box.soldOut'), icon: 'none' })
    return
  }
  if (!payAgreed.value) {
    uni.showToast({ title: '请先勾选已满18岁并同意相关协议', icon: 'none' })
    return
  }
  if (paymentMethod.value === 'WALLET' && !canPay.value) {
    uni.showToast({ title: '余额不足，请选择其他支付方式', icon: 'none' })
    return
  }
  acceptDrawAgreement(auth.user?.userId)
  void buy()
}

function drawAgain() {
  // 已成功开奖后再抽是新的购买，换新幂等键；失败重试沿用原键
  if (record.value) resetPurchaseKey()
  void buy()
}

onLoad((query) => {
  boxId.value = Number(query?.boxId ?? 0)
  const initialCount = Number(query?.count ?? 1)
  if (initialCount > 0) count.value = initialCount
  payAgreed.value = hasAcceptedDrawAgreement(auth.user?.userId)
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
      <!-- 支付弹层 -->
      <view v-if="phase === 'idle'" class="pay-page" @click="goBackDetail">
        <view class="pay-sheet" @click.stop>
          <view class="pay-close" @click="goBackDetail">
            <uni-icons type="closeempty" size="20" color="#cfd8cc" />
          </view>
          <view class="pay-amount">¥{{ payableText }}</view>
          <view class="pay-count">共 {{ count }} 抽</view>
          <view class="pay-hint">⚠ 请核对支付信息无误后再支付</view>

          <view class="pay-row" @click="showCouponTip">
            <text class="pay-label">优惠券</text>
            <view class="pay-value">暂无优惠券 <text class="pay-arrow">›</text></view>
          </view>
          <view class="pay-row">
            <text class="pay-label">吉祥值抵扣</text>
            <view class="pay-loyalty">
              <text>0吉祥值</text>
              <view class="pay-switch"><view class="pay-switch-knob" /></view>
            </view>
          </view>

          <view class="pay-methods">
            <view
              v-for="m in payMethods"
              :key="m.value"
              class="pay-method"
              :class="{ selected: paymentMethod === m.value }"
              @click="selectPaymentMethod(m.value)"
            >
              <view class="pay-method-icon" :class="m.iconClass">{{ m.icon }}</view>
              <text class="pay-method-label">{{ m.label }}</text>
              <text v-if="m.value === 'WALLET'" class="pay-method-balance">
                （¥{{ walletBalance.toFixed(2) }}）
              </text>
              <view class="pay-radio" :class="{ checked: paymentMethod === m.value }">
                <view v-if="paymentMethod === m.value" class="pay-radio-dot" />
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

          <view class="pay-confirm" :class="{ disabled: !payAgreed }" @click="confirmPay">
            确认信息并支付
          </view>
        </view>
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

/* 支付弹层 */
.pay-page {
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

.pay-count {
  text-align: center;
  color: #aab4a7;
  font-size: 24rpx;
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
  background: #07c160;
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
</style>
