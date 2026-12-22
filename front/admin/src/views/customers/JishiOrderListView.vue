<template>
  <div class="jishi-page console-list-page">
    <div class="jishi-toolbar">
      <a-input v-model:value="filters.sellerUserId" class="w-130" placeholder="出售用户ID" allow-clear @press-enter="search" />
      <a-input v-model:value="filters.buyerUserId" class="w-130" placeholder="购买用户ID" allow-clear @press-enter="search" />
      <a-select v-model:value="filters.status" class="w-120" placeholder="订单状态" :options="statusOptions" allow-clear />
      <a-select v-model:value="filters.listingType" class="w-120" placeholder="订单类型" :options="typeOptions" allow-clear />
      <a-checkbox v-model:checked="filters.excludeRobot">排除机器人交易单</a-checkbox>
      <a-range-picker v-model:value="filters.range" class="w-250" />
      <a-button class="btn-query" type="primary" :loading="loading" @click="search">查询</a-button>
      <a-button v-if="canWrite" class="btn-plain" :loading="closing" :disabled="!selectedRowKeys.length" @click="closeSelected">
        批量关闭
      </a-button>
      <span class="ratio-label">出价下限</span>
      <a-input-number v-model:value="bidMinPercent" class="w-90" :min="0.01" :max="1000" :precision="0" />
      <span class="ratio-suffix">%</span>
      <span class="ratio-label">上限</span>
      <a-input-number v-model:value="bidMaxPercent" class="w-90" :min="0.01" :max="1000" :precision="0" />
      <span class="ratio-suffix">%</span>
      <a-button v-if="canWrite" class="btn-plain" :loading="savingConfig" @click="saveConfig">保存出价比例</a-button>
    </div>

    <div class="summary-bar">
      <span>全部：<b>{{ summary.totalCount }}</b></span>
      <span>交易中：<b>{{ summary.tradingCount }}</b></span>
      <span>已完成：<b>{{ summary.completedCount }}</b></span>
      <span>已关闭：<b>{{ summary.closedCount }}</b></span>
      <span>已过期：<b>{{ summary.expiredCount }}</b></span>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="items"
        :loading="loading"
        :pagination="false"
        :row-selection="rowSelection"
        :row-key="(record: JishiOrderItem) => String(record.id)"
        :expanded-row-keys="expandedRowKeys"
        :scroll="{ x: 1380 }"
        size="small"
        @expand="onExpand"
      >
        <template #expandedRowRender="{ record }">
          <div class="detail-panel">
            <a-spin :spinning="!!detailLoading[record.id]">
              <template v-if="details[record.id]">
                <a-descriptions :column="2" size="small" bordered>
                  <a-descriptions-item label="挂牌描述" :span="2">{{ details[record.id]?.description || '-' }}</a-descriptions-item>
                  <a-descriptions-item label="预占ID">{{ details[record.id]?.reservationId }}</a-descriptions-item>
                  <a-descriptions-item label="到期时间">{{ formatTime(details[record.id]?.expiresAtUnixMillis) }}</a-descriptions-item>
                  <a-descriptions-item label="购买用户">
                    {{ details[record.id]?.buyerName || '-' }}（{{ details[record.id]?.buyerUserId || '-' }}）
                  </a-descriptions-item>
                  <a-descriptions-item label="成交金额">
                    {{ Number(details[record.id]?.dealPriceFen ?? 0) > 0 ? money(details[record.id]?.dealPriceFen) : '-' }}
                  </a-descriptions-item>
                </a-descriptions>

                <div class="detail-title">挂牌商品（{{ details[record.id]?.items?.length ?? 0 }}）</div>
                <a-table
                  :data-source="details[record.id]?.items ?? []"
                  :pagination="false"
                  row-key="assetId"
                  size="small"
                  class="inner-table"
                >
                  <a-table-column title="图片" width="80" align="center">
                    <template #default="{ record: item }">
                      <a-image
                        v-if="item.imageUrl"
                        :src="item.imageUrl"
                        :width="42"
                        :height="42"
                        :preview="true"
                      />
                      <span v-else>-</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="资产ID" data-index="assetId" width="200" align="center" />
                  <a-table-column title="SKU ID" data-index="skuId" width="200" align="center" />
                  <a-table-column title="商品名称" data-index="name" />
                </a-table>

                <div class="detail-title">出价记录（{{ details[record.id]?.offers?.length ?? 0 }}）</div>
                <a-table
                  :data-source="details[record.id]?.offers ?? []"
                  :pagination="false"
                  row-key="id"
                  size="small"
                  class="inner-table"
                >
                  <a-table-column title="出价ID" data-index="id" width="180" align="center" />
                  <a-table-column title="出价用户" width="180" align="center">
                    <template #default="{ record: offer }">{{ offer.buyerName || '-' }}（{{ offer.buyerUserId }}）</template>
                  </a-table-column>
                  <a-table-column title="出价金额" width="120" align="right">
                    <template #default="{ record: offer }">{{ money(offer.cashFen) }}</template>
                  </a-table-column>
                  <a-table-column title="换物数量" data-index="itemCount" width="100" align="center" />
                  <a-table-column title="状态" width="100" align="center">
                    <template #default="{ record: offer }">{{ offer.statusText }}</template>
                  </a-table-column>
                  <a-table-column title="出价时间" width="170" align="center">
                    <template #default="{ record: offer }">{{ formatTime(offer.createdAtUnixMillis) }}</template>
                  </a-table-column>
                </a-table>

                <template v-if="details[record.id]?.transaction">
                  <div class="detail-title">交易信息</div>
                  <a-descriptions :column="2" size="small" bordered>
                    <a-descriptions-item label="交易ID">{{ details[record.id]?.transaction?.id }}</a-descriptions-item>
                    <a-descriptions-item label="交易状态">{{ details[record.id]?.transaction?.statusText }}</a-descriptions-item>
                    <a-descriptions-item label="成交金额">{{ money(details[record.id]?.transaction?.cashFen) }}</a-descriptions-item>
                    <a-descriptions-item label="交易时间">{{ formatTime(details[record.id]?.transaction?.createdAtUnixMillis) }}</a-descriptions-item>
                  </a-descriptions>
                </template>

                <template v-if="details[record.id]?.return">
                  <div class="detail-title">退货售后</div>
                  <a-descriptions :column="2" size="small" bordered>
                    <a-descriptions-item label="退货状态">{{ details[record.id]?.return?.statusText }}</a-descriptions-item>
                    <a-descriptions-item label="退货金额">{{ money(details[record.id]?.return?.cashFen) }}</a-descriptions-item>
                    <a-descriptions-item label="申请原因">{{ details[record.id]?.return?.reason || '-' }}</a-descriptions-item>
                    <a-descriptions-item label="处理说明">{{ details[record.id]?.return?.sellerReason || '-' }}</a-descriptions-item>
                  </a-descriptions>
                </template>
              </template>
              <div v-else-if="!detailLoading[record.id]" class="detail-empty">暂无详情</div>
            </a-spin>
          </div>
        </template>

        <a-table-column title="吉市订单号" width="220" align="center">
          <template #default="{ record }">
            <span class="ellipsis-cell" :title="record.orderNo || `JS${record.id}`">{{ record.orderNo || `JS${record.id}` }}</span>
          </template>
        </a-table-column>
        <a-table-column title="商品图片" width="150" align="center">
          <template #default="{ record }">
            <div v-if="record.imageUrls?.length" class="thumb-list">
              <a-image
                v-for="(url, index) in record.imageUrls.slice(0, 3)"
                :key="index"
                :src="url"
                :width="40"
                :height="40"
                :preview="true"
                class="goods-thumb"
              />
              <span v-if="record.imageUrls.length > 3" class="thumb-more">+{{ record.imageUrls.length - 3 }}</span>
            </div>
            <a-image
              v-else-if="record.coverUrl"
              :src="record.coverUrl"
              :width="40"
              :height="40"
              :preview="true"
              class="goods-thumb"
            />
            <span v-else>-</span>
          </template>
        </a-table-column>
        <a-table-column title="创建时间" width="170" align="center">
          <template #default="{ record }">{{ formatTime(record.createdAtUnixMillis) }}</template>
        </a-table-column>
        <a-table-column title="出售用户" width="170" align="center">
          <template #default="{ record }">
            <div class="user-cell">
              <span>{{ record.sellerName || '-' }}</span>
              <small>{{ record.sellerUserId }}</small>
            </div>
          </template>
        </a-table-column>
        <a-table-column title="类型" width="100" align="center">
          <template #default="{ record }">{{ record.listingTypeText }}</template>
        </a-table-column>
        <a-table-column title="成交价格" width="120" align="right">
          <template #default="{ record }">{{ Number(record.dealPriceFen) > 0 ? money(record.dealPriceFen) : '-' }}</template>
        </a-table-column>
        <a-table-column title="状态" width="180" align="center">
          <template #default="{ record }">
            <a-tag :color="statusColor(record.status)">{{ record.statusText }}</a-tag>
            <a-tag v-if="record.returnStatusText" color="orange">{{ record.returnStatusText }}</a-tag>
          </template>
        </a-table-column>
        <a-table-column title="结束时间" width="170" align="center">
          <template #default="{ record }">{{ record.endedAtUnixMillis ? formatTime(record.endedAtUnixMillis) : '-' }}</template>
        </a-table-column>
        <a-table-column title="操作" width="110" align="center" fixed="right">
          <template #default="{ record }">
            <a-button
              v-if="canWrite && Number(record.status) === 2"
              class="btn-close"
              danger
              size="small"
              :loading="closingId === record.id"
              @click="closeOne(record)"
            >
              关闭
            </a-button>
            <span v-else>-</span>
          </template>
        </a-table-column>
      </a-table>
    </div>

    <div class="jishi-footer console-list-footer">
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
import { computed, onMounted, reactive, ref } from 'vue'
import dayjs, { type Dayjs } from 'dayjs'
import { message, Modal } from 'ant-design-vue'

import { allows } from '@/access/grants'
import {
  jishiClient,
  type JishiOrderDetail,
  type JishiOrderItem,
  type JishiOrderSummary,
} from '@/api/jishi'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
const canRead = computed(() => allows(session.permissionNodes, 'payment.order', 'read'))
const canWrite = computed(() => allows(session.permissionNodes, 'payment.order', 'write'))

const statusOptions = [
  { label: '交易中', value: 2 },
  { label: '匹配中', value: 3 },
  { label: '结算中', value: 4 },
  { label: '已完成', value: 5 },
  { label: '已关闭', value: 6 },
  { label: '已过期', value: 7 },
]
const typeOptions = [
  { label: '一口价', value: 1 },
  { label: '议价', value: 2 },
  { label: '换物', value: 3 },
  { label: '混合', value: 4 },
]

const filters = reactive({
  sellerUserId: '',
  buyerUserId: '',
  status: undefined as number | undefined,
  listingType: undefined as number | undefined,
  excludeRobot: false,
  range: null as [Dayjs, Dayjs] | null,
})

const items = ref<JishiOrderItem[]>([])
const summary = ref<JishiOrderSummary>({
  totalCount: 0, tradingCount: 0, completedCount: 0, closedCount: 0, expiredCount: 0,
})
const page = ref(1)
const pageSize = ref(15)
const pageSizeOptions = ['15', '30', '50', '100']
const total = ref(0)
const loading = ref(false)
const closing = ref(false)
const closingId = ref('')
const selectedRowKeys = ref<string[]>([])
const expandedRowKeys = ref<string[]>([])
const details = ref<Record<string, JishiOrderDetail>>({})
const detailLoading = reactive<Record<string, boolean>>({})

const bidMinPercent = ref(75)
const bidMaxPercent = ref(125)
const savingConfig = ref(false)

const rowSelection = computed(() => ({
  selectedRowKeys: selectedRowKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedRowKeys.value = keys.map((key) => String(key))
  },
  getCheckboxProps: (record: JishiOrderItem) => ({
    disabled: Number(record.status) !== 2,
  }),
}))

function money(value?: number | string): string {
  return `¥${(Number(value ?? 0) / 100).toFixed(2)}`
}

function formatTime(value?: number | string): string {
  const n = Number(value ?? 0)
  if (!n) return '-'
  return dayjs(n).format('YYYY-MM-DD HH:mm:ss')
}

function statusColor(status: number): string {
  switch (Number(status)) {
    case 2: return 'blue'
    case 3:
    case 4: return 'orange'
    case 5: return 'green'
    case 7: return 'red'
    default: return 'default'
  }
}

function errorText(error: unknown): string {
  const value = error as { response?: { data?: { message?: string } }; message?: string }
  return value?.response?.data?.message || value?.message || '操作失败'
}

async function load() {
  if (!canRead.value) return
  loading.value = true
  try {
    const reply = await jishiClient().List({
      sellerUserId: filters.sellerUserId.trim(),
      buyerUserId: filters.buyerUserId.trim(),
      status: filters.status ?? 0,
      listingType: filters.listingType ?? 0,
      excludeRobot: filters.excludeRobot,
      startDate: filters.range?.[0] ? filters.range[0].format('YYYY-MM-DD') : '',
      endDate: filters.range?.[1] ? filters.range[1].format('YYYY-MM-DD') : '',
      page: page.value,
      pageSize: pageSize.value,
    })
    items.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
    summary.value = reply.summary ?? {
      totalCount: 0, tradingCount: 0, completedCount: 0, closedCount: 0, expiredCount: 0,
    }
    selectedRowKeys.value = []
    if (expandedRowKeys.value.length) {
      await Promise.all(expandedRowKeys.value.map((id) => loadDetail(id)))
    }
  } catch (error) {
    items.value = []
    total.value = 0
    message.error(errorText(error))
  } finally {
    loading.value = false
  }
}

async function loadDetail(id: string) {
  detailLoading[id] = true
  try {
    details.value = { ...details.value, [id]: await jishiClient().Detail(id) }
  } catch (error) {
    message.error(errorText(error))
  } finally {
    detailLoading[id] = false
  }
}

function onExpand(expanded: boolean, record: JishiOrderItem) {
  const id = String(record.id)
  if (expanded) {
    if (!expandedRowKeys.value.includes(id)) {
      expandedRowKeys.value = [...expandedRowKeys.value, id]
    }
    if (!details.value[id]) void loadDetail(id)
  } else {
    expandedRowKeys.value = expandedRowKeys.value.filter((item) => item !== id)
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

function closeOne(record: JishiOrderItem) {
  Modal.confirm({
    title: '关闭吉市订单',
    content: `确认关闭挂牌「${record.id}」？关闭后将撤下挂牌并释放预占的吉仓商品，未处理的出价会一并拒绝。`,
    okText: '确认关闭',
    cancelText: '取消',
    okType: 'danger',
    onOk: async () => {
      closingId.value = String(record.id)
      try {
        await jishiClient().Close(record.id, '后台关闭')
        message.success('已关闭挂牌')
        await load()
      } catch (error) {
        message.error(errorText(error))
      } finally {
        closingId.value = ''
      }
    },
  })
}

function closeSelected() {
  if (!selectedRowKeys.value.length) return
  const ids = [...selectedRowKeys.value]
  Modal.confirm({
    title: '批量关闭吉市订单',
    content: `确认关闭已选中的 ${ids.length} 个交易中挂牌？关闭后将释放预占商品并拒绝未处理出价。`,
    okText: '确认关闭',
    cancelText: '取消',
    okType: 'danger',
    onOk: async () => {
      closing.value = true
      let success = 0
      let failed = 0
      let firstError = ''
      for (const id of ids) {
        try {
          await jishiClient().Close(id, '后台批量关闭')
          success++
        } catch (error) {
          failed++
          if (!firstError) firstError = errorText(error)
        }
      }
      if (failed > 0) {
        message.warning(`成功关闭 ${success} 个，失败 ${failed} 个：${firstError}`)
      } else {
        message.success(`已关闭 ${success} 个挂牌`)
      }
      closing.value = false
      await load()
    },
  })
}

async function loadConfig() {
  try {
    const reply = await jishiClient().GetConfig()
    bidMinPercent.value = Number(reply.config?.bidMinBps ?? 7500) / 100
    bidMaxPercent.value = Number(reply.config?.bidMaxBps ?? 12500) / 100
  } catch {
    // 保留默认值
  }
}

async function saveConfig() {
  const min = Number(bidMinPercent.value)
  const max = Number(bidMaxPercent.value)
  if (!Number.isFinite(min) || !Number.isFinite(max) || min <= 0 || max < min || max > 1000) {
    message.warning('出价比例需满足 0 < 下限 <= 上限 <= 1000%')
    return
  }
  savingConfig.value = true
  try {
    await jishiClient().SaveConfig({
      bidMinBps: Math.round(min * 100),
      bidMaxBps: Math.round(max * 100),
    })
    message.success('出价比例已保存')
  } catch (error) {
    message.error(errorText(error))
  } finally {
    savingConfig.value = false
  }
}

onMounted(() => {
  void load()
  void loadConfig()
})
</script>

<style scoped>
.jishi-page {
  height: calc(100vh - 132px);
  overflow: hidden;
  padding: 14px 16px 18px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  display: flex;
  flex-direction: column;
}

.jishi-page :deep(.ant-table-small .ant-table-thead > tr > th),
.jishi-page :deep(.ant-table-small .ant-table-tbody > tr > td) {
  padding: 6px 6px;
}

.jishi-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.w-90 { width: 90px; }
.w-120 { width: 120px; }
.w-130 { width: 130px; }
.w-250 { width: 250px; }

.ratio-label {
  color: #303133;
  font-size: 13px;
  white-space: nowrap;
}

.ratio-suffix {
  color: #606266;
  font-size: 13px;
  margin-left: -4px;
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

.summary-bar {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 8px 12px;
  margin-bottom: 10px;
  background: #fafafa;
  border: 1px solid #f0f0f0;
  border-radius: 4px;
  color: #606266;
  font-size: 13px;
}

.summary-bar b {
  color: #303133;
}

.table-fill {
  flex: 1;
  min-height: 0;
  overflow: auto;
}

.thumb-list {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.goods-thumb {
  border-radius: 4px;
  overflow: hidden;
}

.thumb-more {
  color: #909399;
  font-size: 12px;
}

.user-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  line-height: 1.35;
}

.user-cell small {
  color: #909399;
  font-size: 11px;
}

.btn-close {
  color: #cf1322;
  border-color: #ffa39e;
  background: #fff1f0;
}

.detail-panel {
  padding: 12px 20px 8px;
  background: #fafafa;
}

.detail-title {
  margin: 14px 0 8px;
  color: #303133;
  font-size: 13px;
  font-weight: 600;
}

.detail-empty {
  padding: 16px 0;
  color: #909399;
  text-align: center;
  font-size: 13px;
}

.inner-table {
  background: #fff;
}

.jishi-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.ellipsis-cell {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}
</style>
