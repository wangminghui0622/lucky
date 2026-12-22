<script setup lang="ts">
import { computed, ref } from 'vue'
import { onPullDownRefresh, onShow } from '@dcloudio/uni-app'

import * as tradeApi from '@/services/trade'
import type { TradeReturn, TradeTransaction } from '@/services/trade'
import * as userApi from '@/services/user'
import { useAuthStore } from '@/store/authStore'
import { currentPagePath, goLogin, hasToken, isUnauthorizedError } from '@/utils/auth'
import { getWindowInfoCompat } from '@/utils/system'

interface DisplayTransaction {
  tx: TradeTransaction
  ret?: TradeReturn
  isBuyer: boolean
  isSeller: boolean
  canApply: boolean
  canReview: boolean
}

interface ReturnDialogState {
  mode: 'apply' | 'reject'
  transactionId: string
  returnId: string
  title: string
}

const auth = useAuthStore()
const sys = getWindowInfoCompat()
const statusBarHeight = ref(sys.statusBarHeight || 0)
const loading = ref(true)
const transactions = ref<TradeTransaction[]>([])
const returnMap = ref<Record<string, TradeReturn>>({})
const reviewingId = ref('')
const submittingReturn = ref(false)
const dialog = ref<ReturnDialogState | null>(null)
const dialogReason = ref('')

const currentUserId = computed(() => (auth.user?.userId ? String(auth.user.userId) : ''))
const rows = computed<DisplayTransaction[]>(() =>
  transactions.value.map((tx) => {
    const ret = returnMap.value[tx.transactionId]
    const isBuyer = !!currentUserId.value && tx.buyerUserId === currentUserId.value
    const isSeller = !!currentUserId.value && tx.sellerUserId === currentUserId.value
    return {
      tx,
      ret,
      isBuyer,
      isSeller,
      canApply: Number(tx.status) === 5 && isBuyer && !ret,
      canReview: !!ret && Number(ret.status) === 1 && isSeller,
    }
  }),
)

function goBack() {
  uni.navigateBack({
    fail: () => uni.reLaunch({ url: '/pages/trade/index' }),
  })
}

function formatPrice(fen: number): string {
  const value = Number(fen || 0) / 100
  if (!Number.isFinite(value)) return '0'
  return Number.isInteger(value) ? String(value) : value.toFixed(2)
}

function formatTime(seconds: number): string {
  const date = new Date((Number(seconds) || 0) * 1000)
  if (Number.isNaN(date.getTime()) || !seconds) return '-'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function itemSummary(items: Array<{ name?: string }> | undefined, ids: string[] | undefined): string {
  const count = ids?.length || items?.length || 0
  const names = (items ?? []).map((item) => item.name || '').filter(Boolean)
  if (!names.length) return `${count} 件`
  if (names.length <= 2) return `${names.join('、')} x${count}`
  return `${names.slice(0, 2).join('、')}等 ${count} 件`
}

async function ensureProfile() {
  if (auth.user) return
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 个人资料加载失败不阻断成交记录展示，操作入口会等待下次刷新
  }
}

async function load() {
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  loading.value = true
  try {
    await ensureProfile()
    const txReply = await tradeApi.listTradeTransactions()
    transactions.value = txReply.items ?? []
    let returnItems: TradeReturn[] = []
    try {
      const returnReply = await tradeApi.listTradeReturns()
      returnItems = returnReply.items ?? []
    } catch (err) {
      if (isUnauthorizedError(err)) {
        goLogin(currentPagePath())
        return
      }
    }
    const nextMap: Record<string, TradeReturn> = {}
    for (const item of returnItems) {
      nextMap[item.transactionId] = item
    }
    returnMap.value = nextMap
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

function openApplyDialog(tx: TradeTransaction) {
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  dialogReason.value = ''
  dialog.value = {
    mode: 'apply',
    transactionId: tx.transactionId,
    returnId: '',
    title: '申请退货',
  }
}

function openRejectDialog(tx: TradeTransaction, ret: TradeReturn) {
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  dialogReason.value = ''
  dialog.value = {
    mode: 'reject',
    transactionId: tx.transactionId,
    returnId: ret.returnId,
    title: '拒绝退货',
  }
}

function closeDialog() {
  if (submittingReturn.value) return
  dialog.value = null
  dialogReason.value = ''
}

function confirmApprove(ret: TradeReturn, tx: TradeTransaction) {
  if (reviewingId.value || submittingReturn.value) return
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  const parts: string[] = []
  if (Number(ret.cashFen) > 0) parts.push(`¥${formatPrice(ret.cashFen)}`)
  if ((tx.offerAssetIds?.length ?? 0) > 0) parts.push(`换物赏品 ${tx.offerAssetIds.length} 件`)
  if ((tx.listingAssetIds?.length ?? 0) > 0) parts.push(`交易赏品 ${tx.listingAssetIds.length} 件`)
  const summary = parts.length ? parts.join('、') : '全部交易内容'
  uni.showModal({
    title: '同意退货',
    content: `同意后将自动反向交割：${summary}，确认同意退货？`,
    confirmText: '同意退货',
    cancelText: '再想想',
    success: (res) => {
      if (!res.confirm) return
      void reviewReturn(ret.returnId, true, '')
    },
  })
}

async function reviewReturn(returnId: string, approve: boolean, reason: string) {
  if (reviewingId.value) return
  reviewingId.value = returnId
  try {
    await tradeApi.reviewTradeReturn(returnId, approve, reason)
    uni.showToast({ title: approve ? '退货完成，已完成退款' : '已拒绝退货', icon: 'none' })
    await load()
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '处理失败', icon: 'none' })
  } finally {
    reviewingId.value = ''
  }
}

async function submitDialog() {
  const current = dialog.value
  if (!current || submittingReturn.value) return
  const reason = dialogReason.value.trim()
  if (!reason) {
    uni.showToast({ title: current.mode === 'apply' ? '请填写退货原因' : '请填写拒绝原因', icon: 'none' })
    return
  }
  submittingReturn.value = true
  try {
    if (current.mode === 'apply') {
      await tradeApi.applyTradeReturn(current.transactionId, reason)
      uni.showToast({ title: '退货申请已提交', icon: 'none' })
    } else {
      await tradeApi.reviewTradeReturn(current.returnId, false, reason)
      uni.showToast({ title: '已拒绝退货', icon: 'none' })
    }
    dialog.value = null
    dialogReason.value = ''
    await load()
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '提交失败', icon: 'none' })
  } finally {
    submittingReturn.value = false
  }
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
  <view class="tx-page">
    <view class="top-bar" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="top-back" @click="goBack">
        <uni-icons type="left" size="24" color="#f4f6f2" />
        <text>成交记录</text>
      </view>
    </view>

    <view class="content">
      <view v-if="loading" class="state-box">加载中...</view>
      <view v-else-if="!rows.length" class="state-box">暂无成交记录</view>
      <view v-else class="tx-list">
        <view v-for="row in rows" :key="row.tx.transactionId" class="tx-card">
          <view class="tx-head">
            <text class="tx-desc">{{ row.tx.description || `交易 #${row.tx.transactionId}` }}</text>
            <text class="tx-status" :class="`status-${Number(row.tx.status)}`">{{ row.tx.statusText }}</text>
          </view>
          <view class="tx-row">
            <text class="tx-label">成交金额</text>
            <text v-if="row.tx.cashFen > 0" class="tx-value price">吉 {{ formatPrice(row.tx.cashFen) }}</text>
            <text v-else class="tx-value">以物易物</text>
          </view>
          <view v-if="row.tx.offerAssetIds?.length" class="tx-row">
            <text class="tx-label">换物赏品</text>
            <text class="tx-value">{{ itemSummary(row.tx.offerItems, row.tx.offerAssetIds) }}</text>
          </view>
          <view v-if="row.tx.listingAssetIds?.length" class="tx-row">
            <text class="tx-label">交易赏品</text>
            <text class="tx-value">{{ itemSummary(row.tx.listingItems, row.tx.listingAssetIds) }}</text>
          </view>
          <view class="tx-row">
            <text class="tx-label">成交时间</text>
            <text class="tx-value">{{ formatTime(row.tx.updatedAt || row.tx.createdAt) }}</text>
          </view>
          <view class="tx-row">
            <text class="tx-label">交易编号</text>
            <text class="tx-value">{{ row.tx.transactionId }}</text>
          </view>

          <view v-if="row.ret" class="return-box">
            <view class="return-head">
              <text class="return-title">退货售后</text>
              <text class="return-status" :class="`ret-${Number(row.ret.status)}`">{{ row.ret.statusText }}</text>
            </view>
            <view class="return-row">
              <text class="return-label">申请原因</text>
              <text class="return-text">{{ row.ret.reason || '未填写' }}</text>
            </view>
            <view v-if="row.ret.sellerReason" class="return-row">
              <text class="return-label">处理说明</text>
              <text class="return-text">{{ row.ret.sellerReason }}</text>
            </view>
            <view v-if="row.canReview" class="return-actions">
              <view
                class="return-btn reject"
                :class="{ disabled: reviewingId === row.ret.returnId }"
                @click="openRejectDialog(row.tx, row.ret)"
              >
                拒绝退货
              </view>
              <view
                class="return-btn approve"
                :class="{ disabled: reviewingId === row.ret.returnId }"
                @click="confirmApprove(row.ret, row.tx)"
              >
                {{ reviewingId === row.ret.returnId ? '处理中...' : '同意退货' }}
              </view>
            </view>
            <view v-else-if="Number(row.ret.status) === 1 && row.isBuyer" class="return-wait">
              等待卖家处理退货申请
            </view>
          </view>

          <view v-if="row.canApply" class="tx-actions">
            <view class="apply-btn" @click="openApplyDialog(row.tx)">申请退货</view>
          </view>
        </view>
      </view>
    </view>

    <view v-if="dialog" class="dialog-mask" @click="closeDialog">
      <view class="dialog-card" @click.stop>
        <view class="dialog-title">{{ dialog.title }}</view>
        <textarea
          v-model="dialogReason"
          class="dialog-input"
          maxlength="200"
          placeholder="请填写原因（最多200字）"
          placeholder-class="dialog-placeholder"
        />
        <view class="dialog-actions">
          <view class="dialog-btn cancel" @click="closeDialog">取消</view>
          <view class="dialog-btn confirm" :class="{ disabled: submittingReturn }" @click="submitDialog">
            {{ submittingReturn ? '提交中...' : '确认提交' }}
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.tx-page {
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

.state-box {
  padding: 180rpx 0;
  text-align: center;
  color: #8d958b;
  font-size: 26rpx;
}

.tx-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.tx-card {
  padding: 26rpx 24rpx;
  border-radius: 24rpx;
  background: #181a18;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.tx-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin-bottom: 16rpx;
}

.tx-desc {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: #f4f6f2;
  font-size: 28rpx;
  font-weight: 700;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.tx-status {
  flex: 0 0 auto;
  padding: 4rpx 16rpx;
  border-radius: 999rpx;
  background: rgba(255, 211, 107, 0.14);
  color: #ffd36b;
  font-size: 22rpx;
  font-weight: 600;
}

.tx-status.status-5 {
  background: rgba(158, 240, 26, 0.14);
  color: #9ef01a;
}

.tx-status.status-7 {
  background: rgba(255, 107, 94, 0.14);
  color: #ff8a7f;
}

.tx-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
  margin-top: 12rpx;
  font-size: 24rpx;
}

.tx-label {
  color: #7f877d;
}

.tx-value {
  color: #d2d8ce;
}

.tx-value.price {
  color: #ffd36b;
  font-size: 28rpx;
  font-weight: 700;
}

.return-box {
  margin-top: 18rpx;
  padding: 20rpx 18rpx;
  border-radius: 16rpx;
  background: #222522;
  border: 1rpx solid rgba(255, 211, 107, 0.14);
}

.return-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
}

.return-title {
  color: #f4f6f2;
  font-size: 26rpx;
  font-weight: 700;
}

.return-status {
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  font-size: 21rpx;
  font-weight: 600;
  background: rgba(255, 211, 107, 0.14);
  color: #ffd36b;
}

.return-status.ret-2 {
  background: rgba(158, 240, 26, 0.14);
  color: #9ef01a;
}

.return-status.ret-3 {
  background: rgba(255, 107, 94, 0.14);
  color: #ff8a7f;
}

.return-row {
  display: flex;
  align-items: flex-start;
  gap: 12rpx;
  margin-top: 12rpx;
  font-size: 23rpx;
  line-height: 1.5;
}

.return-label {
  flex: 0 0 110rpx;
  color: #7f877d;
}

.return-text {
  flex: 1;
  min-width: 0;
  color: #d2d8ce;
  word-break: break-all;
}

.return-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 14rpx;
  margin-top: 18rpx;
}

.return-btn {
  padding: 10rpx 26rpx;
  border-radius: 999rpx;
  font-size: 24rpx;
  font-weight: 700;
}

.return-btn.reject {
  color: #ff8a7f;
  background: rgba(255, 107, 94, 0.12);
  border: 1rpx solid rgba(255, 107, 94, 0.35);
}

.return-btn.approve {
  color: #141a0a;
  background: linear-gradient(180deg, #bdf548 0%, #8ed61f 100%);
}

.return-btn.disabled {
  opacity: 0.5;
}

.return-wait {
  margin-top: 12rpx;
  color: #9aa198;
  font-size: 22rpx;
  text-align: right;
}

.tx-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 18rpx;
}

.apply-btn {
  padding: 10rpx 28rpx;
  border-radius: 999rpx;
  color: #241a04;
  background: linear-gradient(180deg, #ffd36b 0%, #ffb84d 100%);
  font-size: 24rpx;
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
  margin-bottom: 20rpx;
  color: #f4f6f2;
  font-size: 32rpx;
  font-weight: 700;
}

.dialog-input {
  width: 100%;
  min-height: 180rpx;
  box-sizing: border-box;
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
}

.dialog-btn.cancel {
  background: #2b302b;
  color: #cfd5cc;
}

.dialog-btn.confirm {
  color: #141a0a;
  background: linear-gradient(180deg, #bdf548 0%, #8ed61f 100%);
}

.dialog-btn.disabled {
  opacity: 0.5;
}
</style>
