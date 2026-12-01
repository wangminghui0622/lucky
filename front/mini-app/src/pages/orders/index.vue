<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onPullDownRefresh } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as drawApi from '@/services/draw'
import { formatMoney, formatUnix } from '@/utils/format'

import type { DrawRecordItem } from '@/services/types'

type OrderTab = 'all' | 'gashapon' | 'infinite'

const { t } = useI18n()

const loading = ref(true)
const error = ref('')
const orders = ref<DrawRecordItem[]>([])
const activeTab = ref<OrderTab>('all')

const tabs = computed(() => [
  { key: 'all' as const, label: t('orders.tabAll') },
  { key: 'gashapon' as const, label: t('orders.tabGashapon') },
  { key: 'infinite' as const, label: t('orders.tabInfinite') },
])

const filtered = computed(() =>
  activeTab.value === 'all'
    ? orders.value
    : orders.value.filter((item) => item.mode === activeTab.value),
)

function statusText(item: DrawRecordItem): string {
  switch (item.status) {
    case 'failed':
    case 'refunded':
      return t('orders.statusFailed')
    case 'pending':
      return t('orders.statusPending')
    default:
      return t('orders.statusSuccess')
  }
}

function statusClass(item: DrawRecordItem): string {
  if (item.status === 'failed' || item.status === 'refunded') return 'failed'
  if (item.status === 'pending') return 'pending'
  return 'success'
}

function prizeText(item: DrawRecordItem): string {
  const names = (item.rewards ?? []).filter((reward) => reward.isPrize && reward.name).map((reward) => reward.name)
  if (names.length) return names.join('、')
  return item.isPrize ? item.entryName : t('records.thanks')
}

function paymentText(item: DrawRecordItem): string {
  switch (item.paymentMethod) {
    case 'ALIPAY':
      return t('orders.payAlipay')
    case 'WECHAT':
      return t('orders.payWechat')
    case 'BANK_CARD':
      return t('orders.payBankCard')
    default:
      return t('orders.payWallet')
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await drawApi.listRecords(1, 50)
    orders.value = res.list
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function onTabTap(key: OrderTab) {
  activeTab.value = key
}

function goWarehouse() {
  uni.switchTab({
    url: '/pages/warehouse/index',
    fail: () => uni.reLaunch({ url: '/pages/warehouse/index' }),
  })
}

function goRecords() {
  uni.navigateTo({ url: '/pages/records/index' })
}

onLoad(() => {
  void load()
})

onPullDownRefresh(async () => {
  await load()
  uni.stopPullDownRefresh()
})
</script>

<template>
  <view class="orders-page">
    <view class="page-title">{{ t('orders.title') }}</view>

    <view class="tab-shell">
      <view
        v-for="tab in tabs"
        :key="tab.key"
        class="tab-item"
        :class="{ active: activeTab === tab.key }"
        @click="onTabTap(tab.key)"
      >
        {{ tab.label }}
      </view>
    </view>

    <view v-if="loading" class="list-empty">{{ t('common.loading') }}</view>
    <view v-else-if="error" class="error-text">{{ error }}</view>
    <view v-else-if="!filtered.length" class="list-empty">{{ t('orders.empty') }}</view>

    <view v-else class="order-list">
      <view v-for="item in filtered" :key="item.requestId" class="gacha-card order-card">
        <view class="order-head">
          <text class="order-name">{{ item.boxName }}</text>
          <text class="order-status" :class="statusClass(item)">{{ statusText(item) }}</text>
        </view>

        <view class="order-line">
          <text>{{ t('orders.poolType') }}</text>
          <text>{{ item.mode === 'infinite' ? t('orders.tabInfinite') : t('orders.tabGashapon') }}</text>
        </view>
        <view class="order-line">
          <text>{{ t('orders.count') }}</text>
          <text>×{{ item.count ?? 1 }}</text>
        </view>
        <view class="order-line">
          <text>{{ t('orders.amount') }}</text>
          <text class="money">{{ formatMoney(item.price) }}</text>
        </view>
        <view class="order-line">
          <text>{{ t('orders.payment') }}</text>
          <text>{{ paymentText(item) }}</text>
        </view>
        <view class="order-line">
          <text>{{ t('orders.time') }}</text>
          <text>{{ formatUnix(item.createdAt) }}</text>
        </view>
        <view class="order-line">
          <text>{{ t('orders.orderNo') }}</text>
          <text class="order-no">{{ item.orderNo || item.requestId }}</text>
        </view>

        <view v-if="item.isPrize" class="order-prize">
          <text class="order-prize-label">{{ t('orders.prize') }}</text>
          <text class="order-prize-name">{{ prizeText(item) }}</text>
        </view>
        <view v-else class="order-prize thanks">
          <text class="order-prize-label">{{ t('orders.prize') }}</text>
          <text class="order-prize-name">{{ t('records.thanks') }}</text>
        </view>

        <view class="order-actions">
          <view v-if="item.isPrize" class="order-btn primary" @click="goWarehouse">{{ t('orders.goWarehouse') }}</view>
          <view class="order-btn" @click="goRecords">{{ t('orders.goRecords') }}</view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.orders-page {
  padding-bottom: 40rpx;
}

.tab-shell {
  display: flex;
  gap: 12rpx;
  margin-bottom: 24rpx;
  padding: 8rpx;
  border-radius: 16rpx;
  background: var(--color-bg);
}

.tab-item {
  flex: 1;
  text-align: center;
  padding: 16rpx 0;
  font-size: 28rpx;
  color: var(--color-text-secondary);
  border-radius: 12rpx;

  &.active {
    color: #0b1208;
    background: var(--color-accent);
    font-weight: 600;
  }
}

.order-card {
  .order-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16rpx;
    margin-bottom: 18rpx;
  }

  .order-name {
    font-size: 32rpx;
    font-weight: 700;
  }

  .order-status {
    flex-shrink: 0;
    font-size: 24rpx;
    padding: 2rpx 14rpx;
    border-radius: 8rpx;

    &.success {
      color: #2f7d1c;
      background: rgba(108, 196, 66, 0.16);
    }

    &.pending {
      color: #a86800;
      background: rgba(255, 184, 0, 0.16);
    }

    &.failed {
      color: #b43a3a;
      background: rgba(255, 87, 87, 0.14);
    }
  }

  .order-line {
    display: flex;
    justify-content: space-between;
    gap: 24rpx;
    font-size: 25rpx;
    color: var(--color-text-secondary);
    line-height: 42rpx;
  }

  .order-no {
    max-width: 430rpx;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .order-prize {
    display: flex;
    align-items: center;
    gap: 16rpx;
    margin-top: 16rpx;
    padding: 14rpx 18rpx;
    border-radius: 12rpx;
    background: rgba(182, 255, 59, 0.08);

    &.thanks {
      background: var(--color-bg);
    }

    .order-prize-label {
      flex-shrink: 0;
      font-size: 24rpx;
      color: var(--color-text-secondary);
    }

    .order-prize-name {
      font-size: 27rpx;
      font-weight: 600;
    }
  }

  .order-actions {
    display: flex;
    justify-content: flex-end;
    gap: 16rpx;
    margin-top: 20rpx;

    .order-btn {
      font-size: 25rpx;
      padding: 10rpx 24rpx;
      border-radius: 999rpx;
      border: 1rpx solid var(--color-border);
      color: var(--color-text);

      &.primary {
        border-color: transparent;
        background: var(--color-accent);
        color: #0b1208;
        font-weight: 600;
      }
    }
  }
}

.list-empty {
  text-align: center;
  color: var(--color-text-secondary);
  padding: 48rpx 0;
  font-size: 26rpx;
}
</style>
