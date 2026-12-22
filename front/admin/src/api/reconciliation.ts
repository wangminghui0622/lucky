import { http } from '@/utils/request'

export type ReconciliationProvider = 'NATIVE_WECHAT' | 'NATIVE_ALIPAY' | 'HUIFU'

export interface ProviderReconciliationSummary {
  lineCount: number
  matchedCount: number
  discrepancyCount: number
  openMissingCount: number
  grossMinor: number
  feeMinor: number
  netMinor: number
}

export interface ProviderSettlementLine {
  id: string
  lineId: string
  providerOrderId: string
  grossMinor: number
  feeMinor: number
  netMinor: number
  currency: string
  state: number
  stateText: string
  discrepancyCode: string
  orderId: string
  attemptId: string
  createdAtUnixMillis: number
}

export interface ProviderReconciliationIssue {
  id: string
  issueType: number
  providerOrderId: string
  orderId: string
  attemptId: string
  expectedGrossMinor: number
  currency: string
  resolved: boolean
  resolvedSettlementId: string
  createdAtUnixMillis: number
  resolvedAtUnixMillis: number
}

export interface DailyProviderReconciliationReply {
  provider: number
  providerName: string
  merchantAccountId: string
  settlementDate: string
  summary: ProviderReconciliationSummary
  lines: ProviderSettlementLine[]
  issues: ProviderReconciliationIssue[]
}

export interface ProviderSettlementLineInput {
  lineId: string
  providerOrderId: string
  grossMinor: number
  feeMinor: number
  netMinor: number
  currency: string
}

export interface RecordSettlementLineResult {
  lineId?: string
  providerOrderId?: string
  ok: boolean
  error?: string
  settlementId?: string
  orderId?: string
  attemptId?: string
  state?: string
  discrepancyCode?: string
  replay?: boolean
}

export interface RecordSettlementLinesReply {
  successCount: number
  failureCount: number
  results: RecordSettlementLineResult[]
}

export interface FinalizeProviderReconciliationReply {
  provider: number
  providerName: string
  merchantAccountId: string
  settlementDate: string
  paidFromUnixMillis: number
  paidToUnixMillis: number
  scannedPaidAttemptCount: number
  newIssueCount: number
  openMissingCount: number
}

export function getDailyProviderReconciliation(params: {
  provider: ReconciliationProvider
  merchantAccountId: string
  settlementDate: string
}): Promise<DailyProviderReconciliationReply> {
  return http.get('/console/v2/api/reconciliation/provider/daily', { params })
}

export function recordProviderSettlementLines(payload: {
  provider: ReconciliationProvider
  merchantAccountId: string
  settlementDate: string
  lines: ProviderSettlementLineInput[]
}): Promise<RecordSettlementLinesReply> {
  return http.post('/console/v2/api/reconciliation/provider/lines', payload)
}

export function finalizeDailyProviderReconciliation(payload: {
  provider: ReconciliationProvider
  merchantAccountId: string
  settlementDate: string
}): Promise<FinalizeProviderReconciliationReply> {
  return http.post('/console/v2/api/reconciliation/provider/finalize', payload)
}
