<template>
  <div class="infinite-form">
    <a-form :label-col="{ span: 6 }" :wrapper-col="{ span: 17 }">
      <a-row :gutter="24">
        <a-col :span="12">
          <a-form-item label="主题名称" required>
            <a-input v-model:value="form.name" :maxlength="64" placeholder="无限赏主题名称" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item label="价格" required>
            <a-input-number v-model:value="form.priceYuan" :min="0.01" :precision="2" style="width: 100%" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item label="封面图地址">
            <a-input v-model:value="form.coverImage" :maxlength="512" placeholder="https://..." />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item label="活动开始时间">
            <a-input v-model:value="form.startAt" placeholder="YYYY-MM-DD HH:mm:ss" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item label="活动结束时间">
            <a-input v-model:value="form.endAt" placeholder="YYYY-MM-DD HH:mm:ss" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item label="活动描述">
            <a-input v-model:value="form.description" :maxlength="512" placeholder="选填" />
          </a-form-item>
        </a-col>
      </a-row>
    </a-form>

    <div class="prize-header">
      <div>
        <span class="prize-title">奖池内容</span>
        <span class="prize-hint">按权重抽奖；宝箱奖品会先进入用户吉仓，开箱后按宝箱掉落表出奖</span>
      </div>
      <a-button type="primary" ghost @click="addPrize">添加奖品</a-button>
    </div>

    <a-table
      :data-source="form.prizes"
      :pagination="false"
      :row-key="(row: PrizeRow) => row.prizeIndex"
      size="small"
      :scroll="{ x: 1180 }"
    >
      <a-table-column title="序号" width="60" align="center">
        <template #default="{ index }">{{ index + 1 }}</template>
      </a-table-column>
      <a-table-column title="类型" width="120" align="center">
        <template #default="{ record }">
          <a-select v-model:value="record.prizeKind" size="small" :options="prizeKindOptions" @change="onKindChange(record)" />
        </template>
      </a-table-column>
      <a-table-column title="奖品" min-width="320" align="center">
        <template #default="{ record }">
          <a-select
            v-if="record.prizeKind === 5"
            v-model:value="record.boxTemplateId"
            size="small"
            show-search
            option-filter-prop="label"
            :options="boxOptions"
            placeholder="选择宝箱"
            style="width: 100%"
            @change="onBoxChange(record)"
          />
          <a-select
            v-else-if="record.prizeKind === 4"
            v-model:value="record.skuId"
            size="small"
            show-search
            option-filter-prop="label"
            :options="productOptions"
            placeholder="选择商品"
            style="width: 100%"
            @change="onProductChange(record)"
          />
          <a-input
            v-else-if="record.prizeKind === 0"
            v-model:value="record.name"
            size="small"
            placeholder="如：谢谢参与"
          />
          <a-input v-else v-model:value="record.name" size="small" :placeholder="prizeNamePlaceholder(record.prizeKind)" />
        </template>
      </a-table-column>
      <a-table-column v-if="hasCash" title="现金(元)" width="110" align="center">
        <template #default="{ record }">
          <a-input-number v-if="record.prizeKind === 1" v-model:value="record.cashYuan" size="small" :min="0" :precision="2" style="width: 100%" />
          <span v-else>-</span>
        </template>
      </a-table-column>
      <a-table-column v-if="hasPoints" title="积分" width="110" align="center">
        <template #default="{ record }">
          <a-input-number v-if="record.prizeKind === 2" v-model:value="record.pointsAmount" size="small" :min="0" :precision="0" style="width: 100%" />
          <span v-else>-</span>
        </template>
      </a-table-column>
      <a-table-column v-if="hasCoupon" title="券模板号" width="150" align="center">
        <template #default="{ record }">
          <a-input v-if="record.prizeKind === 3" v-model:value="record.couponTemplateNo" size="small" />
          <span v-else>-</span>
        </template>
      </a-table-column>
      <a-table-column title="权重" width="100" align="center">
        <template #default="{ record }">
          <a-input-number v-model:value="record.weight" size="small" :min="0" :precision="0" style="width: 100%" />
        </template>
      </a-table-column>
      <a-table-column title="库存" width="180" align="center">
        <template #default="{ record }">
          <div class="stock-cell">
            <a-select v-model:value="record.stockMode" size="small" :options="stockModeOptions" style="width: 92px" />
            <a-input-number
              v-if="record.stockMode === 1"
              v-model:value="record.quantity"
              size="small"
              :min="0"
              :precision="0"
              style="width: 70px"
            />
          </div>
        </template>
      </a-table-column>
      <a-table-column title="概率" width="90" align="center">
        <template #default="{ record }">{{ probability(record) }}</template>
      </a-table-column>
      <a-table-column title="操作" width="80" align="center">
        <template #default="{ record }">
          <a-button type="link" danger size="small" @click="removePrize(record)">删除</a-button>
        </template>
      </a-table-column>
    </a-table>

    <div class="form-actions">
      <a-button @click="emit('cancel')">取消</a-button>
      <a-button type="primary" :loading="saving" @click="submit">保存</a-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'ant-design-vue'
import {
  boxTemplateClient,
  infiniteClient,
  type InfiniteBoxTemplate,
  type InfinitePool,
  type InfinitePrize,
  type InfinitePrizeInput,
} from '@/api/infinite'
import { catalogAdminProductClient, type AdminProductItem } from '@/api/catalog'

interface PrizeRow {
  prizeIndex: number
  prizeKind: number
  name: string
  grade: string
  weight: number
  stockMode: number
  quantity: number
  remaining: number
  cashYuan: number
  pointsAmount: number
  couponTemplateNo: string
  skuId: number
  boxTemplateId: number
}

const props = defineProps<{ initial?: InfinitePool | null }>()
const emit = defineEmits<{ success: []; cancel: [] }>()

const prizeKindOptions = [
  { label: '宝箱', value: 5 },
  { label: '商品', value: 4 },
  { label: '现金', value: 1 },
  { label: '积分', value: 2 },
  { label: '优惠券', value: 3 },
  { label: '谢谢参与', value: 0 },
]
const stockModeOptions = [
  { label: '限量', value: 1 },
  { label: '不限量', value: 2 },
]

const form = reactive({
  name: '',
  priceYuan: 1,
  coverImage: '',
  startAt: '',
  endAt: '',
  description: '',
  prizes: [] as PrizeRow[],
})
const saving = ref(false)
const boxTemplates = ref<InfiniteBoxTemplate[]>([])
const products = ref<AdminProductItem[]>([])

const boxOptions = computed(() =>
  boxTemplates.value.map((item) => ({ label: `${item.name} (ID ${item.id})`, value: item.id, template: item })),
)
const productOptions = computed(() =>
  products.value
    .filter((item) => item.productId)
    .map((item) => ({ label: `${item.title || '未命名'} (ID ${item.productId})`, value: Number(item.productId), product: item })),
)
const hasCash = computed(() => form.prizes.some((p) => p.prizeKind === 1))
const hasPoints = computed(() => form.prizes.some((p) => p.prizeKind === 2))
const hasCoupon = computed(() => form.prizes.some((p) => p.prizeKind === 3))
const totalWeight = computed(() =>
  form.prizes.filter((p) => p.prizeKind !== 0).reduce((sum, p) => sum + Math.max(0, Number(p.weight ?? 0)), 0),
)

function newPrize(kind = 5): PrizeRow {
  return {
    prizeIndex: form.prizes.length + 1,
    prizeKind: kind,
    name: '',
    grade: '',
    weight: 1,
    stockMode: 2,
    quantity: -1,
    remaining: -1,
    cashYuan: 0,
    pointsAmount: 0,
    couponTemplateNo: '',
    skuId: 0,
    boxTemplateId: 0,
  }
}

function addPrize() {
  form.prizes.push(newPrize(5))
}

function removePrize(row: PrizeRow) {
  form.prizes = form.prizes.filter((item) => item !== row)
  form.prizes.forEach((item, index) => {
    item.prizeIndex = index + 1
  })
}

function onKindChange(row: PrizeRow) {
  row.name = ''
  row.skuId = 0
  row.boxTemplateId = 0
  row.cashYuan = 0
  row.pointsAmount = 0
  row.couponTemplateNo = ''
  if (row.prizeKind === 0) row.weight = 0
}

function onBoxChange(row: PrizeRow) {
  const template = boxTemplates.value.find((item) => item.id === row.boxTemplateId)
  row.name = template?.name || ''
}

function onProductChange(row: PrizeRow) {
  const product = products.value.find((item) => Number(item.productId) === row.skuId)
  row.name = product?.title || ''
}

function prizeNamePlaceholder(kind: number): string {
  switch (kind) {
    case 1: return '如：现金 5 元'
    case 2: return '如：100 积分'
    case 3: return '如：满 100 减 10 券'
    default: return '奖品名称'
  }
}

function probability(row: PrizeRow): string {
  if (row.prizeKind === 0 || totalWeight.value <= 0) return '0.00'
  return ((Math.max(0, Number(row.weight ?? 0)) * 100) / totalWeight.value).toFixed(2)
}

function applyInitial(pool?: InfinitePool | null) {
  if (!pool) return
  form.name = pool.name || ''
  form.priceYuan = Number(pool.priceFen || 0) / 100
  try {
    const cfg = JSON.parse(pool.configJson || '{}') as Record<string, unknown>
    form.coverImage = String(cfg.coverImage || '')
    form.startAt = String(cfg.startAt || '')
    form.endAt = String(cfg.endAt || '')
    form.description = String(cfg.description || '')
  } catch {
    // ignore invalid config json
  }
  form.prizes = (pool.prizes || []).map((prize: InfinitePrize) => ({
    prizeIndex: prize.prizeIndex,
    prizeKind: prize.prizeKind,
    name: prize.name || '',
    grade: prize.grade || '',
    weight: prize.weight ?? 0,
    stockMode: prize.stockMode || 2,
    quantity: prize.quantity ?? -1,
    remaining: prize.remaining ?? -1,
    cashYuan: Number(prize.cashFen || 0) / 100,
    pointsAmount: prize.pointsAmount || 0,
    couponTemplateNo: prize.couponTemplateNo || '',
    skuId: prize.skuId || 0,
    boxTemplateId: prize.boxTemplateId || 0,
  }))
}

async function loadOptions() {
  const [boxReply, productReply] = await Promise.all([
    boxTemplateClient.List({ page: 1, pageSize: 100 }).catch(() => ({ list: [] })),
    catalogAdminProductClient
      .List({
        keyword: '',
        brandId: '',
        seriesId: '',
        ipId: '',
        saleType: '',
        minPriceMinor: 0,
        maxPriceMinor: 0,
        sortBy: '',
        sortOrder: '',
        page: 1,
        pageSize: 100,
        status: 'PRODUCT_STATUS_ACTIVE',
      })
      .catch(() => ({ products: [] })),
  ])
  boxTemplates.value = boxReply.list || []
  products.value = productReply.products || []
}

function validate(): boolean {
  if (!form.name.trim()) {
    message.warning('请输入主题名称')
    return false
  }
  if (!Number.isFinite(form.priceYuan) || form.priceYuan <= 0) {
    message.warning('价格必须大于 0')
    return false
  }
  if (form.prizes.length === 0) {
    message.warning('请至少添加一个奖品')
    return false
  }
  for (let i = 0; i < form.prizes.length; i += 1) {
    const prize = form.prizes[i]
    if (!prize) continue
    if (!String(prize.name || '').trim()) {
      message.warning(`第 ${i + 1} 个奖品名称不能为空`)
      return false
    }
    if (prize.prizeKind === 5 && prize.boxTemplateId <= 0) {
      message.warning(`第 ${i + 1} 个宝箱奖品需要选择宝箱`)
      return false
    }
    if (prize.prizeKind === 4 && prize.skuId <= 0) {
      message.warning(`第 ${i + 1} 个商品奖品需要选择商品`)
      return false
    }
    if (prize.stockMode === 1 && (prize.quantity === undefined || prize.quantity === null || prize.quantity < 0)) {
      message.warning(`第 ${i + 1} 个奖品的库存不能为负`)
      return false
    }
    if (prize.prizeKind !== 0 && Number(prize.weight ?? 0) < 0) {
      message.warning(`第 ${i + 1} 个奖品的权重不能为负`)
      return false
    }
  }
  if (totalWeight.value <= 0) {
    message.warning('有奖奖品的权重合计必须大于 0')
    return false
  }
  return true
}

async function submit() {
  if (!validate()) return
  saving.value = true
  try {
    const prizes: InfinitePrizeInput[] = form.prizes.map((prize, index) => ({
      prizeIndex: index + 1,
      name: prize.name.trim(),
      grade: prize.grade || '',
      weight: Math.max(0, Math.trunc(prize.weight || 0)),
      stockMode: prize.stockMode,
      quantity: prize.stockMode === 1 ? Math.max(0, Math.trunc(prize.quantity || 0)) : -1,
      remaining: prize.stockMode === 1 ? Math.max(0, Math.trunc(prize.quantity || 0)) : -1,
      isPrize: prize.prizeKind !== 0,
      prizeKind: prize.prizeKind,
      cashFen: Math.round((prize.cashYuan || 0) * 100),
      pointsAmount: Math.max(0, Math.trunc(prize.pointsAmount || 0)),
      couponTemplateNo: prize.couponTemplateNo.trim(),
      skuId: prize.prizeKind === 4 ? prize.skuId : 0,
      boxTemplateId: prize.prizeKind === 5 ? prize.boxTemplateId : 0,
      groupCode: '',
    }))
    const configJson = JSON.stringify({
      coverImage: form.coverImage.trim(),
      startAt: form.startAt.trim(),
      endAt: form.endAt.trim(),
      description: form.description.trim(),
    })
    const payload = {
      requestId: crypto.randomUUID(),
      name: form.name.trim(),
      priceFen: Math.round(form.priceYuan * 100),
      configJson,
      prizes,
    }
    if (props.initial?.poolId) {
      await infiniteClient.UpdatePool(props.initial.poolId, payload)
      message.success('无限赏已更新')
    } else {
      await infiniteClient.CreatePool(payload)
      message.success('无限赏已创建')
    }
    emit('success')
  } catch {
    message.error('保存失败，请检查奖池配置')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await loadOptions()
  applyInitial(props.initial)
})
</script>

<style scoped lang="scss">
.infinite-form {
  padding: 4px 8px 8px;
}

.prize-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 8px 0 12px;
}

.prize-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}

.prize-hint {
  margin-left: 12px;
  font-size: 12px;
  color: #909399;
}

.stock-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.unlimited-text {
  color: #909399;
  font-size: 12px;
}

.form-actions {
  display: flex;
  justify-content: center;
  gap: 12px;
  margin-top: 20px;
}
</style>
