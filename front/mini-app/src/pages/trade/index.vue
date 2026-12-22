<script setup lang="ts">
import { computed, ref } from 'vue'
import { onPullDownRefresh, onReachBottom, onShow } from '@dcloudio/uni-app'

import BottomTabBar from '@/components/BottomTabBar.vue'
import TradeRulesModal from '@/components/TradeRulesModal.vue'
import * as tradeApi from '@/services/trade'
import type { TradeListing, TradeScope, TradeSort } from '@/services/trade'
import * as userApi from '@/services/user'
import { useAuthStore } from '@/store/authStore'
import { goLogin, hasToken, isUnauthorizedError } from '@/utils/auth'
import { tokenStorage } from '@/utils/storage'
import { getWindowInfoCompat } from '@/utils/system'

interface DisplayItem {
  key: string
  name: string
  imageUrl: string
  count: number
}

const auth = useAuthStore()
const sys = getWindowInfoCompat()
const statusBarHeight = ref(sys.statusBarHeight || 0)

const scope = ref<TradeScope>('all')
const keyword = ref('')
const sort = ref<TradeSort>('latest')
const category = ref<'all' | 'fixed' | 'negotiable' | 'barter' | 'mixed'>('all')
const listings = ref<TradeListing[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const rulesOpen = ref(false)

const scopeTabs = [
  { key: 'all' as const, label: '广场' },
  { key: 'mine' as const, label: '我发布的' },
  { key: 'participated' as const, label: '我参与的' },
]
const sortLabels: Record<TradeSort, string> = {
  latest: '最新',
  hot: '最热',
  price_asc: '价格升序',
  price_desc: '价格降序',
}
const categoryLabels: Record<'all' | 'fixed' | 'negotiable' | 'barter' | 'mixed', string> = {
  all: '全部',
  fixed: '一口价',
  negotiable: '可议价',
  barter: '以物易物',
  mixed: '混合',
}

const hasMore = computed(() => listings.value.length < total.value)
const visibleListings = computed(() => {
  const current = category.value
  if (current === 'all') return listings.value
  const expected: Record<'fixed' | 'negotiable' | 'barter' | 'mixed', number> = {
    fixed: 1,
    negotiable: 2,
    barter: 3,
    mixed: 4,
  }
  return listings.value.filter((item) => Number(item.type) === expected[current])
})

function listingTypeText(listing: TradeListing): string {
  if (listing.typeText) return listing.typeText
  switch (Number(listing.type)) {
    case 1: return '一口价'
    case 2: return '可议价'
    case 3: return '以物易物'
    case 4: return '混合'
    default: return '交易'
  }
}

function listingPriceText(listing: TradeListing): string {
  switch (Number(listing.type)) {
    case 1: return `一口价：${formatPrice(listing.priceFen)}`
    case 2: return `可议价：${formatPrice(listing.priceFen)}`
    case 3: return '以物易物'
    case 4: return `可换物：${formatPrice(listing.priceFen)}`
    default: return `¥${formatPrice(listing.priceFen)}`
  }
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
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

function listingItems(listing: TradeListing): DisplayItem[] {
  const map = new Map<string, DisplayItem>()
  for (const item of listing.items ?? []) {
    const key = `${item.name}|${item.imageUrl}`
    const existing = map.get(key)
    if (existing) {
      existing.count += 1
    } else {
      map.set(key, { key, name: item.name, imageUrl: item.imageUrl, count: 1 })
    }
  }
  return Array.from(map.values())
}

function visibleCardItems(listing: TradeListing): DisplayItem[] {
  return listingItems(listing).slice(0, 4)
}

async function refreshProfile() {
  if (!tokenStorage.get()) return
  try {
    auth.setUser(await userApi.getProfile())
  } catch (err) {
    if (isUnauthorizedError(err)) auth.clearAuth()
  }
}

async function load(reset = true) {
  if (scope.value !== 'all' && !hasToken()) {
    goLogin()
    return
  }
  if (reset) {
    page.value = 1
    loading.value = true
  } else {
    if (loading.value || loadingMore.value || !hasMore.value) return
    loadingMore.value = true
  }
  try {
    const reply = await tradeApi.listTradeListings({
      scope: scope.value,
      keyword: keyword.value.trim(),
      sort: sort.value,
      page: page.value,
      pageSize,
    })
    const items = reply.items ?? []
    if (reset) {
      listings.value = items
    } else {
      const seen = new Set(listings.value.map((item) => String(item.id)))
      listings.value = [...listings.value, ...items.filter((item) => !seen.has(String(item.id)))]
    }
    total.value = Number(reply.total ?? items.length)
  } catch (err) {
    if (isUnauthorizedError(err)) {
      auth.clearAuth()
      if (scope.value !== 'all') {
        scope.value = 'all'
        await load(true)
        return
      }
    }
    if (reset) listings.value = []
    total.value = 0
    uni.showToast({ title: (err as Error).message || '加载失败', icon: 'none' })
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

function switchScope(next: TradeScope) {
  if (next === scope.value) return
  if (next !== 'all' && !hasToken()) {
    goLogin()
    return
  }
  scope.value = next
  void load(true)
}

function onSearchConfirm() {
  void load(true)
}

function pickSort() {
  const keys: TradeSort[] = ['latest', 'hot', 'price_asc', 'price_desc']
  uni.showActionSheet({
    itemList: keys.map((key) => sortLabels[key]),
    success: (res) => {
      sort.value = keys[res.tapIndex] ?? 'latest'
      void load(true)
    },
  })
}

function pickCategory() {
  const keys: Array<'all' | 'fixed' | 'negotiable' | 'barter' | 'mixed'> = ['all', 'fixed', 'negotiable', 'barter', 'mixed']
  uni.showActionSheet({
    itemList: keys.map((key) => categoryLabels[key]),
    success: (res) => {
      category.value = keys[res.tapIndex] ?? 'all'
    },
  })
}

function openPublish() {
  if (!hasToken()) {
    goLogin('/pages/trade/publish')
    return
  }
  uni.navigateTo({ url: '/pages/trade/publish' })
}

function openDetail(listing: TradeListing) {
  uni.navigateTo({ url: `/pages/trade/detail?id=${encodeURIComponent(String(listing.id))}` })
}

function openBalance() {
  if (!hasToken()) {
    goLogin()
    return
  }
  uni.navigateTo({ url: '/pages/recharge/index' })
}

function openTransactions() {
  if (!hasToken()) {
    goLogin('/pages/trade/transactions')
    return
  }
  uni.navigateTo({ url: '/pages/trade/transactions' })
}

function loadMore() {
  if (!hasMore.value) return
  page.value += 1
  void load(false)
}

onReachBottom(loadMore)

function hideNativeTabBar() {
  try {
    uni.hideTabBar({ animation: false, fail: () => {} })
  } catch {
    // H5 无原生 tabBar
  }
}

onShow(() => {
  hideNativeTabBar()
  void refreshProfile()
  void load(true)
})

onPullDownRefresh(async () => {
  await refreshProfile()
  await load(true)
  uni.stopPullDownRefresh()
})
</script>

<template>
  <view class="trade-page">
    <view class="trade-top" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="search-box">
        <uni-icons type="search" size="18" color="#8b918b" />
        <input
          v-model="keyword"
          class="search-input"
          placeholder="搜索热门交易"
          placeholder-class="search-placeholder"
          confirm-type="search"
          @confirm="onSearchConfirm"
        />
      </view>

      <view class="scope-row">
        <view class="scope-tabs">
          <view
            v-for="tab in scopeTabs"
            :key="tab.key"
            class="scope-tab"
            :class="{ active: scope === tab.key }"
            @click="switchScope(tab.key)"
          >
            <text>{{ tab.label }}</text>
            <view v-if="scope === tab.key" class="scope-underline" />
          </view>
        </view>
        <view class="scope-actions">
          <view class="record-pill" @click="openTransactions">
            <text>成交记录</text>
          </view>
          <view class="balance-pill" @click="openBalance">
            <view class="coin-dot">吉</view>
            <text>余额</text>
          </view>
        </view>
      </view>
    </view>

    <view class="filter-row">
      <view class="filter-left">
        <view class="filter-pill" @click="pickSort">
          <text>{{ sortLabels[sort] }}</text>
          <uni-icons type="arrow-down" size="12" color="#d7dbd4" />
        </view>
        <view class="filter-pill" @click="pickCategory">
          <text>{{ categoryLabels[category] }}</text>
          <uni-icons type="arrow-down" size="12" color="#d7dbd4" />
        </view>
      </view>
      <view class="rules-pill" @click="rulesOpen = true">
        <text>交易规则</text>
        <view class="rules-tip">!</view>
      </view>
    </view>

    <view class="trade-scroll">
      <view v-if="loading" class="state-box">
        <text class="state-text">加载中...</text>
      </view>
      <view v-else-if="!visibleListings.length" class="state-box">
        <text class="state-text">{{ scope === 'mine' ? '还没有发布交易' : scope === 'participated' ? '还没有参与交易' : '暂无交易，快来发布第一笔吧' }}</text>
      </view>
      <view v-else class="listing-list">
        <view
          v-for="listing in visibleListings"
          :key="listing.id"
          class="listing-card"
        >
          <view class="card-head">
            <view class="seller-row">
              <image class="seller-avatar" :src="listing.sellerAvatar || '/static/art/avatar.png'" mode="aspectFill" />
              <view class="seller-main">
                <text class="seller-name">{{ listing.sellerName }}</text>
                <text class="seller-time">{{ formatTime(listing.createdAt) }}</text>
              </view>
            </view>
            <view class="join-pill">
              <uni-icons type="person-filled" size="12" color="#d7dbd4" />
              <text>{{ listing.offerCount }}人参与</text>
            </view>
          </view>

          <view class="listing-tags">
            <text class="type-tag" :class="`type-tag-${Number(listing.type)}`">{{ listingTypeText(listing) }}</text>
            <text v-if="listing.allowBarter && Number(listing.type) === 4" class="barter-tag">支持换物</text>
          </view>

          <text class="listing-desc">{{ listing.description || '……' }}</text>

          <view class="item-strip">
            <view
              v-for="(item, index) in visibleCardItems(listing)"
              :key="`${listing.id}-${item.key}-${index}`"
              class="item-tile"
            >
              <image v-if="item.imageUrl" class="item-image" :src="item.imageUrl" mode="aspectFill" />
              <text v-else class="item-fallback">{{ (item.name || '赏').slice(0, 1) }}</text>
            </view>
            <text v-if="listing.itemCount > 1" class="item-total">x{{ listing.itemCount }}</text>
          </view>

          <view class="card-foot">
            <view class="price-pill">
              <view v-if="Number(listing.type) !== 3" class="coin-dot small">吉</view>
              <text>{{ listingPriceText(listing) }}</text>
            </view>
            <view class="join-btn" @click="openDetail(listing)">
              <text>参与交易</text>
              <uni-icons type="right" size="14" color="#0b0f0c" />
            </view>
          </view>
        </view>

        <view v-if="loadingMore" class="load-more">加载中...</view>
        <view v-else-if="!hasMore && visibleListings.length > 0" class="load-more">没有更多了</view>
      </view>
    </view>

    <view class="publish-fab" @click="openPublish">
      <uni-icons type="paperplane-filled" size="22" color="#14170d" />
      <text>发布</text>
    </view>

    <BottomTabBar active="trade" />
    <TradeRulesModal v-model:open="rulesOpen" />
  </view>
</template>

<style scoped lang="scss">
.trade-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(150rpx + env(safe-area-inset-bottom));
  background:
    radial-gradient(circle at 50% -10%, rgba(80, 130, 46, 0.18), transparent 38%),
    #050706;
  color: #f2f4ef;
}

.trade-top {
  position: sticky;
  top: 0;
  z-index: 20;
  padding-left: 26rpx;
  padding-right: 26rpx;
  padding-bottom: 10rpx;
  background: rgba(6, 8, 7, 0.96);
  backdrop-filter: blur(12px);
}

.search-box {
  display: flex;
  align-items: center;
  gap: 14rpx;
  height: 76rpx;
  padding: 0 26rpx;
  border-radius: 40rpx;
  background: #1a1d1b;
  border: 1rpx solid rgba(255, 255, 255, 0.06);
}

.search-input {
  flex: 1;
  height: 76rpx;
  color: #eef1eb;
  font-size: 28rpx;
}

.search-placeholder {
  color: #8d958b;
}

.scope-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin-top: 24rpx;
}

.scope-actions {
  display: flex;
  align-items: center;
  gap: 10rpx;
  flex-shrink: 0;
}

.record-pill {
  padding: 8rpx 16rpx;
  border-radius: 999rpx;
  background: rgba(35, 43, 35, 0.86);
  border: 1rpx solid rgba(255, 255, 255, 0.1);
  color: #d6ded1;
  font-size: 22rpx;
  white-space: nowrap;
}

.scope-tabs {
  display: flex;
  align-items: center;
  gap: 30rpx;
}

.scope-tab {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-bottom: 14rpx;
  color: #9aa298;
  font-size: 30rpx;
  font-weight: 600;
  white-space: nowrap;
}

.scope-tab.active {
  color: #f7faf4;
  font-size: 34rpx;
}

.scope-underline {
  position: absolute;
  bottom: 4rpx;
  width: 54rpx;
  height: 8rpx;
  border-radius: 8rpx;
  background: #9ef01a;
  box-shadow: 0 0 12rpx rgba(158, 240, 26, 0.45);
}

.balance-pill {
  display: flex;
  align-items: center;
  gap: 8rpx;
  height: 56rpx;
  padding: 0 12rpx 0 8rpx;
  border-radius: 30rpx;
  background: linear-gradient(90deg, #b9ff33 0%, #72ddff 100%);
  color: #16200d;
  font-size: 24rpx;
  font-weight: 700;
  white-space: nowrap;
}

.coin-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 38rpx;
  height: 38rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, #ffe081 0%, #f6b52f 100%);
  color: #6b3b00;
  font-size: 22rpx;
  font-weight: 800;
  border: 2rpx solid rgba(255, 255, 255, 0.55);
}

.coin-dot.small {
  width: 30rpx;
  height: 30rpx;
  font-size: 18rpx;
  border-width: 1rpx;
}

.filter-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18rpx 26rpx 22rpx;
}

.filter-left {
  display: flex;
  align-items: center;
  gap: 14rpx;
}

.filter-pill {
  display: flex;
  align-items: center;
  gap: 8rpx;
  height: 54rpx;
  padding: 0 22rpx;
  border-radius: 28rpx;
  background: #141716;
  border: 1rpx solid rgba(255, 255, 255, 0.06);
  color: #eef1eb;
  font-size: 24rpx;
}

.rules-pill {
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

.trade-scroll {
  box-sizing: border-box;
}

.state-box {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 160rpx 0;
}

.state-text {
  color: #8d958b;
  font-size: 26rpx;
}

.listing-list {
  padding: 0 22rpx 40rpx;
}

.listing-card {
  margin-bottom: 22rpx;
  padding: 26rpx 24rpx 24rpx;
  border-radius: 26rpx;
  background: linear-gradient(155deg, #22271f 0%, #151815 48%, #171a17 100%);
  border: 1rpx solid rgba(255, 255, 255, 0.06);
  box-shadow: 0 12rpx 30rpx rgba(0, 0, 0, 0.25);
}

.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14rpx;
}

.seller-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
  min-width: 0;
}

.seller-avatar {
  width: 68rpx;
  height: 68rpx;
  flex: 0 0 68rpx;
  border-radius: 50%;
  background: #0b0e0c;
}

.seller-main {
  display: flex;
  flex-direction: column;
  gap: 6rpx;
  min-width: 0;
}

.seller-name {
  color: #f3f6f0;
  font-size: 28rpx;
  font-weight: 600;
}

.seller-time {
  color: #788177;
  font-size: 22rpx;
}

.join-pill {
  display: flex;
  align-items: center;
  gap: 6rpx;
  flex: 0 0 auto;
  height: 44rpx;
  padding: 0 18rpx;
  border-radius: 24rpx;
  background: rgba(255, 255, 255, 0.05);
  color: #d7dbd4;
  font-size: 22rpx;
}

.listing-tags {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-top: 18rpx;
}

.type-tag,
.barter-tag {
  padding: 4rpx 14rpx;
  border-radius: 8rpx;
  font-size: 21rpx;
  font-weight: 600;
}

.type-tag {
  background: rgba(255, 255, 255, 0.07);
  color: #d7dbd4;
}

.type-tag-2 {
  background: rgba(114, 221, 255, 0.14);
  color: #72ddff;
}

.type-tag-3 {
  background: rgba(255, 211, 107, 0.14);
  color: #ffd36b;
}

.type-tag-4 {
  background: rgba(158, 240, 26, 0.14);
  color: #b9ff37;
}

.barter-tag {
  background: rgba(255, 211, 107, 0.4);
  color: #ffd36b;
}

.listing-desc {
  display: block;
  margin-top: 14rpx;
  color: #f5f7f2;
  font-size: 28rpx;
  line-height: 1.5;
  word-break: break-word;
}

.item-strip {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-top: 22rpx;
  overflow: hidden;
}

.item-tile {
  position: relative;
  width: 136rpx;
  height: 136rpx;
  flex: 0 0 136rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 16rpx;
  background: #0e110f;
  border: 2rpx solid #2e332c;
  box-sizing: border-box;
}

.item-image {
  width: 100%;
  height: 100%;
}

.item-fallback {
  color: #8d958b;
  font-size: 40rpx;
  font-weight: 700;
}

.item-total {
  flex: 0 0 auto;
  margin-left: 2rpx;
  color: #b9beb7;
  font-size: 28rpx;
  font-weight: 600;
}

.card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin-top: 24rpx;
}

.price-pill {
  display: flex;
  align-items: center;
  gap: 10rpx;
  height: 58rpx;
  padding: 0 20rpx 0 10rpx;
  border-radius: 30rpx;
  background: linear-gradient(90deg, rgba(71, 78, 65, 0.9), rgba(38, 42, 37, 0.9));
  border: 1rpx solid rgba(255, 255, 255, 0.06);
  color: #f5b534;
  font-size: 25rpx;
  font-weight: 700;
}

.join-btn {
  display: flex;
  align-items: center;
  gap: 6rpx;
  height: 60rpx;
  padding: 0 22rpx;
  border-radius: 30rpx;
  background: linear-gradient(180deg, #b9ff37 0%, #82e61d 100%);
  color: #0b0f0c;
  font-size: 25rpx;
  font-weight: 700;
  box-shadow: 0 6rpx 18rpx rgba(158, 240, 26, 0.22);
}

.load-more {
  padding: 18rpx 0 8rpx;
  text-align: center;
  color: #727a71;
  font-size: 22rpx;
}

.publish-fab {
  position: fixed;
  right: 24rpx;
  bottom: calc(150rpx + env(safe-area-inset-bottom));
  z-index: 90;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 104rpx;
  height: 104rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, #ffd65a 0%, #f3b52f 100%);
  color: #171a10;
  box-shadow: 0 10rpx 26rpx rgba(0, 0, 0, 0.35), 0 0 0 2rpx rgba(255, 255, 255, 0.18) inset;
  font-size: 18rpx;
  font-weight: 700;
}

@media (min-width: 600px) {
  .publish-fab {
    right: calc(50% - 195px + 12px);
  }
}
</style>
