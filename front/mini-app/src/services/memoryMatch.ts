import { get, post, put } from './api'

import type {
  MemoryMatchActionResponse,
  MemoryMatchAppearanceView,
  MemoryMatchCompleteResponse,
  MemoryMatchConfigListResponse,
  MemoryMatchConfigResponse,
  MemoryMatchFaceGalleryResponse,
  MemoryMatchFaceGroup,
  MemoryMatchFaceGroupsResponse,
  MemoryMatchBackPresetsResponse,
  MemoryMatchKingHistoryResponse,
  MemoryMatchKingStatus,
  MemoryMatchPurchaseResponse,
  MemoryMatchQuoteResponse,
  MemoryMatchRecordListResponse,
  MemoryMatchRoundActionResponse,
  MemoryMatchRoundResponse,
  MemoryMatchSessionResponse,
  MemoryMatchSkipResponse,
} from './types'

// M15b 对对碰：services/ 唯一 API 层（规范 05-api-layer）

export function listMemoryMatchConfigs(): Promise<MemoryMatchConfigListResponse> {
  return get('/memory-match/configs')
}

export function getMemoryMatchConfig(configId: number): Promise<MemoryMatchConfigResponse> {
  return get(`/memory-match/configs/${configId}`)
}

export function listMemoryMatchFaceGallery(): Promise<MemoryMatchFaceGalleryResponse> {
  return get('/memory-match/face-gallery')
}

export function listMemoryMatchFaceGroups(id?: number): Promise<MemoryMatchFaceGroupsResponse> {
  return get('/memory-match/face-groups', id ? { id } : undefined)
}

export function createMemoryMatchFacePreset(body: {
  name: string
  imageUrls: string[]
}): Promise<MemoryMatchFaceGroup> {
  return post('/memory-match/face-presets', body)
}

export function useMemoryMatchFacePreset(presetId: number): Promise<{ updated: boolean }> {
  return post(`/memory-match/face-presets/${encodeURIComponent(String(presetId))}/use`, {})
}

export function deleteMemoryMatchFacePreset(presetId: number): Promise<{ deleted: boolean }> {
  return post(`/memory-match/face-presets/${encodeURIComponent(String(presetId))}/delete`, {})
}

export function listMemoryMatchBackPresets(): Promise<MemoryMatchBackPresetsResponse> {
  return get('/memory-match/back-presets')
}

export function useMemoryMatchBackPreset(backId: number): Promise<{ updated: boolean }> {
  return post(`/memory-match/back-presets/${encodeURIComponent(String(backId))}/use`, {})
}

// 报价：与购买共用同一个 Idempotency-Key，购买时后端复用该报价
export function quoteMemoryMatch(
  body: {
    configId: number
    userCouponId?: number
    useLoyaltyOffset?: boolean
  },
  idempotencyKey: string,
): Promise<MemoryMatchQuoteResponse> {
  return post('/memory-match/quote', body, { headers: { 'Idempotency-Key': idempotencyKey } })
}

// 购买：强制 Idempotency-Key（网关轮询 SAGA 至会话建立后返回同步形态响应）
export function purchaseMemoryMatch(
  body: {
    configId: number
    facePresetId?: number
    backPresetId?: number
    userCouponId?: number
    useLoyaltyOffset?: boolean
    paymentMethod?: string
  },
  idempotencyKey: string,
): Promise<MemoryMatchPurchaseResponse> {
  return post('/memory-match/purchase', body, { headers: { 'Idempotency-Key': idempotencyKey } })
}

export function getMemoryMatchAppearance(configId: number): Promise<MemoryMatchAppearanceView> {
  return get('/memory-match/appearance', { configId })
}

export function setMemoryMatchAppearance(
  configId: number,
  facePresetId: number,
  backPresetId: number,
): Promise<MemoryMatchAppearanceView> {
  return put('/memory-match/appearance', { configId, facePresetId, backPresetId })
}

export function getMemoryMatchSession(sessionId: number | string): Promise<MemoryMatchSessionResponse> {
  return get(`/memory-match/sessions/${sessionId}`)
}

// 外部支付结果查询：前端短轮询，支付成功后返回 sessionId
export function getMemoryMatchPayment(requestId: string): Promise<MemoryMatchPurchaseResponse> {
  return get(`/memory-match/payments/${encodeURIComponent(requestId)}`)
}

export function selectMemoryMatchDestiny(
  sessionId: number | string,
  patternId: number,
  buffChoice = 0,
): Promise<MemoryMatchActionResponse> {
  return post(`/memory-match/sessions/${sessionId}/destiny`, { patternId, buffChoice })
}

export function selectMemoryMatchSecondDestiny(
  sessionId: number | string,
  patternId: number,
): Promise<MemoryMatchActionResponse> {
  return post(`/memory-match/sessions/${sessionId}/second-destiny`, { patternId })
}

export function getMemoryMatchRound(
  sessionId: number | string,
  roundNo: number,
): Promise<MemoryMatchRoundResponse> {
  return get(`/memory-match/sessions/${sessionId}/rounds/${roundNo}`)
}

export function applyMemoryMatchPair(
  sessionId: number | string,
  roundNo: number,
  cards: number[],
): Promise<MemoryMatchRoundActionResponse> {
  return post(`/memory-match/sessions/${sessionId}/rounds/${roundNo}/pair`, {
    cards,
    firstCard: cards[0] ?? 0,
    secondCard: cards[1] ?? 0,
  })
}

export function applyMemoryMatchDestinyDraw(
  sessionId: number | string,
  roundNo: number,
): Promise<MemoryMatchRoundActionResponse> {
  return post(`/memory-match/sessions/${sessionId}/rounds/${roundNo}/destiny-draw`)
}

export function completeMemoryMatchRound(
  sessionId: number | string,
  roundNo: number,
): Promise<MemoryMatchCompleteResponse> {
  return post(`/memory-match/sessions/${sessionId}/rounds/${roundNo}/complete`)
}

export function skipMemoryMatch(sessionId: number | string): Promise<MemoryMatchSkipResponse> {
  return post(`/memory-match/sessions/${sessionId}/skip`)
}

export function listMemoryMatchRecords(page = 1, pageSize = 10): Promise<MemoryMatchRecordListResponse> {
  return get('/memory-match/records', { page, pageSize })
}

export function getMemoryMatchKing(configId: number): Promise<MemoryMatchKingStatus> {
  return get(`/memory-match/configs/${configId}/king`)
}

export function listMemoryMatchKingHistory(
  configId: number,
  page = 1,
  pageSize = 20,
): Promise<MemoryMatchKingHistoryResponse> {
  return get(`/memory-match/configs/${configId}/king/history`, { page, pageSize })
}
