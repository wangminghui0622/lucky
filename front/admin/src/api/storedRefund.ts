import { http } from '@/utils/request'

export interface StoredValueRefund {
  id?: string
  orderNo?: string
  userId?: string
  nickname?: string
  amountFen?: number
  accountType?: string
  accountNo?: string
  status?: number
  createdAtUnixMillis?: string
  refundedAtUnixMillis?: string
  remark?: string
}

export interface ListStoredValueRefundsReply {
  items?: StoredValueRefund[]
  total?: string
}

export function listStoredValueRefunds(params: {
  createdFromMillis?: number
  createdToMillis?: number
  refundedFromMillis?: number
  refundedToMillis?: number
  orderId?: string
  userId?: string
  accountType?: string
  status?: number
  page?: number
  pageSize?: number
}): Promise<ListStoredValueRefundsReply> {
  return http.get('/console/v2/api/stored-refunds', { params })
}
