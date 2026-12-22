<script setup lang="ts">
import { computed, ref } from 'vue'
import { onPullDownRefresh, onShow } from '@dcloudio/uni-app'

import * as drawApi from '@/services/draw'
import type { ShipOrderResponse } from '@/services/draw'
import { tokenStorage } from '@/utils/storage'

type ShipOrderTab = 'all' | 'preparing' | 'shipping' | 'signed'

const sys = uni.getSystemInfoSync()
const statusBarHeight = ref(sys.statusBarHeight || 0)

function hasToken(): boolean {
  return Boolean(tokenStorage.get())
}

function currentPagePath(): string {
  return '/pages/ship-orders/index'
}

function goLogin(_path?: string) {
  uni.reLaunch({ url: '/pages/login/index' })
}

function isUnauthorizedError(err: unknown): boolean {
  return (err as { statusCode?: number })?.statusCode === 401
}

const loading = ref(true)
const orders = ref<ShipOrderResponse[]>([])
const cancelling = ref('')
const receiving = ref('')
const activeTab = ref<ShipOrderTab>('all')
const expandedOrderNo = ref('')

const tabs: Array<{ key: ShipOrderTab; label: string; status?: number }> = [
  { key: 'all', label: '全部' },
  { key: 'preparing', label: '备货中', status: 8 },
  { key: 'shipping', label: '发货中', status: 4 },
  { key: 'signed', label: '已签收', status: 5 },
]

const activeStatus = computed(() => tabs.find((tab) => tab.key === activeTab.value)?.status)
const filteredOrders = computed(() =>
  // 待备货（1/2/3）订单不对用户展示，备货中（8）起才展示。
  orders.value.filter((order) => [4, 5, 6, 7, 8].includes(Number(order.status))),
)

function goBack() {
  uni.navigateBack({
    fail: () => uni.switchTab({ url: '/pages/warehouse/index' }),
  })
}

function formatTime(value?: number): string {
  const n = Number(value || 0)
  if (!n) return '-'
  const date = new Date(n)
  if (Number.isNaN(date.getTime())) return '-'
  const pad = (v: number) => String(v).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function statusLabel(order: ShipOrderResponse): string {
  switch (Number(order.status)) {
    case 4: return '发货中'
    case 5: return '已签收'
    case 6: return '已关闭'
    case 7: return '已取消'
    case 8: return '备货中'
    default: return order.statusText || '备货中'
  }
}

function afterSaleTip(order: ShipOrderResponse): string {
  switch (order.afterSaleStatus) {
    case 'USER_CANCELED_RETURNED': return '已取消，商品已退回吉仓'
    case 'USER_CANCELED': return '已取消'
    case 'CLOSED_RETURNED': return '后台关闭，商品已退回吉仓'
    case 'CLOSED': return '订单已关闭'
    default: return ''
  }
}

function canCancel(order: ShipOrderResponse): boolean {
  return Number(order.status) === 3
}

function canReceive(order: ShipOrderResponse): boolean {
  return Number(order.status) === 4
}

function orderKey(order: ShipOrderResponse): string {
  return String(order.orderId || order.orderNo)
}

function isExpanded(order: ShipOrderResponse): boolean {
  return expandedOrderNo.value === orderKey(order)
}

function toggleDetail(order: ShipOrderResponse) {
  const key = orderKey(order)
  expandedOrderNo.value = expandedOrderNo.value === key ? '' : key
}

function summaryItems(order: ShipOrderResponse): ShipOrderResponse['items'] {
  return (order.items ?? []).slice(0, 3)
}

function extraItemCount(order: ShipOrderResponse): number {
  return Math.max(0, (order.items?.length ?? 0) - 3)
}

let loadSeq = 0

function selectTab(key: ShipOrderTab) {
  activeTab.value = key
  expandedOrderNo.value = ''
  void load()
}

async function load() {
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  const seq = ++loadSeq
  loading.value = true
  try {
    const res = await drawApi.listShipOrders(activeStatus.value)
    if (seq !== loadSeq) return
    orders.value = res.list ?? []
  } catch (err) {
    if (seq !== loadSeq) return
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '加载失败', icon: 'none' })
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

function cancelOrder(order: ShipOrderResponse) {
  if (cancelling.value || !canCancel(order)) return
  uni.showModal({
    title: '取消发货',
    content: '取消后订单内商品将退回吉仓，可重新选择发货。确认取消吗？',
    confirmText: '确认取消',
    cancelText: '暂不取消',
    success: async (res) => {
      if (!res.confirm) return
      cancelling.value = order.orderNo
      try {
        await drawApi.cancelShipOrder(order.orderNo)
        uni.showToast({ title: '已取消，商品已退回吉仓', icon: 'none' })
        await load()
      } catch (err) {
        if (isUnauthorizedError(err)) {
          goLogin(currentPagePath())
          return
        }
        uni.showToast({ title: (err as Error).message || '取消失败', icon: 'none' })
      } finally {
        cancelling.value = ''
      }
    },
  })
}

function receiveOrder(order: ShipOrderResponse) {
  if (receiving.value || !canReceive(order)) return
  uni.showModal({
    title: '确认签收',
    content: '确认已收到商品吗？签收后订单将变为已签收。',
    confirmText: '确认签收',
    cancelText: '暂不签收',
    success: async (res) => {
      if (!res.confirm) return
      receiving.value = order.orderNo
      try {
        await drawApi.receiveShipOrder(order.orderNo)
        uni.showToast({ title: '已签收', icon: 'success' })
        await load()
      } catch (err) {
        if (isUnauthorizedError(err)) {
          goLogin(currentPagePath())
          return
        }
        uni.showToast({ title: (err as Error).message || '签收失败', icon: 'none' })
      } finally {
        receiving.value = ''
      }
    },
  })
}

onShow(() => {
  void load()
})

onPullDownRefresh(async () => {
  await load()
  uni.stopPullDownRefresh()
})
</script>

<template>
  <view class="ship-orders-page">
    <view class="header-shell" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="nav-bar">
        <view class="nav-back" @click="goBack">
          <uni-icons type="left" size="26" color="#f4f6f2" />
        </view>
        <text class="nav-title">发货订单</text>
        <view class="nav-placeholder" />
      </view>
      <view class="tab-bar">
        <view
          v-for="tab in tabs"
          :key="tab.key"
          class="tab-item"
          :class="{ active: activeTab === tab.key }"
          @click="selectTab(tab.key)"
        >
          <text class="tab-label">{{ tab.label }}</text>
          <view v-if="activeTab === tab.key" class="tab-underline" />
        </view>
      </view>
    </view>

    <view class="content">
      <view v-if="loading" class="state-box">
        <text class="state-text">加载中...</text>
      </view>
      <view v-else-if="!filteredOrders.length" class="empty-box">
        <text class="empty-icon">📦</text>
        <text class="empty-text">这里空空如也~</text>
      </view>

      <view v-else class="order-list">
        <view v-for="order in filteredOrders" :key="order.orderId || order.orderNo" class="order-card">
          <view class="order-head">
            <text class="order-no">{{ order.orderNo }}</text>
            <text class="order-status" :class="`status-${Number(order.status)}`">{{ statusLabel(order) }}</text>
          </view>

          <view v-if="afterSaleTip(order)" class="after-sale-tip">{{ afterSaleTip(order) }}</view>

          <view v-if="!isExpanded(order) && order.items?.length" class="summary-row">
            <view class="thumb-strip">
              <view
                v-for="item in summaryItems(order)"
                :key="item.id || item.assetId"
                class="thumb"
              >
                <image v-if="item.imageUrl" class="thumb-image" :src="item.imageUrl" mode="aspectFill" />
                <text v-else class="thumb-fallback">{{ (item.itemName || '赏').slice(0, 1) }}</text>
                <text v-if="(item.quantity || 1) > 1" class="thumb-qty">x{{ item.quantity }}</text>
              </view>
              <view v-if="extraItemCount(order) > 0" class="thumb thumb-more">
                <text class="thumb-more-text">+{{ extraItemCount(order) }}</text>
              </view>
            </view>
            <view class="summary-meta">
              <text class="summary-count">共{{ order.itemCount ?? order.items?.length ?? 0 }}件</text>
              <text class="summary-freight">{{ order.freightFen ? `运费 ¥${(order.freightFen / 100).toFixed(2)}` : '免运费' }}</text>
            </view>
          </view>

          <view v-if="isExpanded(order)" class="order-detail">
            <view v-if="order.items?.length" class="item-list">
              <view v-for="item in order.items ?? []" :key="item.id || item.assetId" class="item-row">
                <view class="item-thumb">
                  <image v-if="item.imageUrl" class="item-image" :src="item.imageUrl" mode="aspectFill" />
                  <text v-else class="item-fallback">{{ (item.itemName || '赏').slice(0, 1) }}</text>
                </view>
                <text class="item-name">{{ item.itemName || '赏品' }}</text>
                <text class="item-qty">x{{ item.quantity || 1 }}</text>
              </view>
            </view>

            <view class="info-row">
              <text class="info-label">商品数量</text>
              <text class="info-value">{{ order.itemCount }} 件</text>
            </view>
            <view class="info-row">
              <text class="info-label">运费</text>
              <text class="info-value">{{ order.freightFen ? `¥${(order.freightFen / 100).toFixed(2)}` : '免运费' }}</text>
            </view>
            <view class="info-row">
              <text class="info-label">提交时间</text>
              <text class="info-value">{{ formatTime(order.createdAtUnixMillis || order.createdAt * 1000) }}</text>
            </view>
            <view v-if="order.shippedAtUnixMillis" class="info-row">
              <text class="info-label">发货时间</text>
              <text class="info-value">{{ formatTime(order.shippedAtUnixMillis) }}</text>
            </view>
            <view v-if="order.completedAtUnixMillis" class="info-row">
              <text class="info-label">签收时间</text>
              <text class="info-value">{{ formatTime(order.completedAtUnixMillis) }}</text>
            </view>
            <view v-if="order.receiverName" class="info-row">
              <text class="info-label">收货信息</text>
              <text class="info-value receiver">{{ order.receiverName }} {{ order.receiverPhone }} {{ order.receiverAddress }}</text>
            </view>
            <view v-if="order.logisticsCompany || order.trackingNo" class="logistics-card">
              <view class="logistics-row">
                <text class="logistics-label">物流公司</text>
                <text class="logistics-value">{{ order.logisticsCompany || '-' }}</text>
              </view>
              <view class="logistics-row">
                <text class="logistics-label">物流单号</text>
                <text class="logistics-value tracking">{{ order.trackingNo || '-' }}</text>
              </view>
            </view>
            <view v-if="order.closedAtUnixMillis" class="info-row">
              <text class="info-label">关闭时间</text>
              <text class="info-value">{{ formatTime(order.closedAtUnixMillis) }}</text>
            </view>
          </view>

          <view class="card-actions">
            <view class="detail-btn" @click="toggleDetail(order)">
              <text>{{ isExpanded(order) ? '收起' : '详情' }}</text>
              <view class="detail-arrow" :class="{ open: isExpanded(order) }" />
            </view>
            <view
              v-if="canReceive(order)"
              class="receive-btn"
              :class="{ disabled: receiving === order.orderNo }"
              @click="receiveOrder(order)"
            >
              {{ receiving === order.orderNo ? '签收中...' : '签收' }}
            </view>
            <view
              v-if="canCancel(order)"
              class="cancel-btn"
              :class="{ disabled: cancelling === order.orderNo }"
              @click="cancelOrder(order)"
            >
              {{ cancelling === order.orderNo ? '取消中...' : '取消发货' }}
            </view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.ship-orders-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(60rpx + env(safe-area-inset-bottom));
  background: #000000;
  color: #f3f5f1;
}

.header-shell {
  position: sticky;
  top: 0;
  z-index: 20;
  background: #1a1a1a;
}

.nav-bar {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 88rpx;
  padding: 0 24rpx;
}

.nav-back {
  position: absolute;
  left: 18rpx;
  top: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 72rpx;
}

.nav-title {
  color: #ffffff;
  font-size: 40rpx;
  font-weight: 700;
}

.nav-placeholder {
  width: 40rpx;
}

.tab-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 78rpx;
}

.tab-item {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20rpx 0 32rpx;
  color: #c4c4c4;
  font-size: 30rpx;
  font-weight: 500;
}

.tab-item.active {
  color: #b6e352;
  font-weight: 600;
}

.tab-label {
  line-height: 1.2;
}

.tab-underline {
  position: absolute;
  left: 50%;
  bottom: 0;
  width: 48rpx;
  height: 4rpx;
  margin-left: -24rpx;
  border-radius: 999rpx;
  background: #b6e352;
}

.content {
  padding: 0 20rpx;
}

.state-box {
  display: flex;
  justify-content: center;
  padding: 180rpx 0;
  color: #8d958b;
  font-size: 27rpx;
}

.empty-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 291rpx 0 80rpx;
}

.empty-image {
  flex: 0 0 auto;
  width: 354rpx;
  height: 302rpx;
  margin-right: 32rpx;
}

.empty-text {
  margin-top: 22rpx;
  color: #848484;
  font-size: 28rpx;
  line-height: 1.4;
}

.order-list {
  display: flex;
  flex-direction: column;
  gap: 18rpx;
  padding-top: 22rpx;
}

.order-card {
  padding: 26rpx 24rpx;
  border-radius: 24rpx;
  background: #181a18;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.order-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
}

.order-no {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: #f4f6f2;
  font-size: 26rpx;
  font-weight: 700;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.order-status {
  flex: 0 0 auto;
  padding: 4rpx 16rpx;
  border-radius: 999rpx;
  background: rgba(255, 211, 107, 0.14);
  color: #ffd36b;
  font-size: 22rpx;
  font-weight: 700;
}

.order-status.status-4 {
  background: rgba(114, 221, 255, 0.14);
  color: #72ddff;
}

.order-status.status-5 {
  background: rgba(158, 240, 26, 0.14);
  color: #9ef01a;
}

.order-status.status-6,
.order-status.status-7 {
  background: rgba(255, 255, 255, 0.08);
  color: #9aa198;
}

.after-sale-tip {
  margin-top: 16rpx;
  padding: 14rpx 18rpx;
  border-radius: 14rpx;
  background: rgba(158, 240, 26, 0.08);
  color: #b8e66a;
  font-size: 24rpx;
}

.summary-row {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-top: 20rpx;
}

.thumb-strip {
  display: flex;
  align-items: center;
  gap: 12rpx;
  flex: 1;
  min-width: 0;
  overflow: hidden;
}

.thumb {
  position: relative;
  flex: 0 0 112rpx;
  width: 112rpx;
  height: 112rpx;
  overflow: hidden;
  border-radius: 14rpx;
  background: #242724;
}

.thumb-image {
  width: 100%;
  height: 100%;
}

.thumb-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  color: #8d958b;
  font-size: 38rpx;
  font-weight: 700;
}

.thumb-qty {
  position: absolute;
  right: 6rpx;
  bottom: 4rpx;
  padding: 0 8rpx;
  border-radius: 999rpx;
  background: rgba(0, 0, 0, 0.62);
  color: #fff;
  font-size: 18rpx;
}

.thumb-more {
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  background: #1a1f1a;
  border: 1rpx solid rgba(255, 255, 255, 0.08);
}

.thumb-more-text {
  color: #b6e352;
  font-size: 26rpx;
  font-weight: 700;
}

.summary-meta {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8rpx;
}

.summary-count {
  color: #f4f6f2;
  font-size: 30rpx;
  font-weight: 700;
}

.summary-freight {
  color: #8d958b;
  font-size: 22rpx;
}

.order-detail {
  margin-top: 6rpx;
}

.item-list {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
  margin-top: 20rpx;
}

.item-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
  padding: 12rpx;
  border-radius: 16rpx;
  background: #121712;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.item-thumb {
  flex: 0 0 88rpx;
  width: 88rpx;
  height: 88rpx;
  overflow: hidden;
  border-radius: 12rpx;
  background: #242724;
}

.item-image {
  width: 100%;
  height: 100%;
}

.item-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  color: #8d958b;
  font-size: 34rpx;
  font-weight: 700;
}

.item-name {
  flex: 1;
  min-width: 0;
  color: #eef3ea;
  font-size: 26rpx;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  word-break: break-all;
}

.item-qty {
  flex: 0 0 auto;
  color: #9aa198;
  font-size: 24rpx;
  font-weight: 600;
}

.info-row {
  display: flex;
  justify-content: space-between;
  gap: 22rpx;
  margin-top: 14rpx;
  font-size: 24rpx;
  line-height: 1.5;
}

.info-label {
  flex: 0 0 auto;
  color: #7f877d;
}

.info-value {
  flex: 1;
  min-width: 0;
  text-align: right;
  color: #d2d8ce;
  word-break: break-all;
}

.info-value.receiver {
  text-align: right;
}

.logistics-card {
  margin-top: 16rpx;
  padding: 16rpx 18rpx;
  border-radius: 16rpx;
  background: #141a16;
  border: 1rpx solid rgba(114, 221, 255, 0.18);
}

.logistics-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18rpx;
  font-size: 24rpx;
  line-height: 1.6;
}

.logistics-row + .logistics-row {
  margin-top: 6rpx;
}

.logistics-label {
  color: #7f877d;
}

.logistics-value {
  color: #d2d8ce;
  text-align: right;
  word-break: break-all;
}

.logistics-value.tracking {
  color: #72ddff;
  font-weight: 600;
}

.card-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 16rpx;
  margin-top: 22rpx;
}

.detail-btn {
  margin-right: auto;
  display: inline-flex;
  align-items: center;
  gap: 10rpx;
  height: 60rpx;
  padding: 0 22rpx;
  border-radius: 999rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.16);
  color: #cfd6c9;
  font-size: 24rpx;
  font-weight: 600;
  box-sizing: border-box;
}

.detail-btn:active {
  opacity: 0.75;
}

.detail-arrow {
  width: 14rpx;
  height: 14rpx;
  border-right: 3rpx solid #b6e352;
  border-bottom: 3rpx solid #b6e352;
  transform: rotate(45deg) translateY(-3rpx);
  transition: transform 0.15s ease;
}

.detail-arrow.open {
  transform: rotate(-135deg) translateY(-3rpx);
}

.receive-btn {
  min-width: 190rpx;
  height: 68rpx;
  line-height: 68rpx;
  padding: 0 30rpx;
  text-align: center;
  border-radius: 999rpx;
  background: linear-gradient(135deg, #b6ff3b, #8fe628);
  color: #11170d;
  font-size: 26rpx;
  font-weight: 700;
  box-sizing: border-box;
}

.receive-btn.disabled {
  opacity: 0.5;
}

.cancel-btn {
  min-width: 190rpx;
  height: 68rpx;
  line-height: 64rpx;
  padding: 0 30rpx;
  text-align: center;
  border-radius: 999rpx;
  border: 2rpx solid #ff6b5e;
  color: #ff8a7f;
  font-size: 26rpx;
  font-weight: 700;
  box-sizing: border-box;
}

.cancel-btn.disabled {
  opacity: 0.5;
}
</style>
