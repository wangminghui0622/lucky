import { get, post } from './api'
import type {
  BoxDetailResponse,
  BoxItem,
  BoxListResponse,
  BoxQuoteResponse,
  BuyBoxResponse,
  DrawRecordItem,
  RecordsListResponse,
  WarehouseItem,
  WarehouseListResponse,
} from './types'

// 游戏域服务：直接使用 lucky 网关的 /pools、/infinite/pools、/buy、/records、/warehouse。

interface ApiPrize {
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
  boxTemplateId: number
  probability: string
}

interface ApiInfinitePool {
  poolId: number
  name: string
  status: string
  priceFen: number
  configJson: string
  version: number
  publishedAt: number
}

interface ApiInfinitePoolDetail extends ApiInfinitePool {
  prizes: ApiPrize[]
}

interface ApiPrizeResult {
  prizeIndex: number
  unit: number
  name: string
  grade: string
  specialKind: string
  prizeKind: string
  cashFen: number
  pointsAmount: number
  couponTemplateNo: string
  skuId: number
}

interface ApiBuyResp {
  requestId: string
  poolId: number
  status: string
  amountFen: number
  prizes?: ApiPrizeResult[]
}

interface ApiDrawRecord {
  requestId: string
  poolId: number
  poolName: string
  count: number
  amountFen: number
  ticketStart: number
  prizes: ApiPrizeResult[]
  createdAt: number
}

interface ApiRecordList {
  list: ApiDrawRecord[]
  total: number
}

interface ApiInfiniteRecord {
  requestId: string
  poolId: number
  poolName: string
  count: number
  amountFen: number
  status: string
  createdAt: number
  awards: ApiPrizeResult[]
}

interface ApiInfiniteRecordList {
  list: ApiInfiniteRecord[]
  nextPageToken: string
}

interface ApiWarehouseItem {
  id: number
  poolId: number
  boxTemplateId: number
  name: string
  createdAt: number
}

interface ApiWarehouseList {
  list: ApiWarehouseItem[]
  nextPageToken: string
}

function yuan(fen: number): string {
  return (fen / 100).toFixed(2)
}

function prizeName(awards: ApiPrizeResult[]): string {
  return awards.find((award) => award.name && award.name !== 'NONE')?.name ?? '谢谢参与'
}

function hasPrize(awards: ApiPrizeResult[]): boolean {
  return awards.some((award) => award.prizeKind !== '' || (award.name !== '' && award.name !== 'NONE'))
}

function mapDrawRecord(record: ApiDrawRecord): DrawRecordItem {
  return {
    recordId: record.ticketStart,
    requestId: record.requestId,
    boxId: record.poolId,
    boxName: record.poolName || `赏池 ${record.poolId}`,
    entryName: prizeName(record.prizes ?? []),
    isPrize: hasPrize(record.prizes ?? []),
    price: yuan(record.amountFen),
    createdAt: record.createdAt,
    orderNo: record.requestId,
  }
}

function mapInfiniteRecord(record: ApiInfiniteRecord): DrawRecordItem {
  return {
    recordId: record.createdAt,
    requestId: record.requestId,
    boxId: record.poolId,
    boxName: record.poolName || `赏池 ${record.poolId}`,
    entryName: prizeName(record.awards ?? []),
    isPrize: hasPrize(record.awards ?? []),
    price: yuan(record.amountFen),
    createdAt: record.createdAt,
    orderNo: record.requestId,
  }
}

/** 无限赏宝箱列表（/infinite/pools） */
export function listBoxes(): Promise<BoxListResponse> {
  return get<{ list: ApiInfinitePool[] }>('/infinite/pools', { page: 1, pageSize: 100 }).then((res) => ({
    list: (res.list ?? []).map((pool): BoxItem => ({
      boxId: pool.poolId,
      boxName: pool.name,
      price: yuan(pool.priceFen),
      description: '',
      soldOut: pool.status !== 'LIVE',
    })),
  }))
}

/** 无限赏宝箱详情（/infinite/pools/:poolId） */
export function boxDetail(boxId: number): Promise<BoxDetailResponse> {
  return get<ApiInfinitePoolDetail>(`/infinite/pools/${boxId}`).then((pool) => {
    const totalWeight = (pool.prizes ?? []).reduce((sum, prize) => sum + Math.max(0, prize.weight), 0)
    return {
      boxId: pool.poolId,
      boxName: pool.name,
      price: yuan(pool.priceFen),
      description: '',
      soldOut: pool.status !== 'LIVE',
      entries: (pool.prizes ?? []).map((prize) => ({
        entryId: prize.prizeIndex,
        name: prize.name,
        weight: prize.weight,
        remaining: prize.remaining,
        isPrize: prize.isPrize,
        probability: prize.probability || (totalWeight > 0 ? `${((prize.weight * 100) / totalWeight).toFixed(2)}%` : '0.00%'),
        prizeGrade: prize.grade,
        costFen: prize.cashFen,
      })),
    }
  })
}

/** 钱包购买：走统一 /buy，按 poolId 路由到对应玩法 */
export function buyBox(boxId: number, idempotencyKey: string): Promise<BuyBoxResponse> {
  return post<ApiBuyResp>('/buy', { poolId: boxId, count: 1, paymentMethod: 'WALLET' }, {
    headers: { 'Idempotency-Key': idempotencyKey },
  }).then((res) => ({ requestId: res.requestId, orderNo: res.requestId, status: res.status }))
}

/** 报价：当前只按池单价展示，券/积分抵扣由后续营销能力接入 */
export function getQuote(boxId: number): Promise<BoxQuoteResponse> {
  return boxDetail(boxId).then((detail) => ({
    requestId: '',
    quoteToken: '',
    gross: detail.price,
    couponDiscount: '0.00',
    couponNo: '',
    loyaltyPointsDebit: 0,
    loyalty: '0.00',
    payable: detail.price,
    cash: detail.price,
    loyaltyBalance: '0.00',
    loyaltyRate: 0,
    loyaltyMax: '0.00',
  }))
}

/** 按 requestId 查询记录：同时查吉祥赏与无限赏记录 */
export function getRecordByRequestId(requestId: string): Promise<RecordsListResponse> {
  return Promise.all([
    get<ApiRecordList>('/records', { requestId }),
    get<ApiInfiniteRecordList>('/infinite/records', { requestId }),
  ]).then(([gashapon, infinite]) => {
    const list = [
      ...(gashapon.list ?? []).map(mapDrawRecord),
      ...(infinite.list ?? []).map(mapInfiniteRecord),
    ]
    return { list, total: list.length }
  })
}

/** 抽赏记录：吉祥赏 + 无限赏合并，按时间倒序 */
export function listRecords(page: number, pageSize: number): Promise<RecordsListResponse> {
  return Promise.all([
    get<ApiRecordList>('/records', { page, pageSize }),
    get<ApiInfiniteRecordList>('/infinite/records', { page, pageSize }),
  ]).then(([gashapon, infinite]) => {
    const list = [
      ...(gashapon.list ?? []).map(mapDrawRecord),
      ...(infinite.list ?? []).map(mapInfiniteRecord),
    ].sort((a, b) => b.createdAt - a.createdAt)
    return { list, total: list.length }
  })
}

/** 吉仓列表（/warehouse） */
export function listWarehouse(): Promise<WarehouseListResponse> {
  return get<ApiWarehouseList>('/warehouse', { page: 1, pageSize: 100 }).then((res) => ({
    list: (res.list ?? []).map((item): WarehouseItem => ({
      itemId: item.id,
      recordId: 0,
      boxId: item.boxTemplateId || item.poolId,
      boxName: item.name,
      itemName: item.name,
      createdAt: item.createdAt,
    })),
  }))
}
