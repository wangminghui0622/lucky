import { http } from '@/utils/request'

export interface SmsRecord {
  id?: string
  userId?: string
  phone?: string
  scene?: string
  content?: string
  status?: string
  sentAtUnixMillis?: string
  createdAtUnixMillis?: string
  errorMessage?: string
}

export interface ListSmsRecordsReply {
  items?: SmsRecord[]
  total?: string
}

export function listSmsRecords(params: {
  keyword?: string
  status?: string
  page?: number
  pageSize?: number
}): Promise<ListSmsRecordsReply> {
  return http.get('/console/v2/api/sms-records', { params })
}
