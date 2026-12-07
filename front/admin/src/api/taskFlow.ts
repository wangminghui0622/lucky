import { http } from '@/utils/request'

export interface TaskFlowItem {
  userId?: string
  nickname?: string
  updatedAtUnixMillis?: number
  period?: number
  taskId?: string
  taskKey?: string
  taskName?: string
  status?: string
  completedAtUnixMillis?: number
  rewardTemplateId?: string
  rewardCount?: number
  amount?: number
  target?: number
  claimedCount?: number
  periodKey?: string
}

export interface ListTaskFlowsReply {
  items?: TaskFlowItem[]
  total?: string
}

export interface TaskFlowParams {
  startAtUnixMillis?: number
  endAtUnixMillis?: number
  userId?: string
  nickname?: string
  phone?: string
  period?: number
  taskId?: number
  taskName?: string
  page?: number
  pageSize?: number
}

export function listTaskFlows(params: TaskFlowParams): Promise<ListTaskFlowsReply> {
  return http.get('/console/v2/api/task-flows', { params })
}
