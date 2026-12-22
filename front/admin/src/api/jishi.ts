import { http } from '@/utils/request'

export interface JishiOrderItem {
  id: string
  orderNo?: string
  coverUrl?: string
  imageUrls?: string[]
  sellerUserId: string
  sellerName: string
  buyerUserId: string
  buyerName: string
  listingType: number
  listingTypeText: string
  status: number
  statusText: string
  priceFen: number
  dealPriceFen: number
  currency: string
  allowBarter: boolean
  description: string
  itemCount: number
  offerCount: number
  transactionId: string
  returnStatus: number
  returnStatusText: string
  createdAtUnixMillis: number
  expiresAtUnixMillis: number
  endedAtUnixMillis: number
  updatedAtUnixMillis: number
}

export interface JishiOrderSummary {
  totalCount: number
  tradingCount: number
  completedCount: number
  closedCount: number
  expiredCount: number
}

export interface JishiOrderListReply {
  items: JishiOrderItem[]
  total: string
  summary: JishiOrderSummary
}

export interface JishiOrderAssetItem {
  assetId: string
  skuId: string
  name: string
  imageUrl?: string
}

export interface JishiOfferItem {
  id: string
  buyerUserId: string
  buyerName: string
  status: number
  statusText: string
  cashFen: number
  currency: string
  itemCount: number
  createdAtUnixMillis: number
  updatedAtUnixMillis: number
}

export interface JishiTransactionDetail {
  id: string
  offerId: string
  sellerUserId: string
  buyerUserId: string
  status: number
  statusText: string
  cashFen: number
  currency: string
  correlationId: string
  createdAtUnixMillis: number
  updatedAtUnixMillis: number
}

export interface JishiReturnDetail {
  id: string
  transactionId: string
  status: number
  statusText: string
  reason: string
  sellerReason: string
  cashFen: number
  currency: string
  createdAtUnixMillis: number
  updatedAtUnixMillis: number
}

export interface JishiOrderDetail extends JishiOrderItem {
  reservationId: string
  version: string
  items: JishiOrderAssetItem[]
  offers: JishiOfferItem[]
  transaction?: JishiTransactionDetail | null
  return?: JishiReturnDetail | null
}

export interface JishiConfig {
  bidMinBps?: number
  bidMaxBps?: number
}

export function jishiClient() {
  return {
    List(params: {
      sellerUserId?: string
      buyerUserId?: string
      status?: number
      listingType?: number
      excludeRobot?: boolean
      startDate?: string
      endDate?: string
      page?: number
      pageSize?: number
    }): Promise<JishiOrderListReply> {
      return http.get('/console/v2/api/jishi/orders', {
        params: {
          sellerUserId: params.sellerUserId ?? '',
          buyerUserId: params.buyerUserId ?? '',
          status: params.status ?? 0,
          listingType: params.listingType ?? 0,
          excludeRobot: params.excludeRobot ? '1' : '',
          startDate: params.startDate ?? '',
          endDate: params.endDate ?? '',
          page: params.page ?? 1,
          pageSize: params.pageSize ?? 15,
        },
      })
    },
    Detail(id: string | number): Promise<JishiOrderDetail> {
      return http.get(`/console/v2/api/jishi/orders/${encodeURIComponent(String(id))}`)
    },
    Close(id: string | number, reason = '后台关闭') {
      return http.post(`/console/v2/api/jishi/orders/${encodeURIComponent(String(id))}/close`, { reason })
    },
    GetConfig(): Promise<{ config?: JishiConfig }> {
      return http.get('/console/v2/api/jishi/config')
    },
    SaveConfig(config: JishiConfig): Promise<{ config?: JishiConfig }> {
      return http.put('/console/v2/api/jishi/config', { config })
    },
  }
}
