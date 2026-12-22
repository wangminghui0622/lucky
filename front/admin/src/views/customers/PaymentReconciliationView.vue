<template>
  <section class="reconciliation-page console-list-page">
    <div class="recon-toolbar">
      <span class="filter-label">支付服务商：</span>
      <a-select v-model:value="provider" class="w-180" :options="providerOptions" />
      <span class="filter-label">商户账户ID：</span>
      <a-input v-model:value="merchantAccountId" class="w-220" allow-clear placeholder="请输入商户账户ID" @press-enter="load" />
      <span class="filter-label">对账日期：</span>
      <a-date-picker v-model:value="settlementDate" class="w-150" picker="date" :allow-clear="false" />
      <a-button type="primary" :loading="loading" @click="load">查询对账</a-button>
      <a-button v-if="canWrite" :disabled="!merchantAccountId.trim()" @click="openImport">录入结算明细</a-button>
      <a-button v-if="canWrite" type="primary" ghost :disabled="!merchantAccountId.trim()" @click="confirmFinalize">
        生成缺失对账问题
      </a-button>
    </div>

    <a-alert
      v-if="!data"
      type="info"
      show-icon
      message="选择支付服务商、填写商户账户ID与对账日期后查询每日对账结果；可录入服务商结算明细或扫描当日已支付但未结算的支付尝试。"
    />

    <template v-if="summary">
      <a-row :gutter="[12, 12]" class="summary-row">
        <a-col :xs="12" :sm="8" :lg="6" :xl="3">
          <a-card size="small" class="summary-card">
            <div class="summary-label">明细条数</div>
            <div class="summary-value">{{ summary.lineCount }}</div>
          </a-card>
        </a-col>
        <a-col :xs="12" :sm="8" :lg="6" :xl="3">
          <a-card size="small" class="summary-card">
            <div class="summary-label">匹配条数</div>
            <div class="summary-value green">{{ summary.matchedCount }}</div>
          </a-card>
        </a-col>
        <a-col :xs="12" :sm="8" :lg="6" :xl="3">
          <a-card size="small" class="summary-card">
            <div class="summary-label">差异条数</div>
            <div class="summary-value" :class="{ red: summary.discrepancyCount > 0 }">{{ summary.discrepancyCount }}</div>
          </a-card>
        </a-col>
        <a-col :xs="12" :sm="8" :lg="6" :xl="3">
          <a-card size="small" class="summary-card">
            <div class="summary-label">缺失结算问题</div>
            <div class="summary-value" :class="{ red: summary.openMissingCount > 0 }">{{ summary.openMissingCount }}</div>
          </a-card>
        </a-col>
        <a-col :xs="12" :sm="8" :lg="6" :xl="5">
          <a-card size="small" class="summary-card">
            <div class="summary-label">结算总额</div>
            <div class="summary-value">¥{{ money(summary.grossMinor) }}</div>
          </a-card>
        </a-col>
        <a-col :xs="12" :sm="8" :lg="6" :xl="5">
          <a-card size="small" class="summary-card">
            <div class="summary-label">手续费</div>
            <div class="summary-value">¥{{ money(summary.feeMinor) }}</div>
          </a-card>
        </a-col>
        <a-col :xs="12" :sm="8" :lg="6" :xl="5">
          <a-card size="small" class="summary-card">
            <div class="summary-label">结算净额</div>
            <div class="summary-value">¥{{ money(summary.netMinor) }}</div>
          </a-card>
        </a-col>
      </a-row>

      <a-alert
        v-if="finalized"
        type="success"
        show-icon
        class="finalize-alert"
        :message="`对账扫描完成：扫描已支付尝试 ${finalized.scannedPaidAttemptCount} 笔，新增缺失问题 ${finalized.newIssueCount} 笔，当前未解决缺失问题 ${finalized.openMissingCount} 笔`"
      />

      <a-card size="small" title="服务商结算明细" class="detail-card">
        <a-table
          :data-source="lines"
          :columns="lineColumns"
          :loading="loading"
          :pagination="{ pageSize: 10, hideOnSinglePage: true }"
          row-key="id"
          size="small"
          :scroll="{ x: 1400 }"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'gross'">¥{{ money(record.grossMinor) }}</template>
            <template v-else-if="column.key === 'fee'">¥{{ money(record.feeMinor) }}</template>
            <template v-else-if="column.key === 'net'">¥{{ money(record.netMinor) }}</template>
            <template v-else-if="column.key === 'state'">
              <a-tag :color="record.state === 1 ? 'green' : 'red'">{{ record.state === 1 ? '已匹配' : '有差异' }}</a-tag>
            </template>
            <template v-else-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
          </template>
        </a-table>
      </a-card>

      <a-card size="small" title="缺失结算问题" class="detail-card">
        <a-table
          :data-source="issues"
          :columns="issueColumns"
          :loading="loading"
          :pagination="{ pageSize: 10, hideOnSinglePage: true }"
          row-key="id"
          size="small"
          :scroll="{ x: 1200 }"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'expected'">¥{{ money(record.expectedGrossMinor) }}</template>
            <template v-else-if="column.key === 'resolved'">
              <a-tag :color="record.resolved ? 'green' : 'orange'">{{ record.resolved ? '已解决' : '未解决' }}</a-tag>
            </template>
            <template v-else-if="column.key === 'createdAt'">{{ formatTime(record.createdAtUnixMillis) }}</template>
            <template v-else-if="column.key === 'resolvedAt'">{{ formatTime(record.resolvedAtUnixMillis) }}</template>
          </template>
        </a-table>
      </a-card>
    </template>

    <a-modal
      v-if="importOpen"
      v-model:open="importOpen"
      title="录入服务商结算明细"
      centered
      :width="680"
      :confirm-loading="importing"
      ok-text="提交明细"
      cancel-text="取消"
      @ok="submitImport"
    >
      <a-alert
        type="info"
        show-icon
        message="每行一条明细，字段用英文逗号分隔：明细ID,服务商订单号,总额(分),手续费(分),净额(分),币种"
        style="margin-bottom: 12px"
      />
      <a-textarea
        v-model:value="importText"
        :rows="10"
        spellcheck="false"
        placeholder="line-1,provider-order-1,100,1,99,CNY"
      />
    </a-modal>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import dayjs, { type Dayjs } from 'dayjs'
import { message, Modal } from 'ant-design-vue'

import { allows } from '@/access/grants'
import {
  finalizeDailyProviderReconciliation,
  getDailyProviderReconciliation,
  recordProviderSettlementLines,
  type DailyProviderReconciliationReply,
  type FinalizeProviderReconciliationReply,
  type ProviderSettlementLineInput,
  type ReconciliationProvider,
} from '@/api/reconciliation'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
const canRead = computed(() => allows(session.permissionNodes, 'payment.order', 'read'))
const canWrite = computed(() => allows(session.permissionNodes, 'payment.order', 'write'))

const providerOptions = [
  { value: 'NATIVE_WECHAT', label: '微信支付' },
  { value: 'NATIVE_ALIPAY', label: '支付宝' },
  { value: 'HUIFU', label: '汇付' },
]

const provider = ref<ReconciliationProvider>('NATIVE_ALIPAY')
const merchantAccountId = ref('')
const settlementDate = ref<Dayjs>(dayjs())
const loading = ref(false)
const data = ref<DailyProviderReconciliationReply | null>(null)
const finalized = ref<FinalizeProviderReconciliationReply | null>(null)
const importOpen = ref(false)
const importText = ref('')
const importing = ref(false)

const summary = computed(() => data.value?.summary)
const lines = computed(() => data.value?.lines ?? [])
const issues = computed(() => data.value?.issues ?? [])

const lineColumns = [
  { title: '明细ID', dataIndex: 'lineId', key: 'lineId', width: 180, ellipsis: true },
  { title: '服务商订单号', dataIndex: 'providerOrderId', key: 'providerOrderId', width: 220, ellipsis: true },
  { title: '总额', key: 'gross', width: 110, align: 'right' as const },
  { title: '手续费', key: 'fee', width: 100, align: 'right' as const },
  { title: '净额', key: 'net', width: 110, align: 'right' as const },
  { title: '币种', dataIndex: 'currency', key: 'currency', width: 80, align: 'center' as const },
  { title: '状态', key: 'state', width: 90, align: 'center' as const },
  { title: '差异码', dataIndex: 'discrepancyCode', key: 'discrepancyCode', width: 150, align: 'center' as const },
  { title: '订单ID', dataIndex: 'orderId', key: 'orderId', width: 160, align: 'center' as const },
  { title: '支付尝试ID', dataIndex: 'attemptId', key: 'attemptId', width: 160, align: 'center' as const },
  { title: '创建时间', key: 'createdAt', width: 170, align: 'center' as const },
]

const issueColumns = [
  { title: '服务商订单号', dataIndex: 'providerOrderId', key: 'providerOrderId', width: 220, ellipsis: true },
  { title: '订单ID', dataIndex: 'orderId', key: 'orderId', width: 160, align: 'center' as const },
  { title: '支付尝试ID', dataIndex: 'attemptId', key: 'attemptId', width: 160, align: 'center' as const },
  { title: '应结总额', key: 'expected', width: 120, align: 'right' as const },
  { title: '币种', dataIndex: 'currency', key: 'currency', width: 80, align: 'center' as const },
  { title: '状态', key: 'resolved', width: 100, align: 'center' as const },
  { title: '创建时间', key: 'createdAt', width: 170, align: 'center' as const },
  { title: '解决时间', key: 'resolvedAt', width: 170, align: 'center' as const },
]

function money(value?: number): string {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function formatTime(value?: number): string {
  const number = Number(value ?? 0)
  if (!number) return '-'
  return dayjs(number).format('YYYY-MM-DD HH:mm:ss')
}

function errorText(error: unknown): string {
  const value = error as { response?: { data?: { message?: string } }; message?: string }
  return value?.response?.data?.message || value?.message || '操作失败'
}

async function load() {
  if (!canRead.value) return
  const merchant = merchantAccountId.value.trim()
  if (!merchant) {
    message.warning('请输入商户账户ID')
    return
  }
  loading.value = true
  finalized.value = null
  try {
    data.value = await getDailyProviderReconciliation({
      provider: provider.value,
      merchantAccountId: merchant,
      settlementDate: settlementDate.value.format('YYYY-MM-DD'),
    })
  } catch (error) {
    data.value = null
    message.error(errorText(error))
  } finally {
    loading.value = false
  }
}

function openImport() {
  importText.value = ''
  importOpen.value = true
}

function parseSettlementLines(text: string): ProviderSettlementLineInput[] {
  const rows = text
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line.length > 0)
  if (!rows.length) throw new Error('请至少填写一条结算明细')
  if (rows.length > 500) throw new Error('单次最多录入500条结算明细')
  return rows.map((line, index) => {
    const parts = line.split(',').map((part) => part.trim())
    if (parts.length !== 6) throw new Error(`第 ${index + 1} 行格式不正确，字段应为：明细ID,服务商订单号,总额,手续费,净额,币种`)
    const [lineId, providerOrderId, grossText, feeText, netText, currency] = parts
    const grossMinor = Number(grossText)
    const feeMinor = Number(feeText)
    const netMinor = Number(netText)
    if (!lineId || !providerOrderId || !currency) throw new Error(`第 ${index + 1} 行存在空字段`)
    if (!Number.isInteger(grossMinor) || !Number.isInteger(feeMinor) || !Number.isInteger(netMinor)) {
      throw new Error(`第 ${index + 1} 行金额必须为整数分`)
    }
    if (grossMinor <= 0 || feeMinor < 0 || netMinor < 0 || grossMinor !== feeMinor + netMinor) {
      throw new Error(`第 ${index + 1} 行金额不合法：总额必须大于0且等于手续费加净额`)
    }
    return { lineId, providerOrderId, grossMinor, feeMinor, netMinor, currency: currency.toUpperCase() }
  })
}

async function submitImport() {
  if (importing.value) return
  let parsed: ProviderSettlementLineInput[]
  try {
    parsed = parseSettlementLines(importText.value)
  } catch (error) {
    message.warning(error instanceof Error ? error.message : '结算明细格式无效')
    return
  }
  importing.value = true
  try {
    const reply = await recordProviderSettlementLines({
      provider: provider.value,
      merchantAccountId: merchantAccountId.value.trim(),
      settlementDate: settlementDate.value.format('YYYY-MM-DD'),
      lines: parsed,
    })
    if (reply.failureCount > 0) {
      const firstFailure = reply.results.find((item) => !item.ok)
      message.warning(`成功 ${reply.successCount} 条，失败 ${reply.failureCount} 条：${firstFailure?.error || '存在无效明细'}`)
    } else {
      message.success(`已录入 ${reply.successCount} 条结算明细`)
      importOpen.value = false
      importText.value = ''
    }
    await load()
  } catch (error) {
    message.error(errorText(error))
  } finally {
    importing.value = false
  }
}

function confirmFinalize() {
  const merchant = merchantAccountId.value.trim()
  if (!merchant) {
    message.warning('请输入商户账户ID')
    return
  }
  const date = settlementDate.value.format('YYYY-MM-DD')
  Modal.confirm({
    title: '生成缺失对账问题',
    content: `确认扫描 ${date}（UTC）已支付但未出现在服务商结算明细中的支付尝试，并生成缺失对账问题？`,
    okText: '开始扫描',
    cancelText: '取消',
    onOk: async () => {
      try {
        const reply = await finalizeDailyProviderReconciliation({
          provider: provider.value,
          merchantAccountId: merchant,
          settlementDate: date,
        })
        finalized.value = reply
        message.success(`扫描完成，新增缺失问题 ${reply.newIssueCount} 笔`)
        await load()
      } catch (error) {
        message.error(errorText(error))
      }
    },
  })
}
</script>

<style scoped lang="scss">
.reconciliation-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.recon-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.w-150 { width: 150px; }
.w-180 { width: 180px; }
.w-220 { width: 220px; }

.summary-row {
  margin-bottom: 4px;
}

.summary-card {
  height: 100%;
}

.summary-label {
  color: #909399;
  font-size: 13px;
}

.summary-value {
  margin-top: 6px;
  color: #303133;
  font-size: 20px;
  font-weight: 600;

  &.green { color: #389e0d; }
  &.red { color: #cf1322; }
}

.finalize-alert {
  margin-bottom: 4px;
}

.detail-card {
  :deep(.ant-card-head-title) {
    font-size: 14px;
  }
}
</style>
