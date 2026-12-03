<template>
  <section class="item-flow console-list-page">
    <div class="flow-filters">
      <div class="filter-row">
        <span class="filter-label">时间</span>
        <a-range-picker v-model:value="range" show-time class="range-time" :allow-clear="false" />
        <span class="filter-label">用户ID</span>
        <a-input v-model:value="userId" class="w-150" allow-clear />
        <span class="filter-label">用户昵称</span>
        <a-input v-model:value="nickname" class="w-150" allow-clear />
        <span class="filter-label">手机号</span>
        <a-input v-model:value="phone" class="w-140" allow-clear />
        <span class="filter-label">用户类型</span>
        <a-select v-model:value="userType" class="w-120" :options="userTypeOptions" allow-clear placeholder="请选择" />
        <span class="filter-label">渠道</span>
        <a-select v-model:value="channel" class="w-120" :options="channelOptions" allow-clear placeholder="请选择" />
      </div>
      <div class="filter-row project-row">
        <span class="filter-label">项目</span>
        <a-checkbox-group v-model:value="projects" :options="projectOptions" class="project-group" />
        <span class="filter-label">项目名称</span>
        <a-input v-model:value="projectName" class="w-180" allow-clear />
      </div>
      <div class="filter-row">
        <span class="filter-label">余额变动</span>
        <a-input-number v-model:value="minBalanceYuan" class="w-110" :precision="2" placeholder="最小值" />
        <span class="dash">-</span>
        <a-input-number v-model:value="maxBalanceYuan" class="w-110" :precision="2" placeholder="最大值" />
        <span class="filter-label">成本价</span>
        <a-input-number v-model:value="minCostYuan" class="w-110" :precision="2" placeholder="最小值" />
        <span class="dash">-</span>
        <a-input-number v-model:value="maxCostYuan" class="w-110" :precision="2" placeholder="最大值" />
        <a-button type="primary" :loading="loading" @click="search">查 询</a-button>
        <a-button class="export-button" :loading="loading" :disabled="!rows.length" @click="exportCsv(false)">导 出</a-button>
        <a-button class="detail-button" :loading="loading" :disabled="!rows.length" @click="exportCsv(true)">导出详情</a-button>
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
        :scroll="{ x: 1450 }"
        class="flow-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'project'">{{ projectText(record.project) }}</template>
          <template v-else-if="column.key === 'balance'">{{ money(record.balanceDeltaFen) }}</template>
          <template v-else-if="column.key === 'cost'">{{ money(record.costFen) }}</template>
          <template v-else-if="column.key === 'time'">{{ formatTime(record.createdAtUnixMillis) }}</template>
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
import { listItemFlows, type ItemFlow } from '@/api/itemFlow'

const range = ref<[Dayjs, Dayjs]>([dayjs().subtract(29, 'day').startOf('day'), dayjs().endOf('day')])
const userId = ref('')
const nickname = ref('')
const phone = ref('')
const userType = ref<string>()
const channel = ref<string>()
const projects = ref<string[]>([])
const projectName = ref('')
const minBalanceYuan = ref<number>()
const maxBalanceYuan = ref<number>()
const minCostYuan = ref<number>()
const maxCostYuan = ref<number>()
const rows = ref<ItemFlow[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)

const userTypeOptions = [{ value: 'USER', label: '用户' }]
const channelOptions = [
  { value: '小程序', label: '小程序' },
  { value: 'H5', label: 'H5' },
  { value: '后台', label: '后台' },
]
const projectOptions = [
  { value: 'gashapon', label: '吉祥赏' },
  { value: 'infinite', label: '无限赏' },
  { value: 'box', label: '福袋' },
  { value: 'welfare', label: '福利池' },
  { value: 'soul', label: '魂宝池' },
  { value: 'match', label: '对对碰' },
  { value: 'rank', label: '消费排行' },
  { value: 'exchange', label: '进阶兑换' },
]

const columns = [
  { title: '时间', key: 'time', width: 180, align: 'center' as const },
  { title: '用户ID', dataIndex: 'userId', key: 'userId', width: 150, align: 'center' as const },
  { title: '用户昵称', dataIndex: 'nickname', key: 'nickname', width: 180, align: 'center' as const },
  { title: '项目', key: 'project', width: 120, align: 'center' as const },
  { title: '项目名称', dataIndex: 'projectName', key: 'projectName', minWidth: 200, align: 'center' as const },
  { title: '物品名称', dataIndex: 'itemName', key: 'itemName', minWidth: 200, align: 'center' as const },
  { title: '数量', dataIndex: 'quantity', key: 'quantity', width: 90, align: 'center' as const },
  { title: '奖品类型', dataIndex: 'prizeType', key: 'prizeType', width: 110, align: 'center' as const },
  { title: '余额变动', key: 'balance', width: 120, align: 'center' as const },
  { title: '成本价', key: 'cost', width: 120, align: 'center' as const },
]

function projectText(value?: string) {
  return projectOptions.find((item) => item.value === value)?.label ?? value ?? '-'
}

function money(value?: number) {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function formatTime(value?: string) {
  const number = Number(value ?? 0)
  return number ? dayjs(number).format('YYYY-MM-DD HH:mm:ss') : '-'
}

function yuanToFen(value?: number) {
  return value ? Math.round(value * 100) : undefined
}

async function load() {
  const [start, end] = range.value
  loading.value = true
  try {
    const reply = await listItemFlows({
      startAtUnixMillis: start?.valueOf(),
      endAtUnixMillis: end?.valueOf(),
      userId: userId.value.trim(),
      nickname: nickname.value.trim(),
      phone: phone.value.trim(),
      userType: userType.value,
      channel: channel.value,
      projects: projects.value.join(','),
      projectName: projectName.value.trim(),
      minBalanceFen: yuanToFen(minBalanceYuan.value),
      maxBalanceFen: yuanToFen(maxBalanceYuan.value),
      minCostFen: yuanToFen(minCostYuan.value),
      maxCostFen: yuanToFen(maxCostYuan.value),
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
  } catch {
    message.error('物品流水查询失败')
  } finally {
    loading.value = false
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

function exportCsv(detail: boolean) {
  const header = ['时间', '用户ID', '用户昵称', '项目', '项目名称', '物品名称', '数量', '奖品类型', '余额变动', '成本价', '渠道', '流水ID']
  const lines = rows.value.map((row) => [
    formatTime(row.createdAtUnixMillis), row.userId ?? '', row.nickname ?? '', projectText(row.project),
    row.projectName ?? '', row.itemName ?? '', row.quantity ?? 0, row.prizeType ?? '', money(row.balanceDeltaFen),
    money(row.costFen), row.channel ?? '', detail ? (row.id ?? '') : '',
  ])
  const csv = '\uFEFF' + [header, ...lines].map((line) => line.map((cell) => `"${String(cell).replaceAll('"', '""')}"`).join(',')).join('\n')
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `${detail ? '物品流水详情' : '物品流水'}_${dayjs().format('YYYYMMDD_HHmmss')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<style scoped lang="scss">
.item-flow {
  display: flex;
  flex-direction: column;
}

.flow-filters {
  padding: 12px 16px;
  margin-bottom: 12px;
  background: #fafafa;
  border: 1px solid #f0f0f0;
  border-radius: 4px;
}

.filter-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
  &:last-child {
    margin-bottom: 0;
  }
}

.project-row {
  align-items: flex-start;
}

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.range-time {
  width: 330px;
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

.dash {
  color: #909399;
}

.project-group {
  max-width: 520px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px 14px;
}

.export-button {
  background: #faad14;
  border-color: #faad14;
  color: #fff;
}

.detail-button {
  background: #f2a23a;
  border-color: #f2a23a;
  color: #fff;
}

.table-fill {
  flex: 1;
  min-height: 0;
}

.flow-table {
  :deep(.ant-table-thead > tr > th) {
    background: #fafafa;
    color: #303133;
    font-weight: 500;
    font-size: 14px;
  }
  :deep(.ant-table-tbody > tr > td) {
    font-size: 13px;
    color: #595959;
  }
}

.pagination-bar {
  display: flex;
  justify-content: flex-start;
  margin-top: 12px;
}
</style>
