import { get, post } from './api'
import { randomUUID } from '@/utils/id'
import type {
  BoxDetailResponse,
  BoxItem,
  BoxListResponse,
  BuyBoxResponse,
  DrawRecordItem,
  DrawRecordReward,
  OpenBoxResponse,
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
  imageUrl?: string
  skuId: number
  boxTemplateId: number
  probability: string
  groupProbability?: string
  groupCode?: string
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
  groups?: Array<{ groupCode: string; name?: string; weight: number; probability?: string }>
}

interface ApiPoolConfig {
  coverImage?: string
  coverThumb?: string
  description?: string
  periods?: number
  discount?: number
  startAt?: string
  endAt?: string
  totalDraws?: number
  sinceLastBox?: number
  sinceLastSuper?: number
}

function parsePoolConfig(raw?: string): ApiPoolConfig {
  if (!raw) return {}
  try {
    const parsed = JSON.parse(raw) as unknown
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
      ? (parsed as ApiPoolConfig)
      : {}
  } catch {
    return {}
  }
}

function poolCover(config: ApiPoolConfig): Pick<BoxItem, 'coverImage' | 'coverThumb'> {
  return {
    coverImage: typeof config.coverImage === 'string' ? config.coverImage : '',
    coverThumb: typeof config.coverThumb === 'string' ? config.coverThumb : '',
  }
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
  imageUrl?: string
}

interface ApiBuyResp {
  requestId: string
  poolId: number
  status: string
  amountFen: number
  payableFen?: number
  prizes?: ApiPrizeResult[]
  payment?: {
    method?: string
    provider?: string
    payUrl?: string
    expireAt?: number
  }
}

interface ApiDrawRecord {
  requestId: string
  poolId: number
  poolName: string
  count: number
  amountFen: number
  paymentMethod?: string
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
  userId?: number
  userNickname?: string
  userAvatar?: string
  drawNo?: number
  count: number
  amountFen: number
  status: string
  paymentMethod?: string
  createdAt: number
  awards: ApiPrizeResult[]
}

interface ApiInfiniteRecordList {
  list: ApiInfiniteRecord[]
  nextPageToken: string
}

interface ApiWarehouseDropItem {
  itemNo: number
  skuId: number
  name: string
  imageUrl?: string
  weight: number
  probability: string
  quantity: number
  remaining: number
}

interface ApiWarehouseItem {
  id: string | number
  assetId?: string
  channel?: number
  itemType: number
  poolId: number
  boxTemplateId: number
  name: string
  imageUrl?: string
  quantity: number
  status: number
  expiresAt: number
  createdAt: number
  dropItems?: ApiWarehouseDropItem[]
}

interface ApiWarehouseList {
  list: ApiWarehouseItem[]
  nextPageToken: string
}

function yuan(fen: number): string {
  return (fen / 100).toFixed(2)
}

function prizeKindIsWin(kind?: string): boolean {
  const value = String(kind ?? '').trim().toUpperCase()
  return value !== '' && value !== 'NONE' && value !== 'UNSPECIFIED'
}

function prizeName(awards: ApiPrizeResult[]): string {
  const names = awards
    .filter((award) => prizeKindIsWin(award.prizeKind))
    .map((award) => award.name)
    .filter((name) => name && name !== 'NONE')
  return names.length ? names.join('、') : '谢谢参与'
}

function hasPrize(awards: ApiPrizeResult[]): boolean {
  return awards.some((award) => prizeKindIsWin(award.prizeKind))
}

function prizeRewards(awards: ApiPrizeResult[]): DrawRecordReward[] {
  return awards.map((award) => ({
    name: award.name && award.name !== 'NONE' ? award.name : '',
    isPrize: prizeKindIsWin(award.prizeKind),
    grade: award.grade,
    prizeIndex: award.prizeIndex,
    imageUrl: award.imageUrl ?? '',
    prizeKind: award.prizeKind,
    cashFen: award.cashFen,
    pointsAmount: award.pointsAmount,
  }))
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
    mode: 'gashapon',
    status: 'success',
    paymentMethod: record.paymentMethod,
    count: record.count,
    rewards: prizeRewards(record.prizes ?? []),
  }
}

function mapInfiniteRecord(record: ApiInfiniteRecord): DrawRecordItem {
  return {
    recordId: record.createdAt,
    requestId: record.requestId,
    boxId: record.poolId,
    boxName: record.poolName || `赏池 ${record.poolId}`,
    userId: record.userId,
    userNickname: record.userNickname ?? '',
    userAvatar: record.userAvatar ?? '',
    drawNo: record.drawNo,
    entryName: prizeName(record.awards ?? []),
    isPrize: hasPrize(record.awards ?? []),
    price: yuan(record.amountFen),
    createdAt: record.createdAt,
    orderNo: record.requestId,
    mode: 'infinite',
    status: record.status,
    paymentMethod: record.paymentMethod,
    count: record.count,
    rewards: prizeRewards(record.awards ?? []),
  }
}

/** 无限赏宝箱列表（/infinite/pools） */
export function listBoxes(): Promise<BoxListResponse> {
  return get<{ list: ApiInfinitePool[] }>('/infinite/pools', { page: 1, pageSize: 100 }).then((res) => ({
    list: (res.list ?? []).map((pool): BoxItem => {
      const config = parsePoolConfig(pool.configJson)
      return {
        boxId: pool.poolId,
        boxName: pool.name,
        price: yuan(pool.priceFen),
        description: typeof config.description === 'string' ? config.description : '',
        soldOut: pool.status !== 'LIVE',
        ...poolCover(config),
        periods: Number(config.periods ?? 0),
        discount: Number(config.discount ?? 0),
      }
    }),
  }))
}

/** 无限赏宝箱详情（/infinite/pools/:poolId） */
export function boxDetail(boxId: number): Promise<BoxDetailResponse> {
  return get<ApiInfinitePoolDetail>(`/infinite/pools/${boxId}`).then((pool) => {
    const config = parsePoolConfig(pool.configJson)
    const prizes = pool.prizes ?? []
    const groups = pool.groups ?? []
    const totalWeight = prizes.reduce((sum, prize) => sum + Math.max(0, prize.weight), 0)
    const groupWeightTotal = groups.reduce((sum, group) => sum + Math.max(0, group.weight), 0)
    const groupWeight = new Map(groups.map((group) => [group.groupCode, Math.max(0, group.weight)]))
    const prizeGroupWeight = new Map<string, number>()
    for (const prize of prizes) {
      const code = prize.groupCode ?? ''
      prizeGroupWeight.set(code, (prizeGroupWeight.get(code) ?? 0) + Math.max(0, prize.weight))
    }

    // 无限赏可能配置两级权重：先命中档位（group），再命中档位内商品。
    // 接口会同时返回档位内概率和档位概率，展示概率 = 档位内概率 × 档位概率。
    function effectiveProbability(prize: ApiPrize): string {
      const code = prize.groupCode ?? ''
      let within = Number.parseFloat(prize.probability)
      if (!Number.isFinite(within)) {
        const base = code ? prizeGroupWeight.get(code) ?? 0 : totalWeight
        within = base > 0 ? (Math.max(0, prize.weight) * 100) / base : 0
      }
      let groupProbability = Number.parseFloat(prize.groupProbability ?? '')
      if (!Number.isFinite(groupProbability) && code && groupWeightTotal > 0) {
        groupProbability = ((groupWeight.get(code) ?? 0) * 100) / groupWeightTotal
      }
      const probability = Number.isFinite(groupProbability)
        ? (within * groupProbability) / 100
        : within
      return `${Math.max(0, probability).toFixed(2)}%`
    }

    return {
      boxId: pool.poolId,
      boxName: pool.name,
      price: yuan(pool.priceFen),
      description: typeof config.description === 'string' ? config.description : '',
      soldOut: pool.status !== 'LIVE',
      ...poolCover(config),
      periods: Number(config.periods ?? 0),
      discount: Number(config.discount ?? 0),
      totalDraws: Number(config.totalDraws ?? 0),
      sinceLastBox: Number(config.sinceLastBox ?? 0),
      sinceLastSuper: Number(config.sinceLastSuper ?? 0),
      entries: prizes.map((prize) => ({
        entryId: prize.prizeIndex,
        name: prize.name,
        weight: prize.weight,
        remaining: prize.remaining,
        // 公共接口不返回 isPrize，按奖品类型兜底推导。
        isPrize: typeof prize.isPrize === 'boolean' ? prize.isPrize : prizeKindIsWin(prize.prizeKind),
        probability: effectiveProbability(prize),
        prizeGrade: prize.grade,
        imageUrl: prize.imageUrl ?? '',
        costFen: prize.cashFen,
      })),
    }
  })
}

/** 钱包购买：走统一 /buy，按 poolId 路由到对应玩法 */
export function buyBox(
  boxId: number,
  idempotencyKey: string,
  count = 1,
  engineSeed = '',
  paymentMethod = 'WALLET',
): Promise<BuyBoxResponse> {
  return post<ApiBuyResp>('/buy', { poolId: boxId, count, paymentMethod, engineSeed }, {
    headers: { 'Idempotency-Key': idempotencyKey },
  }).then((res) => ({
    requestId: res.requestId,
    orderNo: res.requestId,
    status: res.status,
    payableFen: res.payableFen,
    payment: res.payment,
  }))
}

export interface DrawOrderStatus {
  requestId: string
  status: 'pending' | 'success' | 'failed' | 'refunded' | string
}

/** 按 requestId 查询订单状态：重试前确认是否已经落单 */
export function getDrawOrderStatus(requestId: string): Promise<DrawOrderStatus> {
  return get<DrawOrderStatus>(`/orders/${encodeURIComponent(requestId)}`)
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

/** 吉祥赏抽赏记录（按页） */
export function listGashaponRecords(page: number, pageSize: number): Promise<RecordsListResponse> {
  return get<ApiRecordList>('/records', { page, pageSize }).then((res) => {
    const list = (res.list ?? []).map(mapDrawRecord)
    const total = Math.max(0, Number(res.total ?? 0))
    return { list, total, hasMore: list.length > 0 && page * pageSize < total }
  })
}

/** 当前用户无限赏抽赏记录（按页） */
export function listUserInfiniteRecords(page: number, pageSize: number): Promise<RecordsListResponse> {
  return get<ApiInfiniteRecordList>('/infinite/records', { page, pageSize }).then((res) => {
    const list = (res.list ?? []).map(mapInfiniteRecord)
    const hasMore = !!res.nextPageToken
    return { list, total: list.length + (hasMore ? 1 : 0), hasMore }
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
    // 无限赏接口没有 total；有下一页 token 时至少还有一条，用下界驱动上拉加载。
    const gashaponTotal = Math.max(0, Number(gashapon.total ?? 0))
    const infiniteTotal = (infinite.list?.length ?? 0) + (infinite.nextPageToken ? 1 : 0)
    return { list, total: Math.max(list.length, gashaponTotal + infiniteTotal) }
  })
}

/** 吉仓列表（/warehouse） */
/** 单池无限赏中奖记录：scope=public 时返回全站公开记录 */
export function listInfiniteRecords(
  poolId: number,
  page = 1,
  pageSize = 20,
  scope = 'public',
): Promise<RecordsListResponse> {
  return get<ApiInfiniteRecordList>('/infinite/records', { poolId, page, pageSize, scope }).then((res) => {
    const list = (res.list ?? []).map(mapInfiniteRecord)
    return { list, total: list.length + (res.nextPageToken ? 1 : 0) }
  })
}

function mapWarehouseItem(item: ApiWarehouseItem): WarehouseItem {
  const itemId = String(item.id ?? item.assetId ?? '')
  return {
    itemId,
    assetId: item.assetId || itemId,
    channel: item.channel,
    recordId: 0,
    boxId: item.boxTemplateId || item.poolId,
    boxName: item.name,
    itemName: item.name,
    createdAt: item.createdAt,
    itemType: item.itemType,
    boxTemplateId: item.boxTemplateId,
    status: item.status,
    imageUrl: item.imageUrl,
    quantity: item.quantity,
    expiresAt: item.expiresAt,
    dropItems: (item.dropItems ?? []).map((drop) => ({
      itemNo: drop.itemNo,
      skuId: drop.skuId,
      name: drop.name,
      imageUrl: drop.imageUrl,
      weight: drop.weight,
      probability: drop.probability,
      quantity: drop.quantity,
      remaining: drop.remaining,
    })),
  }
}

export function listWarehouse(): Promise<WarehouseListResponse> {
  return get<ApiWarehouseList>('/warehouse', { page: 1, pageSize: 100 }).then((res) => ({
    list: (res.list ?? []).map(mapWarehouseItem),
  }))
}

export function getWarehouseItem(itemId: string | number): Promise<WarehouseItem> {
  return get<{ item: ApiWarehouseItem }>(`/warehouse/${encodeURIComponent(String(itemId))}`).then((res) =>
    mapWarehouseItem(res.item),
  )
}

export function openWarehouseItem(itemId: string | number, idempotencyKey: string): Promise<OpenBoxResponse> {
  return post<{ box: ApiWarehouseItem; item: ApiWarehouseItem }>(
    `/warehouse/${encodeURIComponent(String(itemId))}/open`,
    {},
    { headers: { 'Idempotency-Key': idempotencyKey } },
  ).then((res) => ({ box: mapWarehouseItem(res.box), item: mapWarehouseItem(res.item) }))
}

export interface ShipAddress {
  id: string
  name: string
  phone: string
  address: string
}

const SHIP_ADDRESS_LIST_KEY = 'ship_addresses'
const SHIP_SELECTED_ADDRESS_KEY = 'ship_selected_address'

export function loadShipAddresses(): ShipAddress[] {
  try {
    const raw = uni.getStorageSync(SHIP_ADDRESS_LIST_KEY)
    if (!Array.isArray(raw)) return []
    return raw
      .filter((item): item is Record<string, unknown> => !!item && typeof item === 'object')
      .map((item) => ({
        id: String(item.id ?? ''),
        name: String(item.name ?? ''),
        phone: String(item.phone ?? ''),
        address: String(item.address ?? ''),
      }))
      .filter((item) => item.id && item.name && item.phone && item.address)
  } catch {
    return []
  }
}

export function saveShipAddresses(list: ShipAddress[]): void {
  try {
    uni.setStorageSync(SHIP_ADDRESS_LIST_KEY, list)
  } catch {
    // 存储不可用时忽略
  }
}

export function loadSelectedShipAddressId(): string {
  try {
    return String(uni.getStorageSync(SHIP_SELECTED_ADDRESS_KEY) || '')
  } catch {
    return ''
  }
}

export function saveSelectedShipAddressId(id: string): void {
  try {
    uni.setStorageSync(SHIP_SELECTED_ADDRESS_KEY, id)
  } catch {
    // 存储不可用时忽略
  }
}

export interface ShipOrderPayload {
  assetIds: string[]
  receiverName: string
  receiverPhone: string
  receiverAddress: string
  remark: string
  requestId?: string
}

export interface ShipOrderItem {
  id: string
  assetId: string
  warehouseItemId: string
  boxId: number
  itemName: string
  imageUrl: string
  quantity: number
  createdAtUnixMillis: number
}

export interface ShipOrderResponse {
  orderId: string
  orderNo: string
  status: number
  statusText: string
  itemCount: number
  freightFen: number
  createdAt: number
  createdAtUnixMillis?: number
  paidAtUnixMillis?: number
  shippedAtUnixMillis?: number
  completedAtUnixMillis?: number
  closedAtUnixMillis?: number
  closedBy?: string
  closeReason?: string
  assetsReleased?: boolean
  afterSaleStatus?: string
  canCancel?: boolean
  receiverName?: string
  receiverPhone?: string
  receiverAddress?: string
  logisticsCompany?: string
  trackingNo?: string
  remark?: string
  items?: ShipOrderItem[]
}

export interface ShipOrderListResponse {
  list: ShipOrderResponse[]
  nextPageToken?: string
}

export function createShipOrder(payload: ShipOrderPayload): Promise<ShipOrderResponse> {
  const requestId = payload.requestId || randomUUID()
  return post<ShipOrderResponse>(
    '/warehouse/ship-orders',
    {
      assetIds: payload.assetIds,
      receiverName: payload.receiverName,
      receiverPhone: payload.receiverPhone,
      receiverAddress: payload.receiverAddress,
      remark: payload.remark,
      requestId,
    },
    { headers: { 'Idempotency-Key': requestId } },
  )
}

export function listShipOrders(status?: number): Promise<ShipOrderListResponse> {
  return get<ShipOrderListResponse>('/warehouse/ship-orders', status ? { status } : undefined)
}

export function getShipOrder(orderNo: string): Promise<ShipOrderResponse> {
  return get<ShipOrderResponse>(`/warehouse/ship-orders/${encodeURIComponent(orderNo)}`)
}

export function cancelShipOrder(orderNo: string): Promise<ShipOrderResponse> {
  return post<ShipOrderResponse>(`/warehouse/ship-orders/${encodeURIComponent(orderNo)}/cancel`, {})
}

export function receiveShipOrder(orderNo: string): Promise<ShipOrderResponse> {
  return post<ShipOrderResponse>(`/warehouse/ship-orders/${encodeURIComponent(orderNo)}/receive`, {})
}
