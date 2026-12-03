import { http } from '@/utils/request'

export interface ItemFlow {
  id?: string
  userId?: string
  nickname?: string
  project?: string
  projectName?: string
  itemName?: string
  quantity?: number
  prizeType?: string
  balanceDeltaFen?: number
  costFen?: number
  channel?: string
  createdAtUnixMillis?: string
}

export interface ListItemFlowsReply {
  items?: ItemFlow[]
  total?: string
}

export function listItemFlows(params: {
  startAtUnixMillis?: number
  endAtUnixMillis?: number
  userId?: string
  nickname?: string
  phone?: string
  userType?: string
  channel?: string
  projects?: string
  projectName?: string
  minBalanceFen?: number
  maxBalanceFen?: number
  minCostFen?: number
  maxCostFen?: number
  page?: number
  pageSize?: number
}): Promise<ListItemFlowsReply> {
  return http.get('/console/v2/api/item-flows', { params })
}
