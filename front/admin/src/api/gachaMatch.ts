import { http } from '@/utils/request'

export type IntLike = number | string

export interface MemoryMatchGlobalRules {
  id?: IntLike
  name?: string
  pairProbabilityMode?: IntLike
  initialHandCount?: IntLike
  pairSize?: IntLike
  replenishCount?: IntLike
  secondDestinyEnabled?: IntLike
  destinyDoubleEnabled?: IntLike
  destinyIncome?: IntLike
  doubleDestinyBuff?: IntLike
  destinyReplenishCost?: IntLike
  resumeEnabled?: IntLike
  hostModeEnabled?: IntLike
  hostMinPairs?: IntLike
  hostShareBps?: IntLike
  revenueBase?: IntLike
  ledgerType?: IntLike
  status?: IntLike
  createdAt?: string
  updatedAt?: string
}

export interface MemoryMatchDeckTemplate {
  id?: IntLike
  name?: string
  status?: IntLike
  totalCards?: IntLike
  weight?: IntLike
  configJson?: string
  createdAt?: string
  updatedAt?: string
}

export interface MemoryMatchAppearance {
  id?: IntLike
  type?: IntLike
  name?: string
  imageUrl?: string
  backImageUrl?: string
  status?: IntLike
  free?: IntLike
  exchangePoints?: string
  functionType?: string
  functionConfig?: string
  weight?: IntLike
  createdAt?: string
  updatedAt?: string
}

export interface ListMemoryMatchDeckTemplatesReply {
  items?: MemoryMatchDeckTemplate[]
  total?: IntLike
}

export interface ListMemoryMatchAppearancesReply {
  items?: MemoryMatchAppearance[]
  total?: IntLike
}

export interface MatchPoolPrize {
  prizeIndex?: IntLike
  totalPairCount?: IntLike
  quantity?: IntLike
  remaining?: IntLike
  name?: string
  grade?: string
  prizeKind?: IntLike
  cashFen?: IntLike
  pointsAmount?: IntLike
  couponTemplateNo?: string
  skuId?: IntLike
  imageUrl?: string
}

export interface MatchPool {
  poolId?: IntLike
  name?: string
  status?: IntLike
  priceFen?: IntLike
  roundsPerPurchase?: IntLike
  maxPairCount?: IntLike
  configJson?: string
  version?: IntLike
  publishedAt?: IntLike
  createdAt?: IntLike
  updatedAt?: IntLike
  prizes?: MatchPoolPrize[]
}

export interface ListMatchPoolsReply {
  items?: MatchPool[]
  nextPageToken?: string
}

export interface MatchPoolInput {
  name: string
  priceFen: number
  roundsPerPurchase: number
  maxPairCount: number
  configJson: string
  prizes: MatchPoolPrize[]
}

export const gachaMatchClient = {
  ListPools(params: { page?: number; pageSize?: number; status?: number } = {}): Promise<ListMatchPoolsReply> {
    return http.get('/console/v2/api/gacha/match/pools', { params })
  },
  GetPool(poolId: IntLike): Promise<MatchPool> {
    return http.get(`/console/v2/api/gacha/match/pools/${encodeURIComponent(String(poolId))}`)
  },
  CreatePool(payload: MatchPoolInput): Promise<MatchPool> {
    return http.post('/console/v2/api/gacha/match/pools', payload)
  },
  UpdatePool(poolId: IntLike, payload: MatchPoolInput): Promise<MatchPool> {
    return http.put(`/console/v2/api/gacha/match/pools/${encodeURIComponent(String(poolId))}`, payload)
  },
  // 进行中且已有牌局记录的赏池只改名称/价格，不提交奖品和牌桌配置。
  AdminUpdate(poolId: IntLike, payload: { name: string; priceFen: number }): Promise<MatchPool> {
    return http.put(`/console/v2/api/gacha/match/pools/${encodeURIComponent(String(poolId))}`, payload)
  },
  PublishPool(poolId: IntLike): Promise<MatchPool> {
    return http.post(`/console/v2/api/gacha/match/pools/${encodeURIComponent(String(poolId))}/publish`, {})
  },
  OfflinePool(poolId: IntLike): Promise<MatchPool> {
    return http.post(`/console/v2/api/gacha/match/pools/${encodeURIComponent(String(poolId))}/offline`, {})
  },
  GetRules(): Promise<{ rules?: MemoryMatchGlobalRules }> {
    return http.get('/console/v2/api/gacha/match/rules')
  },
  SaveRules(rules: MemoryMatchGlobalRules): Promise<{ rules?: MemoryMatchGlobalRules }> {
    return http.put('/console/v2/api/gacha/match/rules', { rules })
  },
  ListDeckTemplates(params: {
    keyword?: string
    status?: number
    page?: number
    pageSize?: number
  }): Promise<ListMemoryMatchDeckTemplatesReply> {
    return http.get('/console/v2/api/gacha/match/deck-templates', { params })
  },
  SaveDeckTemplate(template: MemoryMatchDeckTemplate): Promise<{ template?: MemoryMatchDeckTemplate }> {
    return http.post('/console/v2/api/gacha/match/deck-templates', { template })
  },
  DeleteDeckTemplate(id: IntLike): Promise<{ deleted?: boolean }> {
    return http.delete(`/console/v2/api/gacha/match/deck-templates/${encodeURIComponent(String(id))}`)
  },
  ListAppearances(params: {
    type?: number
    status?: number
    keyword?: string
    page?: number
    pageSize?: number
  }): Promise<ListMemoryMatchAppearancesReply> {
    return http.get('/console/v2/api/gacha/match/appearances', { params })
  },
  SaveAppearance(item: MemoryMatchAppearance): Promise<{ item?: MemoryMatchAppearance }> {
    return http.post('/console/v2/api/gacha/match/appearances', { item })
  },
  DeleteAppearance(id: IntLike): Promise<{ deleted?: boolean }> {
    return http.delete(`/console/v2/api/gacha/match/appearances/${encodeURIComponent(String(id))}`)
  },
}
