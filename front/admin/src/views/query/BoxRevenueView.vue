<template>
  <section class="box-revenue console-list-page">
    <div class="box-revenue-filters">
      <div class="filter-row">
        <span class="filter-label">项目</span>
        <a-select
          v-model:value="project"
          class="w-120"
          :options="projectOptions"
          allow-clear
          placeholder="全部项目"
        />
        <span class="filter-label">项目名称</span>
        <a-input v-model:value="keyword" class="w-180" allow-clear placeholder="请输入项目名称" />
        <span class="filter-label">已抽取占比(%)</span>
        <a-input-number
          v-model:value="drawRatioMin"
          class="w-110"
          :min="0"
          :max="100"
          :precision="2"
          placeholder="最小值"
        />
        <span class="dash">-</span>
        <a-input-number
          v-model:value="drawRatioMax"
          class="w-110"
          :min="0"
          :max="100"
          :precision="2"
          placeholder="最大值"
        />
        <span class="filter-label">营收范围(元)</span>
        <a-input-number v-model:value="revenueMinYuan" class="w-110" :precision="2" placeholder="最小值" />
        <span class="dash">-</span>
        <a-input-number v-model:value="revenueMaxYuan" class="w-110" :precision="2" placeholder="最大值" />
      </div>
      <div class="filter-row">
        <span class="filter-label">营收率范围(%)</span>
        <a-input-number
          v-model:value="revenueRateMin"
          class="w-110"
          :precision="2"
          placeholder="最小值"
        />
        <span class="dash">-</span>
        <a-input-number
          v-model:value="revenueRateMax"
          class="w-110"
          :precision="2"
          placeholder="最大值"
        />
        <span class="filter-label">过滤福利池</span>
        <a-switch v-model:checked="excludeWelfare" />
        <span class="filter-label">是否按箱统计</span>
        <a-tooltip title="当前版本按赏池统计，暂不支持按箱实例统计">
          <a-switch disabled />
        </a-tooltip>
        <a-button type="primary" :loading="loading" @click="search">查询</a-button>
        <a-button :loading="loading" @click="exportAll">导出</a-button>
      </div>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="rows"
        :columns="columns"
        :loading="loading"
        :pagination="false"
        row-key="poolId"
        size="middle"
        :scroll="{ x: 2300 }"
        class="box-revenue-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'project'">{{ projectText(record.project) }}</template>
          <template v-else-if="column.key === 'draw'">
            <div class="draw-cell">
              <div class="draw-ratio">{{ rate(record.drawRatioBps) }}</div>
              <div class="draw-count">{{ count(record.drawCount) }} / {{ count(record.totalTickets) }}</div>
              <a-progress
                v-if="Number(record.totalTickets) > 0"
                :percent="Math.min(100, Math.max(0, Number(record.drawRatioBps ?? 0) / 100))"
                :show-info="false"
                size="small"
              />
              <div v-else class="draw-unlimited">累计 {{ count(record.drawCount) }} 次</div>
            </div>
          </template>
          <template v-else-if="column.key === 'unitPrice'">{{ money(record.unitPriceFen) }}</template>
          <template v-else-if="column.key === 'discount'">
            {{ Number(record.discountPriceFen) > 0 ? money(record.discountPriceFen) : '-' }}
          </template>
          <template v-else-if="column.key === 'consumption'">{{ money(record.totalConsumptionFen) }}</template>
          <template v-else-if="column.key === 'pending'">{{ money(record.pendingConsumptionFen) }}</template>
          <template v-else-if="column.key === 'issuedCost'">{{ money(record.issuedCostFen) }}</template>
          <template v-else-if="column.key === 'remainingCost'">{{ money(record.remainingCostFen) }}</template>
          <template v-else-if="column.key === 'boxUnit'">
            {{ money(record.issuedBoxUnitFen) }} / {{ money(record.remainingBoxUnitFen) }}
          </template>
          <template v-else-if="column.key === 'boxValue'">
            {{ money(record.issuedBoxValueFen) }} / {{ money(record.remainingBoxValueFen) }}
          </template>
          <template v-else-if="column.key === 'remainingRetail'">{{ money(record.remainingRetailFen) }}</template>
          <template v-else-if="column.key === 'spRemaining'">{{ count(record.spRemaining) }}</template>
          <template v-else-if="column.key === 'revenue'">
            <span :class="Number(record.revenueFen) >= 0 ? 'money-positive' : 'money-negative'">
              {{ money(record.revenueFen) }}
            </span>
          </template>
          <template v-else-if="column.key === 'revenueRate'">
            <span :class="Number(record.revenueRateBps) >= 0 ? 'money-positive' : 'money-negative'">
              {{ rate(record.revenueRateBps) }}
            </span>
          </template>
          <template v-else-if="column.key === 'actions'">
            <a-button type="link" size="small" @click="exportRow(record)">导出</a-button>
          </template>
        </template>
        <template #summary>
          <a-table-summary-row>
            <a-table-summary-cell :index="0" :col-span="2">合计</a-table-summary-cell>
            <a-table-summary-cell :index="2">{{ count(summary.drawCount) }}</a-table-summary-cell>
            <a-table-summary-cell :index="3">-</a-table-summary-cell>
            <a-table-summary-cell :index="4">-</a-table-summary-cell>
            <a-table-summary-cell :index="5">{{ money(summary.totalConsumptionFen) }}</a-table-summary-cell>
            <a-table-summary-cell :index="6">{{ money(summary.pendingConsumptionFen) }}</a-table-summary-cell>
            <a-table-summary-cell :index="7">{{ money(summary.issuedCostFen) }}</a-table-summary-cell>
            <a-table-summary-cell :index="8">{{ money(summary.remainingCostFen) }}</a-table-summary-cell>
            <a-table-summary-cell :index="9">-</a-table-summary-cell>
            <a-table-summary-cell :index="10">-</a-table-summary-cell>
            <a-table-summary-cell :index="11">-</a-table-summary-cell>
            <a-table-summary-cell :index="12">-</a-table-summary-cell>
            <a-table-summary-cell :index="13">
              <span :class="Number(summary.revenueFen) >= 0 ? 'money-positive' : 'money-negative'">
                {{ money(summary.revenueFen) }}
              </span>
            </a-table-summary-cell>
            <a-table-summary-cell :index="14">
              <span :class="Number(summary.revenueRateBps) >= 0 ? 'money-positive' : 'money-negative'">
                {{ rate(summary.revenueRateBps) }}
              </span>
            </a-table-summary-cell>
            <a-table-summary-cell :index="15" />
          </a-table-summary-row>
        </template>
      </a-table>
    </div>

    <div class="pagination-bar">
      <a-pagination
        v-model:current="page"
        v-model:page-size="pageSize"
        :total="total"
        :show-size-changer="true"
        :page-size-options="['20', '50', '100']"
        :show-quick-jumper="true"
        :show-total="(value: number) => `共 ${value} 条`"
        :locale="{ items_per_page: '条/页', jump_to: '前往', page: '页' }"
        @change="load"
        @show-size-change="onPageSizeChange"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'

import {
  getBoxRevenueReport,
  type BoxRevenueReportParams,
  type BoxRevenueReportRow,
  type BoxRevenueSummary,
} from '@/api/boxRevenue'

const projectOptions = [
  { value: 'gashapon', label: '扭蛋机' },
  { value: 'infinite', label: '无限赏' },
  { value: 'match', label: '对对碰' },
]

const project = ref<string>()
const keyword = ref('')
const drawRatioMin = ref<number>()
const drawRatioMax = ref<number>()
const revenueMinYuan = ref<number>()
const revenueMaxYuan = ref<number>()
const revenueRateMin = ref<number>()
const revenueRateMax = ref<number>()
const excludeWelfare = ref(false)

const rows = ref<BoxRevenueReportRow[]>([])
const summary = ref<BoxRevenueSummary>({})
const page = ref(1)
const pageSize = ref(50)
const total = ref(0)
const loading = ref(false)
let requestSeq = 0

const columns = [
  { title: '项目', dataIndex: 'project', key: 'project', width: 100, align: 'center' as const },
  { title: '项目名称', dataIndex: 'projectName', key: 'projectName', width: 280, ellipsis: true },
  { title: '抽取数', key: 'draw', width: 210, align: 'center' as const },
  { title: '单价', key: 'unitPrice', width: 100, align: 'right' as const },
  { title: '折扣价', key: 'discount', width: 100, align: 'right' as const },
  { title: '总消费', key: 'consumption', width: 130, align: 'right' as const },
  { title: '待消费', key: 'pending', width: 130, align: 'right' as const },
  { title: '成本价(已发放)', key: 'issuedCost', width: 140, align: 'right' as const },
  { title: '成本价(剩余)', key: 'remainingCost', width: 140, align: 'right' as const },
  { title: '箱子单价(已发/剩余)', key: 'boxUnit', width: 170, align: 'right' as const },
  { title: '箱子配置品值(已发/剩余)', key: 'boxValue', width: 200, align: 'right' as const },
  { title: '成本价(剩余)(普遍卖)', key: 'remainingRetail', width: 170, align: 'right' as const },
  { title: 'SP剩余数值', key: 'spRemaining', width: 110, align: 'right' as const },
  { title: '营收', key: 'revenue', width: 130, align: 'right' as const },
  { title: '营收率', key: 'revenueRate', width: 110, align: 'right' as const },
  { title: '操作', key: 'actions', width: 90, align: 'center' as const, fixed: 'right' as const },
]

function projectText(value?: string): string {
  switch (value) {
    case 'gashapon':
      return '扭蛋机'
    case 'infinite':
      return '无限赏'
    case 'match':
      return '对对碰'
    default:
      return value || '-'
  }
}

function money(value?: number): string {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function rate(bps?: number): string {
  return `${(Number(bps ?? 0) / 100).toFixed(2)}%`
}

function count(value?: number): string {
  return Number(value ?? 0).toLocaleString('zh-CN')
}

function toFen(value?: number): number | undefined {
  if (value === undefined || value === null || Number.isNaN(Number(value))) {
    return undefined
  }
  return Math.round(Number(value) * 100)
}

function toBps(value?: number): number | undefined {
  if (value === undefined || value === null || Number.isNaN(Number(value))) {
    return undefined
  }
  return Math.round(Number(value) * 100)
}

function currentParams(pageNo = page.value, size = pageSize.value): BoxRevenueReportParams {
  return {
    project: project.value || undefined,
    keyword: keyword.value.trim() || undefined,
    drawRatioMinBps: toBps(drawRatioMin.value),
    drawRatioMaxBps: toBps(drawRatioMax.value),
    revenueMinFen: toFen(revenueMinYuan.value),
    revenueMaxFen: toFen(revenueMaxYuan.value),
    revenueRateMinBps: toBps(revenueRateMin.value),
    revenueRateMaxBps: toBps(revenueRateMax.value),
    excludeWelfare: excludeWelfare.value || undefined,
    page: pageNo,
    pageSize: size,
  }
}

async function load() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const reply = await getBoxRevenueReport(currentParams())
    if (seq !== requestSeq) {
      return
    }
    rows.value = reply.rows ?? []
    summary.value = reply.summary ?? {}
    total.value = Number(reply.summary?.total ?? 0)
  } catch {
    if (seq !== requestSeq) {
      return
    }
    rows.value = []
    summary.value = {}
    total.value = 0
    message.error('赏箱营收查询失败')
  } finally {
    if (seq === requestSeq) {
      loading.value = false
    }
  }
}

function search() {
  page.value = 1
  void load()
}

function onPageSizeChange(_current: number, size: number) {
  pageSize.value = size
  page.value = 1
  void load()
}

function csvEscape(value: unknown): string {
  const text = String(value ?? '')
  return /[",\n]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text
}

function exportCsv(exportRows: BoxRevenueReportRow[], filename: string) {
  if (!exportRows.length) {
    message.warning('暂无可导出的数据')
    return
  }
  const header = [
    '项目',
    '项目名称',
    '抽取数',
    '总抽取数',
    '已抽取占比(%)',
    '单价(元)',
    '折扣价(元)',
    '总消费(元)',
    '待消费(元)',
    '成本价(已发放)(元)',
    '成本价(剩余)(元)',
    '箱子单价已发(元)',
    '箱子单价剩余(元)',
    '箱子配置品值已发(元)',
    '箱子配置品值剩余(元)',
    '成本价(剩余)(普遍卖)(元)',
    'SP剩余数值',
    '营收(元)',
    '营收率(%)',
  ]
  const data = exportRows.map((row) => [
    projectText(row.project),
    row.projectName ?? '',
    count(row.drawCount),
    count(row.totalTickets),
    rate(row.drawRatioBps),
    money(row.unitPriceFen),
    Number(row.discountPriceFen) > 0 ? money(row.discountPriceFen) : '-',
    money(row.totalConsumptionFen),
    money(row.pendingConsumptionFen),
    money(row.issuedCostFen),
    money(row.remainingCostFen),
    money(row.issuedBoxUnitFen),
    money(row.remainingBoxUnitFen),
    money(row.issuedBoxValueFen),
    money(row.remainingBoxValueFen),
    money(row.remainingRetailFen),
    count(row.spRemaining),
    money(row.revenueFen),
    rate(row.revenueRateBps),
  ])
  const csv = '\uFEFF' + [header, ...data].map((line) => line.map(csvEscape).join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}

async function exportAll() {
  if (!total.value) {
    message.warning('暂无可导出的数据')
    return
  }
  loading.value = true
  try {
    const reply = await getBoxRevenueReport(currentParams(1, 500))
    exportCsv(reply.rows ?? [], `赏箱营收_${new Date().toISOString().slice(0, 10)}.csv`)
  } catch {
    message.error('导出失败')
  } finally {
    loading.value = false
  }
}

function exportRow(row: BoxRevenueReportRow) {
  exportCsv([row], `赏箱营收_${row.poolId ?? 'pool'}.csv`)
}

onMounted(load)
</script>

<style scoped lang="scss">
.box-revenue {
  display: flex;
  flex-direction: column;
}

.box-revenue-filters {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 12px;
}

.filter-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.filter-label {
  color: #333;
  white-space: nowrap;
}

.dash {
  color: #999;
}

.w-110 {
  width: 110px;
}

.w-120 {
  width: 120px;
}

.w-180 {
  width: 180px;
}

.draw-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  line-height: 1.3;
}

.draw-ratio {
  font-weight: 600;
  color: #1677ff;
}

.draw-count {
  color: #555;
}

.draw-unlimited {
  color: #555;
}

.money-positive {
  color: #389e0d;
}

.money-negative {
  color: #cf1322;
}

.box-revenue-table {
  :deep(.ant-table-summary) {
    background: #fafafa;
    font-weight: 600;
  }
}
</style>
