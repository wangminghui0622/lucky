<script setup lang="ts">
import { ref } from 'vue'
import { onShow, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as userApi from '@/services/user'
import { useAuthStore } from '@/store/authStore'
import { randomUUID } from '@/utils/id'

// 充值：创建支付宝支付单 → 打开支付链接 → 轮询订单状态 → 支付成功后后端幂等到账

const { t } = useI18n()
const auth = useAuthStore()

const amount = ref('100')
const loading = ref(false)
const refreshing = ref(false)
const pendingOrder = ref<userApi.RechargePaymentOrder | null>(null)
let pollTimer: ReturnType<typeof setInterval> | null = null
let pollTries = 0

const MAX_POLL_TRIES = 450

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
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
    success: () => uni.showToast({ title: t('user.payUrlCopied'), icon: 'none' }),
  })
  // #endif
}

async function finishRecharge() {
  stopPoll()
  pendingOrder.value = null
  uni.showToast({ title: t('user.rechargeSuccess'), icon: 'success' })
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 刷新资料失败不影响到账结果
  }
  setTimeout(() => uni.switchTab({ url: '/pages/mine/index' }), 800)
}

async function refreshPendingOrder(silent = false) {
  const current = pendingOrder.value
  if (!current || refreshing.value) return
  refreshing.value = true
  try {
    const res = await userApi.getRechargeOrder(current.orderNo)
    if (res.paid) {
      await finishRecharge()
      return
    }
    if (res.status === 'canceled' || res.status === 'failed' || res.status === 'refunded') {
      stopPoll()
      pendingOrder.value = null
      uni.showToast({ title: t('user.rechargeCanceled'), icon: 'none' })
    }
  } catch (err) {
    if (!silent) {
      uni.showToast({ title: (err as Error).message || t('user.rechargeQueryFailed'), icon: 'none' })
    }
  } finally {
    refreshing.value = false
  }
}

function startPoll() {
  stopPoll()
  pollTries = 0
  pollTimer = setInterval(() => {
    pollTries += 1
    if (pollTries > MAX_POLL_TRIES) {
      stopPoll()
      return
    }
    void refreshPendingOrder(true)
  }, 2000)
}

async function onRecharge() {
  if (loading.value) return
  const num = Number(amount.value)
  if (!num || num <= 0 || num > 100000) {
    uni.showToast({ title: t('user.rechargeAmountPlaceholder'), icon: 'none' })
    return
  }
  loading.value = true
  try {
    const orderKey = `RC${randomUUID().replace(/-/g, '')}`
    const res = await userApi.createRechargeOrder(num.toFixed(2), orderKey)
    if (res.paid) {
      await finishRecharge()
      return
    }
    pendingOrder.value = res
    if (res.payUrl) {
      openPayUrl(res.payUrl)
    } else {
      uni.showToast({ title: t('user.rechargePending'), icon: 'none' })
    }
    startPoll()
  } catch (err) {
    uni.showToast({ title: (err as Error).message || t('user.rechargeCreateFailed'), icon: 'none' })
  } finally {
    loading.value = false
  }
}

function openPendingPayUrl() {
  const url = pendingOrder.value?.payUrl
  if (!url) return
  openPayUrl(url)
}

onShow(() => {
  if (pendingOrder.value) void refreshPendingOrder(true)
})

onUnload(() => {
  stopPoll()
})
</script>

<template>
  <view class="recharge-page">
    <view class="page-title">{{ t('user.rechargeTitle') }}</view>
    <view class="gacha-card recharge-card">
      <view class="form-label">{{ t('user.rechargeAmount') }}</view>
      <view class="amount-row">
        <text class="amount-prefix">¥</text>
        <input
          v-model="amount"
          class="amount-input"
          type="digit"
          :placeholder="t('user.rechargeAmountPlaceholder')"
        />
      </view>

      <view class="form-label">{{ t('user.payMethod') }}</view>
      <view class="pay-method-row">
        <view class="pay-method-icon">支</view>
        <text class="pay-method-name">{{ t('user.alipay') }}</text>
        <view class="pay-method-check">✓</view>
      </view>

      <view class="recharge-note">{{ t('user.rechargeNote') }}</view>

      <view v-if="pendingOrder" class="pending-box">
        <text class="pending-text">{{ t('user.rechargePending') }}</text>
        <text class="pending-order">{{ t('user.rechargeOrderNo', { no: pendingOrder.orderNo }) }}</text>
        <view class="pending-actions">
          <view v-if="pendingOrder.payUrl" class="pending-btn" @click="openPendingPayUrl">
            {{ t('user.rechargeOpenPay') }}
          </view>
          <view class="pending-btn" @click="refreshPendingOrder(false)">
            {{ t('user.rechargeRefresh') }}
          </view>
        </view>
      </view>

      <view class="btn-primary" :class="{ disabled: loading }" @click="onRecharge">
        {{ loading ? t('user.rechargeCreating') : t('user.rechargeSubmit') }}
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.recharge-page {
  padding-bottom: 60rpx;
}

.recharge-card {
  .form-label {
    font-size: 26rpx;
    color: var(--color-text-secondary);
    margin-bottom: 12rpx;
  }

  .amount-row {
    display: flex;
    align-items: center;
    gap: 8rpx;
    border-bottom: 1rpx solid var(--color-border);
    margin-bottom: 24rpx;

    .amount-prefix {
      font-size: 40rpx;
      color: var(--color-accent);
      font-weight: 600;
    }

    .amount-input {
      flex: 1;
      font-size: 40rpx;
      height: 88rpx;
    }
  }

  .pay-method-row {
    display: flex;
    align-items: center;
    gap: 16rpx;
    padding: 20rpx;
    border-radius: 16rpx;
    background: #f4f7fb;
    border: 1rpx solid #dce6f5;
    margin-bottom: 20rpx;
  }

  .pay-method-icon {
    width: 56rpx;
    height: 56rpx;
    line-height: 56rpx;
    text-align: center;
    border-radius: 12rpx;
    background: #1677ff;
    color: #ffffff;
    font-size: 32rpx;
    font-weight: 700;
  }

  .pay-method-name {
    flex: 1;
    font-size: 30rpx;
    color: var(--color-text);
    font-weight: 600;
  }

  .pay-method-check {
    width: 40rpx;
    height: 40rpx;
    line-height: 40rpx;
    text-align: center;
    border-radius: 50%;
    background: #1677ff;
    color: #ffffff;
    font-size: 24rpx;
    font-weight: 700;
  }

  .recharge-note {
    font-size: 24rpx;
    color: var(--color-text-secondary);
    margin-bottom: 24rpx;
    line-height: 1.5;
  }

  .pending-box {
    display: flex;
    flex-direction: column;
    gap: 10rpx;
    padding: 20rpx;
    border-radius: 16rpx;
    background: #f6ffed;
    border: 1rpx solid #b7eb8f;
    margin-bottom: 24rpx;
  }

  .pending-text {
    font-size: 26rpx;
    color: #237804;
    line-height: 1.5;
  }

  .pending-order {
    font-size: 23rpx;
    color: var(--color-text-secondary);
    word-break: break-all;
  }

  .pending-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 16rpx;
    margin-top: 6rpx;
  }

  .pending-btn {
    padding: 12rpx 24rpx;
    border-radius: 999rpx;
    border: 1rpx solid #1677ff;
    color: #1677ff;
    font-size: 24rpx;
  }
}
</style>
