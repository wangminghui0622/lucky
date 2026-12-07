import { http } from '@/utils/request'

export interface BalanceFlowItem {
  id?: string
  ledgerNo?: string
  createdAtUnixMillis?: number
  completedAtUnixMillis?: number
  userId?: string
  nickname?: string
  project?: string
  projectName?: string
  thirdPartyOrderId?: string
  rechargeTarget?: string
  balanceBeforeFen?: number
  balanceAfterFen?: number
  amountFen?: number
  walletKind?: number
  direction?: number
  remark?: string
}

export interface ListBalanceFlowsReply {
  items?: BalanceFlowItem[]
  total?: string
  totalAmountFen?: number
}

export interface BalanceFlowParams {
  startAtUnixMillis?: number
  endAtUnixMillis?: number
  userId?: string
  nickname?: string
  phone?: string
  userType?: string
  walletKind?: number
  project?: string
  projectName?: string
  direction?: number
  minAmountFen?: number
  hasMinAmount?: boolean
  maxAmountFen?: number
  hasMaxAmount?: boolean
  page?: number
  pageSize?: number
}

export function listBalanceFlows(params: BalanceFlowParams): Promise<ListBalanceFlowsReply> {
  return http.get('/console/v2/api/balance-flows', { params })
}
