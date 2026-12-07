<template>
  <section class="coupon-flow console-list-page">
    <div class="coupon-flow-filters">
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
        <span class="filter-label">优惠券ID</span>
        <a-input v-model:value="couponId" class="w-150" allow-clear placeholder="ID 或券号" />
        <span class="filter-label">优惠券类型</span>
        <a-select v-model:value="couponKind" class="w-130" :options="couponKindOptions" allow-clear placeholder="请选择" />
        <span class="filter-label">优惠券名称</span>
        <a-input v-model:value="couponName" class="w-180" allow-clear />
        <span class="filter-label">行为</span>
        <a-select v-model:value="eventType" class="w-140" :options="eventTypeOptions" allow-clear placeholder="请选择" />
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
        :scroll="{ x: 1200 }"
        class="coupon-flow-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'couponKind'">{{ couponKindText(record.couponKind) }}</template>
          <template v-else-if="column.key === 'eventType'">{{ eventTypeText(record.eventType) }}</template>
          <template v-else-if="column.key === 'discount'">
            <span v-if="Number(record.discountFen) > 0" class="coupon-discount">
              -{{ money(record.discountFen) }}
            </span>
            <span v-else>-</span>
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
  listCouponFlows,
  type CouponFlowItem,
  type CouponFlowParams,
} from '@/api/couponFlow'

const range = ref<[Dayjs, Dayjs]>([dayjs().subtract(7, 'day').startOf('day'), dayjs().endOf('day')])
const userId = ref('')
const nickname = ref('')
const phone = ref('')
const couponId = ref('')
const couponKind = ref<number>()
const couponName = ref('')
const eventType = ref<string>()

const rows = ref<CouponFlowItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)
let requestSeq = 0

const couponKindOptions = [
  { value: 1, label: '固定金额' },
  { value: 2, label: '折扣券' },
  { value: 3, label: '免单券' },
  { value: 4, label: '自定义金额' },
]

const eventTypeOptions = [
  { value: 'GRANT', label: '发券' },
  { value: 'LOCK', label: '锁定' },
  { value: 'USE', label: '核销' },
  { value: 'RELEASE', label: '释放' },
  { value: 'EXPIRE', label: '过期' },
  { value: 'ADMIN_ADD', label: '后台增加' },
  { value: 'ADMIN_SUB', label: '后台扣减' },
  { value: 'INIT', label: '初始化' },
]

const columns = [
  { title: '时间', key: 'createdAt', width: 170, align: 'center' as const },
  { title: '优惠券ID', dataIndex: 'userCouponId', key: 'userCouponId', width: 110, align: 'center' as const },
  { title: '优惠券类型', key: 'couponKind', width: 120, align: 'center' as const },
  { title: '优惠券名称', dataIndex: 'couponName', key: 'couponName', width: 220, ellipsis: true },
  { title: '用户ID', dataIndex: 'userId', key: 'userId', width: 110, align: 'center' as const },
  { title: '用户昵称', dataIndex: 'nickname', key: 'nickname', width: 150, ellipsis: true },
  { title: '行为', key: 'eventType', width: 120, align: 'center' as const },
  { title: '抵扣金额', key: 'discount', width: 120, align: 'right' as const },
]

function couponKindText(value?: number): string {
  switch (Number(value ?? 0)) {
    case 1:
      return '固定金额'
    case 2:
      return '折扣券'
    case 3:
      return '免单券'
    case 4:
      return '自定义金额'
    default:
      return '-'
  }
}

function eventTypeText(value?: string): string {
  switch (value) {
    case 'GRANT':
      return '发券'
    case 'LOCK':
      return '锁定'
    case 'USE':
      return '核销'
    case 'RELEASE':
      return '释放'
    case 'EXPIRE':
      return '过期'
    case 'ADMIN_ADD':
      return '后台增加'
    case 'ADMIN_SUB':
      return '后台扣减'
    case 'INIT':
      return '初始化'
    default:
      return value || '-'
  }
}

function money(value?: number): string {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function formatTime(ms?: number): string {
  if (!ms) return '-'
  return dayjs(Number(ms)).format('YYYY-MM-DD HH:mm:ss')
}

function currentParams(pageNo = page.value, size = pageSize.value): CouponFlowParams {
  const [start, end] = range.value
  return {
    startAtUnixMillis: start?.valueOf(),
    endAtUnixMillis: end?.valueOf(),
    userId: userId.value.trim() || undefined,
    nickname: nickname.value.trim() || undefined,
    phone: phone.value.trim() || undefined,
    couponId: couponId.value.trim() || undefined,
    couponKind: couponKind.value,
    couponName: couponName.value.trim() || undefined,
    eventType: eventType.value || undefined,
    page: pageNo,
    pageSize: size,
  }
}

async function load() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const reply = await listCouponFlows(currentParams())
    if (seq !== requestSeq) {
      return
    }
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
  } catch {
    if (seq !== requestSeq) {
      return
    }
    rows.value = []
    total.value = 0
    message.error('优惠券流水查询失败')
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

function exportCsv(exportRows: CouponFlowItem[], filename: string) {
  if (!exportRows.length) {
    message.warning('暂无可导出的数据')
    return
  }
  const header = [
    '时间', '优惠券ID', '优惠券券号', '优惠券类型', '优惠券名称',
    '用户ID', '用户昵称', '行为', '抵扣金额(元)', '订单号', '备注',
  ]
  const data = exportRows.map((row) => [
    formatTime(row.createdAtUnixMillis),
    row.userCouponId ?? '',
    row.couponNo ?? '',
    couponKindText(row.couponKind),
    row.couponName ?? '',
    row.userId ?? '',
    row.nickname ?? '',
    eventTypeText(row.eventType),
    money(row.discountFen),
    row.orderId ?? '',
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
    const reply = await listCouponFlows(currentParams(1, 500))
    exportCsv(reply.items ?? [], `优惠券流水_${dayjs().format('YYYYMMDD_HHmmss')}.csv`)
  } catch {
    message.error('导出失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.coupon-flow {
  display: flex;
  flex-direction: column;
}

.coupon-flow-filters {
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

.coupon-discount {
  color: #cf1322;
}
</style>
