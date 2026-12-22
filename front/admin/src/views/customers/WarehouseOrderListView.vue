<template>
  <div class="warehouse-orders-page console-list-page">
    <a-alert
      class="warehouse-hint"
      type="info"
      show-icon
      message="吉仓订单展示用户存放在吉仓中的赏品记录（含在库、已开箱、已过期、已发货）；尚未选择发货的赏品不包含收货地址。同一来源订单号的多件商品使用相同底色分组展示（仅一件商品的订单不标色），不同订单使用不同颜色。"
    />

    <div class="warehouse-toolbar">
      <a-input
        v-model:value="filters.keyword"
        class="filter-keyword"
        placeholder="用户ID / 来源订单号 / 商品名称"
        allow-clear
        @press-enter="search"
      />
      <a-select
        v-model:value="filters.status"
        class="filter-status"
        placeholder="在库状态"
        :options="statusOptions"
      />
      <a-button class="btn-query" type="primary" :loading="loading" @click="search">查 询</a-button>
      <a-button class="btn-plain" :loading="loading" @click="exportCsv">导 出</a-button>
      <a-button class="btn-plain" :loading="loading" @click="load">刷 新</a-button>
    </div>

    <a-table
      :data-source="items"
      :loading="loading"
      :pagination="false"
      :row-key="(record: WarehouseOrderItem) => String(record.id ?? '')"
      :row-class-name="rowClassName"
      :custom-row="customRow"
      :scroll="{ x: 1160 }"
      size="middle"
      class="warehouse-table"
    >
      <a-table-column title="来源订单号" width="230" align="center">
        <template #default="{ record }">
          <span class="ellipsis-cell" :title="record.orderNo">{{ record.orderNo || '-' }}</span>
        </template>
      </a-table-column>
      <a-table-column title="用户ID" width="90" align="center">
        <template #default="{ record }">{{ record.userId }}</template>
      </a-table-column>
      <a-table-column title="用户昵称" width="110" align="center">
        <template #default="{ record }">
          <span class="ellipsis-cell" :title="record.userNickname">{{ record.userNickname || '-' }}</span>
        </template>
      </a-table-column>
      <a-table-column title="商品信息" min-width="240" align="center">
        <template #default="{ record }">
          <div class="item-cell">
            <a-image
              v-if="record.coverUrl"
              :src="record.coverUrl"
              :width="40"
              :height="40"
              :preview="false"
            />
            <span v-else class="cover-placeholder">赏</span>
            <span class="item-name" :title="record.itemName">{{ record.itemName || '-' }}</span>
          </div>
        </template>
      </a-table-column>
      <a-table-column title="来源玩法" width="90" align="center">
        <template #default="{ record }">{{ record.sourceLabel || '-' }}</template>
      </a-table-column>
      <a-table-column title="支付方式" width="90" align="center">
        <template #default="{ record }">{{ record.paymentMethod || '-' }}</template>
      </a-table-column>
      <a-table-column title="支付金额" width="90" align="right">
        <template #default="{ record }">
          {{ Number(record.payableFen ?? 0) > 0 ? money(record.payableFen) : '-' }}
        </template>
      </a-table-column>
      <a-table-column title="状态" width="80" align="center">
        <template #default="{ record }">
          <a-tag :color="statusColor(Number(record.status ?? 0))">{{ record.statusLabel || statusText(Number(record.status ?? 0)) }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column title="入库时间" width="160" align="center">
        <template #default="{ record }">{{ formatTime(record.acquiredAtUnixMillis) }}</template>
      </a-table-column>
    </a-table>

    <div class="warehouse-footer console-list-footer">
      <a-pagination
        :current="page"
        :page-size="pageSize"
        :total="total"
        :page-size-options="pageSizeOptions"
        :locale="{ items_per_page: '条/页' }"
        show-size-changer
        show-less-items
        @change="onPageChange"
        @show-size-change="onPageSizeChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { message } from 'ant-design-vue'
import dayjs from 'dayjs'

import { warehouseOrderClient, type WarehouseOrderItem } from '@/api/warehouseOrder'

const defaultOrderGroupPalette = { bg: '#e6f4ff', hover: '#d6ecff', bar: '#69b1ff' }
const orderGroupPalette = [
  defaultOrderGroupPalette, // 淡蓝
  { bg: '#fff1f0', hover: '#ffd8d4', bar: '#ff7875' }, // 淡红
  { bg: '#f6ffed', hover: '#e4f7d3', bar: '#73d13d' }, // 淡绿
  { bg: '#f9f0ff', hover: '#efe0ff', bar: '#b37feb' }, // 淡紫
  { bg: '#fff7e6', hover: '#ffedcc', bar: '#ffc53d' }, // 淡橙
  { bg: '#e6fffb', hover: '#cbf5f0', bar: '#36cfc9' }, // 淡青
  { bg: '#feffe6', hover: '#f7f8c4', bar: '#d4e157' }, // 淡黄
  { bg: '#fff0f6', hover: '#ffd9e8', bar: '#f759ab' }, // 淡粉
  { bg: '#f0f5ff', hover: '#dbe6ff', bar: '#597ef7' }, // 淡靛
  { bg: '#e6f7f2', hover: '#c8efe2', bar: '#36b37e' }, // 淡青绿
  { bg: '#fff2e8', hover: '#ffe0cc', bar: '#ff9c6e' }, // 淡杏
  { bg: '#e6f7ff', hover: '#ccecff', bar: '#40a9ff' }, // 淡天蓝
  { bg: '#fcffe6', hover: '#f2f7c4', bar: '#bae637' }, // 淡柠檬
  { bg: '#f0f0ff', hover: '#e0e0ff', bar: '#9254de' }, // 淡蓝紫
  { bg: '#fafafa', hover: '#f0f0f0', bar: '#bfbfbf' }, // 淡灰
  { bg: '#e6fbff', hover: '#c7f2fa', bar: '#13c2c2' }, // 淡青蓝
]

const statusOptions = [
  { label: '在库', value: 1 },
  { label: '已开箱', value: 2 },
  { label: '已过期', value: 3 },
  { label: '已发货', value: 4 },
  { label: '全部', value: 0 },
]

const filters = reactive({
  keyword: '',
  status: 1,
})

const items = ref<WarehouseOrderItem[]>([])
const page = ref(1)
const pageSize = ref(15)
const pageSizeOptions = ['15', '30', '50', '100']
const total = ref(0)
const loading = ref(false)

function paletteFor(record: WarehouseOrderItem) {
  if (Number(record.orderItemCount ?? 0) <= 1) return null
  const index = Math.max(0, Number(record.groupColorIndex ?? 0))
  return orderGroupPalette[index % orderGroupPalette.length] ?? defaultOrderGroupPalette
}

function rowClassName(record: WarehouseOrderItem): string {
  return paletteFor(record) ? 'order-group-row' : ''
}

function customRow(record: WarehouseOrderItem) {
  const palette = paletteFor(record)
  if (!palette) return {}
  return {
    style: {
      '--order-row-bg': palette.bg,
      '--order-row-hover': palette.hover,
      '--order-row-bar': palette.bar,
    },
  }
}

async function load() {
  loading.value = true
  try {
    const reply = await warehouseOrderClient().List({
      keyword: filters.keyword.trim(),
      status: Number(filters.status ?? 1),
      page: page.value,
      pageSize: pageSize.value,
    })
    items.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
  } catch {
    items.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  void load()
}

function onPageChange(nextPage: number) {
  page.value = nextPage
  void load()
}

function onPageSizeChange(_current: number, nextPageSize: number) {
  pageSize.value = nextPageSize
  page.value = 1
  void load()
}

function statusText(status?: number): string {
  return statusOptions.find((item) => item.value === status)?.label ?? '-'
}

function statusColor(status?: number): string {
  switch (status) {
    case 1: return 'green'
    case 2: return 'orange'
    case 3: return 'red'
    case 4: return 'blue'
    default: return 'default'
  }
}

function money(value?: number) {
  return `¥${(Number(value ?? 0) / 100).toFixed(2)}`
}

function formatTime(value?: string | number): string {
  const n = Number(value ?? 0)
  if (!n) return '-'
  return dayjs(n).format('YYYY-MM-DD HH:mm:ss')
}

function csvEscape(value: unknown): string {
  const text = String(value ?? '')
  if (/[",\n]/.test(text)) return `"${text.replace(/"/g, '""')}"`
  return text
}

function exportCsv() {
  if (!items.value.length) {
    message.warning('暂无可导出的数据')
    return
  }
  const header = ['入库ID', '来源订单号', '用户ID', '用户昵称', '商品名称', '来源玩法', '支付方式', '支付金额', '状态', '入库时间']
  const rows = items.value.map((record) => [
    record.assetId ?? '',
    record.orderNo ?? '',
    record.userId ?? '',
    record.userNickname ?? '',
    record.itemName ?? '',
    record.sourceLabel ?? '',
    record.paymentMethod ?? '',
    Number(record.payableFen ?? 0) > 0 ? money(record.payableFen) : '-',
    record.statusLabel ?? statusText(Number(record.status ?? 0)),
    formatTime(record.acquiredAtUnixMillis),
  ])
  const csv = '\uFEFF' + [header, ...rows].map((row) => row.map(csvEscape).join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `吉仓订单_${dayjs().format('YYYYMMDD_HHmmss')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<style scoped lang="scss">
.warehouse-orders-page {
  padding: 20px 24px 32px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.warehouse-hint {
  margin-bottom: 14px;
}

.warehouse-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.filter-keyword {
  width: 260px;
}

.filter-status {
  width: 130px;
}

.ellipsis-cell {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}

.item-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  text-align: left;
}

.item-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cover-placeholder {
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  background: #f0f2f5;
  color: #909399;
}

:deep(.ant-table-tbody > tr.order-group-row > td) {
  background: var(--order-row-bg);
  transition: background-color 0.15s;
}

:deep(.ant-table-tbody > tr.order-group-row:hover > td) {
  background: var(--order-row-hover) !important;
}

:deep(.ant-table-tbody > tr.order-group-row > td:first-child) {
  box-shadow: inset 4px 0 0 var(--order-row-bar);
}

.warehouse-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
