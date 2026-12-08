import { get, post } from './api'
import type {
  DigPrizeItem,
  GashaponBuyResponse,
  GashaponDetailResponse,
  GashaponPrizeItem,
  GashaponRecordsResponse,
  GashaponSpecialPrizeItem,
  ListPlayPoolsResponse,
  PlayPoolSummary,
} from './types'

// 扭蛋服务：直接使用 lucky 网关的 /pools、/pools/:poolId、/buy、/records。

interface ApiPoolItem {
  poolId: number
  name: string
  status: string
  totalTickets: number
  priceFen: number
  bucketCount: number
  remainingTickets: number
  soldOut: boolean
  version: number
  publishedAt: number
  coverImage?: string
}

interface ApiPoolPrize {
  prizeIndex: number
  name: string
  grade: string
  weight: number
  quantity: number
  remaining: number
  isPrize?: boolean
  prizeKind: string
  cashFen: number
  pointsAmount: number
  couponTemplateNo: string
  skuId: number
  imageUrl: string
  specialKind?: string
  stageOrder?: number
}

interface ApiPoolDetail extends ApiPoolItem {
  prizes: ApiPoolPrize[]
}

interface ApiPrizeResult {
  prizeIndex: number
  unit: number
  name: string
  grade: string
  prizeKind: string
  cashFen: number
  pointsAmount: number
  couponTemplateNo: string
  skuId: number
  imageUrl?: string
}

interface ApiBuyResp {
  requestId: string
  status: string
  paymentMethod?: string
  payableFen?: number
  payment?: {
    method?: string
    provider?: string
    payUrl?: string
    expireAt?: number
  }
}

export interface GashaponOrderResponse {
  requestId: string
  status: 'pending' | 'success' | 'failed' | 'refunded' | string
}

interface ApiRecord {
  requestId: string
  poolId: number
  userId?: number
  userNickname?: string
  userAvatar?: string
  count: number
  amountFen: number
  ticketStart: number
  prizes: ApiPrizeResult[]
  createdAt: number
}

interface ApiRecordList {
  list: ApiRecord[]
  total: number
}

function yuan(fen: number): string {
  return (fen / 100).toFixed(2)
}

function prizeKindNumber(kind: string): number {
  switch (kind) {
    case 'CASH': return 1
    case 'POINTS': return 2
    case 'COUPON': return 3
    case 'GOODS': return 5
    default: return 0
  }
}

function toDigPrize(prize: ApiPoolPrize): DigPrizeItem {
  return {
    kind: prizeKindNumber(prize.prizeKind),
    amount: yuan(prize.cashFen),
    points: prize.pointsAmount,
    couponTemplateNo: prize.couponTemplateNo,
    couponName: '',
    skuId: prize.skuId,
    itemName: prize.name,
  }
}

function toPrizeItem(prize: ApiPoolPrize): GashaponPrizeItem {
  const kind = prizeKindNumber(prize.prizeKind)
  return {
    prizeIndex: prize.prizeIndex,
    prizeGrade: prize.grade,
    name: prize.name,
    quantity: prize.quantity,
    weight: prize.weight,
    // 公共接口不再返回 isPrize，按奖品类型兜底推导。
    isPrize: typeof prize.isPrize === 'boolean' ? prize.isPrize : kind !== 0,
    imageUrl: prize.imageUrl ?? '',
    prize: toDigPrize(prize),
  }
}

/** 已上线吉祥赏池列表（/pools） */
export function listPlayPools(mode = 'gashapon'): Promise<PlayPoolSummary[]> {
  if (mode !== 'gashapon') return Promise.resolve([])
  return get<{ list: ApiPoolItem[] }>('/pools', { page: 1, pageSize: 100 }).then((res) =>
    (res.list ?? []).map((pool) => ({
      poolId: pool.poolId,
      mode: 'gashapon',
      name: pool.name,
      status: pool.status === 'LIVE' ? 1 : 2,
      publishedAt: pool.publishedAt,
      price: yuan(pool.priceFen),
      totalTickets: pool.totalTickets,
      remainingTickets: pool.remainingTickets,
      soldOut: pool.soldOut,
      coverImage: pool.coverImage ?? '',
    })),
  )
}

/** 首页默认入口：优先最后一个已上线吉祥赏池 */
export async function getDefaultGashapon(): Promise<GashaponDetailResponse | null> {
  try {
    const pools = await listPlayPools('gashapon')
    if (pools.length > 0) return await getGashapon(pools[pools.length - 1].poolId)
    return null
  } catch {
    return null
  }
}

/** 扭蛋详情（/pools/:poolId） */
export function getGashapon(configId: number): Promise<GashaponDetailResponse> {
  return get<ApiPoolDetail>(`/pools/${configId}`).then((pool) => {
    const specialPrizes: GashaponSpecialPrizeItem[] = []
    const prizes: GashaponPrizeItem[] = []
    for (const prize of pool.prizes ?? []) {
      const item = toPrizeItem(prize)
      const specialKind = String(prize.specialKind ?? '').trim().toUpperCase()
      if (specialKind) {
        specialPrizes.push({
          prizeIndex: item.prizeIndex,
          specialKind,
          quantity: item.quantity,
          sent: Math.max(0, item.quantity - Number(prize.remaining ?? item.quantity)),
          stageOrder: Number(prize.stageOrder ?? 0),
          name: item.name,
          prizeGrade: item.prizeGrade,
          imageUrl: item.imageUrl,
          prize: item.prize,
        })
        continue
      }
      prizes.push(item)
    }
    specialPrizes.sort((a, b) => a.prizeIndex - b.prizeIndex)
    return {
      configId: pool.poolId,
      name: pool.name,
      price: yuan(pool.priceFen),
      remainingTickets: pool.remainingTickets,
      totalTickets: pool.totalTickets,
      participants: Math.max(0, pool.totalTickets - pool.remainingTickets),
      status: pool.status === 'LIVE' || pool.status === 'SOLD_OUT' ? 1 : 2,
      specialPrizes,
      prizes,
      coverImage: pool.coverImage ?? '',
    }
  })
}

/** 钱包购买（/buy，按 poolId 路由） */
export function gashaponBuy(
  configId: number,
  count: number,
  idempotencyKey: string,
  engineSeed = '',
  paymentMethod = 'WALLET',
): Promise<GashaponBuyResponse> {
  return post<ApiBuyResp>('/buy', { poolId: configId, count, paymentMethod, engineSeed }, {
    headers: { 'Idempotency-Key': idempotencyKey },
  }).then((res) => ({
    requestId: res.requestId,
    status: res.status,
    paymentMethod: res.paymentMethod,
    payableFen: res.payableFen,
    payment: res.payment,
  }))
}

/** 订单查询：同 Key 重试前确认是否已存在订单，外部支付也用它轮询 */
export function getGashaponOrder(requestId: string): Promise<GashaponOrderResponse> {
  return get<GashaponOrderResponse>(`/orders/${encodeURIComponent(requestId)}`)
}

/** 扭蛋记录（/records） */
export function listGashaponRecords(params?: {
  requestId?: string
  poolId?: number
  scope?: string
  page?: number
  pageSize?: number
}): Promise<GashaponRecordsResponse> {
  const page = params?.page ?? 1
  const pageSize = params?.pageSize ?? 20
  const query = params?.requestId
    ? { requestId: params.requestId, poolId: params.poolId, scope: params.scope }
    : { page, pageSize, poolId: params?.poolId, scope: params?.scope }
  return get<ApiRecordList>('/records', query).then((res) => {
    const list = (res.list ?? [])
      .map((record) => ({
        recordId: record.ticketStart,
        requestId: record.requestId,
        configId: record.poolId,
        count: record.count,
        userId: record.userId,
        userNickname: record.userNickname ?? '',
        userAvatar: record.userAvatar ?? '',
        entries: (record.prizes ?? []).map((prize) => ({
          prizeIndex: prize.prizeIndex,
          name: prize.name,
          grade: prize.grade,
          isPrize: prize.prizeKind !== '' || (prize.name !== '' && prize.name !== 'NONE'),
          imageUrl: prize.imageUrl ?? '',
        })),
        price: yuan(record.count > 0 ? record.amountFen / record.count : record.amountFen),
        status: (record.prizes ?? []).length > 0 ? 2 : 1,
        createdAt: record.createdAt,
      }))
    return { items: list, total: list.length }
  })
}
