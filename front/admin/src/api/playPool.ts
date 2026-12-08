import { http } from '@/utils/request'
import { infiniteClient, type InfinitePool, type InfinitePrizeGroup } from '@/api/infinite'
import { gachaMatchClient, type MatchPool } from '@/api/gachaMatch'

export interface PlayPoolPrize {
  prizeIndex: number
  prizeGrade?: string
  specialKind?: string
  prizeType?: number
  name: string
  skuId?: number
  boxTemplateId?: number
  childPoolId?: number
  weight?: number
  quantity?: number
  remaining?: number
  isPrize?: boolean
  targetValue?: number
  cashFen?: number
  pointsAmount?: number
  couponTemplateNo?: string
  costFen?: number
  imageUrl?: string
  parentIndex?: number
  hasParent?: boolean
  extraJson?: string
  groupCode?: string
}

export interface PlayPoolCreateInitial {
  poolId?: string
  mode?: string
  status?: string | number
  name?: string
  priceYuan?: number
  ipId?: string
  tags?: string[]
  periods?: number
  weight?: number
  configJson?: string
  prizes?: PlayPoolPrize[]
  groups?: InfinitePrizeGroup[]
  coverImage?: string
  coverThumb?: string
  startAt?: string
  endAt?: string
  discount?: number
  isNew?: boolean
  isRecommended?: boolean
  isBargain?: boolean
  isPresale?: boolean
  isMiniapp?: boolean
  isWelfare?: boolean
  excludeTask?: boolean
  allowBoxInBox?: boolean
  coupons?: Array<{ id: number; name: string; description: string; status: string }>
}

export interface PlayPoolSummary {
  poolId?: string
  mode?: string
  name?: string
  status?: string | number
  publishedAt?: string
}

export interface AdminPlayPool {
  poolId?: string
  name?: string
  priceFen?: string
  startAt?: string
  createdAt?: string
  publishedAt?: string
  updatedAt?: string
  status?: string | number
  mode?: string
  tags?: string[]
  periods?: string
  weight?: string
  ipId?: string
}

export interface ListAdminPlayPoolsReply {
  items?: AdminPlayPool[]
  total?: string
  page?: number
  pageSize?: number
}

export interface PlayPoolReferenceItem {
  poolId?: string | number
  poolName?: string
  mode?: string
  periods?: string | number
  status?: string | number
  tags?: string[]
  source?: string
  refType?: string | number
  refId?: string | number
  prizeGrade?: string
  quantity?: string | number
}

export interface QueryPlayPoolReferencesResp {
  items?: PlayPoolReferenceItem[]
  total?: string | number
  page?: string | number
  pageSize?: string | number
}

export interface PlayPoolDetail {
  poolId?: string
  mode?: string
  name?: string
  priceFen?: string
  configJson?: string
  status?: string | number
  publishedAt?: string
  prizes?: PlayPoolPrize[]
  adminJson?: string
}

export interface PlayPoolHistoryItem {
  id?: string
  action?: string
  reason?: string
  operatorId?: string
  createdAt?: string | number
  beforeJson?: string
  afterJson?: string
}

interface ApiPoolPrize {
  prizeIndex: number
  name: string
  grade: string
  weight: number
  quantity: number
  remaining: number
  isPrize: boolean
  prizeKind: string
  cashFen: number
  pointsAmount: number
  couponTemplateNo: string
  skuId: number
  imageUrl: string
  specialKind: string
  stageOrder: number
  targetValue: string
}

interface ApiPoolDetail {
  poolId: number
  name: string
  status: string
  totalTickets: number
  priceFen: number
  bucketCount: number
  remainingTickets: number
  version: number
  publishedAt: number
  createdAt?: number
  updatedAt?: number
  prizes: ApiPoolPrize[]
}

interface ApiPoolList {
  list: ApiPoolDetail[]
  total: number
}

function statusNumber(status: string): number {
  switch (status) {
    case 'LIVE':
      return 2
    case 'SOLD_OUT':
      return 5
    case 'SETTLED':
      return 3
    case 'VOID':
      return 4
    default:
      return 1
  }
}

function prizeKindValue(prize: PlayPoolPrize): string {
  if (prize.prizeType === 2 || prize.prizeType === 3) return 'GOODS'
  if (Number(prize.cashFen ?? 0) > 0) return 'CASH'
  if (Number(prize.pointsAmount ?? 0) > 0) return 'POINTS'
  if (prize.couponTemplateNo) return 'COUPON'
  return 'NONE'
}

// axios 响应拦截器已解包 data，这里显式声明返回类型。
function getData<T>(url: string, config?: any): Promise<T> {
  return http.get<T>(url, config) as unknown as Promise<T>
}

function postData<T>(url: string, data?: unknown, config?: any): Promise<T> {
  return http.post<T>(url, data, config) as unknown as Promise<T>
}

function putData<T>(url: string, data?: unknown, config?: any): Promise<T> {
  return http.put<T>(url, data, config) as unknown as Promise<T>
}

function toAdminPool(pool: ApiPoolDetail): AdminPlayPool {
  return {
    poolId: String(pool.poolId),
    name: pool.name,
    priceFen: String(pool.priceFen),
    startAt: String(pool.publishedAt ?? 0),
    createdAt: String(pool.createdAt ?? 0),
    publishedAt: String(pool.publishedAt ?? 0),
    updatedAt: String(pool.updatedAt ?? 0),
    status: statusNumber(pool.status),
    mode: 'gashapon',
    tags: [],
    periods: '',
    weight: '',
    ipId: '',
  }
}

function infiniteStatusNumber(status: string): number {
  switch (status) {
    case 'LIVE': return 2
    case 'OFFLINE': return 3
    case 'VOID': return 4
    default: return 1
  }
}

function toInfiniteAdminPool(pool: InfinitePool): AdminPlayPool {
  let config: Record<string, unknown> = {}
  try {
    config = JSON.parse(pool.configJson || '{}') as Record<string, unknown>
  } catch {
    config = {}
  }
  let startAt = String(pool.publishedAt ?? 0)
  if (typeof config.startAt === 'string' && config.startAt) {
    const parsed = Date.parse(config.startAt.replace(' ', 'T'))
    if (!Number.isNaN(parsed)) startAt = String(Math.floor(parsed / 1000))
  }
  return {
    poolId: String(pool.poolId),
    name: pool.name,
    priceFen: String(pool.priceFen),
    startAt,
    createdAt: String(pool.createdAt ?? 0),
    publishedAt: String(pool.publishedAt ?? 0),
    updatedAt: String(pool.updatedAt ?? 0),
    status: infiniteStatusNumber(pool.status),
    mode: 'box',
    tags: Array.isArray(config.tags) ? (config.tags as string[]) : [],
    periods: config.periods == null ? '' : String(config.periods),
    weight: config.sortWeight == null ? '' : String(config.sortWeight),
    ipId: config.ipId == null ? '' : String(config.ipId),
  }
}

function toMatchAdminPool(pool: MatchPool): AdminPlayPool {
  let config: Record<string, unknown> = {}
  try {
    config = JSON.parse(pool.configJson || '{}') as Record<string, unknown>
  } catch {
    config = {}
  }
  return {
    poolId: String(pool.poolId ?? ''),
    name: pool.name,
    priceFen: String(pool.priceFen ?? 0),
    startAt: String(pool.publishedAt ?? 0),
    createdAt: String(pool.createdAt ?? 0),
    publishedAt: String(pool.publishedAt ?? 0),
    updatedAt: String(pool.updatedAt ?? 0),
    status: Number(pool.status ?? 1),
    mode: 'memorymatch',
    tags: Array.isArray(config.tags) ? (config.tags as string[]) : [],
    periods: config.periods == null ? '' : String(config.periods),
    weight: config.sortWeight == null ? '' : String(config.sortWeight),
    ipId: config.ipId == null ? '' : String(config.ipId),
  }
}

function toPlayPoolSummary(pool: ApiPoolDetail): PlayPoolSummary {
  return {
    poolId: String(pool.poolId),
    mode: 'gashapon',
    name: pool.name,
    status: statusNumber(pool.status),
    publishedAt: String(pool.publishedAt ?? 0),
  }
}

function normalizedSpecialKind(value?: string): string {
  const kind = String(value ?? '').trim().toUpperCase()
  if (kind === 'LUCKY' || kind === 'LAST' || kind === 'MVP' || kind === 'SETTLEMENT') {
    return kind
  }
  return ''
}

function toPlayPoolDetail(pool: ApiPoolDetail): PlayPoolDetail {
  return {
    poolId: String(pool.poolId),
    mode: 'gashapon',
    name: pool.name,
    priceFen: String(pool.priceFen),
    configJson: '',
    status: statusNumber(pool.status),
    publishedAt: String(pool.publishedAt ?? 0),
    prizes: (pool.prizes ?? []).map((prize) => ({
      prizeIndex: prize.prizeIndex,
      prizeGrade: prize.grade,
      specialKind: normalizedSpecialKind(prize.specialKind),
      prizeType: prize.prizeKind === 'GOODS' ? 2 : 0,
      name: prize.name,
      skuId: prize.skuId,
      imageUrl: prize.imageUrl,
      weight: prize.weight,
      quantity: prize.quantity,
      remaining: prize.remaining,
      isPrize: prize.isPrize,
      cashFen: prize.cashFen,
      pointsAmount: prize.pointsAmount,
      couponTemplateNo: prize.couponTemplateNo,
      targetValue: Number(prize.targetValue ?? 0) > 0
        ? Number(prize.targetValue)
        : Number(prize.stageOrder ?? 0),
    })),
  }
}

export const playPoolClient = {
  List(params: { afterPoolId?: string; pageSize?: number; mode?: string } = {}): Promise<{ items?: PlayPoolSummary[] }> {
    return getData<ApiPoolList>('/console/v2/api/gacha/pools', {
      params: { page: 1, pageSize: params.pageSize ?? 100 },
    }).then((res) => ({ items: (res.list ?? []).map(toPlayPoolSummary) }))
  },
  async AdminList(params: {
    keyword: string
    mode: string
    ipId: string
    status: string
    tag: string
    sortOrder: string
    page: number
    pageSize: number
  }): Promise<ListAdminPlayPoolsReply> {
    if (params.mode && params.mode !== 'gashapon' && params.mode !== 'box' && params.mode !== 'memorymatch') {
      return { items: [], total: '0', page: params.page, pageSize: params.pageSize }
    }
    const tasks: Array<Promise<AdminPlayPool[]>> = []
    if (!params.mode || params.mode === 'gashapon') {
      tasks.push(
        getData<ApiPoolList>('/console/v2/api/gacha/pools', { params: { page: 1, pageSize: 100 } })
          .then((res) => (res.list ?? []).map(toAdminPool)),
      )
    }
    if (!params.mode || params.mode === 'box') {
      tasks.push(
        infiniteClient.ListPools({ page: 1, pageSize: 100 })
          .then((res) => (res.list ?? []).map(toInfiniteAdminPool)),
      )
    }
    if (!params.mode || params.mode === 'memorymatch') {
      tasks.push(
        gachaMatchClient.ListPools({ page: 1, pageSize: 100 })
          .then((res) => (res.items ?? []).map(toMatchAdminPool)),
      )
    }
    const groups = await Promise.all(tasks)
    let items = groups.flat()
    if (params.keyword) {
      const keyword = params.keyword.toLowerCase()
      items = items.filter((item) =>
        (item.name ?? '').toLowerCase().includes(keyword) || String(item.poolId ?? '').includes(keyword),
      )
    }
    if (params.status) {
      const statusMap: Record<string, number> = { draft: 1, published: 2, retired: 3, void: 4, soldout: 5 }
      const target = statusMap[params.status]
      if (target) items = items.filter((item) => Number(item.status) === target)
    } else {
      // 默认赏池列表不展示已作废赏池，需从「作废列表」单独查看。
      items = items.filter((item) => Number(item.status) !== 4)
    }
    if (params.ipId) items = items.filter((item) => String(item.ipId ?? '') === params.ipId)
    if (params.tag) items = items.filter((item) => (item.tags ?? []).includes(params.tag))
    items.sort((a, b) => params.sortOrder === 'asc'
      ? Number(a.poolId) - Number(b.poolId)
      : Number(b.poolId) - Number(a.poolId))
    const total = items.length
    const start = (params.page - 1) * params.pageSize
    return {
      items: items.slice(start, start + params.pageSize),
      total: String(total),
      page: params.page,
      pageSize: params.pageSize,
    }
  },
  AdminUpdate(poolId: string, payload: {
    name: string
    ipId: string
    tags: string[]
    periods: number
    weight: number
    priceFen: number
  }): Promise<AdminPlayPool> {
    return putData<ApiPoolDetail>(`/console/v2/api/gacha/pools/${encodeURIComponent(poolId)}`, {
      name: payload.name,
      priceFen: payload.priceFen,
    }).then(toAdminPool)
  },
  SaveAdminWeights(_weights: Array<{ poolId: string; weight: number }>): Promise<{ saved?: boolean }> {
    return Promise.resolve({ saved: true })
  },
  VoidAdminPools(pools: Array<{ poolId: string; mode: string }>): Promise<{ voided?: string }> {
    return postData<{ voided?: string | number }>('/console/v2/api/gacha/admin/pools/void', {
      pools: pools.map((pool) => ({ poolId: Number(pool.poolId), mode: pool.mode })),
    }).then((res) => ({ voided: String(res.voided ?? 0) }))
  },
  Get({ poolId }: { poolId: string }): Promise<PlayPoolDetail> {
    return getData<ApiPoolDetail>(`/console/v2/api/gacha/pools/${encodeURIComponent(poolId)}`).then(toPlayPoolDetail)
  },
  History(params: { poolId: string; limit?: number }): Promise<{ items?: PlayPoolHistoryItem[] }> {
    return getData<{ items?: PlayPoolHistoryItem[] }>(
      `/console/v2/api/gacha/pools/${encodeURIComponent(params.poolId)}/history`,
    )
  },
  QueryReferences(params: {
    refType: number
    refId: number
    page?: number
    pageSize?: number
  }): Promise<QueryPlayPoolReferencesResp> {
    return Promise.resolve({ items: [], total: 0, page: params.page ?? 1, pageSize: params.pageSize ?? 20 })
  },
  CreateDraft(payload: {
    idempotencyKey: string
    poolId?: string
    mode: string
    name: string
    priceFen: number
    configJson: string
    prizes: PlayPoolPrize[]
    ipId?: string
    tags?: string[]
    periods?: number
    weight?: number
    adminJson?: string
  }): Promise<{ poolId?: string; status?: string }> {
    if (payload.mode && payload.mode !== 'gashapon') {
      return Promise.reject(new Error('当前仅支持吉祥赏'))
    }
    const prizes = payload.prizes.map((prize, index) => ({
      prizeIndex: index + 1,
      name: prize.name,
      grade: prize.prizeGrade ?? '',
      weight: prize.weight ?? 0,
      quantity: Math.max(0, prize.quantity ?? 0),
      isPrize: prize.isPrize ?? false,
      prizeKind: prizeKindValue(prize),
      cashFen: prize.cashFen ?? 0,
      pointsAmount: prize.pointsAmount ?? 0,
      couponTemplateNo: prize.couponTemplateNo ?? '',
      skuId: prize.skuId ?? 0,
      imageUrl: prize.imageUrl ?? '',
      specialKind: prize.specialKind ?? 'NONE',
      stageOrder: 0,
      targetValue: String(prize.targetValue ?? ''),
    }))
    const totalTickets = prizes
      .filter((prize) => !prize.specialKind || prize.specialKind === 'NONE')
      .reduce((sum, prize) => sum + prize.quantity, 0)
    if (totalTickets <= 0) {
      return Promise.reject(new Error('奖品格数量合计必须大于 0'))
    }
    const body = {
      name: payload.name,
      totalTickets,
      priceFen: payload.priceFen,
      bucketCount: 10,
      configJson: payload.configJson,
      prizes,
    }
    const request = payload.poolId
      ? putData<ApiPoolDetail>(`/console/v2/api/gacha/pools/${encodeURIComponent(String(payload.poolId))}`, body)
      : postData<ApiPoolDetail>('/console/v2/api/gacha/pools', body, {
          headers: { 'Idempotency-Key': payload.idempotencyKey },
        })
    return request.then((pool) => ({ poolId: String(pool.poolId), status: String(statusNumber(pool.status)) }))
  },
  Publish({ poolId }: { poolId: string }): Promise<{ status?: string }> {
    return postData<ApiPoolDetail>(`/console/v2/api/gacha/pools/${encodeURIComponent(poolId)}/publish`, {})
      .then((pool) => ({ status: String(statusNumber(pool.status)) }))
  },
  Retire({ poolId }: { poolId: string }): Promise<{ status?: string }> {
    return postData<ApiPoolDetail>(`/console/v2/api/gacha/pools/${encodeURIComponent(poolId)}/retire`, {})
      .then((pool) => ({ status: String(statusNumber(pool.status)) }))
  },
  Void({ poolId, reason }: { poolId: string; reason?: string }): Promise<{ status?: string }> {
    return postData<ApiPoolDetail>(`/console/v2/api/gacha/pools/${encodeURIComponent(poolId)}/void`, {
      reason: reason ?? '',
    }).then((pool) => ({ status: String(statusNumber(pool.status)) }))
  },
}
