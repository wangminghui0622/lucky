<script setup lang="ts">
import { reactive, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'

import * as drawApi from '@/services/draw'
import type { ShipAddress } from '@/services/draw'
import { randomUUID } from '@/utils/id'

const sys = uni.getSystemInfoSync()
const statusBarHeight = ref(sys.statusBarHeight || 0)

const addresses = ref<ShipAddress[]>([])
const selectedAddressId = ref('')

const formOpen = ref(false)
const editingId = ref('')
const form = reactive({ name: '', phone: '', address: '' })

function goBack() {
  uni.navigateBack({
    fail: () => uni.reLaunch({ url: '/pages/mine/index' }),
  })
}

function load() {
  addresses.value = drawApi.loadShipAddresses()
  selectedAddressId.value = drawApi.loadSelectedShipAddressId()
  if (selectedAddressId.value && !addresses.value.some((item) => item.id === selectedAddressId.value)) {
    selectedAddressId.value = ''
  }
}

function selectAddress(item: ShipAddress) {
  selectedAddressId.value = item.id
  drawApi.saveSelectedShipAddressId(item.id)
  uni.showToast({ title: '已设为默认地址', icon: 'none' })
}

function openAdd() {
  editingId.value = ''
  form.name = ''
  form.phone = ''
  form.address = ''
  formOpen.value = true
}

function openEdit(item: ShipAddress) {
  editingId.value = item.id
  form.name = item.name
  form.phone = item.phone
  form.address = item.address
  formOpen.value = true
}

function closeForm() {
  formOpen.value = false
  editingId.value = ''
}

function saveForm() {
  const name = form.name.trim()
  const phone = form.phone.trim()
  const address = form.address.trim()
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
    if (!selectedAddressId.value) {
      selectedAddressId.value = created.id
      drawApi.saveSelectedShipAddressId(created.id)
    }
  }
  addresses.value = list
  drawApi.saveShipAddresses(list)
  closeForm()
  uni.showToast({ title: '保存成功', icon: 'success' })
}

function deleteAddress(item: ShipAddress) {
  uni.showModal({
    title: '删除地址',
    content: `确认删除「${item.name} ${item.phone}」这条收货地址吗？`,
    confirmText: '删除',
    confirmColor: '#ff4b3e',
    cancelText: '取消',
    success: (res) => {
      if (!res.confirm) return
      const list = addresses.value.filter((row) => row.id !== item.id)
      addresses.value = list
      drawApi.saveShipAddresses(list)
      if (selectedAddressId.value === item.id) {
        selectedAddressId.value = list.length ? list[0].id : ''
        drawApi.saveSelectedShipAddressId(selectedAddressId.value)
      }
    },
  })
}

onShow(() => {
  load()
})
</script>

<template>
  <view class="address-page">
    <view class="top-bar" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="top-back" @click="goBack">
        <uni-icons type="left" size="24" color="#f4f6f2" />
        <text>地址管理</text>
      </view>
    </view>

    <view class="content">
      <view v-if="!addresses.length" class="empty-box">
        <text class="empty-title">暂无收货地址</text>
        <text class="empty-desc">添加收货地址后，在吉仓申请发货时可直接选用</text>
      </view>

      <view v-else class="address-list">
        <view
          v-for="item in addresses"
          :key="item.id"
          class="address-card"
          :class="{ active: item.id === selectedAddressId }"
          @click="selectAddress(item)"
        >
          <view class="address-head">
            <view class="address-check" :class="{ checked: item.id === selectedAddressId }">
              <view v-if="item.id === selectedAddressId" class="check-dot" />
            </view>
            <text class="address-person">{{ item.name }}</text>
            <text class="address-phone">{{ item.phone }}</text>
            <text v-if="item.id === selectedAddressId" class="default-tag">默认</text>
          </view>
          <text class="address-detail">{{ item.address }}</text>
          <view class="address-actions">
            <view class="action-btn" @click.stop="openEdit(item)">编辑</view>
            <view class="action-btn danger" @click.stop="deleteAddress(item)">删除</view>
          </view>
        </view>
      </view>
    </view>

    <view class="bottom-bar">
      <view class="add-btn" @click="openAdd">新增收货地址</view>
    </view>

    <view v-if="formOpen" class="sheet-mask" @click="closeForm">
      <view class="sheet-panel" @click.stop>
        <view class="sheet-head">
          <text class="sheet-title">{{ editingId ? '编辑收货地址' : '新增收货地址' }}</text>
          <text class="sheet-close" @click="closeForm">×</text>
        </view>
        <view class="address-form">
          <view class="form-field">
            <text class="form-label">收货人</text>
            <input
              v-model="form.name"
              class="form-input"
              maxlength="32"
              placeholder="请输入收货人姓名"
              placeholder-class="input-placeholder"
            />
          </view>
          <view class="form-field">
            <text class="form-label">手机号</text>
            <input
              v-model="form.phone"
              class="form-input"
              type="number"
              maxlength="11"
              placeholder="请输入手机号"
              placeholder-class="input-placeholder"
            />
          </view>
          <view class="form-field">
            <text class="form-label">详细地址</text>
            <textarea
              v-model="form.address"
              class="form-textarea"
              maxlength="200"
              placeholder="请输入详细收货地址"
              placeholder-class="input-placeholder"
            />
          </view>
        </view>
        <view class="address-footer">
          <view class="cancel-btn" @click="closeForm">取消</view>
          <view class="confirm-btn" @click="saveForm">保存</view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.address-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(170rpx + env(safe-area-inset-bottom));
  background: #0c0e0c;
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
  padding: 12rpx 18rpx 0;
}

.empty-box {
  margin-top: 180rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16rpx;
}

.empty-title {
  color: #d8ddd4;
  font-size: 30rpx;
  font-weight: 600;
}

.empty-desc {
  color: #7d857c;
  font-size: 24rpx;
}

.address-list {
  display: flex;
  flex-direction: column;
  gap: 18rpx;
}

.address-card {
  padding: 26rpx 24rpx;
  border-radius: 22rpx;
  background: #181a18;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.address-card.active {
  border-color: rgba(182, 255, 59, 0.55);
  background: linear-gradient(135deg, rgba(182, 255, 59, 0.08), #181a18 60%);
}

.address-head {
  display: flex;
  align-items: center;
  gap: 12rpx;
}

.address-check {
  width: 32rpx;
  height: 32rpx;
  border-radius: 50%;
  border: 2rpx solid #5c6459;
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  flex-shrink: 0;
}

.address-check.checked {
  border-color: #b6ff3b;
}

.check-dot {
  width: 16rpx;
  height: 16rpx;
  border-radius: 50%;
  background: #b6ff3b;
}

.address-person {
  color: #f3f6f0;
  font-size: 30rpx;
  font-weight: 700;
}

.address-phone {
  color: #a9b0a6;
  font-size: 26rpx;
}

.default-tag {
  margin-left: auto;
  padding: 4rpx 14rpx;
  border-radius: 999rpx;
  background: rgba(182, 255, 59, 0.16);
  color: #b6ff3b;
  font-size: 20rpx;
}

.address-detail {
  display: block;
  margin-top: 14rpx;
  color: #aab1a8;
  font-size: 26rpx;
  line-height: 1.5;
  word-break: break-word;
}

.address-actions {
  display: flex;
  justify-content: flex-end;
  gap: 16rpx;
  margin-top: 18rpx;
  padding-top: 16rpx;
  border-top: 1rpx solid rgba(255, 255, 255, 0.06);
}

.action-btn {
  padding: 8rpx 22rpx;
  border-radius: 999rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.16);
  color: #dfe5db;
  font-size: 24rpx;
}

.action-btn.danger {
  border-color: rgba(255, 75, 62, 0.4);
  color: #ff6b60;
}

.bottom-bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 20rpx 28rpx calc(24rpx + env(safe-area-inset-bottom));
  background: linear-gradient(180deg, rgba(12, 14, 12, 0), #0c0e0c 32%);
}

.add-btn {
  height: 88rpx;
  border-radius: 999rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #b6ff3b, #7ee026);
  color: #11170d;
  font-size: 30rpx;
  font-weight: 800;
}

.sheet-mask {
  position: fixed;
  inset: 0;
  z-index: 50;
  background: rgba(0, 0, 0, 0.62);
  display: flex;
  align-items: flex-end;
}

.sheet-panel {
  width: 100%;
  box-sizing: border-box;
  padding: 28rpx 26rpx calc(28rpx + env(safe-area-inset-bottom));
  border-radius: 30rpx 30rpx 0 0;
  background: #161916;
}

.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20rpx;
}

.sheet-title {
  color: #f4f7f2;
  font-size: 32rpx;
  font-weight: 700;
}

.sheet-close {
  padding: 6rpx 12rpx;
  color: #8d958b;
  font-size: 40rpx;
  line-height: 1;
}

.address-form {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.form-field {
  display: flex;
  flex-direction: column;
  gap: 10rpx;
}

.form-label {
  color: #c5ccc2;
  font-size: 25rpx;
}

.form-input,
.form-textarea {
  width: 100%;
  box-sizing: border-box;
  padding: 18rpx 20rpx;
  border-radius: 16rpx;
  background: #202420;
  color: #f4f6f2;
  font-size: 28rpx;
}

.form-textarea {
  height: 150rpx;
}

.input-placeholder {
  color: #6f786d;
}

.address-footer {
  display: flex;
  gap: 18rpx;
  margin-top: 26rpx;
}

.cancel-btn,
.confirm-btn {
  flex: 1;
  height: 80rpx;
  border-radius: 999rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  font-weight: 700;
}

.cancel-btn {
  background: #262a26;
  color: #d8ddd4;
}

.confirm-btn {
  background: linear-gradient(135deg, #b6ff3b, #7ee026);
  color: #11170d;
}
</style>
