<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'

import * as drawApi from '@/services/draw'
import type { WarehouseItem } from '@/services/types'
import { randomUUID } from '@/utils/id'

const itemId = ref(0)
const detail = ref<WarehouseItem | null>(null)
const loading = ref(true)
const opening = ref(false)
const error = ref('')
const result = ref<WarehouseItem | null>(null)

onLoad((query) => {
  itemId.value = Number(query?.itemId ?? 0)
  void load()
})

async function load() {
  if (!itemId.value) {
    error.value = '宝箱不存在'
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  try {
    detail.value = await drawApi.getWarehouseItem(itemId.value)
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

async function openBox() {
  if (opening.value || !detail.value) return
  opening.value = true
  try {
    const res = await drawApi.openWarehouseItem(itemId.value, randomUUID())
    detail.value = res.box
    result.value = res.item
  } catch (err) {
    uni.showModal({
      title: '开箱失败',
      content: (err as Error).message,
      showCancel: false,
    })
  } finally {
    opening.value = false
  }
}

function backWarehouse() {
  uni.navigateBack({
    fail: () => uni.reLaunch({ url: '/pages/warehouse/index' }),
  })
}
</script>

<template>
  <view class="open-page">
    <view class="open-glow" />

    <view v-if="loading" class="state-box">
      <text class="state-emoji">📦</text>
      <text class="state-text">加载中...</text>
    </view>

    <view v-else-if="error || !detail" class="state-box">
      <text class="state-emoji">😢</text>
      <text class="state-text">{{ error || '宝箱不存在' }}</text>
      <view class="btn-ghost" @click="backWarehouse">返回吉仓</view>
    </view>

    <template v-else>
      <view class="hero">
        <view class="box-art">
          <image v-if="detail.imageUrl" :src="detail.imageUrl" mode="aspectFill" class="box-image" />
          <text v-else class="box-emoji">🎁</text>
        </view>
        <view class="hero-info">
          <text class="box-eyebrow">吉仓宝箱</text>
          <text class="box-name">{{ detail.itemName }}</text>
          <text class="box-desc">开箱后宝箱消耗，获得的物品进入吉仓</text>
        </view>
      </view>

      <view class="drop-card">
        <view class="drop-head">
          <text class="drop-title">掉落概率</text>
          <text class="drop-count">{{ (detail.dropItems ?? []).length }} 种</text>
        </view>
        <view v-if="!(detail.dropItems ?? []).length" class="drop-empty">暂无可掉落物品</view>
        <view v-for="drop in detail.dropItems ?? []" :key="drop.itemNo" class="drop-row">
          <view class="drop-art">
            <image v-if="drop.imageUrl" :src="drop.imageUrl" mode="aspectFill" class="drop-image" />
            <text v-else>🎁</text>
          </view>
          <view class="drop-main">
            <text class="drop-name">{{ drop.name }}</text>
            <text class="drop-sub">
              概率 {{ drop.probability || '0.00%' }}
              <template v-if="drop.quantity >= 0"> · 剩余 {{ drop.remaining }}</template>
            </text>
          </view>
        </view>
      </view>

      <view class="open-actions">
        <view class="btn-primary open-btn" :class="{ disabled: opening }" @click="openBox">
          {{ opening ? '开启中...' : '开启宝箱' }}
        </view>
        <view class="btn-ghost" @click="backWarehouse">返回吉仓</view>
      </view>
    </template>

    <view v-if="result" class="result-mask" @click.self="result = null">
      <view class="result-card">
        <text class="result-emoji">🎉</text>
        <text class="result-title">开箱结果</text>
        <text class="result-name">{{ result.itemName }}</text>
        <view class="result-actions">
          <view class="btn-primary" @click="backWarehouse">返回吉仓</view>
          <view class="btn-ghost" @click="result = null">留在本页</view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.open-page {
  position: relative;
  min-height: 100vh;
  box-sizing: border-box;
  padding: 36rpx 28rpx 60rpx;
  background:
    radial-gradient(circle at 22% 0%, rgba(128, 255, 46, 0.16), transparent 34%),
    #050706;
  overflow: hidden;
}

.open-glow {
  position: absolute;
  top: -220rpx;
  right: -180rpx;
  width: 520rpx;
  height: 520rpx;
  border-radius: 50%;
  background: rgba(126, 240, 42, 0.12);
  filter: blur(90rpx);
  pointer-events: none;
}

.state-box {
  position: relative;
  z-index: 2;
  padding: 180rpx 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 18rpx;
}

.state-emoji {
  font-size: 72rpx;
}

.state-text {
  color: #8d9688;
  font-size: 26rpx;
}

.hero {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 24rpx;
  padding: 28rpx;
  border-radius: 28rpx;
  background: linear-gradient(160deg, rgba(30, 38, 30, 0.96), rgba(11, 16, 12, 0.98));
  border: 1rpx solid rgba(255, 255, 255, 0.06);
}

.box-art {
  width: 180rpx;
  height: 180rpx;
  flex: 0 0 180rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 22rpx;
  overflow: hidden;
  background: #0e140f;
  border: 1rpx solid rgba(182, 255, 59, 0.2);
}

.box-image {
  width: 100%;
  height: 100%;
}

.box-emoji {
  font-size: 86rpx;
}

.hero-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 10rpx;
}

.box-eyebrow {
  font-size: 22rpx;
  color: #b6ff3b;
  letter-spacing: 4rpx;
}

.box-name {
  font-size: 38rpx;
  line-height: 1.2;
  font-weight: 800;
  color: #f2f7ee;
}

.box-desc {
  font-size: 23rpx;
  line-height: 1.5;
  color: #8d9688;
}

.drop-card {
  position: relative;
  z-index: 2;
  margin-top: 24rpx;
  padding: 24rpx;
  border-radius: 24rpx;
  background: rgba(18, 24, 19, 0.94);
  border: 1rpx solid rgba(255, 255, 255, 0.06);
}

.drop-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12rpx;
}

.drop-title {
  font-size: 28rpx;
  font-weight: 700;
  color: #e9f0e4;
}

.drop-count {
  font-size: 22rpx;
  color: #7d867a;
}

.drop-empty {
  padding: 40rpx 0;
  text-align: center;
  color: #7d867a;
  font-size: 26rpx;
}

.drop-row {
  display: flex;
  align-items: center;
  gap: 18rpx;
  padding: 16rpx 0;
  border-top: 1rpx solid rgba(255, 255, 255, 0.05);
}

.drop-art {
  width: 78rpx;
  height: 78rpx;
  flex: 0 0 78rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16rpx;
  overflow: hidden;
  background: #0d130e;
  font-size: 38rpx;
}

.drop-image {
  width: 100%;
  height: 100%;
}

.drop-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}

.drop-name {
  font-size: 27rpx;
  color: #e9f0e4;
}

.drop-sub {
  font-size: 22rpx;
  color: #8d9688;
}

.open-actions {
  position: relative;
  z-index: 2;
  margin-top: 28rpx;
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.open-btn {
  height: 92rpx;
  line-height: 92rpx;
  border-radius: 999rpx;
  background: linear-gradient(135deg, #c9ff6a, #9df42f);
  color: #121a0b;
  font-size: 32rpx;
  font-weight: 800;
  text-align: center;
  box-shadow: 0 12rpx 34rpx rgba(140, 240, 40, 0.26);

  &.disabled {
    opacity: 0.6;
  }
}

.btn-ghost {
  height: 88rpx;
  line-height: 88rpx;
  border-radius: 999rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.35);
  color: #b6ff3b;
  font-size: 28rpx;
  text-align: center;
}

.result-mask {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48rpx;
  background: rgba(2, 5, 3, 0.72);
  backdrop-filter: blur(6rpx);
}

.result-card {
  width: 100%;
  max-width: 560rpx;
  padding: 44rpx 32rpx 32rpx;
  border-radius: 28rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14rpx;
  background: linear-gradient(160deg, #1c241d, #0b100c);
  border: 1rpx solid rgba(182, 255, 59, 0.28);
  box-shadow: 0 30rpx 80rpx rgba(0, 0, 0, 0.5);
}

.result-emoji {
  font-size: 80rpx;
}

.result-title {
  font-size: 26rpx;
  color: #8d9688;
}

.result-name {
  font-size: 38rpx;
  font-weight: 800;
  color: #b6ff3b;
  text-align: center;
}

.result-actions {
  width: 100%;
  margin-top: 20rpx;
  display: flex;
  flex-direction: column;
  gap: 14rpx;
}
</style>
