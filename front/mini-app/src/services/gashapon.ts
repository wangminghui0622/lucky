import { get, post } from './api'
import type {
  GashaponBuyResponse,
  GashaponDetailResponse,
  GashaponPrizeItem,
  GashaponRecordsResponse,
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
}

interface ApiBuyResp {
  requestId: string
  status: string
}

interface ApiRecord {
  requestId: string
  poolId: number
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

function toPrizeItem(prize: ApiPoolPrize): GashaponPrizeItem {
  return {
    prizeIndex: prize.prizeIndex,
    prizeGrade: prize.grade,
    name: prize.name,
    quantity: prize.quantity,
    weight: prize.weight,
    isPrize: prize.isPrize,
    prize: {
      kind: prizeKindNumber(prize.prizeKind),
      amount: yuan(prize.cashFen),
      points: prize.pointsAmount,
      couponTemplateNo: prize.couponTemplateNo,
      couponName: '',
      skuId: prize.skuId,
      itemName: prize.name,
    },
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
  return get<ApiPoolDetail>(`/pools/${configId}`).then((pool) => ({
    configId: pool.poolId,
    name: pool.name,
    price: yuan(pool.priceFen),
    remainingTickets: pool.remainingTickets,
    totalTickets: pool.totalTickets,
    participants: Math.max(0, pool.totalTickets - pool.remainingTickets),
    status: pool.status === 'LIVE' || pool.status === 'SOLD_OUT' ? 1 : 2,
    specialPrizes: [],
    prizes: (pool.prizes ?? []).map(toPrizeItem),
  }))
}

/** 钱包购买（/buy，按 poolId 路由） */
export function gashaponBuy(configId: number, count: number, idempotencyKey: string): Promise<GashaponBuyResponse> {
  return post<ApiBuyResp>('/buy', { poolId: configId, count, paymentMethod: 'WALLET' }, {
    headers: { 'Idempotency-Key': idempotencyKey },
  }).then((res) => ({ requestId: res.requestId, status: res.status }))
}

/** 扭蛋记录（/records） */
export function listGashaponRecords(params?: { requestId?: string; page?: number; pageSize?: number }): Promise<GashaponRecordsResponse> {
  const page = params?.page ?? 1
  const pageSize = params?.pageSize ?? 20
  const query = params?.requestId ? { requestId: params.requestId } : { page, pageSize }
  return get<ApiRecordList>('/records', query).then((res) => {
    const list = (res.list ?? [])
      .map((record) => ({
        recordId: record.ticketStart,
        requestId: record.requestId,
        configId: record.poolId,
        count: record.count,
        entries: (record.prizes ?? []).map((prize) => ({
          name: prize.name,
          isPrize: prize.prizeKind !== '' || (prize.name !== '' && prize.name !== 'NONE'),
        })),
        price: yuan(record.count > 0 ? record.amountFen / record.count : record.amountFen),
        status: (record.prizes ?? []).length > 0 ? 2 : 1,
        createdAt: record.createdAt,
      }))
    return { items: list, total: list.length }
  })
}
