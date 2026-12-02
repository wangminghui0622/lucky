<template>
  <section class="sms-page console-list-page">
    <div class="sms-toolbar">
      <a-input v-model:value="keyword" class="filter-keyword" placeholder="手机号/短信内容" allow-clear @press-enter="search" />
      <a-select v-model:value="status" class="filter-status" placeholder="发送状态" :options="statusOptions" allow-clear />
      <a-button type="primary" :loading="loading" @click="search">查 询</a-button>
      <a-button class="export-button" :loading="loading" :disabled="!rows.length" @click="exportCsv">导 出</a-button>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="rows"
        :columns="columns"
        :loading="loading"
        :pagination="false"
        row-key="id"
        size="middle"
        :scroll="{ x: 1350 }"
        class="sms-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="record.status === 'SUCCESS' ? 'green' : 'red'">{{ statusText(record.status) }}</a-tag>
          </template>
          <template v-else-if="column.key === 'sentAt'">{{ formatTime(record.sentAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'error'">{{ record.errorMessage || '-' }}</template>
          <template v-else-if="column.key === 'content'"><span :title="record.content">{{ record.content }}</span></template>
        </template>
      </a-table>
    </div>

    <div class="pagination-bar">
      <a-pagination
        v-model:current="page"
        v-model:page-size="pageSize"
        :total="total"
        :show-size-changer="true"
        :page-size-options="['15', '30', '50', '100']"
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
import dayjs from 'dayjs'
import { message } from 'ant-design-vue'
import { listSmsRecords, type SmsRecord } from '@/api/smsRecord'

const keyword = ref('')
const status = ref<string>()
const rows = ref<SmsRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(15)
const loading = ref(false)

const statusOptions = [
  { value: 'SUCCESS', label: '发送成功' },
  { value: 'FAILED', label: '发送失败' },
]

const columns = [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 80, align: 'center' as const },
  { title: '手机号', dataIndex: 'phone', key: 'phone', width: 150, align: 'center' as const },
  { title: '用户ID', dataIndex: 'userId', key: 'userId', width: 140, align: 'center' as const },
  { title: '场景', dataIndex: 'scene', key: 'scene', width: 140, align: 'center' as const },
  { title: '短信内容', key: 'content', minWidth: 360, align: 'left' as const },
  { title: '状态', key: 'status', width: 120, align: 'center' as const },
  { title: '发送时间', key: 'sentAt', width: 180, align: 'center' as const },
  { title: '创建时间', key: 'createdAt', width: 180, align: 'center' as const },
  { title: '失败原因', key: 'error', width: 180, align: 'center' as const },
]

function statusText(value?: string) {
  return value === 'FAILED' ? '发送失败' : '发送成功'
}

function formatTime(value?: string) {
  const number = Number(value ?? 0)
  if (!number) return '-'
  return dayjs(number).format('YYYY-MM-DD HH:mm:ss')
}

async function load() {
  loading.value = true
  try {
    const reply = await listSmsRecords({
      keyword: keyword.value.trim(),
      status: status.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
  } catch {
    message.error('短信记录查询失败')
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
  const header = ['ID', '手机号', '用户ID', '场景', '短信内容', '状态', '发送时间', '创建时间', '失败原因']
  const lines = rows.value.map((row) => [
    row.id ?? '', row.phone ?? '', row.userId ?? '', row.scene ?? '', row.content ?? '',
    statusText(row.status), formatTime(row.sentAtUnixMillis), formatTime(row.createdAtUnixMillis), row.errorMessage ?? '',
  ])
  const csv = '\uFEFF' + [header, ...lines].map((line) => line.map((cell) => `"${String(cell).replaceAll('"', '""')}"`).join(',')).join('\n')
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `短信记录_${dayjs().format('YYYYMMDD_HHmmss')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<style scoped lang="scss">
.sms-page {
  display: flex;
  flex-direction: column;
}

.sms-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}

.filter-keyword {
  width: 240px;
}

.filter-status {
  width: 140px;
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

.sms-table {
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
