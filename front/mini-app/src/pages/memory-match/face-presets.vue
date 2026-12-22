<template>
  <view class="face-presets-shell">
  <view v-if="pageMode === 'back'" class="face-presets-page">
    <view class="page-head">
      <view class="back-btn" @click="goBack">
        <text class="back-arrow">‹</text>
      </view>
      <text class="page-title">卡背预设</text>
    </view>

    <view v-if="backLoading" class="state-text">加载中...</view>
    <view v-else-if="backError" class="state-text">{{ backError }}</view>
    <view v-else-if="backPresets.length === 0" class="state-text">暂无卡背预设</view>
    <view v-else class="back-grid">
      <view
        v-for="preset in backPresets"
        :key="`back-preset-${preset.id}-${preset.isInuse ? 'on' : 'off'}`"
        class="back-tile"
        :class="{ selected: preset.isInuse }"
      >
        <view class="back-cover">
          <image
            v-if="preset.imageUrl || preset.backImageUrl"
            :src="preset.imageUrl || preset.backImageUrl"
            class="back-cover-img"
            mode="aspectFit"
          />
          <text v-else class="back-cover-fallback">?</text>
        </view>
        <text class="back-name">{{ preset.name }}</text>
        <view
          class="back-use-btn"
          :class="{ 'in-use': preset.isInuse }"
          @click.stop="!preset.isInuse && useBackPreset(preset.id)"
        >
          <text>{{ preset.isInuse ? '使用中' : '使用' }}</text>
        </view>
      </view>
    </view>

    <view class="bottom-actions back-actions">
      <view class="bottom-btn" @click="backRulesOpen = true">
        <text>卡背规则</text>
      </view>
    </view>

    <view v-if="backRulesOpen" class="sheet-mask" @click="backRulesOpen = false">
      <view class="sheet-panel" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">卡背规则</text>
          <text class="sheet-close" @click="backRulesOpen = false">×</text>
        </view>
        <scroll-view scroll-y class="rules-scroll">
          <text class="rules-text">{{ backRulesText }}</text>
        </scroll-view>
      </view>
    </view>
  </view>
  <view v-else-if="!manageMode" class="face-presets-page">
    <view class="page-head">
      <view class="back-btn" @click="goBack">
        <text class="back-arrow">‹</text>
      </view>
      <text class="page-title">卡面预设</text>
    </view>

    <view class="preset-grid">
      <view class="preset-tile add-tile" @click="openCreate">
        <view class="add-cover">
          <view class="add-circle"><text class="add-plus">+</text></view>
        </view>
        <text class="preset-name">新增卡组</text>
      </view>

      <view
        v-for="preset in orderedPresets"
        :key="`face-preset-${preset.presetId}-${preset.inUse ? 'on' : 'off'}`"
        class="preset-tile"
        :class="{ selected: preset.inUse }"
        @click="!preset.inUse && usePreset(preset.presetId)"
      >
        <view class="preset-cover">
          <image
            v-if="preset.coverImageUrl || preset.faces[0]?.imageUrl"
            :src="preset.coverImageUrl || preset.faces[0]!.imageUrl"
            class="preset-cover-img"
            mode="aspectFit"
          />
          <text v-else class="preset-cover-fallback">?</text>
        </view>
        <text class="preset-name">{{ preset.name }}</text>
        <view
          class="use-btn"
          :class="{ 'in-use': preset.inUse }"
          @click.stop="!preset.inUse && usePreset(preset.presetId)"
        >
          {{ preset.inUse ? '使用中' : '使用' }}
        </view>
      </view>
    </view>

    <view class="bottom-actions">
      <view class="bottom-btn" @click="openManage">
        <text>卡组管理</text>
      </view>
      <view class="bottom-btn" @click="rulesOpen = true">
        <text>卡组规则</text>
      </view>
    </view>

    <view v-if="rulesOpen" class="sheet-mask" @click="rulesOpen = false">
      <view class="sheet-panel" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">卡组规则</text>
          <text class="sheet-close" @click="rulesOpen = false">×</text>
        </view>
        <scroll-view scroll-y class="rules-scroll">
          <text class="rules-text">{{ rulesText }}</text>
        </scroll-view>
      </view>
    </view>
  </view>

  <view v-else class="face-manage-page">
    <view class="page-head">
      <view class="back-btn" @click="exitManage">
        <text class="back-arrow">‹</text>
      </view>
      <text class="page-title">卡组管理</text>
    </view>

    <view v-if="managePresets.length === 0" class="state-text">暂无可管理卡组</view>
    <view v-else class="fm-grid">
      <view
        v-for="preset in managePresets"
        :key="`fm-preset-${preset.presetId}-${preset.inUse ? 'on' : 'off'}`"
        class="fm-tile"
        :class="{ selected: preset.inUse }"
      >
        <view class="fm-cover">
          <image
            v-if="preset.coverImageUrl || preset.faces[0]?.imageUrl"
            :src="preset.coverImageUrl || preset.faces[0]!.imageUrl"
            class="fm-cover-img"
            mode="aspectFit"
          />
          <text v-else class="fm-cover-fallback">?</text>
        </view>
        <text class="fm-name">{{ preset.name }}</text>
        <view v-if="preset.isSystem" class="fm-status">
          <text>（系统卡组）</text>
        </view>
        <view v-else-if="preset.inUse" class="fm-status in-use">
          <text>使用中</text>
        </view>
        <view v-else class="delete-btn" @click.stop="deletePreset(preset)">
          <text>删除</text>
        </view>
      </view>
    </view>

    <view class="done-bar">
      <view class="done-btn" @click="exitManage">
        <text>完成管理</text>
      </view>
    </view>
  </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'

import * as memoryMatchApi from '@/services/memoryMatch'
import { goLogin, isUnauthorizedError, requireLogin } from '@/utils/auth'
import type {
  MemoryMatchBackPresetItem,
  MemoryMatchConfigResponse,
  MemoryMatchFaceGroup,
  MemoryMatchFaceItem,
} from '@/services/types'
import {
  getSelectedFacePresetId,
  setSelectedFacePresetId,
} from '@/utils/mmFacePresets'

interface PresetTile {
  presetId: number
  name: string
  coverImageUrl?: string
  faces: MemoryMatchFaceItem[]
  local: boolean
  systemFaceId?: number
  isSystem: boolean
  isSystemInuse: boolean
  isSelfInuse: boolean
  inUse: boolean
}

const configId = ref(1)
const pageMode = ref<'face' | 'back'>('face')
const config = ref<MemoryMatchConfigResponse | null>(null)
const serverGroups = ref<MemoryMatchFaceGroup[]>([])
const selectedId = ref(0)
const selectingId = ref(0)
const deletingId = ref(0)
const manageMode = ref(false)
const rulesOpen = ref(false)
const backPresets = ref<MemoryMatchBackPresetItem[]>([])
const backLoading = ref(true)
const backError = ref('')
const backSelectingId = ref(0)
const backRulesOpen = ref(false)
const backRulesText = `1. 每个卡背预设对应一张卡背图片，点击“使用”后即可应用到对对碰玩法。
2. 卡背仅改变牌背展示效果，不影响牌局概率、牌堆和结算规则。
3. 当前正在使用的卡背会显示“使用中”。`

const presets = computed<PresetTile[]>(() =>
  serverGroups.value.map((group) => ({
    presetId: Number(group.id),
    name: group.name,
    coverImageUrl: group.coverImageUrl,
    faces: (group.faces ?? []).map((face, index) => ({
      patternId: Number(face.patternId || index + 1),
      name: face.name || group.name,
      imageUrl: face.imageUrl,
    })),
    local: false,
    systemFaceId: group.systemFaceId,
    isSystem: Boolean(group.isSystem),
    isSystemInuse: Boolean(group.isSystemInuse),
    isSelfInuse: Boolean(group.isSelfInuse),
    inUse: Boolean(group.isSystemInuse || group.isSelfInuse),
  })),
)

const orderedPresets = computed<PresetTile[]>(() => {
  const all = presets.value
  const active = all.find((preset) => preset.inUse)
  if (!active) return all
  return [active, ...all.filter((preset) => preset.presetId !== active.presetId)]
})

const managePresets = computed<PresetTile[]>(() => [
  ...presets.value.filter((preset) => preset.isSystem),
  ...presets.value.filter((preset) => !preset.isSystem),
])

const rulesText = `1. 每个卡组需要从图库中勾选 9 张不同卡面，分别对应 9 种图案。
2. 保存后的卡组会出现在“卡面预设”列表中，点击“使用”即可应用到本玩法。
3. 卡组仅改变牌面、吉祥卡等展示图片，不影响牌局概率、牌堆和结算规则。
4. 自建卡组可在“卡组管理”中删除；删除当前使用的卡组后会自动恢复默认卡组。`

function goBack() {
  uni.navigateBack({
    delta: 1,
    fail: () => uni.reLaunch({ url: `/pages/memory-match/index?configId=${configId.value}` }),
  })
}

function refreshSelection() {
  const all = presets.value
  const active = all.find((preset) => preset.inUse)
  if (active) {
    selectedId.value = active.presetId
    setSelectedFacePresetId(configId.value, active.presetId)
    return
  }
  const appId = Number(config.value?.appearance.facePresetId || 0)
  if (appId > 0 && all.some((preset) => preset.presetId === appId)) {
    selectedId.value = appId
    setSelectedFacePresetId(configId.value, appId)
    return
  }
  const stored = Number(getSelectedFacePresetId(configId.value))
  if (stored > 0 && all.some((preset) => preset.presetId === stored)) {
    selectedId.value = stored
    return
  }
  const defaultId = Number(config.value?.config.defaultFacePresetId || 0)
  selectedId.value =
    all.find((preset) => preset.presetId === defaultId)?.presetId ?? all[0]?.presetId ?? 0
}

async function loadPage() {
  if (!requireLogin()) return
  try {
    const [cfg, groupsReply] = await Promise.all([
      memoryMatchApi.getMemoryMatchConfig(configId.value),
      memoryMatchApi.listMemoryMatchFaceGroups(),
    ])
    config.value = cfg
    serverGroups.value = groupsReply.items ?? []
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin()
      return
    }
    uni.showToast({ title: (err as Error).message || '卡面预设加载失败', icon: 'none' })
  } finally {
    refreshSelection()
  }
}

async function usePreset(presetId: number) {
  if (!presets.value.some((preset) => preset.presetId === presetId)) return
  if (selectingId.value) return
  selectingId.value = presetId
  try {
    await memoryMatchApi.useMemoryMatchFacePreset(presetId)
    selectedId.value = presetId
    setSelectedFacePresetId(configId.value, presetId)
    for (const group of serverGroups.value) {
      const same = Number(group.id) === presetId
      if (group.isSystem) {
        group.isSystemInuse = same
      } else {
        group.isSelfInuse = same
      }
    }
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin()
      return
    }
    uni.showToast({ title: (err as Error).message || '设置失败', icon: 'none' })
  } finally {
    selectingId.value = 0
  }
}

function openCreate() {
  uni.navigateTo({ url: `/pages/memory-match/face-preset-create?configId=${configId.value}` })
}

function openManage() {
  manageMode.value = true
}

function exitManage() {
  manageMode.value = false
}

function canDeletePreset(preset: PresetTile): boolean {
  return !preset.isSystem && !preset.inUse
}

function deletePreset(preset: PresetTile) {
  if (!canDeletePreset(preset) || deletingId.value) return
  uni.showModal({
    title: '删除卡组',
    content: `确定删除“${preset.name}”吗？`,
    confirmText: '删除',
    confirmColor: '#e25432',
    success: (res) => {
      if (!res.confirm) return
      deletingId.value = preset.presetId
      void memoryMatchApi
        .deleteMemoryMatchFacePreset(preset.presetId)
        .then(() => {
          serverGroups.value = serverGroups.value.filter((group) => Number(group.id) !== preset.presetId)
          uni.showToast({ title: '已删除', icon: 'none' })
        })
        .catch((err) => {
          if (isUnauthorizedError(err)) {
            goLogin()
            return
          }
          uni.showToast({ title: (err as Error).message || '删除失败', icon: 'none' })
        })
        .finally(() => {
          deletingId.value = 0
        })
    },
  })
}

async function loadBackPresets() {
  if (!requireLogin()) return
  backLoading.value = true
  backError.value = ''
  try {
    const reply = await memoryMatchApi.listMemoryMatchBackPresets()
    backPresets.value = reply.items ?? []
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin()
      return
    }
    backError.value = (err as Error).message || '加载失败'
  } finally {
    backLoading.value = false
  }
}

async function useBackPreset(backId: number) {
  if (backSelectingId.value) return
  backSelectingId.value = backId
  try {
    await memoryMatchApi.useMemoryMatchBackPreset(backId)
    for (const preset of backPresets.value) {
      preset.isInuse = preset.id === backId
    }
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin()
      return
    }
    uni.showToast({ title: (err as Error).message || '设置失败', icon: 'none' })
  } finally {
    backSelectingId.value = 0
  }
}

onLoad((query?: Record<string, string | undefined>) => {
  if (query?.mode === 'back') pageMode.value = 'back'
  const id = Number(query?.configId)
  if (Number.isFinite(id) && id > 0) configId.value = id
})

onShow(() => {
  if (pageMode.value === 'back') {
    void loadBackPresets()
  } else {
    void loadPage()
  }
})
</script>

<style scoped lang="scss">
.face-presets-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding: calc(env(safe-area-inset-top) + 34rpx) 26rpx calc(env(safe-area-inset-bottom) + 190rpx);
  background: linear-gradient(180deg, #0d2819 0%, #0a1d13 55%, #07150d 100%);
  color: #f2fff5;
}

.page-head {
  display: flex;
  align-items: center;
  gap: 22rpx;
  padding: 0 4rpx 30rpx;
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

.preset-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16rpx 14rpx;
}

.preset-tile {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  min-height: 330rpx;
  padding: 16rpx 12rpx 14rpx;
  border-radius: 14rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.08);
  background: linear-gradient(180deg, rgba(37, 59, 44, 0.94), rgba(18, 33, 24, 0.96));
  box-shadow: inset 0 0 24rpx rgba(0, 0, 0, 0.28);
  box-sizing: border-box;

  &.selected {
    border-color: #7bff68;
    box-shadow: 0 0 22rpx rgba(123, 255, 104, 0.48), inset 0 0 24rpx rgba(123, 255, 104, 0.2);
    cursor: default;
  }
}

.preset-cover,
.add-cover {
  position: relative;
  width: 100%;
  height: 196rpx;
  border-radius: 12rpx;
  overflow: hidden;
  background: #16251b;
  display: flex;
  align-items: center;
  justify-content: center;
}

.preset-cover-img,
.manage-cover-img {
  width: 100%;
  height: 100%;
}

.preset-cover-fallback {
  color: #9bb4a3;
  font-size: 60rpx;
  font-weight: 900;
}

.add-tile {
  cursor: pointer;
}

.add-cover {
  background: #14271a;
}

.add-circle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 126rpx;
  height: 126rpx;
  border-radius: 50%;
  background: #8c9790;
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.35);
}

.add-plus {
  color: #f4f6f2;
  font-size: 98rpx;
  font-weight: 300;
  line-height: 1;
  margin-top: -8rpx;
}

.preset-name {
  margin-top: 16rpx;
  max-width: 100%;
  overflow: hidden;
  color: #e8f7ec;
  font-size: 26rpx;
  font-weight: 700;
  line-height: 1.35;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.use-btn {
  margin-top: 14rpx;
  min-width: 150rpx;
  padding: 10rpx 24rpx;
  border-radius: 14rpx;
  border: 2rpx solid rgba(207, 255, 183, 0.55);
  background: linear-gradient(180deg, #79dc4b 0%, #3d9a37 100%);
  box-shadow: 0 4rpx 0 rgba(22, 73, 20, 0.85), inset 0 2rpx 0 rgba(255, 255, 255, 0.35);
  color: #ffffff;
  font-size: 26rpx;
  font-weight: 800;
  text-align: center;

  &.in-use {
    border-color: rgba(210, 220, 214, 0.35);
    background: linear-gradient(180deg, #6b716d 0%, #4a504c 100%);
    box-shadow: 0 4rpx 0 rgba(25, 30, 26, 0.75), inset 0 2rpx 0 rgba(255, 255, 255, 0.18);
    color: #d9e0db;
    pointer-events: none;
    cursor: default;
  }
}

.bottom-actions {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  justify-content: space-between;
  gap: 26rpx;
  padding: 20rpx 34rpx calc(env(safe-area-inset-bottom) + 28rpx);
  background: linear-gradient(180deg, rgba(7, 21, 13, 0), rgba(7, 21, 13, 0.96) 36%);
  box-sizing: border-box;
}

.bottom-btn {
  flex: 1;
  height: 86rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 14rpx;
  border: 3rpx solid rgba(218, 235, 222, 0.75);
  background: linear-gradient(180deg, #55b545 0%, #2c7e2d 100%);
  box-shadow: 0 5rpx 0 rgba(16, 58, 18, 0.9), inset 0 3rpx 0 rgba(255, 255, 255, 0.35);
  color: #ffffff;
  font-size: 32rpx;
  font-weight: 800;
  letter-spacing: 2rpx;
}

.sheet-mask {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  background: rgba(0, 0, 0, 0.62);
}

.sheet-panel {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-height: 74vh;
  padding: 26rpx 26rpx 30rpx;
  border-radius: 22rpx;
  border: 2rpx solid rgba(126, 214, 109, 0.45);
  background: linear-gradient(180deg, #123221 0%, #091b11 100%);
  box-sizing: border-box;
}

.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 18rpx;
}

.sheet-title {
  color: #ffffff;
  font-size: 34rpx;
  font-weight: 800;
}

.sheet-close {
  color: #d8e8dc;
  font-size: 44rpx;
  line-height: 1;
  padding: 0 8rpx;
}

.sheet-empty {
  padding: 60rpx 0;
  color: #93aa9b;
  font-size: 28rpx;
  text-align: center;
}

.manage-list {
  max-height: 56vh;
  overflow-y: auto;
}

.manage-row {
  display: flex;
  align-items: center;
  gap: 18rpx;
  padding: 16rpx 0;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.08);
}

.manage-cover {
  width: 88rpx;
  height: 88rpx;
  border-radius: 10rpx;
  overflow: hidden;
  background: #182d20;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.manage-name {
  flex: 1;
  color: #eaffef;
  font-size: 28rpx;
  font-weight: 700;
}

.manage-delete {
  padding: 10rpx 24rpx;
  border-radius: 10rpx;
  border: 1rpx solid rgba(255, 170, 170, 0.55);
  background: rgba(120, 35, 35, 0.62);
  color: #ffd7d7;
  font-size: 24rpx;
}

.rules-scroll {
  height: 46vh;
}

.rules-text {
  display: block;
  color: #d6e7da;
  font-size: 27rpx;
  line-height: 1.9;
  white-space: pre-wrap;
}
.back-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18rpx 14rpx;
}

.back-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16rpx 12rpx 16rpx;
  border-radius: 16rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.08);
  background: linear-gradient(180deg, rgba(35, 48, 41, 0.96), rgba(24, 34, 29, 0.98));
  box-shadow: inset 0 0 20rpx rgba(0, 0, 0, 0.22);
  box-sizing: border-box;

  &.selected {
    border-color: #7bff68;
    box-shadow: 0 0 20rpx rgba(123, 255, 104, 0.48), inset 0 0 20rpx rgba(123, 255, 104, 0.16);
  }
}

.back-cover {
  position: relative;
  width: 100%;
  height: 190rpx;
  border-radius: 10rpx;
  overflow: hidden;
  background: #14231a;
  display: flex;
  align-items: center;
  justify-content: center;
}

.back-cover-img {
  width: 100%;
  height: 100%;
}

.back-cover-fallback {
  color: #9bb4a3;
  font-size: 60rpx;
  font-weight: 900;
}

.back-name {
  margin-top: 14rpx;
  max-width: 100%;
  overflow: hidden;
  color: #e8f7ec;
  font-size: 26rpx;
  font-weight: 700;
  line-height: 1.35;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.back-use-btn {
  margin-top: 14rpx;
  min-width: 170rpx;
  padding: 12rpx 24rpx;
  border-radius: 14rpx;
  border: 2rpx solid rgba(207, 255, 183, 0.55);
  background: linear-gradient(180deg, #79dc4b 0%, #3d9a37 100%);
  box-shadow: 0 4rpx 0 rgba(22, 73, 20, 0.85), inset 0 2rpx 0 rgba(255, 255, 255, 0.35);
  color: #ffffff;
  font-size: 28rpx;
  font-weight: 800;
  text-align: center;

  &.in-use {
    border-color: rgba(210, 220, 214, 0.35);
    background: linear-gradient(180deg, #6b716d 0%, #4a504c 100%);
    box-shadow: 0 4rpx 0 rgba(25, 30, 26, 0.75), inset 0 2rpx 0 rgba(255, 255, 255, 0.18);
    color: #d9e0db;
    pointer-events: none;
    cursor: default;
  }
}

.back-actions {
  justify-content: center;
}

.back-actions .bottom-btn {
  flex: 0 0 440rpx;
}

.face-presets-shell {
  min-height: 100vh;
  background: #07150d;
}

.face-manage-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding: calc(env(safe-area-inset-top) + 34rpx) 26rpx calc(env(safe-area-inset-bottom) + 190rpx);
  background: linear-gradient(180deg, #0d2819 0%, #0a1d13 55%, #07150d 100%);
  color: #f2fff5;
}

.state-text {
  padding: 160rpx 0;
  color: #a9c0b0;
  font-size: 28rpx;
  text-align: center;
}

.face-manage-page .page-head {
  padding-bottom: 34rpx;
}

.fm-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18rpx 14rpx;
}

.fm-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16rpx 12rpx 14rpx;
  border-radius: 16rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.08);
  background: linear-gradient(180deg, rgba(35, 48, 41, 0.96), rgba(24, 34, 29, 0.98));
  box-shadow: inset 0 0 20rpx rgba(0, 0, 0, 0.22);
  box-sizing: border-box;

  &.selected {
    border-color: #8fbe63;
    box-shadow: 0 0 18rpx rgba(143, 190, 99, 0.42), inset 0 0 20rpx rgba(143, 190, 99, 0.16);
  }
}

.fm-cover {
  position: relative;
  width: 100%;
  height: 190rpx;
  border-radius: 12rpx;
  overflow: hidden;
  background: #14231a;
  display: flex;
  align-items: center;
  justify-content: center;
}

.fm-cover-img {
  width: 100%;
  height: 100%;
}

.fm-cover-fallback {
  color: #9bb4a3;
  font-size: 60rpx;
  font-weight: 900;
}

.fm-name {
  margin-top: 14rpx;
  max-width: 100%;
  overflow: hidden;
  color: #e8f7ec;
  font-size: 26rpx;
  font-weight: 700;
  line-height: 1.35;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.fm-status {
  margin-top: 14rpx;
  padding: 10rpx 0;
  color: #a6d88a;
  font-size: 24rpx;
  font-weight: 600;
  line-height: 1.35;
  text-align: center;
}

.delete-btn {
  margin-top: 14rpx;
  width: 86%;
  padding: 10rpx 0;
  border-radius: 14rpx;
  border: 2rpx solid rgba(255, 190, 174, 0.55);
  background: linear-gradient(180deg, #ef6a43 0%, #c94224 100%);
  box-shadow: 0 4rpx 0 rgba(107, 28, 13, 0.85), inset 0 2rpx 0 rgba(255, 255, 255, 0.28);
  color: #ffffff;
  font-size: 26rpx;
  font-weight: 800;
  text-align: center;
}

.done-bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  justify-content: center;
  padding: 22rpx 34rpx calc(env(safe-area-inset-bottom) + 28rpx);
  background: linear-gradient(180deg, rgba(7, 21, 13, 0), rgba(7, 21, 13, 0.96) 36%);
  box-sizing: border-box;
}

.done-btn {
  width: 440rpx;
  height: 88rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16rpx;
  border: 4rpx solid rgba(190, 235, 168, 0.75);
  background: linear-gradient(180deg, #63c945 0%, #2f8c2d 100%);
  box-shadow: 0 5rpx 0 rgba(16, 58, 18, 0.9), inset 0 3rpx 0 rgba(255, 255, 255, 0.32);
  color: #ffffff;
  font-size: 32rpx;
  font-weight: 800;
  letter-spacing: 2rpx;
}
</style>
