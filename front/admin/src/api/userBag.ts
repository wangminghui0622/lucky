import { http } from '@/utils/request'

export interface UserBagItem {
  id?: string
  userId?: string
  nickname?: string
  itemName?: string
  level?: string
  status?: number
  coverUrl?: string
  costFen?: number
  channel?: string
  createdAtUnixMillis?: string
}

export interface ListUserBagItemsReply {
  items?: UserBagItem[]
  total?: string
}

export function listUserBagItems(params: {
  userId?: string
  nickname?: string
  phone?: string
  userType?: string
  channel?: string
  itemName?: string
  status?: number
  minCostFen?: number
  maxCostFen?: number
  sort?: string
  page?: number
  pageSize?: number
}): Promise<ListUserBagItemsReply> {
  return http.get('/console/v2/api/user-bag-items', { params })
}

export function recycleUserBagItems(ids: string[]): Promise<{ recycled?: number }> {
  return http.post('/console/v2/api/user-bag-items/recycle', { ids })
}
