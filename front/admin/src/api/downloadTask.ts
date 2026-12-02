import { http } from '@/utils/request'

export interface ExportTask {
  id?: string
  taskType?: string
  taskName?: string
  status?: string
  progress?: number
  filename?: string
  params?: string
  fileSize?: number
  failureReason?: string
  createdAtUnixMillis?: string
  updatedAtUnixMillis?: string
}

export interface ListExportTasksReply {
  items?: ExportTask[]
  total?: string
}

export function listExportTasks(params: {
  taskType?: string
  status?: number
  page?: number
  pageSize?: number
}): Promise<ListExportTasksReply> {
  return http.get('/console/v2/api/download-tasks', { params })
}

export function retryExportTask(id: string): Promise<ExportTask> {
  return http.post(`/console/v2/api/download-tasks/${encodeURIComponent(id)}/retry`, {})
}

export async function downloadExportTask(id: string, filename: string): Promise<void> {
  const token = localStorage.getItem('lb_console_access') ?? ''
  const response = await fetch(`/console/v2/api/download-tasks/${encodeURIComponent(id)}/download`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
  })
  if (!response.ok) {
    throw new Error(await response.text())
  }
  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename || 'export.xlsx'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}
