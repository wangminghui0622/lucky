import { http } from '@/utils/request'

export interface InfinitePrizeGroup {
  groupCode: string
  name: string
  weight: number
  probability?: string
  sortOrder?: number
}

export interface InfinitePrize {
  prizeIndex: number
  name: string
  grade?: string
  weight: number
  stockMode: number
  quantity: number
  remaining: number
  isPrize: boolean
  prizeKind: number
  cashFen: number
  pointsAmount: number
  couponTemplateNo: string
  imageUrl?: string
  skuId: number
  boxTemplateId: number
  groupCode?: string
  probability?: string
  groupProbability?: string
}

export interface InfinitePool {
  poolId: number
  name: string
  status: string
  priceFen: number
  configJson: string
  version: number
  publishedAt: number
  createdAt?: number
  updatedAt?: number
  groups?: InfinitePrizeGroup[]
  prizes?: InfinitePrize[]
}

export interface InfinitePoolListReply {
  list: InfinitePool[]
  nextPageToken?: string
}

export interface InfinitePrizeInput {
  prizeIndex: number
  name: string
  grade: string
  weight: number
  stockMode: number
  quantity: number
  remaining: number
  isPrize: boolean
  prizeKind: number
  cashFen: number
  pointsAmount: number
  couponTemplateNo: string
  imageUrl: string
  skuId: number
  boxTemplateId: number
  groupCode: string
}

export interface InfinitePoolInput {
  requestId: string
  name: string
  priceFen: number
  configJson: string
  groups?: InfinitePrizeGroup[]
  prizes: InfinitePrizeInput[]
}

export interface InfiniteBoxDropItem {
  itemNo: number
  skuId: number
  name: string
  imageUrl: string
  weight: number
  quantity: number
  remaining: number
}

export interface InfiniteBoxTemplate {
  id: number
  name: string
  description: string
  imageUrl: string
  expiresDays: number
  dailyOpenLimit: number
  status: number
  dropItems?: InfiniteBoxDropItem[]
  createdAt?: number
  updatedAt?: number
}

export interface InfiniteBoxTemplateListReply {
  list: InfiniteBoxTemplate[]
  nextPageToken?: string
}

export interface InfiniteBoxTemplateInput {
  requestId: string
  name: string
  description: string
  imageUrl: string
  expiresDays: number
  dailyOpenLimit: number
  status: number
  dropItems: InfiniteBoxDropItem[]
}

export const infiniteClient = {
  ListPools(params: { page?: number; pageSize?: number } = {}): Promise<InfinitePoolListReply> {
    return http.get('/console/v2/api/infinite/pools', {
      params: { page: params.page ?? 1, pageSize: params.pageSize ?? 20 },
    })
  },
  GetPool(poolId: string | number): Promise<InfinitePool> {
    return http.get(`/console/v2/api/infinite/pools/${encodeURIComponent(String(poolId))}`)
  },
  CreatePool(payload: InfinitePoolInput): Promise<InfinitePool> {
    return http.post('/console/v2/api/infinite/pools', payload)
  },
  UpdatePool(poolId: string | number, payload: InfinitePoolInput): Promise<InfinitePool> {
    return http.put(`/console/v2/api/infinite/pools/${encodeURIComponent(String(poolId))}`, payload)
  },
  PublishPool(poolId: string | number): Promise<InfinitePool> {
    return http.post(`/console/v2/api/infinite/pools/${encodeURIComponent(String(poolId))}/publish`, {})
  },
  OfflinePool(poolId: string | number): Promise<InfinitePool> {
    return http.post(`/console/v2/api/infinite/pools/${encodeURIComponent(String(poolId))}/offline`, {})
  },
}

export const boxTemplateClient = {
  List(params: { page?: number; pageSize?: number } = {}): Promise<InfiniteBoxTemplateListReply> {
    return http.get('/console/v2/api/box-templates', {
      params: { page: params.page ?? 1, pageSize: params.pageSize ?? 100 },
    })
  },
  Get(templateId: string | number): Promise<InfiniteBoxTemplate> {
    return http.get(`/console/v2/api/box-templates/${encodeURIComponent(String(templateId))}`)
  },
  Create(payload: InfiniteBoxTemplateInput): Promise<InfiniteBoxTemplate> {
    return http.post('/console/v2/api/box-templates', payload)
  },
  Update(templateId: string | number, payload: InfiniteBoxTemplateInput): Promise<InfiniteBoxTemplate> {
    return http.put(`/console/v2/api/box-templates/${encodeURIComponent(String(templateId))}`, payload)
  },
}
