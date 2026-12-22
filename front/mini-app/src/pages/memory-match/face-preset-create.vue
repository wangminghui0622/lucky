<template>
  <view class="face-create-page">
    <view class="page-head">
      <view class="back-btn" @click="goBack">
        <text class="back-arrow">‹</text>
      </view>
      <text class="page-title">新增卡组</text>
    </view>

    <view class="progress-line">勾选9张卡面（{{ selectedKeys.length }}/9）</view>

    <view v-if="loading" class="state-text">加载图库中...</view>
    <view v-else-if="loadError" class="state-text">{{ loadError }}</view>
    <view v-else-if="gallery.length === 0" class="state-text">暂无可选卡面</view>
    <view v-else class="gallery-grid">
      <view
        v-for="item in gallery"
        :key="`gallery-${item.key}`"
        class="gallery-cell"
        :class="{ selected: isSelected(item.key) }"
        @click="toggle(item)"
      >
        <image v-if="item.imageUrl" :src="item.imageUrl" class="gallery-img" mode="aspectFit" />
        <text v-else class="gallery-fallback">?</text>
        <view class="gallery-check" :class="{ checked: isSelected(item.key) }">
          <text v-if="isSelected(item.key)" class="gallery-check-icon">✓</text>
        </view>
      </view>
    </view>

    <view class="save-bar">
      <view class="save-btn" :class="{ disabled: selectedKeys.length !== 9 }" @click="savePreset">
        <text>保存预设</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'

import * as memoryMatchApi from '@/services/memoryMatch'
import type { MemoryMatchFaceGalleryItem } from '@/services/types'
import { goLogin, isUnauthorizedError, requireLogin } from '@/utils/auth'
import { loadLocalFacePresets } from '@/utils/mmFacePresets'

interface GalleryCell {
  key: string
  imageUrl: string
}

const configId = ref(1)
const gallery = ref<GalleryCell[]>([])
const selectedKeys = ref<string[]>([])
const loading = ref(true)
const loadError = ref('')
const saving = ref(false)

function goBack() {
  uni.navigateBack({
    delta: 1,
    fail: () => uni.reLaunch({ url: `/pages/memory-match/face-presets?configId=${configId.value}` }),
  })
}

function toCells(items: MemoryMatchFaceGalleryItem[]): GalleryCell[] {
  const seen = new Set<string>()
  const cells: GalleryCell[] = []
  for (const item of items) {
    const imageUrl = String(item.imageUrl || '').trim()
    if (!imageUrl || seen.has(imageUrl)) continue
    seen.add(imageUrl)
    cells.push({
      key: String(item.id ?? imageUrl),
      imageUrl,
    })
  }
  return cells
}

async function loadGallery() {
  loading.value = true
  loadError.value = ''
  try {
    const reply = await memoryMatchApi.listMemoryMatchFaceGallery()
    gallery.value = toCells(reply.items ?? [])
  } catch (err) {
    loadError.value = (err as Error).message || '卡组图库加载失败'
  } finally {
    loading.value = false
  }
}

function isSelected(key: string): boolean {
  return selectedKeys.value.includes(key)
}

function toggle(item: GalleryCell) {
  const index = selectedKeys.value.indexOf(item.key)
  if (index >= 0) {
    selectedKeys.value.splice(index, 1)
    return
  }
  if (selectedKeys.value.length >= 9) {
    uni.showToast({ title: '最多只能选择9张卡面', icon: 'none' })
    return
  }
  selectedKeys.value.push(item.key)
}

function nextPresetName(): string {
  const existing = new Set(loadLocalFacePresets().map((preset) => preset.name))
  for (let i = 0; i < 50; i += 1) {
    const name = `卡组-${Math.floor(100 + Math.random() * 900)}`
    if (!existing.has(name)) return name
  }
  return `卡组-${Date.now() % 100000}`
}

async function savePreset() {
  if (!requireLogin()) return
  if (saving.value) return
  if (selectedKeys.value.length !== 9) {
    uni.showToast({ title: '请先勾选9张卡面', icon: 'none' })
    return
  }
  const byKey = new Map(gallery.value.map((item) => [item.key, item]))
  const imageUrls = selectedKeys.value
    .map((key) => byKey.get(key)?.imageUrl || '')
    .filter((url) => !!url)
  if (imageUrls.length !== 9) {
    uni.showToast({ title: '卡面信息不完整，请重新选择', icon: 'none' })
    return
  }
  saving.value = true
  try {
    await memoryMatchApi.createMemoryMatchFacePreset({
      name: nextPresetName(),
      imageUrls,
    })
    uni.showToast({ title: '预设已保存', icon: 'success' })
    setTimeout(() => {
      uni.navigateBack({
        delta: 1,
        fail: () => uni.reLaunch({ url: `/pages/memory-match/face-presets?configId=${configId.value}` }),
      })
    }, 260)
  } catch (err) {
    saving.value = false
    if (isUnauthorizedError(err)) {
      goLogin()
      return
    }
    uni.showToast({ title: (err as Error).message || '预设保存失败', icon: 'none' })
  }
}

onLoad((query?: Record<string, string | undefined>) => {
  const id = Number(query?.configId)
  if (Number.isFinite(id) && id > 0) configId.value = id
  void loadGallery()
})
</script>

<style scoped lang="scss">
.face-create-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding: calc(env(safe-area-inset-top) + 34rpx) 22rpx calc(env(safe-area-inset-bottom) + 170rpx);
  background: linear-gradient(180deg, #0d2819 0%, #0a1d13 55%, #07150d 100%);
  color: #f2fff5;
}

.page-head {
  display: flex;
  align-items: center;
  gap: 22rpx;
  padding: 0 8rpx 16rpx;
}

.back-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 68rpx;
  height: 68rpx;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #c6ff5e 0%, #62c63a 48%, #25651e 100%);
  box-shadow: 0 4rpx 14rpx rgba(0, 0, 0, 0.4), inset 0 2rpx 0 rgba(255, 255, 255, 0.45);
}

.back-arrow {
  margin-top: -6rpx;
  color: #ffffff;
  font-size: 54rpx;
  font-weight: 700;
  line-height: 1;
  text-shadow: 0 2rpx 4rpx rgba(0, 0, 0, 0.35);
}

.page-title {
  color: #ffffff;
  font-size: 40rpx;
  font-weight: 800;
  letter-spacing: 2rpx;
}

.progress-line {
  padding: 10rpx 0 24rpx;
  color: #f4fff7;
  font-size: 34rpx;
  font-weight: 800;
  text-align: center;
  letter-spacing: 1rpx;
}

.state-text {
  padding: 140rpx 0;
  color: #a9c0b0;
  font-size: 28rpx;
  text-align: center;
}

.gallery-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16rpx 14rpx;
}

.gallery-cell {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 236rpx;
  padding: 12rpx;
  box-sizing: border-box;
  border-radius: 12rpx;
  border: 2rpx solid rgba(231, 242, 234, 0.82);
  background: #13261a;
  overflow: hidden;

  &.selected {
    border-color: #8cff62;
    box-shadow: 0 0 18rpx rgba(126, 255, 96, 0.6), inset 0 0 18rpx rgba(126, 255, 96, 0.25);
  }
}

.gallery-img {
  width: 100%;
  height: 100%;
}

.gallery-fallback {
  color: #93ac9b;
  font-size: 60rpx;
  font-weight: 900;
}

.gallery-check {
  position: absolute;
  right: 10rpx;
  bottom: 10rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 42rpx;
  height: 42rpx;
  border-radius: 8rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.85);
  background: rgba(224, 228, 224, 0.9);
  box-sizing: border-box;

  &.checked {
    border-color: #e6ffdc;
    background: linear-gradient(180deg, #8ef25e 0%, #42b33d 100%);
    box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.35);
  }
}

.gallery-check-icon {
  color: #0b3510;
  font-size: 30rpx;
  font-weight: 900;
  line-height: 1;
}

.save-bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 18rpx 56rpx calc(env(safe-area-inset-bottom) + 26rpx);
  background: linear-gradient(180deg, rgba(7, 21, 13, 0), rgba(7, 21, 13, 0.97) 34%);
  box-sizing: border-box;
}

.save-btn {
  height: 92rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 14rpx;
  border: 4rpx solid #dbe6dd;
  background: linear-gradient(180deg, #63c84f 0%, #2f8b32 100%);
  box-shadow: 0 5rpx 0 #19521b, 0 10rpx 24rpx rgba(0, 0, 0, 0.45), inset 0 3rpx 0 rgba(255, 255, 255, 0.35);
  color: #ffffff;
  font-size: 34rpx;
  font-weight: 800;
  letter-spacing: 3rpx;

  &.disabled {
    border-color: #c9d1cb;
    background: linear-gradient(180deg, #858f88 0%, #59635c 100%);
    box-shadow: 0 5rpx 0 #343a35, 0 8rpx 18rpx rgba(0, 0, 0, 0.35), inset 0 3rpx 0 rgba(255, 255, 255, 0.22);
    opacity: 0.9;
  }
}
</style>
