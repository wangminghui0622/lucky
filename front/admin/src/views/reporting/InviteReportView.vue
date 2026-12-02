<template>
  <section class="invite-report console-list-page">
    <div class="report-toolbar">
      <span class="filter-label">时间</span>
      <a-range-picker v-model:value="range" class="date-range" :allow-clear="false" />
      <span class="filter-label">用户类型</span>
      <a-select v-model:value="userType" class="filter-select" :options="userTypeOptions" allow-clear placeholder="请选择" />
      <span class="filter-label">用户ID</span>
      <a-input v-model:value="userId" class="filter-input" placeholder="请输入" allow-clear @press-enter="search" />
      <span class="filter-label">用户昵称</span>
      <a-input v-model:value="nickname" class="filter-input" placeholder="请输入" allow-clear @press-enter="search" />
      <span class="filter-label">手机号</span>
      <a-input v-model:value="phone" class="filter-input" placeholder="请输入" allow-clear @press-enter="search" />
      <span class="filter-label">日维度统计</span>
      <a-switch v-model:checked="daily" />
      <a-button type="primary" :loading="loading" @click="search">查 询</a-button>
      <a-button class="export-button" :loading="loading" :disabled="!rows.length" @click="exportCsv">导 出</a-button>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="rows"
        :columns="columns"
        :loading="loading"
        :pagination="false"
        row-key="rowKey"
        size="middle"
        :scroll="{ x: 1250 }"
        class="report-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'amount'">{{ money(record.inviteeDrawAmountFen) }}</template>
          <template v-else-if="column.key === 'inviteeNickname'">{{ record.inviteeNickname || '-' }}</template>
          <template v-else-if="column.key === 'inviterNickname'">{{ record.inviterNickname || '-' }}</template>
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
import { getInviteReport, type InviteReportRow } from '@/api/inviteReport'

const range = ref<[Dayjs, Dayjs]>([dayjs().subtract(29, 'day'), dayjs()])
const userType = ref<number>()
const userId = ref('')
const nickname = ref('')
const phone = ref('')
const daily = ref(false)
const rows = ref<InviteReportRow[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)

const userTypeOptions = [
  { value: 1, label: '被邀请用户' },
  { value: 2, label: '邀请用户' },
]

const columns = [
  { title: '日期', dataIndex: 'date', key: 'date', width: 130, align: 'center' as const },
  { title: '被邀请用户ID', dataIndex: 'inviteeUserId', key: 'inviteeUserId', width: 150, align: 'center' as const },
  { title: '被邀请用户昵称', key: 'inviteeNickname', width: 180, align: 'center' as const },
  { title: '邀请用户ID', dataIndex: 'inviterUserId', key: 'inviterUserId', width: 150, align: 'center' as const },
  { title: '邀请用户昵称', key: 'inviterNickname', width: 180, align: 'center' as const },
  { title: '被邀请用户抽赏金额', key: 'amount', width: 180, align: 'center' as const },
]

function money(value?: number) {
  return (Number(value ?? 0) / 100).toFixed(2)
}

async function load() {
  const [start, end] = range.value
  if (!start || !end) return
  loading.value = true
  try {
    const reply = await getInviteReport({
      startDate: start.format('YYYY-MM-DD'),
      endDate: end.format('YYYY-MM-DD'),
      userType: userType.value,
      userId: userId.value.trim(),
      nickname: nickname.value.trim(),
      phone: phone.value.trim(),
      daily: daily.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = (reply.rows ?? []).map((row, index) => ({ ...row, rowKey: `${row.date}-${row.inviteeUserId}-${index}` }))
    total.value = Number(reply.total ?? 0)
  } catch {
    message.error('邀请报表查询失败')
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

function exportCsv() {
  const header = ['日期', '被邀请用户ID', '被邀请用户昵称', '邀请用户ID', '邀请用户昵称', '被邀请用户抽赏金额']
  const lines = rows.value.map((row) => [
    row.date ?? '', row.inviteeUserId ?? '', row.inviteeNickname ?? '', row.inviterUserId ?? '', row.inviterNickname ?? '', money(row.inviteeDrawAmountFen),
  ])
  const csv = '\uFEFF' + [header, ...lines].map((line) => line.map((cell) => `"${String(cell).replaceAll('"', '""')}"`).join(',')).join('\n')
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `邀请报表_${dayjs().format('YYYYMMDD_HHmmss')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<style scoped lang="scss">
.invite-report {
  display: flex;
  flex-direction: column;
}

.report-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
}

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.date-range {
  width: 260px;
}

.filter-select {
  width: 140px;
}

.filter-input {
  width: 130px;
}

.export-button {
  background: #faad14;
  border-color: #faad14;
  color: #fff;
}

.table-fill {
  flex: 1;
  min-height: 0;
}

.report-table {
  :deep(.ant-table-thead > tr > th) {
    background: #fafafa;
    color: #303133;
    font-weight: 500;
    font-size: 14px;
  }

  :deep(.ant-table-tbody > tr > td) {
    font-size: 13px;
    color: #595959;
    padding-top: 10px;
    padding-bottom: 10px;
  }
}

.pagination-bar {
  display: flex;
  justify-content: flex-start;
  margin-top: 12px;
}
</style>
