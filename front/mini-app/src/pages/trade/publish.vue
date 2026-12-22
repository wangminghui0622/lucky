<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'

import TradeRulesModal from '@/components/TradeRulesModal.vue'
import * as tradeApi from '@/services/trade'
import type { TradeAssetItem } from '@/services/trade'
import { goLogin, hasToken, isUnauthorizedError } from '@/utils/auth'
import { randomUUID } from '@/utils/id'
import { getWindowInfoCompat } from '@/utils/system'

type PickerTab = 'all' | 'spot' | 'ship'
type TradeListingType = 1 | 2 | 3 | 4

interface TradeGroup {
  key: string
  skuId: string
  itemIds: string[]
  itemName: string
  imageUrl: string
  quantity: number
}

const sys = getWindowInfoCompat()
const statusBarHeight = ref(sys.statusBarHeight || 0)

const assets = ref<TradeAssetItem[]>([])
const selectedQty = ref<Record<string, number>>({})
const draftQty = ref<Record<string, number>>({})
const pickerOpen = ref(false)
const pickerTab = ref<PickerTab>('all')
const rulesOpen = ref(false)
const assetsLoading = ref(false)
const submitting = ref(false)
const price = ref('')
const description = ref('')
const requestId = ref('')
const listingType = ref<TradeListingType>(1)
const tradeConfig = ref({ bidMinBps: 7500, bidMaxBps: 12500 })

const listingTypeOptions: Array<{ value: TradeListingType; label: string; desc: string }> = [
  { value: 1, label: '一口价', desc: '按标价出价' },
  { value: 2, label: '可议价', desc: '按比例出价' },
  { value: 3, label: '以物易物', desc: '仅赏品交换' },
  { value: 4, label: '混合', desc: '现金或换物' },
]

const pickerTabs: Array<{ key: PickerTab; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'spot', label: '现货' },
  { key: 'ship', label: '仅发货' },
]

function formatBps(bps: number): string {
  const value = Number(bps || 0) / 100
  return Number.isInteger(value) ? String(value) : String(Number(value.toFixed(2)))
}

const bidPercentText = computed(
  () => `${formatBps(tradeConfig.value.bidMinBps)}%–${formatBps(tradeConfig.value.bidMaxBps)}%`,
)
const needsPrice = computed(() => Number(listingType.value) !== 3)
const allowsBarter = computed(() => Number(listingType.value) === 3 || Number(listingType.value) === 4)
const priceLabel = computed(() => {
  if (Number(listingType.value) === 1) return '设置一口价'
  if (Number(listingType.value) === 2) return '设置要价'
  return '设置现金要价'
})
const priceTip = computed(() => {
  if (Number(listingType.value) === 1) return '一口价为整单总价，非单价'
  if (Number(listingType.value) === 2) return `买家现金出价需在要价的 ${bidPercentText.value} 之间，非单价`
  return `现金部分需在要价的 ${bidPercentText.value} 之间，也可仅以赏品交换`
})

const groups = computed<TradeGroup[]>(() => {
  const map = new Map<string, TradeGroup>()
  for (const item of assets.value) {
    const skuId = String(item.skuId ?? '')
    const itemName = item.name || '赏品'
    const imageUrl = item.imageUrl || ''
    const key = skuId ? `sku:${skuId}` : `${itemName}|${imageUrl}`
    const assetId = String(item.assetId)
    const existing = map.get(key)
    if (existing) {
      existing.itemIds.push(assetId)
      existing.quantity += 1
      continue
    }
    map.set(key, {
      key,
      skuId,
      itemIds: [assetId],
      itemName,
      imageUrl,
      quantity: 1,
    })
  }
  return Array.from(map.values())
})

const selectedEntries = computed(() => {
  const out: Array<{ group: TradeGroup; count: number }> = []
  for (const group of groups.value) {
    const count = selectedQty.value[group.key] ?? 0
    if (count > 0) {
      out.push({ group, count: Math.min(count, group.quantity) })
    }
  }
  return out
})

const selectedTotal = computed(() => selectedEntries.value.reduce((sum, entry) => sum + entry.count, 0))

const selectedIds = computed(() => {
  const ids: string[] = []
  for (const entry of selectedEntries.value) {
    ids.push(...entry.group.itemIds.slice(0, entry.count))
  }
  return ids
})

const pickerGroups = computed(() => groups.value)

const pickerTotalQty = computed(() => pickerGroups.value.reduce((sum, group) => sum + group.quantity, 0))

const pickerPickedTotal = computed(() => {
  let total = 0
  for (const group of groups.value) {
    const count = draftQty.value[group.key] ?? 0
    if (count > 0) total += Math.min(count, group.quantity)
  }
  return total
})

function goBack() {
  uni.navigateBack({
    fail: () => uni.reLaunch({ url: '/pages/trade/index' }),
  })
}

function pruneSelection() {
  const next: Record<string, number> = {}
  for (const group of groups.value) {
    const count = selectedQty.value[group.key] ?? 0
    if (count > 0) next[group.key] = Math.min(count, group.quantity)
  }
  selectedQty.value = next
}

async function loadAssets() {
  assetsLoading.value = true
  try {
    const reply = await tradeApi.listTradeAssets()
    assets.value = reply.items ?? []
    pruneSelection()
    const preselect = tradeApi.consumeTradePreselect()
    if (preselect.length) {
      const available = new Map(assets.value.map((item) => [String(item.assetId), item]))
      const counted: Record<string, number> = {}
      let validCount = 0
      for (const id of preselect) {
        const item = available.get(String(id))
        if (!item) continue
        const skuId = String(item.skuId ?? '')
        const itemName = item.name || '赏品'
        const imageUrl = item.imageUrl || ''
        const key = skuId ? `sku:${skuId}` : `${itemName}|${imageUrl}`
        const group = groups.value.find((entry) => entry.key === key)
        if (!group) continue
        const current = counted[group.key] ?? 0
        if (current >= group.quantity) continue
        counted[group.key] = current + 1
        validCount += 1
      }
      if (validCount > 0) {
        const merged = { ...selectedQty.value }
        for (const [key, count] of Object.entries(counted)) {
          const group = groups.value.find((entry) => entry.key === key)
          merged[key] = Math.min((merged[key] ?? 0) + count, group?.quantity ?? count)
        }
        selectedQty.value = merged
      } else {
        uni.showToast({ title: '所选赏品暂不可交易', icon: 'none' })
      }
    }
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin('/pages/trade/publish')
      return
    }
    uni.showToast({ title: (err as Error).message || '赏品加载失败', icon: 'none' })
  } finally {
    assetsLoading.value = false
  }
}

function openPicker() {
  draftQty.value = { ...selectedQty.value }
  pickerTab.value = 'all'
  pickerOpen.value = true
}

function closePicker() {
  pickerOpen.value = false
}

function confirmPicker() {
  const next: Record<string, number> = {}
  for (const group of groups.value) {
    const count = draftQty.value[group.key] ?? 0
    if (count > 0) next[group.key] = Math.min(count, group.quantity)
  }
  selectedQty.value = next
  pickerOpen.value = false
}

function incDraft(group: TradeGroup) {
  const current = draftQty.value[group.key] ?? 0
  if (current >= group.quantity) return
  draftQty.value = { ...draftQty.value, [group.key]: current + 1 }
}

function decDraft(group: TradeGroup) {
  const current = draftQty.value[group.key] ?? 0
  if (current <= 0) return
  const next = { ...draftQty.value }
  if (current <= 1) {
    delete next[group.key]
  } else {
    next[group.key] = current - 1
  }
  draftQty.value = next
}

function removeSelected(key: string) {
  const next = { ...selectedQty.value }
  delete next[key]
  selectedQty.value = next
}

function showPriceTip() {
  uni.showToast({ title: priceTip.value, icon: 'none' })
}

function pickListingType(next: TradeListingType) {
  if (listingType.value === next) return
  listingType.value = next
  requestId.value = ''
  if (next === 3) price.value = ''
}

async function loadTradeConfig() {
  try {
    const cfg = await tradeApi.getTradeConfig()
    if (cfg && Number(cfg.bidMinBps) > 0 && Number(cfg.bidMaxBps) >= Number(cfg.bidMinBps)) {
      tradeConfig.value = { bidMinBps: Number(cfg.bidMinBps), bidMaxBps: Number(cfg.bidMaxBps) }
    }
  } catch {
    // 配置接口失败时保留默认 75%–125%
  }
}

async function submit() {
  if (submitting.value) return
  if (!hasToken()) {
    goLogin('/pages/trade/publish')
    return
  }
  if (!selectedIds.value.length) {
    uni.showToast({ title: '请选择交易赏品', icon: 'none' })
    return
  }
  const type = Number(listingType.value) as TradeListingType
  let priceFen = 0
  if (type !== 3) {
    const amount = Number(String(price.value || '').trim())
    if (!Number.isFinite(amount) || amount <= 0) {
      uni.showToast({ title: type === 1 ? '请输入正确的一口价' : '请输入正确的要价', icon: 'none' })
      return
    }
    priceFen = Math.round(amount * 100)
    if (priceFen <= 0) {
      uni.showToast({ title: type === 1 ? '请输入正确的一口价' : '请输入正确的要价', icon: 'none' })
      return
    }
  }
  if (description.value.length > 50) {
    uni.showToast({ title: '留言最多50个字', icon: 'none' })
    return
  }
  if (!requestId.value) requestId.value = randomUUID()
  submitting.value = true
  try {
    await tradeApi.createTradeListing({
      assetIds: selectedIds.value,
      type,
      allowBarter: allowsBarter.value,
      priceFen,
      description: description.value.trim(),
      requestId: requestId.value,
    })
    requestId.value = ''
    uni.showToast({ title: '发布成功', icon: 'success' })
    setTimeout(() => {
      goBack()
    }, 500)
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin('/pages/trade/publish')
      return
    }
    uni.showToast({ title: (err as Error).message || '发布失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

onShow(() => {
  if (!hasToken()) {
    goLogin('/pages/trade/publish')
    return
  }
  void loadTradeConfig()
  void loadAssets()
})
</script>

<template>
  <view class="publish-page">
    <view class="publish-top" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="top-back" @click="goBack">
        <uni-icons type="left" size="22" color="#f4f6f2" />
        <text>返回</text>
      </view>
      <view class="top-rules" @click="rulesOpen = true">
        <text>交易须知</text>
        <view class="rules-tip">!</view>
      </view>
    </view>

    <view class="publish-card">
      <view class="section-head">
        <view class="section-title">
          <text class="required">*</text>
          <text>交易赏品</text>
        </view>
        <view class="asset-count">
          赏品共{{ assets.length }}个，已选<span>{{ selectedTotal }}</span>个
        </view>
      </view>

      <view class="selected-grid">
        <view
          v-for="entry in selectedEntries"
          :key="entry.group.key"
          class="selected-tile"
          @click="openPicker"
        >
          <image v-if="entry.group.imageUrl" class="tile-image" :src="entry.group.imageUrl" mode="aspectFill" />
          <text v-else class="tile-fallback">{{ (entry.group.itemName || '赏').slice(0, 1) }}</text>
          <view class="tile-qty">x{{ entry.count }}</view>
          <view class="tile-remove" @click.stop="removeSelected(entry.group.key)">×</view>
        </view>
        <view class="add-tile" @click="openPicker">
          <text class="add-plus">+</text>
        </view>
      </view>

      <view class="field-block">
        <text class="field-title">交易类型</text>
        <view class="type-grid">
          <view
            v-for="option in listingTypeOptions"
            :key="option.value"
            class="type-option"
            :class="{ active: listingType === option.value }"
            @click="pickListingType(option.value)"
          >
            <text class="type-name">{{ option.label }}</text>
            <text class="type-desc">{{ option.desc }}</text>
          </view>
        </view>
      </view>

      <view v-if="needsPrice" class="field-block">
        <text class="field-title">{{ priceLabel }}</text>
        <view class="price-input-wrap">
          <text class="price-symbol">¥</text>
          <input
            v-model="price"
            class="price-input"
            type="digit"
            placeholder="请输入金额"
            placeholder-class="input-placeholder"
          />
          <view class="info-dot" @click="showPriceTip">i</view>
        </view>
        <text class="type-hint">
          {{ listingType === 1 ? '买家需按此价格直接出价' : `买家现金出价范围为要价的 ${bidPercentText}` }}
        </text>
      </view>
      <view v-else class="field-block">
        <view class="barter-hint">
          <text class="barter-hint-title">以物易物</text>
          <text class="barter-hint-text">买家需选择吉仓中的赏品进行交换，无需设置价格；发布后赏品会被锁定，取消或过期自动释放。</text>
        </view>
      </view>

      <view class="field-block">
        <text class="field-title">留言</text>
        <view class="textarea-wrap">
          <textarea
            v-model="description"
            class="desc-input"
            maxlength="50"
            placeholder="请输入留言（最大长度50字）"
            placeholder-class="input-placeholder"
          />
        </view>
      </view>

      <text class="warning-text">
        请注意！发布钓鱼、欺诈、广告等违规信息将封禁交易！所有出价物品为总价，非单价！
      </text>
    </view>

    <view class="publish-footer">
      <view class="publish-btn" :class="{ disabled: submitting }" @click="submit">
        {{ submitting ? '发布中...' : '发布交易' }}
      </view>
    </view>

    <view v-if="pickerOpen" class="sheet-mask" @click="closePicker">
      <view class="sheet-panel picker-sheet" @click.stop>
        <view class="picker-tabs">
          <view
            v-for="tab in pickerTabs"
            :key="tab.key"
            class="picker-tab"
            :class="{ active: pickerTab === tab.key }"
            @click="pickerTab = tab.key"
          >
            {{ tab.label }}
          </view>
        </view>

        <view class="picker-stats">
          <text class="stats-left">赏品共{{ pickerTotalQty }}个</text>
          <view class="stats-right">
            <view class="stats-check">✓</view>
            <text>已选{{ pickerPickedTotal }}个</text>
          </view>
        </view>

        <scroll-view scroll-y class="picker-scroll" :show-scrollbar="false">
          <view v-if="assetsLoading" class="picker-state">加载中...</view>
          <view v-else-if="!pickerGroups.length" class="picker-state">暂无可交易的赏品</view>
          <view v-else class="picker-grid">
            <view v-for="group in pickerGroups" :key="group.key" class="picker-item">
              <view class="picker-art-wrap" :class="{ picked: (draftQty[group.key] || 0) > 0 }">
                <image v-if="group.imageUrl" class="tile-image" :src="group.imageUrl" mode="aspectFill" />
                <text v-else class="tile-fallback">{{ (group.itemName || '赏').slice(0, 1) }}</text>
                <view class="picker-qty-bar">共{{ group.quantity }}个</view>
              </view>
              <text class="picker-name">{{ group.itemName }}</text>
              <view class="stepper">
                <view
                  class="step-btn"
                  :class="{ muted: (draftQty[group.key] || 0) <= 0 }"
                  @click="decDraft(group)"
                >−</view>
                <text class="step-num">{{ draftQty[group.key] || 0 }}</text>
                <view
                  class="step-btn"
                  :class="{ muted: (draftQty[group.key] || 0) >= group.quantity }"
                  @click="incDraft(group)"
                >+</view>
              </view>
            </view>
          </view>
        </scroll-view>

        <view class="picker-footer">
          <view class="cancel-btn" @click="closePicker">取消</view>
          <view class="confirm-btn" @click="confirmPicker">确认</view>
        </view>
      </view>
    </view>

    <TradeRulesModal v-model:open="rulesOpen" />
  </view>
</template>

<style scoped lang="scss">
.publish-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(170rpx + env(safe-area-inset-bottom));
  background: #050706;
  color: #f3f5f1;
}

.publish-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-left: 24rpx;
  padding-right: 24rpx;
  padding-bottom: 20rpx;
}

.top-back {
  display: flex;
  align-items: center;
  gap: 8rpx;
  height: 68rpx;
  color: #f4f6f2;
  font-size: 32rpx;
  font-weight: 600;
}

.top-rules {
  display: flex;
  align-items: center;
  gap: 8rpx;
  height: 54rpx;
  padding: 0 20rpx;
  border-radius: 28rpx;
  background: #2a2d2b;
  color: #eef1eb;
  font-size: 24rpx;
}

.rules-tip {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 26rpx;
  height: 26rpx;
  border-radius: 50%;
  background: #f2f4ef;
  color: #1c1f1d;
  font-size: 18rpx;
  font-weight: 800;
}

.publish-card {
  margin: 0 18rpx;
  padding: 30rpx 24rpx 34rpx;
  border-radius: 28rpx;
  background: #151815;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8rpx;
  color: #f5f7f3;
  font-size: 30rpx;
  font-weight: 700;
}

.required {
  color: #ff4b3e;
  font-size: 30rpx;
}

.asset-count {
  height: 50rpx;
  line-height: 50rpx;
  padding: 0 18rpx;
  border-radius: 12rpx;
  background: #242824;
  color: #f0b64d;
  font-size: 23rpx;
  white-space: nowrap;

  span {
    color: #a4e83a;
    font-weight: 700;
  }
}

.selected-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-top: 26rpx;
}

.selected-tile,
.add-tile {
  position: relative;
  width: 150rpx;
  height: 150rpx;
  flex: 0 0 150rpx;
  border-radius: 14rpx;
  overflow: hidden;
  background: #232724;
  border: 1rpx solid rgba(255, 255, 255, 0.06);
  box-sizing: border-box;
}

.add-tile {
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.add-plus {
  color: #d7dbd4;
  font-size: 70rpx;
  font-weight: 300;
  line-height: 1;
}

.tile-image {
  width: 100%;
  height: 100%;
}

.tile-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  color: #8d958b;
  font-size: 44rpx;
  font-weight: 700;
}

.tile-qty {
  position: absolute;
  right: 8rpx;
  bottom: 6rpx;
  padding: 0 10rpx;
  height: 32rpx;
  line-height: 32rpx;
  border-radius: 16rpx;
  background: rgba(0, 0, 0, 0.62);
  color: #fff;
  font-size: 20rpx;
  font-weight: 600;
}

.tile-remove {
  position: absolute;
  top: 0;
  right: 0;
  width: 38rpx;
  height: 38rpx;
  line-height: 34rpx;
  text-align: center;
  background: rgba(0, 0, 0, 0.62);
  color: #fff;
  font-size: 28rpx;
  border-bottom-left-radius: 12rpx;
}

.field-block {
  margin-top: 36rpx;
}

.field-title {
  display: block;
  margin-bottom: 18rpx;
  color: #f5f7f3;
  font-size: 30rpx;
  font-weight: 700;
}

.type-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12rpx;
}

.type-option {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
  padding: 20rpx 6rpx;
  border-radius: 16rpx;
  background: #222624;
  border: 2rpx solid transparent;
  box-sizing: border-box;
}

.type-option.active {
  background: rgba(158, 240, 26, 0.12);
  border-color: #9ef01a;
}

.type-name {
  color: #f2f5ef;
  font-size: 25rpx;
  font-weight: 700;
}

.type-option.active .type-name {
  color: #b9ff37;
}

.type-desc {
  color: #7f877d;
  font-size: 19rpx;
  white-space: nowrap;
}

.type-hint {
  display: block;
  margin-top: 14rpx;
  color: #8f978c;
  font-size: 22rpx;
  line-height: 1.5;
}

.barter-hint {
  padding: 22rpx;
  border-radius: 16rpx;
  background: #222624;
  border: 1rpx solid rgba(158, 240, 26, 0.24);
}

.barter-hint-title {
  display: block;
  color: #b9ff37;
  font-size: 26rpx;
  font-weight: 700;
}

.barter-hint-text {
  display: block;
  margin-top: 10rpx;
  color: #9aa298;
  font-size: 23rpx;
  line-height: 1.6;
}

.price-input-wrap {
  display: flex;
  align-items: center;
  gap: 12rpx;
  width: 70%;
  height: 82rpx;
  padding: 0 22rpx;
  border-radius: 18rpx;
  background: #252925;
}

.price-symbol {
  color: #e9ece7;
  font-size: 34rpx;
  font-weight: 700;
}

.price-input {
  flex: 1;
  height: 82rpx;
  color: #f4f7f2;
  font-size: 30rpx;
}

.input-placeholder {
  color: #6e756c;
}

.info-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40rpx;
  height: 40rpx;
  border-radius: 50%;
  background: #60665e;
  color: #202320;
  font-size: 24rpx;
  font-weight: 800;
  font-style: italic;
}

.textarea-wrap {
  padding: 22rpx;
  border-radius: 18rpx;
  background: #252925;
}

.desc-input {
  width: 100%;
  height: 170rpx;
  color: #f4f7f2;
  font-size: 28rpx;
  line-height: 1.6;
}

.warning-text {
  display: block;
  margin-top: 24rpx;
  color: #c84c37;
  font-size: 24rpx;
  line-height: 1.6;
}

.publish-footer {
  position: fixed;
  left: 0;
  right: 0;
  bottom: calc(30rpx + env(safe-area-inset-bottom));
  z-index: 30;
  display: flex;
  justify-content: center;
  pointer-events: none;
}

.publish-btn {
  width: 360rpx;
  height: 86rpx;
  line-height: 86rpx;
  text-align: center;
  border-radius: 44rpx;
  background: linear-gradient(180deg, #a8e442 0%, #7bb52d 100%);
  color: #1a220f;
  font-size: 32rpx;
  font-weight: 700;
  pointer-events: auto;
  box-shadow: 0 10rpx 24rpx rgba(0, 0, 0, 0.35);
}

.publish-btn.disabled {
  opacity: 0.55;
}

.sheet-mask {
  position: fixed;
  inset: 0;
  z-index: 240;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  background: rgba(0, 0, 0, 0.66);
}

.sheet-panel {
  width: 100%;
  max-width: 390px;
  display: flex;
  flex-direction: column;
  border-radius: 32rpx 32rpx 0 0;
  background: #171917;
  border-top: 1rpx solid rgba(255, 255, 255, 0.07);
}

.picker-sheet {
  height: 86vh;
  max-height: 86vh;
}

.picker-tabs {
  display: flex;
  align-items: center;
  align-self: center;
  margin-top: 28rpx;
  padding: 6rpx;
  border-radius: 999rpx;
  background: #0c0e0c;
}

.picker-tab {
  min-width: 148rpx;
  height: 62rpx;
  line-height: 62rpx;
  padding: 0 24rpx;
  text-align: center;
  border-radius: 999rpx;
  color: #f1f4ee;
  font-size: 27rpx;
  font-weight: 600;
  box-sizing: border-box;
}

.picker-tab.active {
  background: linear-gradient(180deg, #c4ff4d 0%, #9ef01a 100%);
  color: #141a0a;
  font-weight: 800;
}

.picker-stats {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 26rpx 28rpx 14rpx;
}

.stats-left {
  color: #f4f6f2;
  font-size: 30rpx;
  font-weight: 700;
}

.stats-right {
  display: flex;
  align-items: center;
  gap: 10rpx;
  color: #9ef01a;
  font-size: 28rpx;
  font-weight: 700;
}

.stats-check {
  width: 36rpx;
  height: 36rpx;
  line-height: 36rpx;
  text-align: center;
  border-radius: 50%;
  background: #9ef01a;
  color: #12180a;
  font-size: 24rpx;
  font-weight: 800;
}

.picker-scroll {
  flex: 1;
  min-height: 0;
  max-height: calc(86vh - 320rpx);
}

.picker-state {
  padding: 140rpx 0;
  text-align: center;
  color: #8d958b;
  font-size: 26rpx;
}

.picker-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 22rpx 16rpx;
  padding: 10rpx 22rpx 26rpx;
}

.picker-item {
  min-width: 0;
}

.picker-art-wrap {
  position: relative;
  width: 100%;
  aspect-ratio: 1;
  overflow: hidden;
  border-radius: 18rpx;
  background: #101210;
  border: 2rpx solid #2f322f;
  box-sizing: border-box;
}

.picker-art-wrap.picked {
  border-color: #9ef01a;
}

.picker-qty-bar {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 46rpx;
  line-height: 46rpx;
  text-align: center;
  background: rgba(8, 10, 8, 0.72);
  color: #f4f6f2;
  font-size: 22rpx;
  font-weight: 600;
}

.picker-name {
  display: block;
  margin-top: 12rpx;
  overflow: hidden;
  color: #eef1eb;
  font-size: 24rpx;
  font-weight: 600;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.stepper {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 56rpx;
  margin-top: 10rpx;
  padding: 0 4rpx;
  border-radius: 999rpx;
  background: #232623;
}

.step-btn {
  width: 46rpx;
  height: 46rpx;
  line-height: 44rpx;
  text-align: center;
  color: #f5f7f2;
  font-size: 34rpx;
  font-weight: 500;
}

.step-btn.muted {
  color: #646a63;
}

.step-num {
  flex: 1;
  text-align: center;
  color: #f5f7f2;
  font-size: 26rpx;
  font-weight: 700;
}

.picker-footer {
  display: flex;
  align-items: center;
  gap: 24rpx;
  padding: 18rpx 32rpx calc(26rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid rgba(255, 255, 255, 0.05);
}

.cancel-btn,
.confirm-btn {
  flex: 1;
  height: 84rpx;
  line-height: 80rpx;
  text-align: center;
  border-radius: 999rpx;
  font-size: 30rpx;
  font-weight: 700;
  box-sizing: border-box;
}

.cancel-btn {
  border: 2rpx solid #a4d93c;
  color: #a4d93c;
  background: transparent;
}

.confirm-btn {
  background: linear-gradient(180deg, #bdf548 0%, #8ed61f 100%);
  color: #141a0a;
  font-weight: 800;
}
</style>
