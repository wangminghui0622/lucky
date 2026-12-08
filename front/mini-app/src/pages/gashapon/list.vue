<script setup lang="ts">
import { computed, ref } from 'vue'
import { onPullDownRefresh, onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as gashaponApi from '@/services/gashapon'

import type { PlayPoolSummary } from '@/services/types'

const { t } = useI18n()

const loading = ref(true)
const pools = ref<PlayPoolSummary[]>([])
const keyword = ref('')

const filtered = computed(() => {
  const value = keyword.value.trim().toLowerCase()
  if (!value) return pools.value
  return pools.value.filter(
    (pool) => pool.name.toLowerCase().includes(value) || String(pool.poolId).includes(value),
  )
})

async function load() {
  loading.value = true
  try {
    pools.value = await gashaponApi.listPlayPools('gashapon')
  } catch {
    pools.value = []
  } finally {
    loading.value = false
  }
}

onShow(() => {
  void load()
})

onPullDownRefresh(async () => {
  await load()
  uni.stopPullDownRefresh()
})

function goPool(pool: PlayPoolSummary) {
  uni.navigateTo({ url: `/pages/gashapon/index?configId=${pool.poolId}` })
}
</script>

<template>
  <view class="gashapon-list-page">
    <view class="search-box">
      <uni-icons type="search" size="18" color="#7e887a" />
      <input
        v-model="keyword"
        class="search-input"
        :placeholder="t('gashapon.searchPlaceholder')"
        placeholder-class="search-placeholder"
        confirm-type="search"
      />
      <view v-if="keyword" class="clear-btn" @click="keyword = ''">
        <uni-icons type="closeempty" size="16" color="#7e887a" />
      </view>
    </view>

    <view v-if="loading" class="status-box">
      <text class="status-text">{{ t('common.loading') }}</text>
    </view>
    <view v-else-if="!filtered.length" class="status-box">
      <text class="empty-icon">🥚</text>
      <text class="status-text">{{ keyword ? t('home.searchEmpty') : t('gashapon.empty') }}</text>
    </view>

    <view v-else class="pool-grid">
      <view v-for="pool in filtered" :key="pool.poolId" class="pool-card" @click="goPool(pool)">
        <view class="pool-art-wrap">
          <image class="pool-art" :src="pool.coverImage || '/static/art/gashapon.png'" mode="aspectFill" />
          <view v-if="pool.soldOut" class="sold-out">{{ t('home.soldOut') }}</view>
          <view class="remain-badge">{{ t('gashapon.remaining', { n: pool.remainingTickets }) }}</view>
        </view>
        <text class="pool-title">{{ pool.name }}</text>
        <view class="pool-footer">
          <text class="pool-price">¥{{ pool.price }}</text>
          <text class="pool-total">{{ t('gashapon.totalTickets', { n: pool.totalTickets }) }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
page {
  background: #050706;
}

.gashapon-list-page {
  min-height: 100vh;
  padding: 24rpx 24rpx 60rpx;
  box-sizing: border-box;
  background:
    radial-gradient(circle at 80% 0%, rgba(99, 255, 67, 0.14), transparent 34%),
    repeating-linear-gradient(118deg, rgba(255, 255, 255, 0.012) 0 2rpx, transparent 2rpx 96rpx),
    #050706;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 12rpx;
  height: 76rpx;
  padding: 0 24rpx;
  margin-bottom: 24rpx;
  border-radius: 999rpx;
  background: rgba(255, 255, 255, 0.06);
  border: 1rpx solid rgba(255, 255, 255, 0.08);
}

.search-input {
  flex: 1;
  min-width: 0;
  font-size: 27rpx;
  color: #f4f8f2;
}

.search-placeholder {
  color: #7e887a;
}

.clear-btn {
  width: 40rpx;
  height: 40rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.status-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16rpx;
  padding: 120rpx 0;
  color: #7e887a;
  font-size: 26rpx;
}

.empty-icon {
  font-size: 60rpx;
}

.pool-grid {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
}

.pool-card {
  flex: 0 0 48.5%;
  width: 48.5%;
  margin-bottom: 20rpx;
  box-sizing: border-box;
  padding: 16rpx;
  border-radius: 20rpx;
  background: linear-gradient(160deg, rgba(255, 255, 255, 0.07), rgba(255, 255, 255, 0.02));
  border: 1rpx solid rgba(182, 255, 59, 0.12);
}

.pool-art-wrap {
  position: relative;
  width: 100%;
  height: 260rpx;
  border-radius: 16rpx;
  overflow: hidden;
  background: #0d130e;
}

.pool-art {
  width: 100%;
  height: 100%;
}

.sold-out {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.56);
  color: #fff;
  font-size: 30rpx;
  font-weight: 700;
}

.remain-badge {
  position: absolute;
  left: 12rpx;
  bottom: 12rpx;
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(0, 0, 0, 0.62);
  color: #c8ff7a;
  font-size: 22rpx;
}

.pool-title {
  display: block;
  margin: 16rpx 4rpx 8rpx;
  font-size: 29rpx;
  font-weight: 600;
  color: #f4f8f2;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.pool-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 4rpx;
}

.pool-price {
  font-size: 30rpx;
  font-weight: 800;
  color: #b6ff3b;
}

.pool-total {
  font-size: 22rpx;
  color: #7e887a;
}
</style>
