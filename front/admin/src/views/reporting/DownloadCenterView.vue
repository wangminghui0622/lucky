<template>
  <section class="download-center console-list-page">
    <div class="download-toolbar">
      <span class="filter-label">任务类型</span>
      <a-select v-model:value="taskType" class="filter-select" :options="taskTypeOptions" allow-clear placeholder="请选择" />
      <span class="filter-label">状态</span>
      <a-select v-model:value="status" class="filter-select" :options="statusOptions" allow-clear placeholder="请选择" />
      <a-button type="primary" :loading="loading" @click="search">查 询</a-button>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="rows"
        :columns="columns"
        :loading="loading"
        :pagination="false"
        row-key="id"
        size="middle"
        :scroll="{ x: 1850 }"
        class="download-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'progress'">{{ record.progress ?? 0 }}%</template>
          <template v-else-if="column.key === 'status'">
            <span :class="['download-status', statusClass(record.status)]">{{ statusText(record.status) }}</span>
          </template>
          <template v-else-if="column.key === 'fileSize'">{{ record.fileSize ?? 0 }}</template>
          <template v-else-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'updatedAt'">{{ formatTime(record.updatedAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'action'">
            <a-button v-if="record.status === 'EXPORT_TASK_STATUS_SUCCESS'" type="primary" size="small" @click="download(record)">下载</a-button>
            <a-button v-else-if="canRetry(record.status)" class="retry-button" size="small" :loading="retryingId === record.id" @click="retry(record)">重试</a-button>
          </template>
          <template v-else-if="column.key === 'params'">{{ record.params || '-' }}</template>
          <template v-else-if="column.key === 'filename'">{{ record.filename || '-' }}</template>
          <template v-else-if="column.key === 'failureReason'">{{ record.failureReason || '-' }}</template>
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
import { computed, onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { downloadExportTask, listExportTasks, retryExportTask, type ExportTask } from '@/api/downloadTask'

const taskType = ref<string>()
const status = ref<number>()
const rows = ref<ExportTask[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const retryingId = ref('')

const taskTypeOptions = [
  { value: 'item_bet_export', label: '用户背包剩余导出' },
  { value: 'delivery_order_export', label: '发货日报导出' },
  { value: 'gacha_revenue_export', label: '赏箱营收导出' },
]
const statusOptions = [
  { value: 3, label: '成功' },
  { value: 4, label: '失败' },
  { value: 5, label: '已过期' },
]

const columns = [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 70, align: 'center' as const },
  { title: '任务名称', dataIndex: 'taskName', key: 'taskName', width: 170, align: 'center' as const },
  { title: '任务类型', dataIndex: 'taskType', key: 'taskType', width: 190, align: 'center' as const },
  { title: '状态', key: 'status', width: 90, align: 'center' as const },
  { title: '进度', key: 'progress', width: 80, align: 'center' as const },
  { title: '文件名', key: 'filename', width: 330, align: 'center' as const },
  { title: '任务参数', key: 'params', minWidth: 300, align: 'center' as const },
  { title: '文件大小', key: 'fileSize', width: 100, align: 'center' as const },
  { title: '创建时间', key: 'createdAt', width: 170, align: 'center' as const },
  { title: '更新时间', key: 'updatedAt', width: 170, align: 'center' as const },
  { title: '失败原因', key: 'failureReason', minWidth: 160, align: 'center' as const },
  { title: '操作', key: 'action', width: 100, align: 'center' as const, fixed: 'right' as const },
]

function statusText(value?: string) {
  switch (value) {
    case 'EXPORT_TASK_STATUS_SUCCESS':
      return '成功'
    case 'EXPORT_TASK_STATUS_FAILED':
      return '失败'
    case 'EXPORT_TASK_STATUS_EXPIRED':
      return '已过期'
    case 'EXPORT_TASK_STATUS_RUNNING':
      return '进行中'
    default:
      return '待处理'
  }
}

function statusClass(value?: string) {
  if (value === 'EXPORT_TASK_STATUS_SUCCESS') return 'is-success'
  if (value === 'EXPORT_TASK_STATUS_FAILED') return 'is-failed'
  return 'is-expired'
}

function canRetry(value?: string) {
  return value === 'EXPORT_TASK_STATUS_FAILED' || value === 'EXPORT_TASK_STATUS_EXPIRED'
}

function formatTime(value?: string) {
  const number = Number(value ?? 0)
  if (!number) return '-'
  return new Date(number).toLocaleString('zh-CN', { hour12: false }).replaceAll('/', '-')
}

async function load() {
  loading.value = true
  try {
    const reply = await listExportTasks({
      taskType: taskType.value || undefined,
      status: status.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
  } catch {
    message.error('下载任务查询失败')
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

async function retry(record: ExportTask) {
  if (!record.id) return
  retryingId.value = record.id
  try {
    await retryExportTask(record.id)
    message.success('已提交重试')
    await load()
  } finally {
    retryingId.value = ''
  }
}

async function download(record: ExportTask) {
  if (!record.id) return
  try {
    await downloadExportTask(record.id, record.filename || 'export.xlsx')
  } catch {
    message.error('下载失败')
  }
}

const summary = computed(() => `共 ${total.value} 条`)
onMounted(load)
</script>

<style scoped lang="scss">
.download-center {
  display: flex;
  flex-direction: column;
}

.download-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.filter-select {
  width: 180px;
}

.table-fill {
  flex: 1;
  min-height: 0;
}

.download-table {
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

.download-status {
  &.is-success {
    color: #52c41a;
  }
  &.is-failed {
    color: #ff4d4f;
  }
  &.is-expired {
    color: #8c8c8c;
  }
}

.retry-button {
  background: #faad14;
  border-color: #faad14;
  color: #fff;
}

.pagination-bar {
  display: flex;
  justify-content: flex-start;
  margin-top: 12px;
}

.download-footer {
  display: none;
}
</style>
