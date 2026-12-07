<template>
  <section class="task-flow console-list-page">
    <div class="task-flow-filters">
      <div class="filter-row">
        <span class="filter-label">时间</span>
        <a-range-picker v-model:value="range" show-time class="range-time" :allow-clear="false" />
        <span class="filter-label">用户ID</span>
        <a-input v-model:value="userId" class="w-150" allow-clear />
        <span class="filter-label">用户昵称</span>
        <a-input v-model:value="nickname" class="w-150" allow-clear />
        <span class="filter-label">手机号</span>
        <a-input v-model:value="phone" class="w-140" allow-clear />
      </div>
      <div class="filter-row">
        <span class="filter-label">类型</span>
        <a-select v-model:value="period" class="w-130" :options="periodOptions" allow-clear placeholder="请选择" />
        <span class="filter-label">key</span>
        <a-input v-model:value="taskId" class="w-150" allow-clear placeholder="任务ID" />
        <span class="filter-label">名称</span>
        <a-input v-model:value="taskName" class="w-180" allow-clear />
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
        row-key="rowKey"
        size="middle"
        :scroll="{ x: 1400 }"
        class="task-flow-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'time'">{{ formatTime(record.updatedAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'period'">{{ periodText(record.period) }}</template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="statusColor(record.status)">{{ statusText(record.status) }}</a-tag>
          </template>
          <template v-else-if="column.key === 'completedAt'">{{ formatTime(record.completedAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'reward'">
            <span :title="record.rewardTemplateId || ''">{{ rewardText(record) }}</span>
          </template>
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
  listTaskFlows,
  type TaskFlowItem,
  type TaskFlowParams,
} from '@/api/taskFlow'

const range = ref<[Dayjs, Dayjs]>([dayjs().subtract(7, 'day').startOf('day'), dayjs().endOf('day')])
const userId = ref('')
const nickname = ref('')
const phone = ref('')
const period = ref<number>()
const taskId = ref('')
const taskName = ref('')

const rows = ref<TaskFlowItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)
let requestSeq = 0

const periodOptions = [
  { value: 1, label: '一次性' },
  { value: 2, label: '每日' },
  { value: 3, label: '每周' },
]

const columns = [
  { title: '时间', key: 'time', width: 170, align: 'center' as const },
  { title: '用户ID', dataIndex: 'userId', key: 'userId', width: 110, align: 'center' as const },
  { title: '用户昵称', dataIndex: 'nickname', key: 'nickname', width: 150, ellipsis: true },
  { title: '类型', key: 'period', width: 100, align: 'center' as const },
  { title: 'key', dataIndex: 'taskKey', key: 'taskKey', width: 110, align: 'center' as const },
  { title: '名称', dataIndex: 'taskName', key: 'taskName', width: 240, ellipsis: true },
  { title: '状态', key: 'status', width: 110, align: 'center' as const },
  { title: '完成时间', key: 'completedAt', width: 170, align: 'center' as const },
  { title: '奖励值', key: 'reward', width: 120, align: 'center' as const },
]

function periodText(value?: number): string {
  switch (Number(value ?? 0)) {
    case 1:
      return '一次性'
    case 2:
      return '每日'
    case 3:
      return '每周'
    default:
      return '-'
  }
}

function statusText(value?: string): string {
  switch (value) {
    case 'CLAIMABLE':
      return '可领取'
    case 'FINISHED':
      return '已完成'
    case 'IN_PROGRESS':
      return '进行中'
    default:
      return value || '-'
  }
}

function statusColor(value?: string): string {
  switch (value) {
    case 'CLAIMABLE':
      return 'gold'
    case 'FINISHED':
      return 'green'
    default:
      return 'blue'
  }
}

function rewardText(row: TaskFlowItem): string {
  if (!row.rewardCount) return '-'
  return String(row.rewardCount)
}

function formatTime(ms?: number): string {
  if (!ms) return '-'
  return dayjs(Number(ms)).format('YYYY-MM-DD HH:mm:ss')
}

function currentParams(pageNo = page.value, size = pageSize.value): TaskFlowParams {
  const [start, end] = range.value
  const parsedTaskId = Number(taskId.value)
  return {
    startAtUnixMillis: start?.valueOf(),
    endAtUnixMillis: end?.valueOf(),
    userId: userId.value.trim() || undefined,
    nickname: nickname.value.trim() || undefined,
    phone: phone.value.trim() || undefined,
    period: period.value,
    taskId: Number.isFinite(parsedTaskId) && parsedTaskId > 0 ? parsedTaskId : undefined,
    taskName: taskName.value.trim() || undefined,
    page: pageNo,
    pageSize: size,
  }
}

async function load() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const reply = await listTaskFlows(currentParams())
    if (seq !== requestSeq) {
      return
    }
    rows.value = (reply.items ?? []).map((row, index) => ({
      ...row,
      rowKey: `${row.userId}-${row.taskId}-${row.periodKey}-${index}`,
    }))
    total.value = Number(reply.total ?? 0)
  } catch {
    if (seq !== requestSeq) {
      return
    }
    rows.value = []
    total.value = 0
    message.error('任务流水查询失败')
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

function exportCsv(exportRows: TaskFlowItem[], filename: string) {
  if (!exportRows.length) {
    message.warning('暂无可导出的数据')
    return
  }
  const header = [
    '时间', '用户ID', '用户昵称', '类型', 'key', '名称', '状态', '完成时间',
    '奖励模板ID', '奖励值', '当前进度', '目标值', '已领取次数', '周期键',
  ]
  const data = exportRows.map((row) => [
    formatTime(row.updatedAtUnixMillis),
    row.userId ?? '',
    row.nickname ?? '',
    periodText(row.period),
    row.taskKey ?? row.taskId ?? '',
    row.taskName ?? '',
    statusText(row.status),
    formatTime(row.completedAtUnixMillis),
    row.rewardTemplateId ?? '',
    row.rewardCount ?? 0,
    row.amount ?? 0,
    row.target ?? 0,
    row.claimedCount ?? 0,
    row.periodKey ?? '',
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
    const reply = await listTaskFlows(currentParams(1, 500))
    exportCsv(reply.items ?? [], `任务流水_${dayjs().format('YYYYMMDD_HHmmss')}.csv`)
  } catch {
    message.error('导出失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.task-flow {
  display: flex;
  flex-direction: column;
}

.task-flow-filters {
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

.w-130 {
  width: 130px;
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
</style>
