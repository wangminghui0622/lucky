import { http } from '@/utils/request'

export interface WarehouseOrderItem {
  id?: string
  assetId?: string
  orderNo?: string
  rawOrderNo?: string
  sourceType?: string
  sourceId?: string
  sourceLabel?: string
  userId?: string
  userNickname?: string
  skuId?: string
  itemName?: string
  coverUrl?: string
  costFen?: number
  channel?: number
  channelLabel?: string
  paymentRequestId?: string
  paymentOrderId?: string
  paymentMethod?: string
  paymentState?: string
  payableFen?: number
  state?: number
  status?: number
  statusLabel?: string
  acquiredAtUnixMillis?: string
  updatedAtUnixMillis?: string
  orderItemCount?: number
  groupColorIndex?: number
}

export interface ListWarehouseOrdersReply {
  items?: WarehouseOrderItem[]
  total?: string
}

export function warehouseOrderClient() {
  return {
    List(params: {
      keyword?: string
      status?: number
      page?: number
      pageSize?: number
    }): Promise<ListWarehouseOrdersReply> {
      return http.get('/console/v2/api/warehouse-orders', {
        params: {
          keyword: params.keyword ?? '',
          status: params.status ?? 1,
          page: params.page ?? 1,
          pageSize: params.pageSize ?? 15,
        },
      })
    },
  }
}
