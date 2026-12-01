import type { RollingRecentWinsResponse } from './types'

// 当前 lucky 网关没有公开的实时中奖 feed；首页滚动条保持空列表，
// 后续可在 /records 基础上增加公开只读投影端点。
export function listRecentWins(_options?: {
  marqueeOnly?: boolean
  limit?: number
  boxId?: number
}): Promise<RollingRecentWinsResponse> {
  return Promise.resolve({ wins: [], highValueThresholdFen: 0 })
}
