<script setup lang="ts">
import { ref } from 'vue'
import { onPullDownRefresh, onShow, onUnload } from '@dcloudio/uni-app'

import * as userApi from '@/services/user'
import type { AfterSaleOrder, AfterSaleOverview, AfterSaleRequest } from '@/services/user'
import { currentPagePath, goLogin, hasToken, isUnauthorizedError } from '@/utils/auth'
import { getWindowInfoCompat } from '@/utils/system'

const sys = getWindowInfoCompat()
const statusBarHeight = ref(sys.statusBarHeight || 0)
const loading = ref(true)
const overview = ref<AfterSaleOverview | null>(null)
const orders = ref<AfterSaleOrder[]>([])
const requests = ref<AfterSaleRequest[]>([])
const dialogOpen = ref(false)
const targetOrder = ref<AfterSaleOrder | null>(null)
const reason = ref('')
const submitting = ref(false)
let refreshTimer: ReturnType<typeof setTimeout> | null = null

function goBack() {
  uni.navigateBack({
    fail: () => uni.reLaunch({ url: '/pages/mine/index' }),
  })
}

function formatPrice(fen?: number): string {
  const value = Number(fen || 0) / 100
  if (!Number.isFinite(value)) return '0'
  return Number.isInteger(value) ? String(value) : value.toFixed(2)
}

function formatTime(ms?: number): string {
  const value = Number(ms || 0)
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function requestStatusClass(status?: number): string {
  switch (Number(status)) {
    case 3: return 'success'
    case 2: return 'processing'
    case 4:
    case 5: return 'failed'
    default: return 'pending'
  }
}

function clearRefreshTimer() {
  if (refreshTimer) {
    clearTimeout(refreshTimer)
    refreshTimer = null
  }
}

function scheduleRefresh() {
  clearRefreshTimer()
  refreshTimer = setTimeout(() => {
    refreshTimer = null
    if (hasToken()) void load()
  }, 2500)
}

async function load() {
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  loading.value = true
  try {
    const reply = await userApi.getAfterSaleOverview()
    overview.value = reply
    orders.value = reply.orders ?? []
    requests.value = reply.requests ?? []
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function openApply(order: AfterSaleOrder) {
  if (!order.canApply) return
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  targetOrder.value = order
  reason.value = ''
  dialogOpen.value = true
}

function closeDialog() {
  if (submitting.value) return
  dialogOpen.value = false
}

async function submitApply() {
  const current = targetOrder.value
  if (!current || submitting.value) return
  const text = reason.value.trim()
  if (!text) {
    uni.showToast({ title: '请填写退款原因', icon: 'none' })
    return
  }
  submitting.value = true
  try {
    const result = await userApi.createAfterSaleRequest(current.orderNo, text)
    dialogOpen.value = false
    uni.showToast({
      title: result.autoApproveAtUnixMillis > 0 ? '申请已提交，规则审核中' : '申请已提交，等待人工审核',
      icon: 'none',
    })
    await load()
    scheduleRefresh()
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '提交失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

onShow(() => {
  void load()
})

onPullDownRefresh(async () => {
  await load()
  uni.stopPullDownRefresh()
})

onUnload(() => {
  clearRefreshTimer()
})
</script>

<template>
  <view class="after-sale-page">
    <view class="top-bar" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="top-back" @click="goBack">
        <uni-icons type="left" size="24" color="#f4f6f2" />
        <text>售后 / 退款申请</text>
      </view>
    </view>

    <view class="content">
      <view class="limit-card">
        <view class="limit-head">
          <text class="limit-title">售后申请额度</text>
          <text class="limit-tip">仅支持已支付的充值订单</text>
        </view>
        <view class="limit-grid">
          <view class="limit-item">
            <text class="limit-label">剩余申请次数</text>
            <text class="limit-value">{{ overview?.limits?.remainingCount ?? '-' }} 次</text>
          </view>
          <view class="limit-item">
            <text class="limit-label">剩余可申请金额</text>
            <text class="limit-value">¥{{ formatPrice(overview?.limits?.remainingAmountFen) }}</text>
          </view>
        </view>
        <text class="limit-note">
          提交后将按平台自动退款规则处理或转人工审核；退款成功后款项将原路退回，已消费金额需先完成钱包扣减校验。
        </text>
      </view>

      <view class="section-title">充值订单</view>
      <view v-if="loading" class="state-box">加载中...</view>
      <view v-else-if="!orders.length" class="state-box">暂无可申请售后的充值订单</view>
      <view v-else class="card-list">
        <view v-for="order in orders" :key="order.orderNo" class="order-card">
          <view class="card-head">
            <text class="order-no">{{ order.orderNo }}</text>
            <text class="order-status" :class="`pay-${order.status}`">{{ order.statusText }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">充值金额</text>
            <text class="info-value price">¥{{ formatPrice(order.amountFen) }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">支付时间</text>
            <text class="info-value">{{ formatTime(order.paidAtUnixMillis || order.createdAtUnixMillis) }}</text>
          </view>
          <view v-if="order.request" class="request-box">
            <view class="request-head">
              <text class="request-title">售后申请</text>
              <text class="request-status" :class="requestStatusClass(order.request.status)">{{ order.request.statusText }}</text>
            </view>
            <view class="request-line">
              <text class="request-label">申请原因</text>
              <text class="request-text">{{ order.request.applyReason || '-' }}</text>
            </view>
            <view v-if="order.request.auditRemark || order.request.errorMessage" class="request-line">
              <text class="request-label">处理说明</text>
              <text class="request-text">{{ order.request.errorMessage || order.request.auditRemark }}</text>
            </view>
          </view>
          <view v-if="order.canApply" class="card-actions">
            <view class="apply-btn" @click="openApply(order)">申请退款</view>
          </view>
        </view>
      </view>

      <view class="section-title">售后申请记录</view>
      <view v-if="!loading && !requests.length" class="state-box small">暂无售后申请记录</view>
      <view v-else class="card-list">
        <view v-for="item in requests" :key="item.requestId" class="order-card">
          <view class="card-head">
            <text class="order-no">{{ item.orderNo }}</text>
            <text class="request-status" :class="requestStatusClass(item.status)">{{ item.statusText }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">申请金额</text>
            <text class="info-value price">¥{{ formatPrice(item.amountFen) }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">申请时间</text>
            <text class="info-value">{{ formatTime(item.createdAt) }}</text>
          </view>
          <view class="request-line">
            <text class="request-label">申请原因</text>
            <text class="request-text">{{ item.applyReason || '-' }}</text>
          </view>
          <view v-if="item.auditRemark || item.errorMessage" class="request-line">
            <text class="request-label">处理说明</text>
            <text class="request-text">{{ item.errorMessage || item.auditRemark }}</text>
          </view>
          <view v-if="item.autoApproved" class="auto-tag">系统自动审核通过</view>
        </view>
      </view>
    </view>

    <view v-if="dialogOpen" class="dialog-mask" @click="closeDialog">
      <view class="dialog-card" @click.stop>
        <view class="dialog-title">申请退款</view>
        <view class="dialog-subtitle">
          订单 {{ targetOrder?.orderNo }}，退款金额 ¥{{ formatPrice(targetOrder?.amountFen) }}
        </view>
        <textarea
          v-model="reason"
          class="dialog-input"
          maxlength="200"
          placeholder="请填写退款原因（最多200字）"
          placeholder-class="dialog-placeholder"
        />
        <view class="dialog-actions">
          <view class="dialog-btn cancel" @click="closeDialog">取消</view>
          <view class="dialog-btn confirm" :class="{ disabled: submitting }" @click="submitApply">
            {{ submitting ? '提交中...' : '提交申请' }}
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.after-sale-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(60rpx + env(safe-area-inset-bottom));
  background: #050706;
  color: #f3f5f1;
}

.top-bar {
  padding: 0 20rpx 8rpx;
}

.top-back {
  display: flex;
  align-items: center;
  gap: 10rpx;
  height: 84rpx;
  color: #f4f6f2;
  font-size: 38rpx;
  font-weight: 700;
}

.content {
  padding: 12rpx 20rpx 0;
}

.limit-card {
  padding: 24rpx;
  border-radius: 24rpx;
  background: linear-gradient(180deg, #1d241b 0%, #171a17 100%);
  border: 1rpx solid rgba(189, 245, 72, 0.14);
}

.limit-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
}

.limit-title {
  color: #f4f6f2;
  font-size: 30rpx;
  font-weight: 700;
}

.limit-tip {
  color: #9aa198;
  font-size: 22rpx;
}

.limit-grid {
  display: flex;
  gap: 18rpx;
  margin-top: 20rpx;
}

.limit-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
  padding: 18rpx;
  border-radius: 16rpx;
  background: #111411;
}

.limit-label {
  color: #7f877d;
  font-size: 22rpx;
}

.limit-value {
  color: #bdf548;
  font-size: 34rpx;
  font-weight: 700;
}

.limit-note {
  display: block;
  margin-top: 18rpx;
  color: #8d958b;
  font-size: 22rpx;
  line-height: 1.5;
}

.section-title {
  margin: 28rpx 0 16rpx;
  color: #d6ded1;
  font-size: 27rpx;
  font-weight: 700;
}

.state-box {
  padding: 80rpx 0;
  text-align: center;
  color: #8d958b;
  font-size: 26rpx;

  &.small {
    padding: 40rpx 0;
    font-size: 24rpx;
  }
}

.card-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.order-card {
  padding: 24rpx;
  border-radius: 24rpx;
  background: #181a18;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin-bottom: 14rpx;
}

.order-no {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: #f4f6f2;
  font-size: 25rpx;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.order-status {
  flex: 0 0 auto;
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(158, 240, 26, 0.14);
  color: #9ef01a;
  font-size: 22rpx;

  &.pay-5,
  &.pay-6 {
    background: rgba(255, 211, 107, 0.14);
    color: #ffd36b;
  }
}

.info-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
  margin-top: 10rpx;
  font-size: 24rpx;
}

.info-label {
  color: #7f877d;
}

.info-value {
  color: #d2d8ce;

  &.price {
    color: #ffd36b;
    font-size: 27rpx;
    font-weight: 700;
  }
}

.request-box {
  margin-top: 16rpx;
  padding: 16rpx;
  border-radius: 16rpx;
  background: #222522;
}

.request-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12rpx;
  margin-bottom: 8rpx;
}

.request-title {
  color: #f4f6f2;
  font-size: 24rpx;
  font-weight: 600;
}

.request-status {
  flex: 0 0 auto;
  padding: 3rpx 12rpx;
  border-radius: 999rpx;
  font-size: 21rpx;
  background: rgba(255, 211, 107, 0.14);
  color: #ffd36b;

  &.success {
    background: rgba(158, 240, 26, 0.14);
    color: #9ef01a;
  }

  &.processing {
    background: rgba(96, 165, 250, 0.14);
    color: #93c5fd;
  }

  &.failed {
    background: rgba(255, 107, 94, 0.14);
    color: #ff8a7f;
  }
}

.request-line {
  display: flex;
  align-items: flex-start;
  gap: 12rpx;
  margin-top: 8rpx;
  font-size: 23rpx;
  line-height: 1.5;
}

.request-label {
  flex: 0 0 110rpx;
  color: #7f877d;
}

.request-text {
  flex: 1;
  min-width: 0;
  color: #d2d8ce;
  word-break: break-all;
}

.auto-tag {
  display: inline-block;
  margin-top: 12rpx;
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(158, 240, 26, 0.12);
  color: #9ef01a;
  font-size: 21rpx;
}

.card-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 18rpx;
}

.apply-btn {
  padding: 12rpx 32rpx;
  border-radius: 999rpx;
  background: linear-gradient(180deg, #bdf548 0%, #8ed61f 100%);
  color: #141a0a;
  font-size: 25rpx;
  font-weight: 700;
}

.dialog-mask {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 300;
  padding: 40rpx;
  background: rgba(0, 0, 0, 0.62);
  display: flex;
  align-items: center;
  justify-content: center;
}

.dialog-card {
  width: 100%;
  box-sizing: border-box;
  padding: 32rpx;
  border-radius: 24rpx;
  background: #1b1e1b;
  border: 1rpx solid rgba(255, 255, 255, 0.08);
}

.dialog-title {
  color: #f4f6f2;
  font-size: 32rpx;
  font-weight: 700;
}

.dialog-subtitle {
  margin-top: 10rpx;
  color: #9aa198;
  font-size: 23rpx;
  line-height: 1.5;
  word-break: break-all;
}

.dialog-input {
  width: 100%;
  min-height: 180rpx;
  box-sizing: border-box;
  margin-top: 20rpx;
  padding: 20rpx;
  border-radius: 16rpx;
  background: #111311;
  color: #f4f6f2;
  font-size: 26rpx;
  line-height: 1.5;
}

.dialog-placeholder {
  color: #6f786d;
}

.dialog-actions {
  display: flex;
  gap: 16rpx;
  margin-top: 24rpx;
}

.dialog-btn {
  flex: 1;
  height: 76rpx;
  line-height: 76rpx;
  border-radius: 999rpx;
  text-align: center;
  font-size: 26rpx;
  font-weight: 700;

  &.cancel {
    background: #2b302b;
    color: #cfd5cc;
  }

  &.confirm {
    color: #141a0a;
    background: linear-gradient(180deg, #bdf548 0%, #8ed61f 100%);
  }

  &.disabled {
    opacity: 0.5;
  }
}
</style>
