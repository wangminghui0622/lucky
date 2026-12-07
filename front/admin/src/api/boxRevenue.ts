import { http } from '@/utils/request'

export interface BoxRevenueReportRow {
  poolId?: string
  project?: string
  projectName?: string
  drawCount?: number
  totalTickets?: number
  drawRatioBps?: number
  unitPriceFen?: number
  totalConsumptionFen?: number
  pendingConsumptionFen?: number
  issuedCostFen?: number
  remainingCostFen?: number
  revenueFen?: number
  revenueRateBps?: number
  welfare?: boolean
  discountPriceFen?: number
  issuedBoxUnitFen?: number
  remainingBoxUnitFen?: number
  issuedBoxValueFen?: number
  remainingBoxValueFen?: number
  remainingRetailFen?: number
  spRemaining?: number
}

export interface BoxRevenueSummary {
  drawCount?: number
  totalConsumptionFen?: number
  pendingConsumptionFen?: number
  issuedCostFen?: number
  remainingCostFen?: number
  revenueFen?: number
  revenueRateBps?: number
  total?: number
}

export interface BoxRevenueReportResponse {
  rows?: BoxRevenueReportRow[]
  summary?: BoxRevenueSummary
}

export interface BoxRevenueReportParams {
  project?: string
  keyword?: string
  drawRatioMinBps?: number
  drawRatioMaxBps?: number
  revenueMinFen?: number
  revenueMaxFen?: number
  revenueRateMinBps?: number
  revenueRateMaxBps?: number
  excludeWelfare?: boolean
  page?: number
  pageSize?: number
}

export function getBoxRevenueReport(params: BoxRevenueReportParams): Promise<BoxRevenueReportResponse> {
  return http.get('/console/v2/api/reporting/box-revenue', { params })
}
