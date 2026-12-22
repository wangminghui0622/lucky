<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'

import * as tradeApi from '@/services/trade'
import type { TradeAssetItem, TradeListing, TradeOffer } from '@/services/trade'
import { currentPagePath, goLogin, hasToken, isUnauthorizedError } from '@/utils/auth'
import { randomUUID } from '@/utils/id'
import { getWindowInfoCompat } from '@/utils/system'

interface DisplayItem {
  key: string
  name: string
  imageUrl: string
  count: number
}

interface OfferAssetGroup {
  key: string
  skuId: string
  itemName: string
  imageUrl: string
  itemIds: string[]
  quantity: number
}

const sys = getWindowInfoCompat()
const statusBarHeight = ref(sys.statusBarHeight || 0)

const listingId = ref('')
const listing = ref<TradeListing | null>(null)
const loading = ref(true)
const acting = ref(false)
const submitted = ref(false)
const offers = ref<TradeOffer[]>([])
const loadingOffers = ref(false)
const acceptingOfferId = ref('')
const authOpen = ref(false)
const authForm = reactive({
  realName: '',
  idCard: '',
  phone: '',
  agreed: false,
})
const tradeConfig = ref({ bidMinBps: 7500, bidMaxBps: 12500 })
const offerOpen = ref(false)
const offerAmount = ref('')
const offerAssets = ref<TradeAssetItem[]>([])
const offerAssetsLoading = ref(false)
const offerAssetCounts = ref<Record<string, number>>({})
const pendingOfferCash = ref<number | null>(null)
const pendingOfferAssetIds = ref<string[]>([])

const listingType = computed(() => Number(listing.value?.type || 1))
const allowsBarter = computed(
  () => listingType.value === 3 || listingType.value === 4 || !!listing.value?.allowBarter,
)
const showBidRange = computed(
  () => (listingType.value === 2 || listingType.value === 4) && Number(listing.value?.priceFen || 0) > 0,
)

function formatBps(bps: number): string {
  const value = Number(bps || 0) / 100
  return Number.isInteger(value) ? String(value) : String(Number(value.toFixed(2)))
}

const bidPercentText = computed(
  () => `${formatBps(tradeConfig.value.bidMinBps)}%–${formatBps(tradeConfig.value.bidMaxBps)}%`,
)

const bidRange = computed(() => {
  const asking = Number(listing.value?.priceFen || 0)
  const minBps = Number(tradeConfig.value.bidMinBps || 7500)
  const maxBps = Number(tradeConfig.value.bidMaxBps || 12500)
  if (asking <= 0) return { minFen: 0, maxFen: 0 }
  let minFen = Math.floor((asking * minBps + 9999) / 10000)
  let maxFen = Math.floor((asking * maxBps) / 10000)
  if (minFen < 1) minFen = 1
  if (maxFen < minFen) maxFen = minFen
  return { minFen, maxFen }
})

const listingTypeLabel = computed(() => {
  if (listing.value?.typeText) return listing.value.typeText
  switch (listingType.value) {
    case 1: return '一口价'
    case 2: return '可议价'
    case 3: return '以物易物'
    case 4: return '混合'
    default: return '交易'
  }
})

const listingPriceTitle = computed(() => {
  const current = listing.value
  if (!current) return ''
  switch (listingType.value) {
    case 1: return `一口价：${formatPrice(current.priceFen)}`
    case 2: return `要价：${formatPrice(current.priceFen)}（可议价）`
    case 3: return '以物易物'
    case 4: return `要价：${formatPrice(current.priceFen)}（支持换物）`
    default: return `¥${formatPrice(current.priceFen)}`
  }
})

const offerAssetGroups = computed<OfferAssetGroup[]>(() => {
  const map = new Map<string, OfferAssetGroup>()
  for (const item of offerAssets.value) {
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
    map.set(key, { key, skuId, itemName, imageUrl, itemIds: [assetId], quantity: 1 })
  }
  return Array.from(map.values())
})

const selectedOfferAssetIds = computed(() => {
  const ids: string[] = []
  for (const group of offerAssetGroups.value) {
    const count = offerAssetCounts.value[group.key] ?? 0
    if (count > 0) ids.push(...group.itemIds.slice(0, Math.min(count, group.quantity)))
  }
  return ids
})

const selectedOfferAssetTotal = computed(() => {
  let total = 0
  for (const group of offerAssetGroups.value) {
    const count = offerAssetCounts.value[group.key] ?? 0
    if (count > 0) total += Math.min(count, group.quantity)
  }
  return total
})

const groupedItems = computed<DisplayItem[]>(() => {
  const map = new Map<string, DisplayItem>()
  for (const item of listing.value?.items ?? []) {
    const key = `${item.name}|${item.imageUrl}`
    const existing = map.get(key)
    if (existing) {
      existing.count += 1
    } else {
      map.set(key, { key, name: item.name, imageUrl: item.imageUrl, count: 1 })
    }
  }
  return Array.from(map.values())
})

const visibleItems = computed(() => groupedItems.value.slice(0, 4))
const totalItemCount = computed(() => listing.value?.itemCount || listing.value?.items?.length || 0)

const actionText = computed(() => {
  if (acting.value) return '处理中...'
  if (!listing.value) return '我要出价'
  if (Number(listing.value.status) !== 2) return '交易已结束'
  if (listing.value.isOwner) return '取消发布'
  if (submitted.value) return '已出价'
  return listingType.value === 3 ? '我要换物' : '我要出价'
})

const actionDisabled = computed(() => {
  if (acting.value || !listing.value) return true
  if (Number(listing.value.status) !== 2) return true
  return !listing.value.isOwner && submitted.value
})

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

function goBack() {
  uni.navigateBack({
    fail: () => uni.reLaunch({ url: '/pages/trade/index' }),
  })
}

async function load() {
  if (!listingId.value) {
    loading.value = false
    return
  }
  loading.value = true
  try {
    listing.value = await tradeApi.getTradeListing(listingId.value)
    await loadOffers()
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

async function loadOffers() {
  if (!listing.value || !hasToken()) {
    offers.value = []
    return
  }
  loadingOffers.value = true
  try {
    const reply = await tradeApi.listTradeOffers(listing.value.id)
    offers.value = reply.items ?? []
  } catch (err) {
    if (isUnauthorizedError(err)) {
      offers.value = []
      return
    }
    offers.value = []
  } finally {
    loadingOffers.value = false
  }
}

async function loadTradeConfig() {
  try {
    const cfg = await tradeApi.getTradeConfig()
    if (cfg && Number(cfg.bidMinBps) > 0 && Number(cfg.bidMaxBps) >= Number(cfg.bidMinBps)) {
      tradeConfig.value = { bidMinBps: Number(cfg.bidMinBps), bidMaxBps: Number(cfg.bidMaxBps) }
    }
  } catch {
    // 配置加载失败时使用默认 75%–125%
  }
}

function offerSummary(offer: TradeOffer): string {
  const parts: string[] = []
  if (Number(offer.cashFen) > 0) {
    parts.push(`现金 ¥${formatPrice(offer.cashFen)}`)
  }
  const items = offer.items ?? []
  const count = Number(offer.itemCount) || items.length
  if (count > 0) {
    const names = items.slice(0, 2).map((item) => item.name).filter(Boolean).join('、')
    const suffix = names ? `（${names}${count > 2 || items.length > 2 ? '等' : ''}）` : ''
    parts.push(`换物 ${count} 件${suffix}`)
  }
  return parts.length ? parts.join(' + ') : '无对价'
}

async function loadOfferAssets() {
  offerAssetsLoading.value = true
  try {
    const reply = await tradeApi.listTradeAssets()
    offerAssets.value = reply.items ?? []
    const next: Record<string, number> = {}
    for (const group of offerAssetGroups.value) {
      const current = offerAssetCounts.value[group.key] ?? 0
      if (current > 0) next[group.key] = Math.min(current, group.quantity)
    }
    offerAssetCounts.value = next
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    offerAssets.value = []
    uni.showToast({ title: (err as Error).message || '赏品加载失败', icon: 'none' })
  } finally {
    offerAssetsLoading.value = false
  }
}

async function openOfferModal() {
  offerAmount.value = ''
  offerAssetCounts.value = {}
  pendingOfferCash.value = null
  pendingOfferAssetIds.value = []
  offerAssets.value = []
  offerOpen.value = true
  if (allowsBarter.value) {
    await loadOfferAssets()
  }
}

function closeOfferModal() {
  if (acting.value) return
  offerOpen.value = false
}

function incOfferAsset(group: OfferAssetGroup) {
  const current = offerAssetCounts.value[group.key] ?? 0
  if (current >= group.quantity) return
  offerAssetCounts.value = { ...offerAssetCounts.value, [group.key]: current + 1 }
}

function decOfferAsset(group: OfferAssetGroup) {
  const current = offerAssetCounts.value[group.key] ?? 0
  if (current <= 0) return
  const next = { ...offerAssetCounts.value }
  if (current <= 1) {
    delete next[group.key]
  } else {
    next[group.key] = current - 1
  }
  offerAssetCounts.value = next
}

function confirmOfferModal() {
  const current = listing.value
  if (!current || acting.value) return
  const type = Number(current.type)
  const assetIds = [...selectedOfferAssetIds.value]
  let cashFen = 0
  if (type === 2) {
    const amount = Number(String(offerAmount.value || '').trim())
    if (!Number.isFinite(amount) || amount <= 0) {
      uni.showToast({ title: '请输入出价金额', icon: 'none' })
      return
    }
    cashFen = Math.round(amount * 100)
    if (cashFen <= 0) {
      uni.showToast({ title: '请输入出价金额', icon: 'none' })
      return
    }
    const { minFen, maxFen } = bidRange.value
    if (cashFen < minFen || cashFen > maxFen) {
      uni.showToast({ title: `出价需在 ¥${formatPrice(minFen)}–¥${formatPrice(maxFen)} 之间`, icon: 'none' })
      return
    }
  } else if (type === 3) {
    if (!assetIds.length) {
      uni.showToast({ title: '请选择交换赏品', icon: 'none' })
      return
    }
  } else if (type === 4) {
    const raw = String(offerAmount.value || '').trim()
    if (raw) {
      const amount = Number(raw)
      if (!Number.isFinite(amount) || amount < 0) {
        uni.showToast({ title: '请输入正确的出价金额', icon: 'none' })
        return
      }
      cashFen = Math.round(amount * 100)
    }
    if (cashFen > 0) {
      const { minFen, maxFen } = bidRange.value
      if (cashFen < minFen || cashFen > maxFen) {
        uni.showToast({ title: `现金出价需在 ¥${formatPrice(minFen)}–¥${formatPrice(maxFen)} 之间`, icon: 'none' })
        return
      }
    }
    if (cashFen === 0 && !assetIds.length) {
      uni.showToast({ title: '请填写出价金额或选择换物赏品', icon: 'none' })
      return
    }
  }
  pendingOfferCash.value = cashFen
  pendingOfferAssetIds.value = assetIds
  offerOpen.value = false
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  authOpen.value = true
}

function acceptOffer(offer: TradeOffer) {
  const current = listing.value
  if (!current || acceptingOfferId.value) return
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  uni.showModal({
    title: '接受出价',
    content: `确认接受该出价并成交？买家支付：${offerSummary(offer)}，系统将自动完成钱款与商品交割。`,
    confirmText: '确认成交',
    cancelText: '再想想',
    success: (res) => {
      if (!res.confirm) return
      void confirmAcceptOffer(current.id, offer.offerId)
    },
  })
}

async function confirmAcceptOffer(listingKey: string, offerId: string) {
  acceptingOfferId.value = offerId
  try {
    await tradeApi.acceptTradeOffer(listingKey, offerId, randomUUID())
    uni.showToast({ title: '交易成功，已完成交割', icon: 'success' })
    await load()
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '成交失败', icon: 'none' })
  } finally {
    acceptingOfferId.value = ''
  }
}

function handleAction() {
  const current = listing.value
  if (!current || actionDisabled.value) return
  if (!hasToken()) {
    goLogin(currentPagePath())
    return
  }
  if (current.isOwner) {
    uni.showModal({
      title: '取消发布',
      content: '确认取消该笔交易吗？取消后赏品会退回吉仓。',
      confirmText: '确认取消',
      cancelText: '再想想',
      success: (res) => {
        if (res.confirm) void cancelListing()
      },
    })
    return
  }
  if (Number(current.type) === 1) {
    pendingOfferCash.value = current.priceFen
    pendingOfferAssetIds.value = []
    authOpen.value = true
    return
  }
  void openOfferModal()
}

function closeAuthModal() {
  if (acting.value) return
  authOpen.value = false
}

function showAgreement() {
  uni.showModal({
    title: '敏感信息处理征求同意函',
    content: '为保障交易安全，平台将在您出价时收集真实姓名、身份证号及手机号码，仅用于交易身份核验与争议处理，未经您的同意不会向第三方披露。',
    showCancel: false,
  })
}

async function confirmAuthAndOffer() {
  if (acting.value) return
  const name = authForm.realName.trim()
  const idCard = authForm.idCard.trim().toUpperCase()
  const phone = authForm.phone.trim()
  if (!name) {
    uni.showToast({ title: '请输入真实姓名', icon: 'none' })
    return
  }
  if (!/^[\u4e00-\u9fa5A-Za-z·]{2,20}$/.test(name)) {
    uni.showToast({ title: '请输入正确的真实姓名', icon: 'none' })
    return
  }
  if (!/^[1-9]\d{5}(18|19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dX]$/.test(idCard)) {
    uni.showToast({ title: '请输入正确的身份证号', icon: 'none' })
    return
  }
  if (!/^1[3-9]\d{9}$/.test(phone)) {
    uni.showToast({ title: '请输入正确的手机号码', icon: 'none' })
    return
  }
  if (!authForm.agreed) {
    uni.showToast({ title: '请先同意《敏感信息处理征求同意函》', icon: 'none' })
    return
  }
  authForm.idCard = idCard
  authOpen.value = false
  await submitOffer()
}

async function submitOffer() {
  const current = listing.value
  if (!current || acting.value) return
  const cashFen = Number(pendingOfferCash.value ?? 0)
  const assetIds = [...pendingOfferAssetIds.value]
  acting.value = true
  try {
    await tradeApi.createTradeOffer(current.id, { amountFen: cashFen, assetIds }, randomUUID())
    submitted.value = true
    const title = Number(current.type) === 3 ? '换物出价成功，等待卖家确认' : '出价成功，等待卖家确认'
    uni.showToast({ title, icon: 'none' })
    await load()
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '出价失败', icon: 'none' })
  } finally {
    acting.value = false
  }
}

async function cancelListing() {
  const current = listing.value
  if (!current || acting.value) return
  acting.value = true
  try {
    await tradeApi.cancelTradeListing(current.id, randomUUID())
    uni.showToast({ title: '已取消发布', icon: 'none' })
    await load()
  } catch (err) {
    if (isUnauthorizedError(err)) {
      goLogin(currentPagePath())
      return
    }
    uni.showToast({ title: (err as Error).message || '取消失败', icon: 'none' })
  } finally {
    acting.value = false
  }
}

onLoad((query?: Record<string, string | undefined>) => {
  listingId.value = String(query?.id ?? '')
})

onShow(() => {
  void loadTradeConfig()
  void load()
})
</script>

<template>
  <view class="detail-page">
    <view class="detail-top" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="top-back" @click="goBack">
        <uni-icons type="left" size="26" color="#f4f6f2" />
        <text>返回</text>
      </view>
    </view>

    <view v-if="loading" class="state-box">
      <text class="state-text">加载中...</text>
    </view>
    <view v-else-if="!listing" class="state-box">
      <text class="state-text">交易不存在或已下架</text>
    </view>
    <template v-else>
      <view class="detail-card">
        <view class="seller-row">
          <image class="seller-avatar" :src="listing.sellerAvatar || '/static/art/avatar.png'" mode="aspectFill" />
          <view class="seller-main">
            <view class="seller-name-row">
              <text class="seller-name">{{ listing.sellerName }}</text>
              <text class="type-pill" :class="`type-pill-${listingType}`">{{ listingTypeLabel }}</text>
            </view>
            <text class="seller-time">{{ formatTime(listing.createdAt) }}</text>
          </view>
        </view>

        <text class="detail-desc">{{ listing.description || '……' }}</text>

        <view class="item-strip">
          <view
            v-for="item in visibleItems"
            :key="item.key"
            class="item-tile"
          >
            <image v-if="item.imageUrl" class="item-image" :src="item.imageUrl" mode="aspectFill" />
            <text v-else class="item-fallback">{{ (item.name || '赏').slice(0, 1) }}</text>
          </view>
          <text v-if="totalItemCount > 1" class="item-total">x{{ totalItemCount }}</text>
        </view>

        <view class="price-block">
          <view class="price-row">
            <view v-if="listingType !== 3" class="coin-dot">吉</view>
            <text>{{ listingPriceTitle }}</text>
          </view>
          <view v-if="showBidRange" class="bid-range-tip">
            <text>现金出价范围：¥{{ formatPrice(bidRange.minFen) }}–¥{{ formatPrice(bidRange.maxFen) }}（要价的 {{ bidPercentText }}）</text>
            <text v-if="listingType === 4" class="bid-range-sub">也可仅选择赏品交换</text>
          </view>
        </view>
      </view>

      <view v-if="hasToken()" class="offer-card">
        <view class="offer-head">
          <text class="offer-title">{{ listing.isOwner ? '收到的出价' : '我的出价' }}</text>
          <text class="offer-count">{{ offers.length }} 条</text>
        </view>
        <view v-if="loadingOffers" class="offer-empty">加载中...</view>
        <view v-else-if="!offers.length" class="offer-empty">暂无出价</view>
        <view v-else class="offer-list">
          <view v-for="offer in offers" :key="offer.offerId" class="offer-item">
            <view class="offer-line">
              <view class="offer-main">
                <text class="offer-buyer">{{ listing.isOwner ? offer.buyerName : '我的出价' }}</text>
                <text class="offer-time">{{ formatTime(offer.createdAt) }}</text>
              </view>
              <view v-if="offer.cashFen > 0" class="offer-price">
                <view class="coin-dot small">吉</view>
                <text>{{ formatPrice(offer.cashFen) }}</text>
              </view>
              <view class="offer-side">
                <text class="offer-status" :class="`offer-status-${offer.status}`">{{ offer.statusText }}</text>
                <view
                  v-if="listing.isOwner && Number(listing.status) === 2 && Number(offer.status) === 1"
                  class="accept-btn"
                  :class="{ disabled: acceptingOfferId === offer.offerId }"
                  @click="acceptOffer(offer)"
                >
                  {{ acceptingOfferId === offer.offerId ? '处理中...' : '接受出价' }}
                </view>
              </view>
            </view>
            <view v-if="offer.items && offer.items.length" class="offer-items">
              <text class="offer-items-label">换物</text>
              <view v-for="asset in offer.items.slice(0, 4)" :key="asset.assetId" class="offer-item-thumb">
                <image v-if="asset.imageUrl" class="offer-item-image" :src="asset.imageUrl" mode="aspectFill" />
                <text v-else class="offer-item-fallback">{{ (asset.name || '赏').slice(0, 1) }}</text>
              </view>
              <text class="offer-items-more">x{{ offer.itemCount || offer.items.length }}</text>
            </view>
            <text v-else-if="offer.cashFen <= 0" class="offer-items-label">以物易物</text>
          </view>
        </view>
      </view>

      <view class="detail-footer">
        <view class="action-btn" :class="{ disabled: actionDisabled }" @click="handleAction">
          {{ actionText }}
        </view>
      </view>
    </template>

    <view v-if="offerOpen" class="auth-mask" @click="closeOfferModal">
      <view class="auth-panel offer-panel" @click.stop>
        <view class="auth-head">
          <text class="auth-title">{{ listingType === 3 ? '换物出价' : '我要出价' }}</text>
          <view class="auth-close" @click="closeOfferModal">×</view>
        </view>
        <view class="auth-body offer-body">
          <view v-if="listingType === 2 || listingType === 4" class="offer-field">
            <text class="offer-field-label">{{ listingType === 4 ? '现金出价（选填）' : '出价金额' }}</text>
            <view class="offer-amount-wrap">
              <text class="price-symbol">¥</text>
              <input
                v-model="offerAmount"
                class="offer-amount-input"
                type="digit"
                :placeholder="listingType === 2 ? '请输入出价金额' : '不填则仅以赏品交换'"
                placeholder-class="auth-placeholder"
              />
            </view>
            <text class="offer-range-tip">
              要价 ¥{{ formatPrice(listing?.priceFen ?? 0) }}，现金出价范围 ¥{{ formatPrice(bidRange.minFen) }}–¥{{ formatPrice(bidRange.maxFen) }}（{{ bidPercentText }}）
            </text>
          </view>

          <view v-if="allowsBarter" class="offer-field">
            <view class="offer-field-head">
              <text class="offer-field-label">{{ listingType === 3 ? '选择交换赏品' : '补充换物赏品（选填）' }}</text>
              <text class="offer-picked">已选 {{ selectedOfferAssetTotal }} 件</text>
            </view>
            <text v-if="listingType === 3" class="offer-range-tip">请选择您吉仓中的赏品进行交换，成交后自动交割给卖家。</text>
            <view v-if="offerAssetsLoading" class="offer-assets-state">加载中...</view>
            <view v-else-if="!offerAssetGroups.length" class="offer-assets-state">暂无可用于换物的赏品</view>
            <scroll-view v-else scroll-y class="offer-assets-scroll" :show-scrollbar="false">
              <view v-for="group in offerAssetGroups" :key="group.key" class="offer-asset-row">
                <image v-if="group.imageUrl" class="offer-asset-thumb" :src="group.imageUrl" mode="aspectFill" />
                <view v-else class="offer-asset-thumb offer-asset-fallback">{{ (group.itemName || '赏').slice(0, 1) }}</view>
                <view class="offer-asset-info">
                  <text class="offer-asset-name">{{ group.itemName }}</text>
                  <text class="offer-asset-qty">可用 {{ group.quantity }} 件</text>
                </view>
                <view class="offer-stepper">
                  <view
                    class="step-btn"
                    :class="{ muted: (offerAssetCounts[group.key] || 0) <= 0 }"
                    @click="decOfferAsset(group)"
                  >−</view>
                  <text class="step-num">{{ offerAssetCounts[group.key] || 0 }}</text>
                  <view
                    class="step-btn"
                    :class="{ muted: (offerAssetCounts[group.key] || 0) >= group.quantity }"
                    @click="incOfferAsset(group)"
                  >+</view>
                </view>
              </view>
            </scroll-view>
          </view>

          <view class="offer-submit" :class="{ disabled: acting }" @click="confirmOfferModal">下一步</view>
        </view>
      </view>
    </view>

    <view v-if="authOpen" class="auth-mask" @click="closeAuthModal">
      <view class="auth-panel" @click.stop>
        <view class="auth-head">
          <text class="auth-title">认证信息</text>
          <view class="auth-close" @click="closeAuthModal">×</view>
        </view>
        <view class="auth-body">
          <view class="auth-row">
            <text class="auth-label">真实姓名:</text>
            <input
              v-model="authForm.realName"
              class="auth-input"
              maxlength="20"
              placeholder="请输入真实姓名"
              placeholder-class="auth-placeholder"
            />
          </view>
          <view class="auth-row">
            <text class="auth-label">身份证号:</text>
            <input
              v-model="authForm.idCard"
              class="auth-input"
              maxlength="18"
              placeholder="请输入身份证号"
              placeholder-class="auth-placeholder"
            />
          </view>
          <view class="auth-row">
            <text class="auth-label">手机号码:</text>
            <input
              v-model="authForm.phone"
              class="auth-input"
              type="number"
              maxlength="11"
              placeholder="请输入手机号码"
              placeholder-class="auth-placeholder"
            />
          </view>
          <view class="auth-agree">
            <view class="auth-check" :class="{ checked: authForm.agreed }" @click="authForm.agreed = !authForm.agreed">
              <text v-if="authForm.agreed" class="auth-check-mark">✓</text>
            </view>
            <text class="auth-agree-text">我已同意</text>
            <text class="auth-agree-link" @click="showAgreement">《敏感信息处理征求同意函》</text>
          </view>
          <view class="auth-confirm" :class="{ disabled: acting }" @click="confirmAuthAndOffer">确认</view>
        </view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.detail-page {
  min-height: 100vh;
  box-sizing: border-box;
  padding-bottom: calc(170rpx + env(safe-area-inset-bottom));
  background: #050706;
  color: #f3f5f1;
}

.detail-top {
  padding-left: 24rpx;
  padding-right: 24rpx;
  padding-bottom: 10rpx;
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

.state-box {
  display: flex;
  justify-content: center;
  padding: 180rpx 0;
}

.state-text {
  color: #8d958b;
  font-size: 26rpx;
}

.detail-card {
  margin: 0;
  padding: 34rpx 28rpx 14rpx;
  border-radius: 34rpx 34rpx 0 0;
  background: #181a18;
  border-top: 1rpx solid rgba(255, 255, 255, 0.05);
}

.seller-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.seller-avatar {
  width: 72rpx;
  height: 72rpx;
  flex: 0 0 72rpx;
  border-radius: 50%;
  background: #0b0e0c;
}

.seller-main {
  display: flex;
  flex-direction: column;
  gap: 6rpx;
  min-width: 0;
}

.seller-name-row {
  display: flex;
  align-items: center;
  gap: 12rpx;
  min-width: 0;
}

.seller-name {
  color: #f3f6f0;
  font-size: 29rpx;
  font-weight: 600;
}

.type-pill {
  flex: 0 0 auto;
  padding: 2rpx 12rpx;
  border-radius: 8rpx;
  background: rgba(255, 255, 255, 0.08);
  color: #d7dbd4;
  font-size: 20rpx;
  font-weight: 600;
}

.type-pill-2 {
  background: rgba(114, 221, 255, 0.14);
  color: #72ddff;
}

.type-pill-3 {
  background: rgba(255, 211, 107, 0.14);
  color: #ffd36b;
}

.type-pill-4 {
  background: rgba(158, 240, 26, 0.14);
  color: #b9ff37;
}

.seller-time {
  color: #788177;
  font-size: 22rpx;
}

.detail-desc {
  display: block;
  margin-top: 30rpx;
  color: #f5f7f2;
  font-size: 33rpx;
  font-weight: 600;
  line-height: 1.5;
  word-break: break-word;
}

.item-strip {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-top: 26rpx;
  overflow: hidden;
}

.item-tile {
  position: relative;
  width: 152rpx;
  height: 152rpx;
  flex: 0 0 152rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 18rpx;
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
  font-size: 42rpx;
  font-weight: 700;
}

.item-total {
  flex: 0 0 auto;
  margin-left: 2rpx;
  color: #b9beb7;
  font-size: 30rpx;
  font-weight: 600;
}

.price-block {
  margin: 30rpx -28rpx 0;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.02), rgba(255, 255, 255, 0.075), rgba(255, 255, 255, 0.02));
}

.price-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  padding: 24rpx 0;
  color: #f5b534;
  font-size: 34rpx;
  font-weight: 700;
}

.bid-range-tip {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6rpx;
  padding: 0 24rpx 20rpx;
  color: #c8cfc5;
  font-size: 22rpx;
  line-height: 1.4;
  text-align: center;
}

.bid-range-sub {
  color: #9aa298;
  font-size: 21rpx;
}

.coin-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44rpx;
  height: 44rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, #ffe081 0%, #f6b52f 100%);
  color: #6b3b00;
  font-size: 23rpx;
  font-weight: 800;
  border: 2rpx solid rgba(255, 255, 255, 0.55);
}

.offer-card {
  margin-top: 16rpx;
  padding: 26rpx 24rpx;
  border-radius: 24rpx;
  background: #181a18;
  border: 1rpx solid rgba(255, 255, 255, 0.05);
}

.offer-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.offer-title {
  color: #f4f6f2;
  font-size: 30rpx;
  font-weight: 700;
}

.offer-count {
  color: #8d958b;
  font-size: 24rpx;
}

.offer-empty {
  padding: 40rpx 0 20rpx;
  text-align: center;
  color: #8d958b;
  font-size: 25rpx;
}

.offer-list {
  display: flex;
  flex-direction: column;
  gap: 14rpx;
  margin-top: 18rpx;
}

.offer-item {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
  padding: 18rpx 16rpx;
  border-radius: 16rpx;
  background: #222522;
}

.offer-line {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.offer-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}

.offer-items {
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding-top: 10rpx;
  border-top: 1rpx solid rgba(255, 255, 255, 0.05);
}

.offer-items-label {
  color: #8d958b;
  font-size: 21rpx;
  white-space: nowrap;
}

.offer-item-thumb {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 52rpx;
  height: 52rpx;
  flex: 0 0 52rpx;
  overflow: hidden;
  border-radius: 10rpx;
  background: #101210;
  border: 1rpx solid #2e332c;
  box-sizing: border-box;
}

.offer-item-image {
  width: 100%;
  height: 100%;
}

.offer-item-fallback {
  color: #8d958b;
  font-size: 22rpx;
  font-weight: 700;
}

.offer-items-more {
  color: #b9beb7;
  font-size: 22rpx;
  font-weight: 600;
}

.offer-buyer {
  color: #f2f5ef;
  font-size: 26rpx;
  font-weight: 600;
}

.offer-time {
  color: #7f877d;
  font-size: 21rpx;
}

.offer-price {
  display: flex;
  align-items: center;
  gap: 6rpx;
  color: #ffd36b;
  font-size: 28rpx;
  font-weight: 700;
}

.offer-side {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8rpx;
}

.offer-status {
  color: #9aa198;
  font-size: 22rpx;
}

.offer-status-1 {
  color: #ffd36b;
}

.offer-status-2 {
  color: #9ef01a;
}

.accept-btn {
  padding: 8rpx 18rpx;
  border-radius: 999rpx;
  background: linear-gradient(180deg, #bdf548 0%, #8ed61f 100%);
  color: #141a0a;
  font-size: 23rpx;
  font-weight: 700;
}

.accept-btn.disabled {
  opacity: 0.5;
}

.detail-footer {
  position: fixed;
  left: 0;
  right: 0;
  bottom: calc(36rpx + env(safe-area-inset-bottom));
  z-index: 30;
  display: flex;
  justify-content: center;
}

.action-btn {
  width: 360rpx;
  height: 86rpx;
  line-height: 86rpx;
  text-align: center;
  border-radius: 44rpx;
  background: linear-gradient(180deg, #b9ff37 0%, #82e61d 100%);
  color: #0b0f0c;
  font-size: 32rpx;
  font-weight: 700;
  box-shadow: 0 10rpx 24rpx rgba(0, 0, 0, 0.35);
}

.action-btn.disabled {
  opacity: 0.55;
}

.auth-mask {
  position: fixed;
  inset: 0;
  z-index: 240;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 42rpx;
  background: rgba(0, 0, 0, 0.62);
}

.auth-panel {
  width: 100%;
  border-radius: 34rpx;
  overflow: hidden;
  background: #181b18;
  box-shadow: 0 30rpx 70rpx rgba(0, 0, 0, 0.5);
}

.auth-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 38rpx 32rpx;
  background: linear-gradient(100deg, #c0f04e 0%, #a4e53b 100%);
}

.auth-title {
  color: #12170b;
  font-size: 40rpx;
  font-weight: 800;
  letter-spacing: 2rpx;
}

.auth-close {
  width: 56rpx;
  height: 56rpx;
  line-height: 52rpx;
  text-align: center;
  border-radius: 50%;
  background: rgba(15, 18, 12, 0.88);
  color: #ffffff;
  font-size: 40rpx;
  box-sizing: border-box;
}

.auth-body {
  padding: 42rpx 34rpx 38rpx;
}

.auth-row {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-bottom: 28rpx;
}

.auth-label {
  flex: 0 0 132rpx;
  color: #f5f7f2;
  font-size: 29rpx;
  font-weight: 700;
  white-space: nowrap;
}

.auth-input {
  flex: 1;
  min-width: 0;
  height: 86rpx;
  padding: 0 24rpx;
  border-radius: 16rpx;
  background: #2a2d2a;
  color: #f4f7f2;
  font-size: 28rpx;
  box-sizing: border-box;
}

.auth-placeholder {
  color: #7c837a;
}

.auth-agree {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6rpx;
  margin-top: 12rpx;
  padding-left: 4rpx;
}

.auth-check {
  width: 34rpx;
  height: 34rpx;
  flex: 0 0 34rpx;
  margin-right: 8rpx;
  border-radius: 50%;
  border: 2rpx solid #7f867d;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
}

.auth-check.checked {
  background: #a4e83a;
  border-color: #a4e83a;
}

.auth-check-mark {
  color: #12170b;
  font-size: 22rpx;
  font-weight: 800;
  line-height: 1;
}

.auth-agree-text {
  color: #d7dcd4;
  font-size: 25rpx;
}

.auth-agree-link {
  color: #a4e83a;
  font-size: 25rpx;
  font-weight: 600;
}

.auth-confirm {
  width: 330rpx;
  height: 88rpx;
  line-height: 88rpx;
  margin: 40rpx auto 0;
  text-align: center;
  border-radius: 46rpx;
  background: linear-gradient(180deg, #a9cf4c 0%, #7c9f2c 100%);
  color: #141a0e;
  font-size: 33rpx;
  font-weight: 700;
  letter-spacing: 2rpx;
}

.auth-confirm.disabled {
  opacity: 0.55;
}

.offer-panel {
  display: flex;
  flex-direction: column;
  max-height: 84vh;
}

.offer-body {
  max-height: calc(84vh - 116rpx);
  overflow-y: auto;
  padding: 32rpx 30rpx 34rpx;
}

.offer-field {
  margin-bottom: 28rpx;
}

.offer-field-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
}

.offer-field-label {
  display: block;
  margin-bottom: 14rpx;
  color: #f5f7f2;
  font-size: 28rpx;
  font-weight: 700;
}

.offer-field-head .offer-field-label {
  margin-bottom: 0;
}

.offer-picked {
  color: #9ef01a;
  font-size: 23rpx;
  font-weight: 600;
}

.offer-amount-wrap {
  display: flex;
  align-items: center;
  gap: 12rpx;
  height: 84rpx;
  padding: 0 22rpx;
  border-radius: 16rpx;
  background: #2a2d2a;
}

.offer-amount-input {
  flex: 1;
  min-width: 0;
  height: 84rpx;
  color: #f4f7f2;
  font-size: 30rpx;
}

.offer-range-tip {
  display: block;
  margin-top: 12rpx;
  color: #8f978c;
  font-size: 22rpx;
  line-height: 1.5;
}

.offer-field-head + .offer-range-tip {
  margin-top: 8rpx;
}

.offer-assets-state {
  margin-top: 16rpx;
  padding: 40rpx 0;
  border-radius: 16rpx;
  background: #202320;
  color: #8d958b;
  font-size: 24rpx;
  text-align: center;
}

.offer-assets-scroll {
  max-height: 340rpx;
  margin-top: 16rpx;
}

.offer-asset-row {
  display: flex;
  align-items: center;
  gap: 14rpx;
  padding: 12rpx 4rpx;
}

.offer-asset-thumb {
  width: 76rpx;
  height: 76rpx;
  flex: 0 0 76rpx;
  overflow: hidden;
  border-radius: 12rpx;
  background: #101210;
  border: 1rpx solid #2e332c;
  box-sizing: border-box;
}

.offer-asset-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  color: #8d958b;
  font-size: 28rpx;
  font-weight: 700;
}

.offer-asset-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}

.offer-asset-name {
  overflow: hidden;
  color: #eef1eb;
  font-size: 25rpx;
  font-weight: 600;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.offer-asset-qty {
  color: #7f877d;
  font-size: 21rpx;
}

.offer-stepper {
  display: flex;
  align-items: center;
  flex: 0 0 auto;
  width: 150rpx;
  height: 52rpx;
  border-radius: 999rpx;
  background: #2a2e2a;
}

.step-btn {
  width: 46rpx;
  height: 46rpx;
  line-height: 44rpx;
  text-align: center;
  color: #f5f7f2;
  font-size: 32rpx;
  font-weight: 500;
}

.step-btn.muted {
  color: #646a63;
}

.step-num {
  flex: 1;
  text-align: center;
  color: #f5f7f2;
  font-size: 24rpx;
  font-weight: 700;
}

.offer-submit {
  width: 330rpx;
  height: 86rpx;
  line-height: 86rpx;
  margin: 10rpx auto 0;
  text-align: center;
  border-radius: 44rpx;
  background: linear-gradient(180deg, #b9ff37 0%, #82e61d 100%);
  color: #0b0f0c;
  font-size: 31rpx;
  font-weight: 700;
}

.offer-submit.disabled {
  opacity: 0.55;
}
</style>
