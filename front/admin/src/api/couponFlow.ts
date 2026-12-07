import { http } from '@/utils/request'

export interface CouponFlowItem {
  id?: string
  createdAtUnixMillis?: number
  userCouponId?: string
  couponNo?: string
  couponKind?: number
  couponName?: string
  userId?: string
  nickname?: string
  eventType?: string
  discountFen?: number
  orderId?: string
  remark?: string
}

export interface ListCouponFlowsReply {
  items?: CouponFlowItem[]
  total?: string
}

export interface CouponFlowParams {
  startAtUnixMillis?: number
  endAtUnixMillis?: number
  userId?: string
  nickname?: string
  phone?: string
  userType?: string
  couponId?: string
  couponKind?: number
  couponName?: string
  eventType?: string
  page?: number
  pageSize?: number
}

export function listCouponFlows(params: CouponFlowParams): Promise<ListCouponFlowsReply> {
  return http.get('/console/v2/api/coupon-flows', { params })
}
