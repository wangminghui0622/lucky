<template>
  <div class="box-page console-list-page">
    <div class="box-toolbar">
      <a-input
        v-model:value="keyword"
        class="filter-keyword"
        placeholder="主题名称 / 奖池ID"
        allow-clear
        @press-enter="search"
      />
      <a-button class="btn-query" type="primary" :loading="loading" @click="search">查询</a-button>
      <a-button class="btn-plain" :loading="loading" @click="load">刷新</a-button>
      <a-button v-if="canCreate" class="btn-plain" @click="openCreate">创建无限赏</a-button>
      <a-button class="btn-plain" @click="router.push('/gacha/box-templates')">宝箱管理</a-button>
      <a-button class="btn-plain" @click="router.push('/gacha')">返回赏池管理</a-button>
    </div>

    <a-table
      :data-source="pageItems"
      :loading="loading"
      :pagination="false"
      :row-key="(record: InfinitePool) => String(record.poolId)"
      size="middle"
      :scroll="{ x: 1200 }"
    >
      <a-table-column title="奖池ID" data-index="poolId" width="110" align="center" />
      <a-table-column title="主题名称" data-index="name" min-width="260" align="center" />
      <a-table-column title="价格" width="100" align="center">
        <template #default="{ record }">{{ formatPrice(record.priceFen) }}</template>
      </a-table-column>
      <a-table-column title="奖品数" width="90" align="center">
        <template #default="{ record }">{{ record.prizes?.length ?? 0 }}</template>
      </a-table-column>
      <a-table-column title="奖池内容" min-width="300" align="center">
        <template #default="{ record }">
          <div class="prize-summary">{{ prizeSummary(record) }}</div>
        </template>
      </a-table-column>
      <a-table-column title="状态" width="100" align="center">
        <template #default="{ record }">
          <a-tag :color="statusColor(record.status)">{{ statusText(record.status) }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column title="版本" width="80" align="center">
        <template #default="{ record }">v{{ record.version }}</template>
      </a-table-column>
      <a-table-column title="发布时间" width="170" align="center">
        <template #default="{ record }">{{ formatTime(record.publishedAt) }}</template>
      </a-table-column>
      <a-table-column title="操作" width="260" align="center" fixed="right">
        <template #default="{ record }">
          <a-space :size="4">
            <a-button v-if="record.status === 'DRAFT'" size="small" @click="openEdit(record)">编辑</a-button>
            <a-button v-if="record.status === 'DRAFT'" size="small" type="primary" @click="publish(record)">发布</a-button>
            <a-button v-if="record.status === 'LIVE'" size="small" @click="offline(record)">下线</a-button>
          </a-space>
        </template>
      </a-table-column>
    </a-table>

    <div class="box-footer console-list-footer">
      <a-pagination
        v-model:current="page"
        v-model:page-size="pageSize"
        :total="filteredItems.length"
        :page-size-options="pageSizeOptions"
        :locale="{ items_per_page: '条/页' }"
        show-size-changer
        show-less-items
      />
    </div>

    <a-modal
      v-if="formOpen"
      v-model:open="formOpen"
      centered
      width="96vw"
      :style="{ maxWidth: '1700px', top: '24px' }"
      :footer="null"
      :destroy-on-close="true"
      :body-style="{ maxHeight: 'calc(100vh - 120px)', overflowY: 'auto' }"
    >
      <template #title>
        <div class="form-title">{{ formInitial?.poolId ? '编辑无限赏' : '创建无限赏' }}</div>
      </template>
      <InfinitePoolForm :initial="formInitial" @success="onFormSuccess" @cancel="formOpen = false" />
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { useRouter } from 'vue-router'

import { allows } from '@/access/grants'
import { useSessionStore } from '@/stores/session'
import { infiniteClient, type InfinitePool } from '@/api/infinite'
import InfinitePoolForm from '@/views/gacha/InfinitePoolForm.vue'

const session = useSessionStore()
const router = useRouter()

const canCreate = computed(() => allows(session.permissionNodes, 'gacha.pool', 'create'))
const keyword = ref('')
const searchKeyword = ref('')
const items = ref<InfinitePool[]>([])
const page = ref(1)
const pageSize = ref(20)
const pageSizeOptions = ['10', '20', '50', '100']
const loading = ref(false)
const formOpen = ref(false)
const formInitial = ref<InfinitePool | null>(null)

const filteredItems = computed(() => {
  const key = searchKeyword.value.trim().toLowerCase()
  if (!key) return items.value
  return items.value.filter((item) => String(item.poolId).includes(key) || (item.name || '').toLowerCase().includes(key))
})
const pageItems = computed(() => {
  const start = (page.value - 1) * pageSize.value
  return filteredItems.value.slice(start, start + pageSize.value)
})

function statusText(status: string): string {
  switch (status) {
    case 'LIVE': return '进行中'
    case 'OFFLINE': return '已下线'
    case 'VOID': return '已作废'
    default: return '草稿'
  }
}

function statusColor(status: string): string {
  switch (status) {
    case 'LIVE': return 'green'
    case 'OFFLINE': return 'orange'
    case 'VOID': return 'default'
    default: return 'blue'
  }
}

function formatPrice(value?: number): string {
  return `¥${(Number(value ?? 0) / 100).toFixed(2)}`
}

function formatTime(value?: number): string {
  if (!value) return '-'
  return new Date(value * 1000).toLocaleString('zh-CN', { hour12: false })
}

function prizeSummary(pool: InfinitePool): string {
  const prizes = pool.prizes || []
  if (prizes.length === 0) return '-'
  return prizes
    .slice(0, 3)
    .map((prize) => {
      if (prize.prizeKind === 5) return `宝箱·${prize.name}`
      if (prize.prizeKind === 4) return `商品·${prize.name}`
      if (prize.prizeKind === 1) return `现金·${(prize.cashFen / 100).toFixed(2)}元`
      if (prize.prizeKind === 2) return `积分·${prize.pointsAmount}`
      if (prize.prizeKind === 3) return `券·${prize.couponTemplateNo}`
      return '谢谢参与'
    })
    .join(' / ') + (prizes.length > 3 ? ' ...' : '')
}

async function load() {
  loading.value = true
  try {
    const reply = await infiniteClient.ListPools({ page: 1, pageSize: 100 })
    items.value = reply.list || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

function search() {
  searchKeyword.value = keyword.value
  page.value = 1
}

function openCreate() {
  formInitial.value = null
  formOpen.value = true
}

async function openEdit(record: InfinitePool) {
  try {
    formInitial.value = await infiniteClient.GetPool(record.poolId)
    formOpen.value = true
  } catch {
    message.error('奖池详情加载失败')
  }
}

function onFormSuccess() {
  formOpen.value = false
  page.value = 1
  void load()
}

function publish(record: InfinitePool) {
  Modal.confirm({
    title: '发布无限赏',
    content: `确认发布「${record.name}」？`,
    okText: '发布',
    cancelText: '取消',
    onOk: async () => {
      await infiniteClient.PublishPool(record.poolId)
      message.success('已发布')
      void load()
    },
  })
}

function offline(record: InfinitePool) {
  Modal.confirm({
    title: '下线无限赏',
    content: `确认下线「${record.name}」？`,
    okText: '下线',
    cancelText: '取消',
    onOk: async () => {
      await infiniteClient.OfflinePool(record.poolId)
      message.success('已下线')
      void load()
    },
  })
}

onMounted(load)
</script>

<style scoped>
.box-page {
  padding: 20px 24px 32px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.box-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.filter-keyword {
  width: 260px;
}

.btn-query {
  background: #42b983;
  border-color: #42b983;
}

.btn-query:hover {
  background: #36a374 !important;
  border-color: #36a374 !important;
}

.btn-plain {
  background: #fff;
  border-color: #d9d9d9;
}

.prize-summary {
  color: #606266;
  font-size: 12px;
  line-height: 1.5;
}

.box-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.form-title {
  text-align: center;
  font-size: 16px;
  font-weight: 600;
}
</style>
