import { get, post } from './api'
import { randomUUID } from '@/utils/id'

export interface TradeItem {
  assetId: string
  skuId: string
  name: string
  imageUrl: string
  acquiredAt: number
}

export interface TradeListing {
  id: string
  sellerUserId: string
  sellerName: string
  sellerAvatar: string
  description: string
  priceFen: number
  type: number
  typeText: string
  allowBarter: boolean
  status: number
  statusText: string
  offerCount: number
  createdAt: number
  expiresAt: number
  items: TradeItem[]
  itemCount: number
  isOwner: boolean
}

export interface TradeConfig {
  bidMinBps: number
  bidMaxBps: number
}

export interface TradeListingListResponse {
  items: TradeListing[]
  total: number
}

export interface TradeAssetItem {
  assetId: string
  skuId: string
  name: string
  imageUrl: string
  acquiredAt: number
  state: number
  channel: number
}

export interface TradeAssetListResponse {
  items: TradeAssetItem[]
  total: number
}

export type TradeScope = 'all' | 'mine' | 'participated'
export type TradeSort = 'latest' | 'hot' | 'price_asc' | 'price_desc'

const PRESELECT_KEY = 'trade_preselect_assets'

/** 吉仓选中赏品后跳转发布交易页时暂存预选资产 ID */
export function saveTradePreselect(assetIds: string[]): void {
  try {
    uni.setStorageSync(PRESELECT_KEY, assetIds)
  } catch {
    // 存储不可用时忽略，发布页可手动选择
  }
}

/** 读取并清除预选资产 ID */
export function consumeTradePreselect(): string[] {
  try {
    const raw = uni.getStorageSync(PRESELECT_KEY)
    if (raw) uni.removeStorageSync(PRESELECT_KEY)
    if (!Array.isArray(raw)) return []
    return raw.map((item) => String(item)).filter((item) => item.length > 0)
  } catch {
    return []
  }
}

export function listTradeListings(params: {
  scope?: TradeScope
  keyword?: string
  sort?: TradeSort
  page?: number
  pageSize?: number
}): Promise<TradeListingListResponse> {
  return get<TradeListingListResponse>('/trade/listings', {
    scope: params.scope ?? 'all',
    keyword: params.keyword ?? '',
    sort: params.sort ?? 'latest',
    page: params.page ?? 1,
    pageSize: params.pageSize ?? 20,
  })
}

export function getTradeListing(id: string | number): Promise<TradeListing> {
  return get<TradeListing>(`/trade/listings/${encodeURIComponent(String(id))}`)
}

export function listTradeAssets(): Promise<TradeAssetListResponse> {
  return get<TradeAssetListResponse>('/trade/assets')
}

export function getTradeConfig(): Promise<TradeConfig> {
  return get<TradeConfig>('/trade/config')
}

export function createTradeListing(payload: {
  assetIds: string[]
  priceFen: number
  description: string
  type?: number
  allowBarter?: boolean
  requestId?: string
}): Promise<TradeListing> {
  const requestId = payload.requestId || randomUUID()
  return post<TradeListing>(
    '/trade/listings',
    {
      assetIds: payload.assetIds,
      type: payload.type ?? 1,
      priceFen: payload.priceFen,
      allowBarter: payload.allowBarter ?? false,
      description: payload.description,
    },
    { headers: { 'Idempotency-Key': requestId } },
  )
}

export function createTradeOffer(
  listingId: string | number,
  payload: { amountFen: number; assetIds?: string[] },
  requestId?: string,
): Promise<{
  offerId: string
  listingId: string
  status: number
  cashFen: number
  assetIds?: string[]
  itemCount?: number
}> {
  const id = requestId || randomUUID()
  return post(
    `/trade/listings/${encodeURIComponent(String(listingId))}/offers`,
    { amountFen: payload.amountFen, assetIds: payload.assetIds ?? [] },
    { headers: { 'Idempotency-Key': id } },
  )
}

export function cancelTradeListing(
  listingId: string | number,
  requestId?: string,
): Promise<TradeListing> {
  const id = requestId || randomUUID()
  return post<TradeListing>(
    `/trade/listings/${encodeURIComponent(String(listingId))}/cancel`,
    {},
    { headers: { 'Idempotency-Key': id } },
  )
}

export interface TradeOffer {
  offerId: string
  listingId: string
  buyerUserId: string
  buyerName: string
  cashFen: number
  status: number
  statusText: string
  assetIds: string[]
  items?: TradeItem[]
  itemCount: number
  createdAt: number
}

export interface TradeOfferListResponse {
  items: TradeOffer[]
  total: number
}

export interface TradeTransaction {
  transactionId: string
  listingId: string
  offerId: string
  sellerUserId: string
  buyerUserId: string
  status: number
  statusText: string
  cashFen: number
  description: string
  listingAssetIds: string[]
  offerAssetIds: string[]
  listingItems?: TradeItem[]
  offerItems?: TradeItem[]
  createdAt: number
  updatedAt: number
}

export interface TradeTransactionListResponse {
  items: TradeTransaction[]
  total: number
}

export function listTradeOffers(listingId: string | number): Promise<TradeOfferListResponse> {
  return get<TradeOfferListResponse>(`/trade/listings/${encodeURIComponent(String(listingId))}/offers`)
}

export function acceptTradeOffer(
  listingId: string | number,
  offerId: string | number,
  requestId?: string,
): Promise<TradeTransaction> {
  const id = requestId || randomUUID()
  return post<TradeTransaction>(
    `/trade/listings/${encodeURIComponent(String(listingId))}/offers/${encodeURIComponent(String(offerId))}/accept`,
    {},
    { headers: { 'Idempotency-Key': id } },
  )
}

export function listTradeTransactions(): Promise<TradeTransactionListResponse> {
  return get<TradeTransactionListResponse>('/trade/transactions')
}

export function getTradeTransaction(id: string | number): Promise<TradeTransaction> {
  return get<TradeTransaction>(`/trade/transactions/${encodeURIComponent(String(id))}`)
}

export interface TradeReturn {
  returnId: string
  transactionId: string
  listingId: string
  sellerUserId: string
  buyerUserId: string
  status: number
  statusText: string
  reason: string
  sellerReason: string
  cashFen: number
  createdAt: number
  updatedAt: number
}

export interface TradeReturnListResponse {
  items: TradeReturn[]
  total: number
}

export function applyTradeReturn(
  transactionId: string | number,
  reason: string,
  requestId?: string,
): Promise<TradeReturn> {
  const id = requestId || randomUUID()
  return post<TradeReturn>(
    `/trade/transactions/${encodeURIComponent(String(transactionId))}/return`,
    { reason },
    { headers: { 'Idempotency-Key': id } },
  )
}

export function listTradeReturns(): Promise<TradeReturnListResponse> {
  return get<TradeReturnListResponse>('/trade/returns')
}

export function getTradeReturn(id: string | number): Promise<TradeReturn> {
  return get<TradeReturn>(`/trade/returns/${encodeURIComponent(String(id))}`)
}

export function reviewTradeReturn(
  returnId: string | number,
  approve: boolean,
  reason = '',
  requestId?: string,
): Promise<TradeReturn> {
  const id = requestId || randomUUID()
  return post<TradeReturn>(
    `/trade/returns/${encodeURIComponent(String(returnId))}/review`,
    { approve, reason },
    { headers: { 'Idempotency-Key': id } },
  )
}
