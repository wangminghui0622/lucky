<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { onPullDownRefresh, onReady, onShow } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import BottomTabBar from '@/components/BottomTabBar.vue'
import HorizontalScroll from '@/components/HorizontalScroll.vue'
import * as bannerApi from '@/services/banner'
import * as drawApi from '@/services/draw'
import * as gashaponApi from '@/services/gashapon'
import * as memoryMatchApi from '@/services/memoryMatch'
import * as rollingApi from '@/services/rolling'
import * as userApi from '@/services/user'
import { useAuthStore } from '@/store/authStore'

import type { BoxItem, MemoryMatchConfigSummary, PlayPoolSummary } from '@/services/types'

type CategoryKey = 'hot' | 'lucky' | 'infinite' | 'match'
type CardKind = 'box' | 'gashapon'

interface HomeCard {
  key: string
  name: string
  price: string
  image: string
  soldOut: boolean
  kind: CardKind
  boxId?: number
  poolId?: number
}

interface BannerSlide {
  key: string
  title: string
  price: string
  art: string
  imageUrl?: string
  dbBanner?: boolean
  kind: CardKind | 'brand'
  boxId?: number
  poolId?: number
}

const { t } = useI18n()
const auth = useAuthStore()

const sys = uni.getSystemInfoSync()
const statusBarHeight = ref(sys.statusBarHeight || 0)
const capsuleRight = ref(0)
try {
  // #ifdef MP-WEIXIN
  const rect = (uni as any).getMenuButtonBoundingClientRect?.()
  if (rect) {
    capsuleRight.value = Math.max(0, (sys.windowWidth || 0) - rect.left + 8)
  }
  // #endif
} catch {
  capsuleRight.value = 0
}

const rpxScale = (sys.windowWidth || 375) / 750
const topHeight = ref((sys.statusBarHeight || 0) + Math.ceil(180 * rpxScale))

function measureTop() {
  uni.createSelectorQuery()
    .select('.home-top')
    .boundingClientRect((rect) => {
      const info = Array.isArray(rect) ? rect[0] : rect
      if (info && info.height) {
        topHeight.value = Math.ceil(info.height)
      }
    })
    .exec()
}

onReady(() => {
  nextTick(() => measureTop())
})

const loading = ref(true)
const boxes = ref<BoxItem[]>([])
const gashaponPools = ref<PlayPoolSummary[]>([])
const matchPools = ref<MemoryMatchConfigSummary[]>([])
const activeCategory = ref<CategoryKey>('hot')
const bannerIndex = ref(0)
const homeBanners = ref<bannerApi.HomeBannerItem[]>([])

const liveNotices = ref<string[]>([])
const notices = computed(() => [t('home.notice1'), t('home.notice2'), t('home.notice3'), ...liveNotices.value])

const categories = computed(() => [
  { key: 'hot' as const, label: t('home.categories.hot') },
  { key: 'lucky' as const, label: t('home.categories.lucky') },
  { key: 'infinite' as const, label: t('home.categories.infinite') },
  { key: 'match' as const, label: t('home.categories.match') },
])

function defaultQuickEntries(): bannerApi.HomeQuickEntry[] {
  return [
    { id: 1, key: 'dig', name: t('home.quick.dig'), icon: '⛏', iconUrl: '', background: 'linear-gradient(145deg, #b6ff3b, #42c94f)', action: 'dig', path: '/pages/dig/index', sort: 1 },
    { id: 2, key: 'codex', name: t('home.quick.codex'), icon: '📖', iconUrl: '', background: 'linear-gradient(145deg, #ffd85a, #ff9f1a)', action: 'codex', path: '', sort: 2 },
    { id: 3, key: 'community', name: t('home.quick.community'), icon: '💬', iconUrl: '', background: 'linear-gradient(145deg, #8dff9d, #24c46a)', action: 'community', path: '', sort: 3 },
    { id: 4, key: 'exchange', name: t('home.quick.exchange'), icon: '🎁', iconUrl: '', background: 'linear-gradient(145deg, #ff9bd2, #b15cff)', action: 'exchange', path: '/pages/campaigns/index', sort: 4 },
    { id: 5, key: 'benefits', name: t('home.quick.benefits'), icon: '⚡', iconUrl: '', background: 'linear-gradient(145deg, #8fe8ff, #2b9bff)', action: 'benefits', path: '/pages/tasks/index', sort: 5 },
  ]
}

const quickEntries = ref<bannerApi.HomeQuickEntry[]>(defaultQuickEntries())

const heroArts = ['/static/art/hero-1.png', '/static/art/hero-2.png', '/static/art/hero-3.png']

function boxArt(boxId: number | undefined): string {
  const id = Number(boxId ?? 1)
  const index = ((id - 1) % 3 + 3) % 3
  return `/static/art/box-${index + 1}.png`
}

function boxImage(box: BoxItem): string {
  return box.coverImage || box.coverThumb || boxArt(box.boxId)
}

function toCard(box: BoxItem): HomeCard {
  return {
    key: `box-${box.boxId}`,
    name: box.boxName,
    price: box.price,
    image: boxImage(box),
    soldOut: box.soldOut,
    kind: 'box',
    boxId: box.boxId,
  }
}

const infiniteCards = computed<HomeCard[]>(() => boxes.value.map(toCard))

interface MatchCard {
  key: string
  name: string
  price: string
  image: string
  rounds: number
  maxPairCount: number
  configId: number
}

const matchCards = computed<MatchCard[]>(() =>
  matchPools.value.map((pool) => ({
    key: `match-${pool.configId}`,
    name: pool.name,
    price: pool.purchasePrice,
    image: pool.coverImage || '/static/art/hero-1.png',
    rounds: Number(pool.roundsPerPurchase ?? 1),
    maxPairCount: Number(pool.maxPairCount ?? 3),
    configId: Number(pool.configId),
  })),
)

const luckyCards = computed<HomeCard[]>(() =>
  gashaponPools.value.map((pool) => ({
    key: `gashapon-${pool.poolId}`,
    name: pool.name,
    price: pool.price,
    image: pool.coverImage || '/static/art/gashapon.png',
    soldOut: pool.soldOut || pool.remainingTickets <= 0,
    kind: 'gashapon' as const,
    poolId: pool.poolId,
  })),
)

// 热门推荐只露出前 5 个，分类页展开全部。
const hotLuckyCards = computed(() => luckyCards.value.slice(0, 5))

const bannerSlides = computed<BannerSlide[]>(() => {
  if (homeBanners.value.length) {
    return homeBanners.value.map((banner) => {
      const targetPoolId = Number(banner.targetPoolId || 0)
      return {
        key: `db-banner-${banner.id}`,
        title: banner.name,
        price: '',
        art: heroArts[0],
        imageUrl: banner.imageUrl,
        dbBanner: true,
        kind: targetPoolId > 0 ? ('gashapon' as const) : ('brand' as const),
        poolId: targetPoolId > 0 ? targetPoolId : undefined,
      }
    })
  }
  if (boxes.value.length) {
    return boxes.value.slice(0, 3).map((box, index) => ({
      key: `banner-${box.boxId}`,
      title: box.boxName,
      price: box.price,
      art: heroArts[index % heroArts.length],
      kind: 'box' as const,
      boxId: box.boxId,
    }))
  }
  if (gashaponPools.value.length) {
    return gashaponPools.value.slice(0, 3).map((pool, index) => ({
      key: `banner-gashapon-${pool.poolId}`,
      title: pool.name,
      price: pool.price,
      art: heroArts[index % heroArts.length],
      kind: 'gashapon' as const,
      poolId: pool.poolId,
    }))
  }
  return [
    {
      key: 'banner-brand',
      title: t('home.brand'),
      price: '',
      art: heroArts[0],
      kind: 'brand' as const,
    },
  ]
})

// 轮播图和快捷入口只属于“热门推荐”；吉祥赏/无限赏/对对碰只展示对应分类列表。
const showHomeHero = computed(() => activeCategory.value === 'hot')
const showLucky = computed(() => activeCategory.value === 'hot' || activeCategory.value === 'lucky')
const showInfinite = computed(() => activeCategory.value === 'hot' || activeCategory.value === 'infinite')
const showMatch = computed(() => activeCategory.value === 'hot' || activeCategory.value === 'match')

async function refreshProfile() {
  if (auth.user) return
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 401 由请求适配器统一处理
  }
}

async function load() {
  loading.value = true
  const [boxResult, gasResult, matchResult, winsResult, bannerResult, quickResult] = await Promise.allSettled([
    drawApi.listBoxes(),
    gashaponApi.listPlayPools('gashapon'),
    memoryMatchApi.listMemoryMatchConfigs(),
    rollingApi.listRecentWins({ marqueeOnly: true, limit: 5 }),
    bannerApi.listBanners(),
    bannerApi.listHomeEntries(),
  ])
  homeBanners.value =
    bannerResult.status === 'fulfilled'
      ? (bannerResult.value.items ?? []).filter((item) => !!String(item.imageUrl || '').trim())
      : []
  if (quickResult.status === 'fulfilled' && (quickResult.value.items ?? []).length > 0) {
    quickEntries.value = quickResult.value.items
  }
  if (boxResult.status === 'fulfilled') {
    boxes.value = boxResult.value.list ?? []
  } else {
    boxes.value = []
  }
  gashaponPools.value = gasResult.status === 'fulfilled' ? gasResult.value : []
  matchPools.value = matchResult.status === 'fulfilled' ? (matchResult.value.configs ?? []) : []
  if (winsResult.status === 'fulfilled') {
    liveNotices.value = (winsResult.value.wins ?? []).map((win) => {
      const suffix = String(win.userId).padStart(4, '0').slice(-4)
      return `${t('rolling.userMask', { suffix })} ${t('rolling.winText', { entry: win.entryName })}`
    })
  } else {
    liveNotices.value = []
  }
  loading.value = false
}

function hideNativeTabBar() {
  try {
    uni.hideTabBar({ animation: false, fail: () => {} })
  } catch {
    // H5 下无原生 tabBar 时忽略
  }
}

onShow(() => {
  hideNativeTabBar()
  void refreshProfile()
  void load()
})

onPullDownRefresh(async () => {
  await Promise.allSettled([refreshProfile(), load()])
  uni.stopPullDownRefresh()
})

function onCategoryTap(key: string) {
  activeCategory.value = key as CategoryKey
  // 分类栏吸顶：切换后回到内容顶部，避免停留在上一分类的滚动位置。
  nextTick(() => {
    uni.pageScrollTo({ scrollTop: 0, duration: 200 })
  })
}

function goSearch() {
  uni.navigateTo({ url: '/pages/boxes/index?focus=1' })
}

function gashaponUrl(poolId?: number): string {
  return poolId ? `/pages/gashapon/index?configId=${poolId}` : '/pages/gashapon/list'
}

function goMore(kind: 'lucky' | 'infinite') {
  if (kind === 'lucky') {
    uni.navigateTo({ url: '/pages/gashapon/list' })
    return
  }
  uni.navigateTo({ url: '/pages/boxes/index' })
}

function goMatchList() {
  uni.navigateTo({ url: '/pages/memory-match/list' })
}

function goMatchCard(card: MatchCard) {
  uni.navigateTo({ url: `/pages/memory-match/index?configId=${card.configId}` })
}

function goCard(card: HomeCard) {
  if (card.kind === 'gashapon') {
    uni.navigateTo({ url: gashaponUrl(card.poolId) })
    return
  }
  if (card.boxId) {
    uni.navigateTo({ url: `/pages/box-detail/index?boxId=${card.boxId}` })
  }
}

function goBanner(slide: BannerSlide) {
  if (slide.kind === 'gashapon') {
    uni.navigateTo({ url: gashaponUrl(slide.poolId) })
    return
  }
  if (slide.boxId) {
    uni.navigateTo({ url: `/pages/box-detail/index?boxId=${slide.boxId}` })
  }
}

function onBannerChange(event: { detail: { current: number } }) {
  bannerIndex.value = event.detail.current
}

const unavailableQuickPaths = [
  '/pages/dig/index',
  '/pages/full-car/index',
  '/pages/combo-chain/index',
  '/pages/group-buy/index',
]

function isUnavailableQuickPath(path: string): boolean {
  const base = path.split('?')[0] || ''
  return unavailableQuickPaths.includes(base)
}

function onQuickTap(entry: bannerApi.HomeQuickEntry | string) {
  const key = typeof entry === 'string' ? entry : entry.action || entry.key
  const path = typeof entry === 'string' ? '' : String(entry.path || '').trim()
  if (path.startsWith('/')) {
    if (isUnavailableQuickPath(path)) {
      uni.showToast({ title: t('common.comingSoon'), icon: 'none' })
      return
    }
    uni.navigateTo({
      url: path,
      fail: () => uni.reLaunch({ url: path }),
    })
    return
  }
  if (key === 'match') {
    uni.navigateTo({ url: '/pages/memory-match/list' })
    return
  }
  if (key === 'dig' || key === 'full-car' || key === 'combo-chain' || key === 'group-buy') {
    uni.showToast({ title: t('common.comingSoon'), icon: 'none' })
    return
  }
  if (key === 'exchange') {
    uni.navigateTo({ url: '/pages/campaigns/index' })
    return
  }
  if (key === 'benefits') {
    uni.navigateTo({ url: '/pages/tasks/index' })
    return
  }
  if (key === 'codex') {
    uni.showModal({
      title: t('home.codexTitle'),
      content: t('home.codexText'),
      showCancel: false,
    })
    return
  }
  uni.showModal({
    title: t('home.communityTitle'),
    content: `${t('home.communityText')}\n${t('home.serviceWechat')}`,
    success: (res) => {
      if (!res.confirm) return
      uni.setClipboardData({
        data: 'jixiangshang',
        success: () => uni.showToast({ title: t('home.communityCopied'), icon: 'none' }),
      })
    },
  })
}
</script>

<template>
  <view class="home-root">
    <view class="home-top" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="home-header" :style="capsuleRight ? { paddingRight: `${capsuleRight}px` } : undefined">
        <view class="brand-wrap">
          <text class="brand-text">{{ t('home.brand') }}</text>
          <view class="brand-underline" />
        </view>
        <view class="notice-pill">
          <text class="notice-icon">📢</text>
          <swiper class="notice-swiper" vertical circular autoplay :interval="2800" :duration="450" :disable-touch="true">
            <swiper-item v-for="notice in notices" :key="notice">
              <text class="notice-text">{{ notice }}</text>
            </swiper-item>
          </swiper>
        </view>
        <view class="search-btn" @click="goSearch">
          <uni-icons type="search" size="21" color="#f4f8f2" />
        </view>
      </view>

      <view class="category-sticky">
        <HorizontalScroll class="category-scroll">
          <view class="category-inner">
            <view
              v-for="cat in categories"
              :key="cat.key"
              class="category-item"
              :class="{ active: activeCategory === cat.key }"
              @click="onCategoryTap(cat.key)"
            >
              <text>{{ cat.label }}</text>
              <view v-if="activeCategory === cat.key" class="cat-underline" />
            </view>
          </view>
        </HorizontalScroll>
      </view>
    </view>

    <view class="top-spacer" :style="{ height: `${topHeight}px` }" />

    <view class="home-page">
      <view class="bg-layer">
        <view class="bg-glow bg-glow-a" />
        <view class="bg-glow bg-glow-b" />
      </view>

      <view v-if="showHomeHero" class="hero-wrap">
      <swiper
        class="hero-swiper"
        circular
        autoplay
        :interval="4200"
        :duration="500"
        @change="onBannerChange"
      >
        <swiper-item v-for="slide in bannerSlides" :key="slide.key">
          <view class="hero-card" @click="goBanner(slide)">
            <image class="hero-image" :src="slide.imageUrl || slide.art" mode="aspectFill" />
            <template v-if="!slide.dbBanner">
              <view class="hero-shade" />
              <view class="hero-copy">
                <text class="hero-tag">{{ t('home.newBox') }}</text>
                <text class="hero-title">{{ slide.title }}</text>
                <text v-if="slide.price" class="hero-price">¥{{ slide.price }}</text>
              </view>
              <view class="hero-line" />
            </template>
          </view>
        </swiper-item>
      </swiper>
      <view class="hero-dots">
        <view
          v-for="(slide, index) in bannerSlides"
          :key="slide.key"
          class="hero-dot"
          :class="{ active: index === bannerIndex }"
        />
      </view>
    </view>

    <view v-if="showHomeHero" class="quick-row">
      <view v-for="entry in quickEntries" :key="entry.key" class="quick-item" @click="onQuickTap(entry)">
        <view class="quick-icon" :style="{ background: entry.background || 'linear-gradient(145deg, #b6ff3b, #42c94f)' }">
          <image v-if="entry.iconUrl" class="quick-icon-image" :src="entry.iconUrl" mode="aspectFill" />
          <text v-else class="quick-icon-emoji">{{ entry.icon }}</text>
        </view>
        <text class="quick-label">{{ entry.name }}</text>
      </view>
    </view>

    <view v-if="loading" class="status-box">
      <text class="status-text">{{ t('common.loading') }}</text>
    </view>

    <template v-else>
      <view
        v-if="showLucky && luckyCards.length"
        class="section-card lucky-section"
        :class="{ expanded: !showHomeHero }"
      >
        <view v-if="showHomeHero" class="section-head">
          <text class="section-title">{{ t('home.luckySection') }}</text>
          <view class="more-link" @click="goMore('lucky')">
            <text>{{ t('home.viewMore') }}</text>
            <text class="more-arrow">→</text>
          </view>
        </view>
        <HorizontalScroll class="box-scroll" :wrap="!showHomeHero">
          <view class="box-row" :class="{ grid: !showHomeHero }">
            <view
              v-for="card in (showHomeHero ? hotLuckyCards : luckyCards)"
              :key="card.key"
              class="box-card"
              @click="goCard(card)"
            >
              <view class="box-art-wrap">
                <image class="box-art" :src="card.image" mode="aspectFill" />
                <view class="new-badge">{{ t('home.newBox') }}</view>
                <view v-if="card.soldOut" class="sold-out">{{ t('home.soldOut') }}</view>
              </view>
              <text class="box-title">{{ card.name }}</text>
              <text class="box-price">¥{{ card.price }}</text>
            </view>
          </view>
        </HorizontalScroll>
      </view>

      <view
        v-if="showInfinite && infiniteCards.length"
        class="section-card infinite-section"
        :class="{ expanded: !showHomeHero }"
      >
        <view v-if="showHomeHero" class="section-head">
          <text class="section-title">{{ t('home.infiniteSection') }}</text>
          <view class="more-link" @click="goMore('infinite')">
            <text>{{ t('home.viewMore') }}</text>
            <text class="more-arrow">→</text>
          </view>
        </view>
        <HorizontalScroll class="box-scroll" :wrap="!showHomeHero">
          <view class="box-row" :class="{ grid: !showHomeHero }">
            <view v-for="card in infiniteCards" :key="card.key" class="box-card" @click="goCard(card)">
              <view class="box-art-wrap">
                <image class="box-art" :src="card.image" mode="aspectFill" />
                <view class="new-badge">{{ t('home.newBox') }}</view>
                <view v-if="card.soldOut" class="sold-out">{{ t('home.soldOut') }}</view>
              </view>
              <text class="box-title">{{ card.name }}</text>
              <text class="box-price">¥{{ card.price }}</text>
            </view>
          </view>
        </HorizontalScroll>
      </view>

      <view
        v-if="showMatch && matchCards.length"
        class="section-card match-section"
        :class="{ expanded: !showHomeHero }"
      >
        <view v-if="showHomeHero" class="section-head">
          <text class="section-title">{{ t('home.categories.match') }}</text>
          <view class="more-link" @click="goMatchList">
            <text>{{ t('home.viewMore') }}</text>
            <text class="more-arrow">→</text>
          </view>
        </view>
        <HorizontalScroll class="box-scroll" :wrap="!showHomeHero">
          <view class="box-row" :class="{ grid: !showHomeHero }">
            <view v-for="card in matchCards" :key="card.key" class="box-card" @click="goMatchCard(card)">
              <view class="box-art-wrap">
                <image class="box-art" :src="card.image" mode="aspectFill" />
                <view class="new-badge">{{ t('home.newBox') }}</view>
              </view>
              <text class="box-title">{{ card.name }}</text>
              <text class="box-price">¥{{ card.price }}</text>
              <text class="box-meta">{{ card.rounds }} 回合 · 最多 {{ card.maxPairCount }} 对</text>
            </view>
          </view>
        </HorizontalScroll>
      </view>

      <view v-if="!luckyCards.length && !infiniteCards.length && !matchCards.length" class="status-box">
        <text class="status-text">{{ t('home.empty') }}</text>
      </view>
    </template>

    </view>
    <BottomTabBar active="home" />
  </view>
</template>

<style scoped lang="scss">
page {
  background: #050706;
}

.home-root {
  min-height: 100vh;
  background: #050706;
}

.home-top {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 60;
  box-sizing: border-box;
  background:
    radial-gradient(circle at 22% 0%, rgba(107, 255, 52, 0.16), transparent 36%),
    repeating-linear-gradient(118deg, rgba(255, 255, 255, 0.012) 0 2rpx, transparent 2rpx 96rpx),
    #050706;
  box-shadow: 0 10rpx 24rpx rgba(0, 0, 0, 0.24);
}

.top-spacer {
  width: 100%;
}

.home-page {
  position: relative;
  min-height: 100vh;
  padding-bottom: 190rpx;
  background:
    radial-gradient(circle at 22% 0%, rgba(107, 255, 52, 0.16), transparent 36%),
    radial-gradient(circle at 95% 18%, rgba(25, 120, 72, 0.16), transparent 34%),
    repeating-linear-gradient(118deg, rgba(255, 255, 255, 0.012) 0 2rpx, transparent 2rpx 96rpx),
    #050706;
}

.bg-layer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 0;
  overflow: hidden;
  pointer-events: none;
}

.bg-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(80rpx);
  pointer-events: none;
}

.bg-glow-a {
  width: 420rpx;
  height: 420rpx;
  top: -180rpx;
  left: -120rpx;
  background: rgba(131, 255, 40, 0.12);
}

.bg-glow-b {
  width: 360rpx;
  height: 360rpx;
  top: 260rpx;
  right: -160rpx;
  background: rgba(22, 180, 110, 0.1);
}

.home-header {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 18rpx;
  padding: 16rpx 26rpx 0;
}

.brand-wrap {
  position: relative;
  flex-shrink: 0;
  padding-right: 8rpx;
}

.brand-text {
  font-size: 48rpx;
  line-height: 1;
  font-weight: 900;
  font-style: italic;
  letter-spacing: -2rpx;
  color: #b6ff3b;
  text-shadow: 0 0 22rpx rgba(182, 255, 59, 0.3);
}

.brand-underline {
  width: 86rpx;
  height: 10rpx;
  margin: 2rpx 0 0 2rpx;
  border-radius: 999rpx;
  background: #b6ff3b;
  transform: rotate(-2deg);
  box-shadow: 0 0 18rpx rgba(182, 255, 59, 0.5);
}

.notice-pill {
  flex: 1;
  min-width: 0;
  height: 62rpx;
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding: 0 18rpx;
  border: 3rpx solid #b6ff3b;
  border-radius: 999rpx;
  background: rgba(7, 12, 9, 0.86);
  box-shadow: inset 0 0 20rpx rgba(182, 255, 59, 0.08);
}

.notice-icon {
  font-size: 24rpx;
  flex-shrink: 0;
}

.notice-swiper {
  flex: 1;
  min-width: 0;
  height: 40rpx;
}

.notice-swiper swiper-item {
  display: flex;
  align-items: center;
}

.notice-text {
  display: block;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 22rpx;
  color: #f0f5ed;
}

.search-btn {
  width: 68rpx;
  height: 68rpx;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgba(30, 38, 31, 0.86);
  border: 2rpx solid rgba(255, 255, 255, 0.18);
}

.category-sticky {
  position: relative;
  z-index: 2;
  padding-top: 22rpx;
  background: transparent;
}

.category-scroll {
  position: relative;
  z-index: 2;
  width: 100%;
}

.category-inner {
  display: flex;
  align-items: flex-end;
  gap: 38rpx;
  padding: 0 28rpx 16rpx;
  white-space: nowrap;
}

.category-item {
  position: relative;
  flex-shrink: 0;
  padding-bottom: 10rpx;
  font-size: 31rpx;
  font-weight: 600;
  color: #e6ebe3;
}

.category-item.active {
  color: #b6ff3b;
  font-size: 34rpx;
  font-weight: 800;
}

.cat-underline {
  position: absolute;
  left: 8rpx;
  right: 8rpx;
  bottom: 0;
  height: 8rpx;
  border-radius: 999rpx;
  background: #b6ff3b;
  transform: rotate(-3deg);
  box-shadow: 0 0 16rpx rgba(182, 255, 59, 0.5);
}

.hero-wrap {
  position: relative;
  z-index: 2;
  margin: 10rpx 26rpx 0;
}

.hero-swiper {
  height: 342rpx;
  border-radius: 30rpx;
  overflow: hidden;
}

.hero-card {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
  border-radius: 30rpx;
  background: #0b120d;
}

.hero-image {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  width: 100%;
  height: 100%;
}

.hero-shade {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  background: linear-gradient(180deg, rgba(0, 0, 0, 0.08) 20%, rgba(0, 0, 0, 0.68) 100%);
}

.hero-copy {
  position: absolute;
  left: 28rpx;
  right: 28rpx;
  bottom: 28rpx;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.hero-tag {
  align-self: flex-start;
  padding: 2rpx 14rpx;
  border-radius: 999rpx;
  background: #b6ff3b;
  color: #0a0e0b;
  font-size: 20rpx;
  font-weight: 700;
}

.hero-title {
  font-size: 36rpx;
  font-weight: 800;
  color: #fff;
  text-shadow: 0 2rpx 14rpx rgba(0, 0, 0, 0.45);
}

.hero-price {
  font-size: 30rpx;
  font-weight: 800;
  color: #b6ff3b;
}

.hero-line {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 8rpx;
  background: linear-gradient(90deg, #b6ff3b, #4dff9b, #b6ff3b);
  box-shadow: 0 0 24rpx rgba(182, 255, 59, 0.6);
}

.hero-dots {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 18rpx;
  display: flex;
  justify-content: center;
  gap: 8rpx;
  z-index: 2;
}

.hero-dot {
  width: 8rpx;
  height: 8rpx;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.22);
  transition: width 0.2s ease;
}

.hero-dot.active {
  width: 22rpx;
  border-radius: 999rpx;
  background: #b6ff3b;
}

.quick-row {
  position: relative;
  z-index: 2;
  display: flex;
  justify-content: flex-start;
  gap: 56rpx;
  padding: 26rpx 30rpx 8rpx;
}

.quick-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10rpx;
  min-width: 20%;
}

.quick-icon {
  width: 92rpx;
  height: 92rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 28rpx;
  font-size: 48rpx;
  overflow: hidden;
  box-shadow: inset 0 -10rpx 18rpx rgba(0, 0, 0, 0.12), 0 8rpx 22rpx rgba(0, 0, 0, 0.35);
}

.quick-icon-image {
  width: 100%;
  height: 100%;
}

.quick-icon-emoji {
  line-height: 1;
}

.quick-label {
  font-size: 22rpx;
  color: #e2e8de;
  white-space: nowrap;
}

.section-card {
  position: relative;
  z-index: 2;
  margin: 22rpx 24rpx 0;
  padding: 24rpx 4rpx 24rpx 22rpx;
  border-radius: 28rpx;
  background: linear-gradient(160deg, rgba(28, 36, 29, 0.94), rgba(12, 17, 13, 0.96));
  border: 1rpx solid rgba(182, 255, 59, 0.08);
  box-shadow: 0 16rpx 40rpx rgba(0, 0, 0, 0.28);
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-right: 20rpx;
}

.section-title {
  font-size: 34rpx;
  font-weight: 800;
  color: #f4f8f2;
  letter-spacing: 1rpx;
}

.more-link {
  display: flex;
  align-items: center;
  gap: 6rpx;
  font-size: 23rpx;
  color: #c8d1c4;
}

.more-arrow {
  color: #b6ff3b;
  font-weight: 700;
}

.box-scroll {
  margin-top: 20rpx;
  width: 100%;
}

.box-row {
  display: flex;
  gap: 18rpx;
}

/* 分类页展开：两列网格，展示全部条目，不再横向滑动。 */
.section-card.expanded {
  padding-right: 22rpx;
}

.box-row.grid {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0;
}

.box-row.grid .box-card {
  flex: 0 0 48.5%;
  width: 48.5%;
  margin-bottom: 20rpx;
}

.box-row.grid .box-art-wrap {
  width: 100%;
  height: 300rpx;
}

.box-card {
  width: 222rpx;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}

.box-art-wrap {
  position: relative;
  width: 222rpx;
  height: 210rpx;
  border-radius: 20rpx;
  overflow: hidden;
  background: #101711;
}

.box-art {
  width: 100%;
  height: 100%;
}

.new-badge {
  position: absolute;
  top: 0;
  right: 0;
  padding: 4rpx 12rpx;
  border-radius: 0 18rpx 0 16rpx;
  background: #b6ff3b;
  color: #0a0e0b;
  font-size: 20rpx;
  font-weight: 700;
}

.sold-out {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.55);
  color: #fff;
  font-size: 26rpx;
  font-weight: 700;
}

.box-title {
  margin-top: 12rpx;
  font-size: 25rpx;
  line-height: 34rpx;
  color: #f1f5ee;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 68rpx;
}

.box-price {
  margin-top: 4rpx;
  font-size: 30rpx;
  font-weight: 800;
  color: #b6ff3b;
}

.box-meta {
  margin-top: 2rpx;
  font-size: 20rpx;
  color: #9aa59a;
}

.status-box {
  padding: 80rpx 0;
  text-align: center;
}

.status-text {
  color: #7d867a;
  font-size: 26rpx;
}
</style>
