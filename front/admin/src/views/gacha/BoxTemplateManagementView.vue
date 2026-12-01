<template>
  <div class="box-template-page">
    <div class="toolbar">
      <a-input v-model:value="keyword" class="keyword" placeholder="宝箱名称 / ID" allow-clear @press-enter="search" />
      <a-button class="btn-query" type="primary" @click="search">查询</a-button>
      <a-button @click="load">刷新</a-button>
      <a-button type="primary" ghost @click="openCreate">新建宝箱</a-button>
      <a-button @click="router.push('/gacha/box-pools')">返回无限赏</a-button>
    </div>

    <a-table
      :data-source="pageItems"
      :loading="loading"
      :pagination="false"
      :row-key="(row: InfiniteBoxTemplate) => String(row.id)"
      size="middle"
      :scroll="{ x: 1100 }"
    >
      <a-table-column title="ID" data-index="id" width="90" align="center" />
      <a-table-column title="宝箱名称" data-index="name" min-width="220" align="center" />
      <a-table-column title="封面" width="100" align="center">
        <template #default="{ record }">
          <a-image v-if="record.imageUrl" :src="record.imageUrl" :width="42" :height="42" :preview="false" />
          <span v-else>-</span>
        </template>
      </a-table-column>
      <a-table-column title="掉落数" width="90" align="center">
        <template #default="{ record }">{{ record.dropItems?.length ?? 0 }}</template>
      </a-table-column>
      <a-table-column title="每日上限" width="100" align="center">
        <template #default="{ record }">{{ record.dailyOpenLimit || '不限' }}</template>
      </a-table-column>
      <a-table-column title="有效期" width="100" align="center">
        <template #default="{ record }">{{ record.expiresDays ? `${record.expiresDays} 天` : '永久' }}</template>
      </a-table-column>
      <a-table-column title="状态" width="100" align="center">
        <template #default="{ record }">
          <a-tag :color="record.status === 1 ? 'green' : 'default'">{{ record.status === 1 ? '启用' : '停用' }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column title="更新时间" width="170" align="center">
        <template #default="{ record }">{{ formatTime(record.updatedAt) }}</template>
      </a-table-column>
      <a-table-column title="操作" width="100" align="center" fixed="right">
        <template #default="{ record }">
          <a-button size="small" class="btn-edit" @click="openEdit(record)">编辑</a-button>
        </template>
      </a-table-column>
    </a-table>

    <div class="footer">
      <a-pagination
        v-model:current="page"
        v-model:page-size="pageSize"
        :total="filteredItems.length"
        :page-size-options="['10', '20', '50']"
        show-size-changer
        show-less-items
      />
    </div>

    <a-modal
      v-model:open="modalOpen"
      :title="editing ? '编辑宝箱' : '新建宝箱'"
      :confirm-loading="saving"
      width="980px"
      centered
      :mask-closable="false"
      :body-style="{ maxHeight: 'calc(100vh - 180px)', overflowY: 'auto' }"
      @ok="submit"
    >
      <a-form :label-col="{ span: 5 }" :wrapper-col="{ span: 18 }">
        <a-row :gutter="20">
          <a-col :span="12">
            <a-form-item label="宝箱名称" required>
              <a-input v-model:value="form.name" :maxlength="128" placeholder="如：新春限定宝箱" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="封面图地址">
              <a-input v-model:value="form.imageUrl" :maxlength="512" placeholder="https://..." />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="有效期(天)">
              <a-input-number v-model:value="form.expiresDays" :min="0" :precision="0" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="每日开箱上限">
              <a-input-number v-model:value="form.dailyOpenLimit" :min="0" :precision="0" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="状态">
              <a-switch v-model:checked="form.enabled" checked-children="启用" un-checked-children="停用" />
            </a-form-item>
          </a-col>
          <a-col :span="24">
            <a-form-item label="描述" :label-col="{ span: 3 }" :wrapper-col="{ span: 20 }">
              <a-input v-model:value="form.description" :maxlength="512" placeholder="选填" />
            </a-form-item>
          </a-col>
        </a-row>
      </a-form>

      <div class="drop-header">
        <div>
          <span class="drop-title">掉落配置</span>
          <span class="drop-hint">开箱按权重抽取；库存 -1 表示不限量</span>
        </div>
        <a-button type="primary" ghost size="small" @click="addDrop">添加掉落</a-button>
      </div>

      <a-table
        :data-source="form.dropItems"
        :pagination="false"
        :row-key="(row: DropRow) => row.key"
        size="small"
        :scroll="{ x: 900 }"
      >
        <a-table-column title="序号" width="60" align="center">
          <template #default="{ index }">{{ index + 1 }}</template>
        </a-table-column>
        <a-table-column title="商品" min-width="300" align="center">
          <template #default="{ record }">
            <a-select
              v-model:value="record.skuId"
              size="small"
              show-search
              option-filter-prop="label"
              :options="productOptions"
              placeholder="从商品库选择"
              style="width: 100%"
              @change="onProductChange(record)"
            />
          </template>
        </a-table-column>
        <a-table-column title="名称" min-width="220" align="center">
          <template #default="{ record }">
            <a-input v-model:value="record.name" size="small" placeholder="奖品名称" />
          </template>
        </a-table-column>
        <a-table-column title="权重" width="100" align="center">
          <template #default="{ record }">
            <a-input-number v-model:value="record.weight" size="small" :min="0" :precision="0" style="width: 100%" />
          </template>
        </a-table-column>
        <a-table-column title="库存(-1不限)" width="120" align="center">
          <template #default="{ record }">
            <a-input-number v-model:value="record.quantity" size="small" :min="-1" :precision="0" style="width: 100%" />
          </template>
        </a-table-column>
        <a-table-column title="概率" width="90" align="center">
          <template #default="{ record }">{{ probability(record) }}</template>
        </a-table-column>
        <a-table-column title="操作" width="80" align="center">
          <template #default="{ record }">
            <a-button type="link" danger size="small" @click="removeDrop(record)">删除</a-button>
          </template>
        </a-table-column>
      </a-table>

      <div class="total-hint">总权重 {{ totalWeight }}，概率按权重自动计算</div>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { message } from 'ant-design-vue'
import { useRouter } from 'vue-router'
import {
  boxTemplateClient,
  type InfiniteBoxDropItem,
  type InfiniteBoxTemplate,
  type InfiniteBoxTemplateInput,
} from '@/api/infinite'
import { catalogAdminProductClient, type AdminProductItem } from '@/api/catalog'

interface DropRow {
  key: number
  skuId: number
  name: string
  imageUrl: string
  weight: number
  quantity: number
}

const router = useRouter()
const keyword = ref('')
const searchKeyword = ref('')
const items = ref<InfiniteBoxTemplate[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const modalOpen = ref(false)
const saving = ref(false)
const editing = ref<InfiniteBoxTemplate | null>(null)
const products = ref<AdminProductItem[]>([])

const form = reactive({
  name: '',
  description: '',
  imageUrl: '',
  expiresDays: 0,
  dailyOpenLimit: 0,
  enabled: true,
  dropItems: [] as DropRow[],
})

let dropKey = 1
const productOptions = computed(() =>
  products.value
    .filter((item) => item.productId)
    .map((item) => ({ label: `${item.title || '未命名'} (ID ${item.productId})`, value: Number(item.productId), product: item })),
)
const totalWeight = computed(() =>
  form.dropItems.reduce((sum, item) => sum + Math.max(0, Number(item.weight ?? 0)), 0),
)
const filteredItems = computed(() => {
  const key = searchKeyword.value.trim().toLowerCase()
  if (!key) return items.value
  return items.value.filter((item) => String(item.id).includes(key) || (item.name || '').toLowerCase().includes(key))
})
const pageItems = computed(() => {
  const start = (page.value - 1) * pageSize.value
  return filteredItems.value.slice(start, start + pageSize.value)
})

function formatTime(value?: number): string {
  if (!value) return '-'
  return new Date(value * 1000).toLocaleString('zh-CN', { hour12: false })
}

function probability(row: DropRow): string {
  if (totalWeight.value <= 0 || row.weight <= 0) return '0.00'
  return ((row.weight * 100) / totalWeight.value).toFixed(2)
}

async function load() {
  loading.value = true
  try {
    const reply = await boxTemplateClient.List({ page: 1, pageSize: 100 })
    items.value = reply.list || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function loadProducts() {
  try {
    const reply = await catalogAdminProductClient.List({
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
    products.value = reply.products || []
  } catch {
    products.value = []
  }
}

function search() {
  searchKeyword.value = keyword.value
  page.value = 1
}

function addDrop() {
  form.dropItems.push({
    key: dropKey++,
    skuId: 0,
    name: '',
    imageUrl: '',
    weight: 1,
    quantity: -1,
  })
}

function removeDrop(row: DropRow) {
  form.dropItems = form.dropItems.filter((item) => item !== row)
}

function onProductChange(row: DropRow) {
  const product = products.value.find((item) => Number(item.productId) === row.skuId)
  if (product) {
    row.name = product.title || ''
    row.imageUrl = product.coverUrl || ''
  }
}

function resetForm() {
  form.name = ''
  form.description = ''
  form.imageUrl = ''
  form.expiresDays = 0
  form.dailyOpenLimit = 0
  form.enabled = true
  form.dropItems = []
  dropKey = 1
}

function openCreate() {
  editing.value = null
  resetForm()
  addDrop()
  modalOpen.value = true
}

async function openEdit(record: InfiniteBoxTemplate) {
  editing.value = record
  resetForm()
  try {
    const detail = await boxTemplateClient.Get(record.id)
    form.name = detail.name || ''
    form.description = detail.description || ''
    form.imageUrl = detail.imageUrl || ''
    form.expiresDays = detail.expiresDays || 0
    form.dailyOpenLimit = detail.dailyOpenLimit || 0
    form.enabled = detail.status === 1
    form.dropItems = (detail.dropItems || []).map((item: InfiniteBoxDropItem) => ({
      key: dropKey++,
      skuId: item.skuId,
      name: item.name,
      imageUrl: item.imageUrl || '',
      weight: item.weight,
      quantity: item.quantity,
    }))
    if (form.dropItems.length === 0) addDrop()
  } catch {
    message.error('宝箱详情加载失败')
  }
  modalOpen.value = true
}

function validate(): boolean {
  if (!form.name.trim()) {
    message.warning('请输入宝箱名称')
    return false
  }
  if (form.dropItems.length === 0) {
    message.warning('请至少添加一个掉落')
    return false
  }
  for (let i = 0; i < form.dropItems.length; i += 1) {
    const item = form.dropItems[i]
    if (!item) continue
    if (!item.name.trim()) {
      message.warning(`第 ${i + 1} 个掉落名称不能为空`)
      return false
    }
    if (item.weight < 0) {
      message.warning(`第 ${i + 1} 个掉落权重不能为负`)
      return false
    }
    if (item.quantity !== -1 && item.quantity < 0) {
      message.warning(`第 ${i + 1} 个掉落库存必须为 -1 或非负整数`)
      return false
    }
  }
  if (totalWeight.value <= 0) {
    message.warning('掉落权重合计必须大于 0')
    return false
  }
  return true
}

async function submit() {
  if (!validate()) return
  saving.value = true
  try {
    const payload: InfiniteBoxTemplateInput = {
      requestId: crypto.randomUUID(),
      name: form.name.trim(),
      description: form.description.trim(),
      imageUrl: form.imageUrl.trim(),
      expiresDays: Math.max(0, Math.trunc(form.expiresDays || 0)),
      dailyOpenLimit: Math.max(0, Math.trunc(form.dailyOpenLimit || 0)),
      status: form.enabled ? 1 : 0,
      dropItems: form.dropItems.map((item, index) => ({
        itemNo: index + 1,
        skuId: item.skuId,
        name: item.name.trim(),
        imageUrl: item.imageUrl.trim(),
        weight: Math.max(0, Math.trunc(item.weight || 0)),
        quantity: item.quantity === -1 ? -1 : Math.max(0, Math.trunc(item.quantity || 0)),
        remaining: item.quantity === -1 ? -1 : Math.max(0, Math.trunc(item.quantity || 0)),
      })),
    }
    if (editing.value?.id) {
      await boxTemplateClient.Update(editing.value.id, payload)
      message.success('宝箱已更新')
    } else {
      await boxTemplateClient.Create(payload)
      message.success('宝箱已创建')
    }
    modalOpen.value = false
    await load()
  } catch {
    message.error('保存失败，请检查宝箱配置')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await Promise.all([load(), loadProducts()])
})
</script>

<style scoped lang="scss">
.box-template-page {
  min-height: calc(100vh - 132px);
  padding: 20px 24px 32px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
}

.keyword {
  width: 240px;
}

.btn-query {
  background: #42b983 !important;
  border-color: #42b983 !important;
}

.btn-edit {
  background: #ff9f1a !important;
  border-color: #ff9f1a !important;
  color: #fff !important;
}

.footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.drop-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 8px 0 12px;
}

.drop-title {
  font-size: 15px;
  font-weight: 600;
}

.drop-hint {
  margin-left: 10px;
  font-size: 12px;
  color: #909399;
}

.total-hint {
  margin-top: 10px;
  color: #909399;
  font-size: 12px;
  text-align: right;
}
</style>
