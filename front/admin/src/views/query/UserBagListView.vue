<template>
  <section class="user-bag console-list-page">
    <div class="bag-filters">
      <div class="filter-row">
        <span class="filter-label">用户ID</span>
        <a-input v-model:value="userId" class="w-150" allow-clear />
        <span class="filter-label">用户昵称</span>
        <a-input v-model:value="nickname" class="w-150" allow-clear />
        <span class="filter-label">手机号</span>
        <a-input v-model:value="phone" class="w-140" allow-clear />
        <span class="filter-label">用户身份</span>
        <a-select v-model:value="userType" class="w-120" :options="userTypeOptions" allow-clear placeholder="用户" />
        <span class="filter-label">渠道</span>
        <a-select v-model:value="channel" class="w-120" :options="channelOptions" allow-clear placeholder="请选择" />
      </div>
      <div class="filter-row">
        <span class="filter-label">物品名称</span>
        <a-input v-model:value="itemName" class="w-180" allow-clear />
        <span class="filter-label">状态</span>
        <a-select v-model:value="status" class="w-120" :options="statusOptions" placeholder="在库存" allow-clear />
        <span class="filter-label">成本价</span>
        <a-input-number v-model:value="minCostYuan" class="w-110" :precision="2" placeholder="最小值" />
        <span class="dash">-</span>
        <a-input-number v-model:value="maxCostYuan" class="w-110" :precision="2" placeholder="最大值" />
        <span class="filter-label">排序方式</span>
        <a-select v-model:value="sort" class="w-130" :options="sortOptions" />
        <a-button type="primary" :loading="loading" @click="search">查 询</a-button>
        <a-button class="export-button" :loading="loading" :disabled="!rows.length" @click="exportCsv">导 出</a-button>
        <a-button class="recycle-button" danger :loading="recycling" :disabled="!rows.length" @click="recycleSelected">一键回收</a-button>
      </div>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="rows"
        :columns="columns"
        :loading="loading"
        :pagination="false"
        :row-selection="rowSelection"
        row-key="id"
        size="middle"
        :scroll="{ x: 1200 }"
        class="bag-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'time'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status === 1 ? 'green' : record.status === 2 ? 'default' : 'blue'">{{ statusText(record.status) }}</a-tag>
          </template>
          <template v-else-if="column.key === 'cover'">
            <a-image v-if="record.coverUrl" :src="record.coverUrl" :width="40" :height="40" :preview="false" />
            <span v-else class="cover-placeholder">{{ record.level || '?' }}</span>
          </template>
          <template v-else-if="column.key === 'cost'">{{ money(record.costFen) }}</template>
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
import dayjs from 'dayjs'
import { message, Modal } from 'ant-design-vue'
import { listUserBagItems, recycleUserBagItems, type UserBagItem } from '@/api/userBag'

const userId = ref('')
const nickname = ref('')
const phone = ref('')
const userType = ref<string>()
const channel = ref<string>()
const itemName = ref('')
const status = ref<number>()
const minCostYuan = ref<number>()
const maxCostYuan = ref<number>()
const sort = ref('time_desc')
const rows = ref<UserBagItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const loading = ref(false)
const recycling = ref(false)
const selectedRowKeys = ref<string[]>([])

const userTypeOptions = [{ value: 'USER', label: '用户' }]
const channelOptions = [
  { value: '小程序', label: '小程序' },
  { value: 'H5', label: 'H5' },
  { value: '后台', label: '后台' },
]
const statusOptions = [
  { value: 1, label: '在库存' },
  { value: 2, label: '已回收' },
  { value: 3, label: '已发货' },
]
const sortOptions = [
  { value: 'time_desc', label: '时间倒序' },
  { value: 'cost_desc', label: '成本价倒序' },
]

const columns = [
  { title: '时间', key: 'time', width: 180, align: 'center' as const },
  { title: '用户昵称', dataIndex: 'nickname', key: 'nickname', width: 180, align: 'center' as const },
  { title: '物品名称', dataIndex: 'itemName', key: 'itemName', minWidth: 240, align: 'center' as const },
  { title: '等级', dataIndex: 'level', key: 'level', width: 100, align: 'center' as const },
  { title: '状态', key: 'status', width: 110, align: 'center' as const },
  { title: '封面缩略图', key: 'cover', width: 130, align: 'center' as const },
  { title: '成本价', key: 'cost', width: 120, align: 'center' as const },
]

const rowSelection = computed(() => ({
  selectedRowKeys: selectedRowKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedRowKeys.value = keys.map(String)
  },
}))

function money(value?: number) {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function formatTime(value?: string) {
  const number = Number(value ?? 0)
  return number ? dayjs(number).format('YYYY-MM-DD HH:mm:ss') : '-'
}

function statusText(value?: number) {
  return statusOptions.find((item) => item.value === value)?.label ?? '-'
}

function yuanToFen(value?: number) {
  return value ? Math.round(value * 100) : undefined
}

async function load() {
  loading.value = true
  try {
    const reply = await listUserBagItems({
      userId: userId.value.trim(),
      nickname: nickname.value.trim(),
      phone: phone.value.trim(),
      userType: userType.value,
      channel: channel.value,
      itemName: itemName.value.trim(),
      status: status.value,
      minCostFen: yuanToFen(minCostYuan.value),
      maxCostFen: yuanToFen(maxCostYuan.value),
      sort: sort.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
    selectedRowKeys.value = []
  } catch {
    message.error('用户背包查询失败')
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

function recycleSelected() {
  const ids = selectedRowKeys.value.length ? selectedRowKeys.value : rows.value.map((row) => String(row.id ?? '')).filter(Boolean)
  if (!ids.length) {
    message.warning('没有可回收的物品')
    return
  }
  Modal.confirm({
    title: '一键回收',
    content: `确认回收 ${ids.length} 件物品？回收后状态变为已回收。`,
    okText: '回收',
    cancelText: '取消',
    okType: 'danger',
    onOk: async () => {
      recycling.value = true
      try {
        const reply = await recycleUserBagItems(ids)
        message.success(`已回收 ${reply.recycled ?? 0} 件物品`)
        await load()
      } finally {
        recycling.value = false
      }
    },
  })
}

function exportCsv() {
  const header = ['时间', '用户昵称', '物品名称', '等级', '状态', '封面缩略图', '成本价']
  const lines = rows.value.map((row) => [
    formatTime(row.createdAtUnixMillis), row.nickname ?? '', row.itemName ?? '', row.level ?? '',
    statusText(row.status), row.coverUrl ?? '', money(row.costFen),
  ])
  const csv = '\uFEFF' + [header, ...lines].map((line) => line.map((cell) => `"${String(cell).replaceAll('"', '""')}"`).join(',')).join('\n')
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `用户背包_${dayjs().format('YYYYMMDD_HHmmss')}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<style scoped lang="scss">
.user-bag {
  display: flex;
  flex-direction: column;
}

.bag-filters {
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

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.w-110 {
  width: 110px;
}
.w-120 {
  width: 120px;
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

.dash {
  color: #909399;
}

.export-button {
  background: #faad14;
  border-color: #faad14;
  color: #fff;
}

.recycle-button {
  background: #ff4d4f;
  border-color: #ff4d4f;
}

.table-fill {
  flex: 1;
  min-height: 0;
}

.bag-table {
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

.cover-placeholder {
  display: inline-flex;
  width: 40px;
  height: 40px;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  background: #f0f2f5;
  color: #909399;
  font-size: 12px;
}

.pagination-bar {
  display: flex;
  justify-content: flex-start;
  margin-top: 12px;
}
</style>
