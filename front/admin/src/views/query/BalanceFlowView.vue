<template>
  <section class="balance-flow console-list-page">
    <div class="balance-flow-filters">
      <div class="filter-row">
        <span class="filter-label">时间</span>
        <a-range-picker
          v-model:value="range"
          show-time
          class="range-time"
          :allow-clear="false"
        />
        <span class="filter-label">用户ID</span>
        <a-input v-model:value="userId" class="w-150" allow-clear />
        <span class="filter-label">用户昵称</span>
        <a-input v-model:value="nickname" class="w-150" allow-clear />
        <span class="filter-label">手机号</span>
        <a-input v-model:value="phone" class="w-140" allow-clear />
      </div>
      <div class="filter-row">
        <span class="filter-label">类型</span>
        <a-select v-model:value="project" class="w-120" :options="projectOptions" allow-clear placeholder="请选择" />
        <span class="filter-label">项目名称</span>
        <a-input v-model:value="projectName" class="w-180" allow-clear />
        <span class="filter-label">流水类型</span>
        <a-select v-model:value="walletKind" class="w-120" :options="walletKindOptions" allow-clear placeholder="请选择" />
        <span class="filter-label">方向</span>
        <a-select v-model:value="direction" class="w-120" :options="directionOptions" allow-clear placeholder="请选择" />
        <span class="filter-label">余额变动(元)</span>
        <a-input-number v-model:value="minAmountYuan" class="w-110" :precision="2" placeholder="最小值" />
        <span class="dash">-</span>
        <a-input-number v-model:value="maxAmountYuan" class="w-110" :precision="2" placeholder="最大值" />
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
        row-key="id"
        size="middle"
        :scroll="{ x: 1900 }"
        class="balance-flow-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'completedAt'">{{ formatTime(record.completedAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'project'">{{ projectText(record.project) }}</template>
          <template v-else-if="column.key === 'balance'">
            <span class="balance-pair">
              {{ moneyPlain(record.balanceBeforeFen) }} → {{ moneyPlain(record.balanceAfterFen) }}
            </span>
          </template>
          <template v-else-if="column.key === 'amount'">
            <span :class="Number(record.amountFen) >= 0 ? 'money-positive' : 'money-negative'">
              {{ signedMoney(record.amountFen) }}
            </span>
          </template>
          <template v-else-if="column.key === 'walletKind'">{{ walletKindText(record.walletKind) }}</template>
        </template>
        <template #summary>
          <a-table-summary-row>
            <a-table-summary-cell :index="0" :col-span="10">合计</a-table-summary-cell>
            <a-table-summary-cell :index="10">
              <span :class="Number(totalAmountFen) >= 0 ? 'money-positive' : 'money-negative'">
                {{ signedMoney(totalAmountFen) }}
              </span>
            </a-table-summary-cell>
            <a-table-summary-cell :index="11" />
            <a-table-summary-cell :index="12" />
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
import dayjs, { type Dayjs } from 'dayjs'
import { message } from 'ant-design-vue'

import {
  listBalanceFlows,
  type BalanceFlowItem,
  type BalanceFlowParams,
} from '@/api/balanceFlow'

const range = ref<[Dayjs, Dayjs]>([dayjs().subtract(7, 'day').startOf('day'), dayjs().endOf('day')])
const userId = ref('')
const nickname = ref('')
const phone = ref('')
const project = ref<string>()
const projectName = ref('')
const walletKind = ref<number>()
const direction = ref<number>()
const minAmountYuan = ref<number>()
const maxAmountYuan = ref<number>()

const rows = ref<BalanceFlowItem[]>([])
const total = ref(0)
const totalAmountFen = ref(0)
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)
let requestSeq = 0

const projectOptions = [
  { value: 'gashapon', label: '扭蛋机' },
  { value: 'infinite', label: '无限赏' },
  { value: 'match', label: '对对碰' },
  { value: 'campaign', label: '活动' },
  { value: 'recharge', label: '充值' },
  { value: 'other', label: '其他' },
]

const walletKindOptions = [
  { value: 1, label: '余额' },
  { value: 2, label: '吉豆' },
  { value: 3, label: '积分' },
  { value: 4, label: '吉祥值' },
  { value: 5, label: '吉祥币' },
]

const directionOptions = [
  { value: 1, label: '入账' },
  { value: 2, label: '出账' },
  { value: 3, label: '冻结' },
  { value: 4, label: '解冻' },
  { value: 5, label: '捕获' },
]

const columns = [
  { title: '流水ID', dataIndex: 'id', key: 'id', width: 100, align: 'center' as const, fixed: 'left' as const },
  { title: '创建时间', key: 'createdAt', width: 165, align: 'center' as const },
  { title: '完成时间', key: 'completedAt', width: 165, align: 'center' as const },
  { title: '用户ID', dataIndex: 'userId', key: 'userId', width: 100, align: 'center' as const },
  { title: '用户昵称', dataIndex: 'nickname', key: 'nickname', width: 130, ellipsis: true },
  { title: '类型', key: 'project', width: 100, align: 'center' as const },
  { title: '项目名称', dataIndex: 'projectName', key: 'projectName', width: 220, ellipsis: true },
  { title: '第三方订单ID', dataIndex: 'thirdPartyOrderId', key: 'thirdPartyOrderId', width: 180, ellipsis: true },
  { title: '充值目标', dataIndex: 'rechargeTarget', key: 'rechargeTarget', width: 100, align: 'center' as const },
  { title: '余额', key: 'balance', width: 220, align: 'right' as const },
  { title: '余额变动', key: 'amount', width: 110, align: 'right' as const },
  { title: '流水类型', key: 'walletKind', width: 100, align: 'center' as const },
  { title: '备注', dataIndex: 'remark', key: 'remark', width: 140, ellipsis: true },
]

function projectText(value?: string): string {
  switch (value) {
    case 'gashapon':
      return '扭蛋机'
    case 'infinite':
      return '无限赏'
    case 'match':
      return '对对碰'
    case 'campaign':
      return '活动'
    case 'recharge':
      return '充值'
    case 'other':
      return '其他'
    default:
      return value || '-'
  }
}

function walletKindText(value?: number): string {
  switch (Number(value ?? 0)) {
    case 1:
      return '余额'
    case 2:
      return '吉豆'
    case 3:
      return '积分'
    case 4:
      return '吉祥值'
    case 5:
      return '吉祥币'
    default:
      return '-'
  }
}

function moneyPlain(fen?: number): string {
  return (Number(fen ?? 0) / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

function signedMoney(fen?: number): string {
  const value = Number(fen ?? 0) / 100
  return `${value > 0 ? '+' : ''}${value.toFixed(2)}`
}

function formatTime(ms?: number): string {
  if (!ms) return '-'
  return dayjs(Number(ms)).format('YYYY-MM-DD HH:mm:ss')
}

function toFen(value?: number): number | undefined {
  if (value === undefined || value === null || Number.isNaN(Number(value))) {
    return undefined
  }
  return Math.round(Number(value) * 100)
}

function currentParams(pageNo = page.value, size = pageSize.value): BalanceFlowParams {
  const [start, end] = range.value
  const minFen = toFen(minAmountYuan.value)
  const maxFen = toFen(maxAmountYuan.value)
  return {
    startAtUnixMillis: start?.valueOf(),
    endAtUnixMillis: end?.valueOf(),
    userId: userId.value.trim() || undefined,
    nickname: nickname.value.trim() || undefined,
    phone: phone.value.trim() || undefined,
    project: project.value || undefined,
    projectName: projectName.value.trim() || undefined,
    walletKind: walletKind.value,
    direction: direction.value,
    minAmountFen: minFen,
    hasMinAmount: minFen !== undefined,
    maxAmountFen: maxFen,
    hasMaxAmount: maxFen !== undefined,
    page: pageNo,
    pageSize: size,
  }
}

async function load() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const reply = await listBalanceFlows(currentParams())
    if (seq !== requestSeq) {
      return
    }
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
    totalAmountFen.value = Number(reply.totalAmountFen ?? 0)
  } catch {
    if (seq !== requestSeq) {
      return
    }
    rows.value = []
    total.value = 0
    totalAmountFen.value = 0
    message.error('余额流水查询失败')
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

function exportCsv(exportRows: BalanceFlowItem[], filename: string) {
  if (!exportRows.length) {
    message.warning('暂无可导出的数据')
    return
  }
  const header = [
    '流水ID', '创建时间', '完成时间', '用户ID', '用户昵称', '类型', '项目名称',
    '第三方订单ID', '充值目标', '余额变动前(元)', '余额变动后(元)', '余额变动(元)', '流水类型', '备注',
  ]
  const data = exportRows.map((row) => [
    row.id ?? '',
    formatTime(row.createdAtUnixMillis),
    formatTime(row.completedAtUnixMillis),
    row.userId ?? '',
    row.nickname ?? '',
    projectText(row.project),
    row.projectName ?? '',
    row.thirdPartyOrderId ?? '',
    row.rechargeTarget ?? '',
    moneyPlain(row.balanceBeforeFen),
    moneyPlain(row.balanceAfterFen),
    signedMoney(row.amountFen),
    walletKindText(row.walletKind),
    row.remark ?? '',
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
    const reply = await listBalanceFlows(currentParams(1, 500))
    exportCsv(reply.items ?? [], `余额流水_${dayjs().format('YYYYMMDD_HHmmss')}.csv`)
  } catch {
    message.error('导出失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.balance-flow {
  display: flex;
  flex-direction: column;
}

.balance-flow-filters {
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

.w-140 {
  width: 140px;
}

.w-150 {
  width: 150px;
}

.w-180 {
  width: 180px;
}

.range-time {
  width: 360px;
}

.balance-pair {
  white-space: nowrap;
  color: #555;
}

.money-positive {
  color: #389e0d;
}

.money-negative {
  color: #cf1322;
}

.balance-flow-table {
  :deep(.ant-table-summary) {
    background: #fafafa;
    font-weight: 600;
  }
}
</style>
