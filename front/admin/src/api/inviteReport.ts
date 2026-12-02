import { http } from '@/utils/request'

export interface InviteReportRow {
  date?: string
  inviteeUserId?: string
  inviteeNickname?: string
  inviterUserId?: string
  inviterNickname?: string
  inviteeDrawAmountFen?: number
}

export interface InviteReportResponse {
  rows?: InviteReportRow[]
  total?: string
}

export function getInviteReport(params: {
  startDate: string
  endDate: string
  userType?: number
  userId?: string
  nickname?: string
  phone?: string
  daily?: boolean
  page?: number
  pageSize?: number
}): Promise<InviteReportResponse> {
  return http.get('/console/v2/api/reporting/invite', { params })
}
