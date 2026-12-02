<template>
  <section class="stored-refund console-list-page">
    <div class="report-toolbar">
      <span class="filter-label">创建时间：</span>
      <a-range-picker v-model:value="createdRange" class="date-range" show-time :allow-clear="true" />
      <span class="filter-label">退款时间：</span>
      <a-range-picker v-model:value="refundedRange" class="date-range" show-time :allow-clear="true" />
      <span class="filter-label">订单id：</span>
      <a-input v-model:value="orderId" class="filter-input" allow-clear @press-enter="search" />
      <span class="filter-label">用户id：</span>
      <a-input v-model:value="userId" class="filter-input small" allow-clear @press-enter="search" />
      <span class="filter-label">账号类型：</span>
      <a-select v-model:value="accountType" class="filter-select" :options="accountTypeOptions" allow-clear placeholder="外部账号" />
      <span class="filter-label">状态：</span>
      <a-select v-model:value="status" class="filter-select small" :options="statusOptions" allow-clear placeholder="请选择" />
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
        :scroll="{ x: 1450 }"
        class="report-table"
      >
        <template #expandedRowRender="{ record }">
          <div class="refund-detail">
            <span>订单号：{{ record.orderNo || '-' }}</span>
            <span>账号类型：{{ accountTypeText(record.accountType) }}</span>
            <span>退款账号：{{ record.accountNo || '-' }}</span>
            <span>备注：{{ record.remark || '-' }}</span>
          </div>
        </template>
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'amount'">{{ money(record.amountFen) }}</template>
          <template v-else-if="column.key === 'status'">{{ statusText(record.status) }}</template>
          <template v-else-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'refundedAt'">{{ formatTime(record.refundedAtUnixMillis) }}</template>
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
        :show-total="(value: number) => `总${value}条`"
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
import { listStoredValueRefunds, type StoredValueRefund } from '@/api/storedRefund'

const createdRange = ref<[Dayjs, Dayjs] | undefined>()
const refundedRange = ref<[Dayjs, Dayjs] | undefined>()
const orderId = ref('')
const userId = ref('')
const accountType = ref<string>()
const status = ref<number>()
const rows = ref<StoredValueRefund[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)

const accountTypeOptions = [
  { value: 'EXTERNAL', label: '外部账号' },
  { value: 'ALIPAY', label: '支付宝' },
  { value: 'BANK_CARD', label: '银行卡' },
  { value: 'WECHAT', label: '微信' },
]
const statusOptions = [
  { value: 1, label: '初始化' },
  { value: 2, label: '处理中' },
  { value: 3, label: '已完成' },
  { value: 4, label: '失败' },
]

const columns = [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 80, align: 'center' as const },
  { title: '创建时间', key: 'createdAt', width: 180, align: 'center' as const },
  { title: '用户ID', dataIndex: 'userId', key: 'userId', width: 160, align: 'center' as const },
  { title: '用户昵称', dataIndex: 'nickname', key: 'nickname', width: 200, align: 'center' as const },
  { title: '金额', key: 'amount', width: 140, align: 'center' as const },
  { title: '状态', key: 'status', width: 140, align: 'center' as const },
  { title: '退款时间', key: 'refundedAt', width: 180, align: 'center' as const },
]

function money(value?: number) {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function accountTypeText(value?: string) {
  return accountTypeOptions.find((item) => item.value === value)?.label ?? value ?? '-'
}

function statusText(value?: number) {
  return statusOptions.find((item) => item.value === value)?.label ?? '初始化'
}

function formatTime(value?: string) {
  const number = Number(value ?? 0)
  if (!number) return '-'
  return dayjs(number).format('YYYY-MM-DD HH:mm:ss')
}

function millis(value?: [Dayjs, Dayjs]): { from?: number; to?: number } {
  if (!value) return {}
  return { from: value[0].valueOf(), to: value[1].valueOf() }
}

async function load() {
  loading.value = true
  try {
    const created = millis(createdRange.value)
    const refunded = millis(refundedRange.value)
    const reply = await listStoredValueRefunds({
      createdFromMillis: created.from,
      createdToMillis: created.to,
      refundedFromMillis: refunded.from,
      refundedToMillis: refunded.to,
      orderId: orderId.value.trim(),
      userId: userId.value.trim(),
      accountType: accountType.value,
      status: status.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
  } catch {
    message.error('储值退款订单查询失败')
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
  const header = ['ID', '创建时间', '用户ID', '用户昵称', '金额', '状态', '退款时间', '订单号', '账号类型', '退款账号', '备注']
  const lines = rows.value.map((row) => [
    row.id ?? '', formatTime(row.createdAtUnixMillis), row.userId ?? '', row.nickname ?? '', money(row.amountFen),
    statusText(row.status), formatTime(row.refundedAtUnixMillis), row.orderNo ?? '', accountTypeText(row.accountType),
    row.accountNo ?? '', row.remark ?? '',
  ])
  const csv = '\uFEFF' + [header, ...lines].map((line) => line.map((cell) => `"${String(cell).replaceAll('"', '""')}"`).join(',')).join('\n')
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `储值退款订单_${dayjs().format('YYYYMMDD_HHmmss')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<style scoped lang="scss">
.stored-refund {
  display: flex;
  flex-direction: column;
}

.report-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.date-range {
  width: 250px;
}

.filter-input {
  width: 170px;
  &.small {
    width: 110px;
  }
}

.filter-select {
  width: 130px;
  &.small {
    width: 110px;
  }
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

.refund-detail {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  color: #595959;
  font-size: 13px;
  padding: 8px 20px;
}

.pagination-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
