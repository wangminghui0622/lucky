<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'

import * as drawApi from '@/services/draw'
import type { ShipAddress } from '@/services/draw'
import { randomUUID } from '@/utils/id'
import { tokenStorage } from '@/utils/storage'
import type { BoxItem, WarehouseItem } from '@/services/types'

type PickerTab = 'all' | 'spot' | 'ship'

interface ShipGroup {
  key: string
  itemIds: string[]
  itemName: string
  itemType: number
  boxId: number
  boxName: string
  image: string
  quantity: number
  createdAt: number
  isPresale: boolean
  channel: number
}

const sys = uni.getSystemInfoSync()
const statusBarHeight = ref(sys.statusBarHeight || 0)

function hasToken(): boolean {
  return Boolean(tokenStorage.get())
}

function currentPagePath(): string {
  return '/pages/warehouse-ship/index'
}

function goLogin(_path?: string) {
  uni.reLaunch({ url: '/pages/login/index' })
}

function isUnauthorizedError(err: unknown): boolean {
  return (err as { statusCode?: number })?.statusCode === 401
}

const boxes = ref<BoxItem[]>([])
const groups = ref<ShipGroup[]>([])
const loading = ref(true)
const selectedQty = ref<Record<string, number>>({})
const remark = ref('')

const pickerOpen = ref(false)
const pickerTab = ref<PickerTab>('all')
const draftQty = ref<Record<string, number>>({})

const addresses = ref<ShipAddress[]>([])
const selectedAddressId = ref('')
const addressOpen = ref(false)
const addressFormOpen = ref(false)
const editingId = ref('')
const addressForm = reactive({ name: '', phone: '', address: '' })

const rulesOpen = ref(false)
const submitting = ref(false)
let requestId = ''

const pickerTabs: Array<{ key: PickerTab; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'spot', label: '现货' },
  { key: 'ship', label: '仅发货' },
]

const boxMap = computed(() => {
  const map = new Map<number, BoxItem>()
  for (const box of boxes.value) {
    map.set(box.boxId, box)
  }
  return map
})

function boxArt(boxId: number): string {
  const index = ((Number(boxId) - 1) % 3 + 3) % 3
  return `/static/art/box-${index + 1}.png`
}

function boxImage(boxId: number): string {
  const box = boxMap.value.get(boxId)
  return box?.coverImage || box?.coverThumb || boxArt(boxId)
}

function isPresaleBox(boxId: number, boxName: string): boolean {
  if (/presale|pre-sale/i.test(boxName) || boxName.includes('预售')) return true
  const box = boxMap.value.get(boxId)
  return /presale|pre-sale/i.test(box?.boxName ?? '')
}

function buildGroups(items: WarehouseItem[]): ShipGroup[] {
  const map = new Map<string, ShipGroup>()
  for (const item of items) {
    const itemType = item.itemType ?? 1
    const channel = 1
    // 宝箱不可发货，仅商品可申请发货
    if (itemType === 2) continue
    const key = `${item.boxId}|${item.itemName}`
    const assetId = String(item.itemId)
    const existing = map.get(key)
    if (existing) {
      existing.itemIds.push(assetId)
      existing.quantity += 1
      existing.createdAt = Math.max(existing.createdAt, item.createdAt)
      continue
    }
    const box = boxMap.value.get(item.boxId)
    const boxName = box?.boxName || item.boxName || ''
    map.set(key, {
      key,
      itemIds: [assetId],
      itemName: item.itemName,
      itemType,
      boxId: item.boxId,
      boxName,
      image: boxImage(item.boxId),
      quantity: 1,
      createdAt: item.createdAt,
      isPresale: isPresaleBox(item.boxId, boxName),
      channel,
    })
  }
  return Array.from(map.values()).sort((a, b) => b.createdAt - a.createdAt)
}

const selectedEntries = computed(() => {
  const out: Array<{ group: ShipGroup; count: number }> = []
  for (const group of groups.value) {
    const count = selectedQty.value[group.key] ?? 0
    if (count > 0) {
      out.push({ group, count: Math.min(count, group.quantity) })
    }
  }
  return out
})

const selectedTotal = computed(() => selectedEntries.value.reduce((sum, entry) => sum + entry.count, 0))
const freightText = computed(() => (selectedTotal.value >= 5 ? '免运费' : '10元'))
const selectedAddress = computed(
  () => addresses.value.find((item) => item.id === selectedAddressId.value) || null,
)

const pickerGroups = computed(() => {
  return groups.value.filter((group) => {
    if (pickerTab.value === 'all') return true
    return !group.isPresale
  })
})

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
    fail: () => uni.reLaunch({ url: '/pages/warehouse/index' }),
  })
}

async function load() {
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  loading.value = true
  try {
    const [warehouseResult, boxesResult] = await Promise.allSettled([
      drawApi.listWarehouse(),
      drawApi.listBoxes(),
    ])
    if (warehouseResult.status === 'rejected') {
      throw warehouseResult.reason
    }
    boxes.value = boxesResult.status === 'fulfilled' ? boxesResult.value.list ?? [] : []
    groups.value = buildGroups(warehouseResult.value.list ?? [])
    const next: Record<string, number> = {}
    for (const group of groups.value) {
      const count = selectedQty.value[group.key] ?? 0
      if (count > 0) next[group.key] = Math.min(count, group.quantity)
    }
    selectedQty.value = next
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '赏品加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function loadAddresses() {
  addresses.value = drawApi.loadShipAddresses()
  const savedId = drawApi.loadSelectedShipAddressId()
  if (savedId && addresses.value.some((item) => item.id === savedId)) {
    selectedAddressId.value = savedId
  } else if (addresses.value.length > 0) {
    selectedAddressId.value = addresses.value[0].id
  } else {
    selectedAddressId.value = ''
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

function incDraft(group: ShipGroup) {
  const current = draftQty.value[group.key] ?? 0
  if (current >= group.quantity) return
  draftQty.value = { ...draftQty.value, [group.key]: current + 1 }
}

function decDraft(group: ShipGroup) {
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

function openAddressSheet() {
  editingId.value = ''
  addressFormOpen.value = false
  addressOpen.value = true
}

function closeAddressSheet() {
  addressOpen.value = false
  addressFormOpen.value = false
  editingId.value = ''
}

function selectAddress(item: ShipAddress) {
  selectedAddressId.value = item.id
  drawApi.saveSelectedShipAddressId(item.id)
  addressOpen.value = false
  addressFormOpen.value = false
}

function startAddAddress() {
  editingId.value = ''
  addressForm.name = ''
  addressForm.phone = ''
  addressForm.address = ''
  addressFormOpen.value = true
}

function startEditAddress(item: ShipAddress) {
  editingId.value = item.id
  addressForm.name = item.name
  addressForm.phone = item.phone
  addressForm.address = item.address
  addressFormOpen.value = true
}

function saveAddressForm() {
  const name = addressForm.name.trim()
  const phone = addressForm.phone.trim()
  const address = addressForm.address.trim()
  if (!name) {
    uni.showToast({ title: '请填写收货人姓名', icon: 'none' })
    return
  }
  if (!/^1[3-9]\d{9}$/.test(phone)) {
    uni.showToast({ title: '请填写正确的手机号', icon: 'none' })
    return
  }
  if (!address) {
    uni.showToast({ title: '请填写详细地址', icon: 'none' })
    return
  }
  const list = [...addresses.value]
  if (editingId.value) {
    const index = list.findIndex((item) => item.id === editingId.value)
    if (index >= 0) {
      list[index] = { id: editingId.value, name, phone, address }
    }
  } else {
    const created: ShipAddress = { id: randomUUID(), name, phone, address }
    list.unshift(created)
    selectedAddressId.value = created.id
    drawApi.saveSelectedShipAddressId(created.id)
  }
  addresses.value = list
  drawApi.saveShipAddresses(list)
  addressFormOpen.value = false
  addressOpen.value = false
  editingId.value = ''
}

async function submitOrder() {
  if (submitting.value) return
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  if (loading.value) {
    uni.showToast({ title: '赏品加载中，请稍候', icon: 'none' })
    return
  }
  if (!selectedAddress.value) {
    uni.showToast({ title: '请选择收货地址', icon: 'none' })
    return
  }
  const assetIds: string[] = []
  for (const entry of selectedEntries.value) {
    assetIds.push(...entry.group.itemIds.slice(0, entry.count))
  }
  if (!assetIds.length) {
    uni.showToast({ title: '请选择赏品', icon: 'none' })
    return
  }
  if (remark.value.length > 50) {
    uni.showToast({ title: '留言最多50个字', icon: 'none' })
    return
  }
  if (!requestId) requestId = randomUUID()
  submitting.value = true
  try {
    const address = selectedAddress.value
    await drawApi.createShipOrder({
      assetIds,
      receiverName: address.name,
      receiverPhone: address.phone,
      receiverAddress: address.address,
      remark: remark.value.trim(),
      requestId,
    })
    requestId = ''
    uni.showToast({ title: '提交成功', icon: 'success' })
    setTimeout(() => {
      goBack()
    }, 600)
  } catch (err) {
    requestId = ''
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
  loadAddresses()
  void load()
})
</script>

<template>
  <view class="ship-page">
    <view class="ship-top" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="top-back" @click="goBack">
        <uni-icons type="left" size="24" color="#f4f6f2" />
        <text>返回</text>
      </view>
    </view>

    <view class="ship-content">
      <view class="ship-card address-card">
        <view class="card-title">
          <text class="required">*</text>
          <text>收货地址</text>
        </view>
        <view class="address-row" @click="openAddressSheet">
          <uni-icons type="location-filled" size="20" color="#f4f6f2" />
          <view v-if="selectedAddress" class="address-info">
            <text class="address-person">{{ selectedAddress.name }} {{ selectedAddress.phone }}</text>
            <text class="address-detail">{{ selectedAddress.address }}</text>
          </view>
          <text v-else class="address-placeholder">选择收货地址</text>
          <uni-icons type="right" size="16" color="#7d857c" />
        </view>
      </view>

      <view class="dash-divider" />

      <view class="ship-card goods-card">
        <view class="card-title">
          <text class="required">*</text>
          <text>选择赏品</text>
        </view>

        <view class="selected-grid">
          <view
            v-for="entry in selectedEntries"
            :key="entry.group.key"
            class="selected-item"
            @click="openPicker"
          >
            <view class="selected-tile">
              <image v-if="entry.group.image" class="tile-image" :src="entry.group.image" mode="aspectFill" />
              <text v-else class="tile-fallback">{{ (entry.group.itemName || '赏').slice(0, 1) }}</text>
              <view class="tile-qty">x{{ entry.count }}</view>
              <view class="tile-remove" @click.stop="removeSelected(entry.group.key)">×</view>
            </view>
            <text class="selected-name">{{ entry.group.itemName || '赏品' }}</text>
          </view>
          <view class="add-tile" @click="openPicker">
            <text class="add-plus">+</text>
          </view>
        </view>

        <view class="remark-block">
          <text class="block-title">发货备注</text>
          <view class="textarea-wrap">
            <textarea
              v-model="remark"
              class="remark-input"
              maxlength="50"
              placeholder="请输入留言（最大长度50字）"
              placeholder-class="input-placeholder"
            />
          </view>
        </view>
      </view>

      <view class="ship-card shipping-card">
        <view class="card-title">
          <text>发货信息</text>
        </view>
        <view class="shipping-row">
          <text class="shipping-label">快递公司</text>
          <text class="shipping-value">快递</text>
        </view>
        <view class="shipping-row">
          <text class="shipping-label">运费</text>
          <text class="shipping-value">{{ freightText }}</text>
        </view>
        <text class="shipping-note">
          下单后会在3-7天内完成发货，邮费10元，一次发货五件商品免邮费；更多详情请点击
          <text class="rules-link" @click="rulesOpen = true">《发货规则》</text>
        </text>
      </view>
    </view>

    <view class="submit-wrap">
      <view class="submit-btn" :class="{ disabled: submitting }" @click="submitOrder">
        {{ submitting ? '提交中...' : '提交订单' }}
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
          <view v-if="loading" class="picker-state">加载中...</view>
          <view v-else-if="!pickerGroups.length" class="picker-state">暂无可发货的赏品</view>
          <view v-else class="picker-grid">
            <view v-for="group in pickerGroups" :key="group.key" class="picker-item">
              <view class="picker-art-wrap" :class="{ picked: (draftQty[group.key] || 0) > 0 }">
                <image v-if="group.image" class="tile-image" :src="group.image" mode="aspectFill" />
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

    <view v-if="addressOpen" class="sheet-mask" @click="closeAddressSheet">
      <view class="sheet-panel address-sheet" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">{{ addressFormOpen ? (editingId ? '编辑收货地址' : '新增收货地址') : '选择收货地址' }}</text>
          <text class="sheet-close" @click="closeAddressSheet">×</text>
        </view>

        <template v-if="!addressFormOpen">
          <scroll-view scroll-y class="address-scroll" :show-scrollbar="false">
            <view v-if="!addresses.length" class="address-empty">暂无收货地址，请点击下方新增</view>
            <view
              v-for="item in addresses"
              :key="item.id"
              class="address-item"
              :class="{ active: item.id === selectedAddressId }"
              @click="selectAddress(item)"
            >
              <view class="address-radio" :class="{ checked: item.id === selectedAddressId }">
                <view v-if="item.id === selectedAddressId" class="radio-dot" />
              </view>
              <view class="address-item-main">
                <text class="address-person">{{ item.name }} {{ item.phone }}</text>
                <text class="address-detail">{{ item.address }}</text>
              </view>
              <text class="address-edit" @click.stop="startEditAddress(item)">编辑</text>
            </view>
          </scroll-view>
          <view class="address-footer">
            <view class="confirm-btn" @click="startAddAddress">新增收货地址</view>
          </view>
        </template>

        <template v-else>
          <view class="address-form">
            <view class="form-field">
              <text class="form-label">收货人</text>
              <input v-model="addressForm.name" class="form-input" maxlength="32" placeholder="请输入收货人姓名" placeholder-class="input-placeholder" />
            </view>
            <view class="form-field">
              <text class="form-label">手机号</text>
              <input v-model="addressForm.phone" class="form-input" type="number" maxlength="11" placeholder="请输入手机号" placeholder-class="input-placeholder" />
            </view>
            <view class="form-field">
              <text class="form-label">详细地址</text>
              <textarea v-model="addressForm.address" class="form-textarea" maxlength="200" placeholder="请输入详细收货地址" placeholder-class="input-placeholder" />
            </view>
          </view>
          <view class="address-footer">
            <view class="cancel-btn" @click="addressFormOpen = false">取消</view>
            <view class="confirm-btn" @click="saveAddressForm">保存</view>
          </view>
        </template>
      </view>
    </view>

    <view v-if="rulesOpen" class="rules-mask" @click="rulesOpen = false">
      <view class="rules-panel" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">发货规则</text>
          <text class="sheet-close" @click="rulesOpen = false">×</text>
        </view>
        <view class="rules-body">
          <text class="rules-text">
            1. 吉仓中的赏品可随时申请发货，下单后会在3-7天内完成发货。
            2. 运费为10元/单，一次发货满5件商品免邮费。
            3. 提交发货订单后对应赏品将从吉仓移除并锁定，无法再用于交易。
            4. 发货订单提交后如需修改地址或取消，请联系客服处理。
            5. 预售赏品需到货后方可发货，请留意商品说明。
          </text>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.ship-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
  background: #0c0e0c;
  color: #f3f5f1;
}

.ship-top {
  padding-left: 20rpx;
  padding-right: 20rpx;
  padding-bottom: 8rpx;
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

.ship-content {
  padding: 12rpx 18rpx 0;
}

.ship-card {
  padding: 30rpx 26rpx;
  border-radius: 26rpx;
  background: #181a18;
  border: 1rpx solid rgba(255, 255, 255, 0.04);
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8rpx;
  color: #f5f7f3;
  font-size: 32rpx;
  font-weight: 700;
}

.required {
  color: #ff4b3e;
  font-size: 30rpx;
}

.address-row {
  display: flex;
  align-items: center;
  gap: 14rpx;
  margin-top: 28rpx;
  min-height: 56rpx;
}

.address-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}

.address-person {
  color: #f2f5ef;
  font-size: 28rpx;
  font-weight: 600;
}

.address-detail {
  color: #9aa198;
  font-size: 24rpx;
  line-height: 1.45;
  word-break: break-word;
}

.address-placeholder {
  flex: 1;
  color: #f2f5ef;
  font-size: 30rpx;
  font-weight: 600;
}

.dash-divider {
  height: 4rpx;
  margin: 12rpx 4rpx 0;
  background: repeating-linear-gradient(
    90deg,
    rgba(181, 116, 255, 0.85) 0 26rpx,
    transparent 26rpx 36rpx,
    rgba(255, 105, 180, 0.8) 36rpx 62rpx,
    transparent 62rpx 72rpx
  );
  opacity: 0.75;
}

.goods-card {
  margin-top: 0;
  border-top-left-radius: 0;
  border-top-right-radius: 0;
}

.selected-grid {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 16rpx;
  margin-top: 26rpx;
}

.selected-item {
  display: flex;
  flex-direction: column;
  gap: 8rpx;
  width: 152rpx;
  flex: 0 0 152rpx;
}

.selected-tile,
.add-tile {
  position: relative;
  width: 152rpx;
  height: 152rpx;
  flex: 0 0 152rpx;
  border-radius: 16rpx;
  overflow: hidden;
  background: #242724;
  border: 1rpx solid rgba(255, 255, 255, 0.06);
  box-sizing: border-box;
}

.selected-name {
  width: 100%;
  color: #cfd6c9;
  font-size: 20rpx;
  line-height: 1.35;
  text-align: center;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.add-tile {
  display: flex;
  align-items: center;
  justify-content: center;
}

.add-plus {
  color: #d7dbd4;
  font-size: 72rpx;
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

.remark-block {
  margin-top: 34rpx;
}

.block-title {
  display: block;
  color: #f5f7f3;
  font-size: 30rpx;
  font-weight: 700;
}

.textarea-wrap {
  margin-top: 18rpx;
  padding: 20rpx 22rpx;
  border-radius: 18rpx;
  background: #262926;
}

.remark-input {
  width: 100%;
  height: 168rpx;
  color: #f4f7f2;
  font-size: 28rpx;
  line-height: 1.6;
}

.input-placeholder {
  color: #6e756c;
}

.shipping-card {
  margin-top: 16rpx;
}

.shipping-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 26rpx;
}

.shipping-label {
  color: #c9cfc6;
  font-size: 28rpx;
}

.shipping-value {
  color: #f4f6f2;
  font-size: 28rpx;
  font-weight: 600;
}

.shipping-note {
  display: block;
  margin-top: 24rpx;
  color: #8d958b;
  font-size: 23rpx;
  line-height: 1.65;
}

.rules-link {
  color: #a4e83a;
}

.submit-wrap {
  position: fixed;
  left: 0;
  right: 0;
  bottom: calc(34rpx + env(safe-area-inset-bottom));
  z-index: 30;
  display: flex;
  justify-content: center;
  pointer-events: none;
}

.submit-btn {
  width: 340rpx;
  height: 86rpx;
  line-height: 86rpx;
  text-align: center;
  border-radius: 44rpx;
  background: linear-gradient(180deg, #a9cf4c 0%, #7c9f2c 100%);
  color: #171c10;
  font-size: 32rpx;
  font-weight: 700;
  letter-spacing: 2rpx;
  pointer-events: auto;
  box-shadow: 0 10rpx 24rpx rgba(0, 0, 0, 0.35);
}

.submit-btn.disabled {
  opacity: 0.55;
}

.sheet-mask {
  position: fixed;
  inset: 0;
  z-index: 200;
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

.picker-footer,
.address-footer {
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

.address-sheet {
  max-height: 80vh;
}

.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28rpx 30rpx 18rpx;
}

.sheet-title {
  color: #f4f6f2;
  font-size: 32rpx;
  font-weight: 700;
}

.sheet-close {
  color: #9aa298;
  font-size: 48rpx;
  line-height: 1;
  padding: 0 6rpx;
}

.address-scroll {
  max-height: 48vh;
  padding: 8rpx 26rpx 10rpx;
  box-sizing: border-box;
}

.address-empty {
  padding: 100rpx 0;
  text-align: center;
  color: #8d958b;
  font-size: 26rpx;
}

.address-item {
  display: flex;
  align-items: flex-start;
  gap: 16rpx;
  margin-bottom: 16rpx;
  padding: 22rpx 20rpx;
  border-radius: 20rpx;
  background: #202320;
  border: 2rpx solid transparent;
  box-sizing: border-box;
}

.address-item.active {
  border-color: #9ef01a;
}

.address-radio {
  width: 34rpx;
  height: 34rpx;
  flex: 0 0 34rpx;
  margin-top: 4rpx;
  border-radius: 50%;
  border: 2rpx solid #6f776e;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
}

.address-radio.checked {
  border-color: #9ef01a;
}

.radio-dot {
  width: 18rpx;
  height: 18rpx;
  border-radius: 50%;
  background: #9ef01a;
}

.address-item-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.address-edit {
  flex: 0 0 auto;
  color: #a4e83a;
  font-size: 24rpx;
  padding: 4rpx 0 4rpx 8rpx;
}

.address-form {
  padding: 8rpx 28rpx 10rpx;
  max-height: 56vh;
  overflow-y: auto;
}

.form-field {
  margin-top: 22rpx;
}

.form-field:first-child {
  margin-top: 6rpx;
}

.form-label {
  display: block;
  margin-bottom: 12rpx;
  color: #c9cfc6;
  font-size: 26rpx;
  font-weight: 600;
}

.form-input {
  height: 80rpx;
  padding: 0 22rpx;
  border-radius: 16rpx;
  background: #262926;
  color: #f4f7f2;
  font-size: 28rpx;
}

.form-textarea {
  width: 100%;
  height: 150rpx;
  padding: 18rpx 22rpx;
  border-radius: 16rpx;
  background: #262926;
  color: #f4f7f2;
  font-size: 28rpx;
  line-height: 1.5;
  box-sizing: border-box;
}

.rules-mask {
  position: fixed;
  inset: 0;
  z-index: 240;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 48rpx;
  background: rgba(0, 0, 0, 0.68);
}

.rules-panel {
  width: 100%;
  max-height: 76vh;
  border-radius: 28rpx;
  background: linear-gradient(180deg, #1d221d 0%, #121512 100%);
  border: 1rpx solid rgba(255, 255, 255, 0.08);
  overflow: hidden;
}

.rules-body {
  max-height: calc(76vh - 110rpx);
  overflow-y: auto;
  padding: 10rpx 32rpx 36rpx;
}

.rules-text {
  display: block;
  color: #c8cfc5;
  font-size: 26rpx;
  line-height: 1.8;
  white-space: pre-wrap;
}

@media (min-width: 600px) {
  .submit-wrap {
    bottom: calc(34rpx + env(safe-area-inset-bottom));
  }
}
</style>
