<template>
  <div>
    <PageHeader :title="$t('catalog.productTitle', { id: productId })" />
    <a-spin :spinning="loading">
      <a-alert v-if="error" type="error" show-icon :message="error" class="notice" />
      <template v-if="detail">
        <a-descriptions bordered :column="2" size="small" class="notice">
          <a-descriptions-item :label="$t('catalog.productId')">{{ detail.product?.productId }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.productCode')">{{ detail.product?.productCode || $t('common.none') }}</a-descriptions-item>
          <a-descriptions-item :label="$t('common.name')">{{ detail.product?.title }}</a-descriptions-item>
          <a-descriptions-item :label="$t('common.status')">{{ statusText(detail.product?.status) }}</a-descriptions-item>
          <a-descriptions-item :label="$t('common.version')">{{ detail.product?.version }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.ip')">{{ detail.product?.ipName || $t('common.none') }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.brandSeries')">
            {{ detail.product?.brandName || $t('common.none') }}
            <template v-if="detail.product?.seriesName"> / {{ detail.product.seriesName }}</template>
          </a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.status')">{{ saleTypeText(detail.product?.saleType) }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.costPrice')">{{ formatMoney(detail.product?.costAmountMinor) }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.totalStock')">{{ detail.totalStock ?? 0 }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.frozenStock')">{{ detail.frozenStock ?? 0 }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.shippedQuantity')">{{ detail.product?.shippedQuantity ?? 0 }}</a-descriptions-item>
          <a-descriptions-item :label="$t('catalog.detailIntro')" :span="2">{{ detail.detailIntro || $t('common.none') }}</a-descriptions-item>
        </a-descriptions>

        <h3>{{ $t('catalog.detailParams') }}</h3>
        <a-empty v-if="!detail.detailParams?.length" :description="$t('common.none')" />
        <a-descriptions v-else bordered :column="1" size="small" class="notice">
          <a-descriptions-item v-for="(param, index) in detail.detailParams" :key="index" :label="param.name">
            {{ param.value }}
          </a-descriptions-item>
        </a-descriptions>

        <h3>{{ $t('catalog.detailImages') }}</h3>
        <div v-if="detail.detailImages?.length" class="detail-images">
          <a-image v-for="(image, index) in detail.detailImages" :key="index" :src="image" :width="120" />
        </div>
        <a-empty v-else :description="$t('common.none')" />
      </template>
    </a-spin>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PageHeader from '@/components/PageHeader.vue'
import { catalogAdminProductClient, type AdminProductDetail } from '@/api/catalog'
import { routeParam } from '@/utils/routeParams'

const route = useRoute()
const { t } = useI18n()
const productId = computed(() => routeParam(route, 'productId'))
const detail = ref<AdminProductDetail | null>(null)
const loading = ref(false)
const error = ref('')

function statusText(status?: string | number): string {
  const value = Number(status)
  if (value === 2) return t('catalog.statuses.active')
  if (value === 3) return t('catalog.statuses.archived')
  return t('catalog.statuses.draft')
}

function saleTypeText(value?: string): string {
  return value === 'PREORDER' ? t('catalog.saleTypePreorder') : t('catalog.saleTypeInStock')
}

function formatMoney(value?: string | number): string {
  return String(Number(value ?? 0) / 100)
}

watch(
  productId,
  async (id, _old, onCleanup) => {
    let active = true
    onCleanup(() => {
      active = false
    })
    detail.value = null
    error.value = ''
    loading.value = true
    try {
      const result = await catalogAdminProductClient.Get(id)
      if (active) detail.value = result
    } catch {
      if (active) error.value = t('catalog.detailFailed')
    } finally {
      if (active) loading.value = false
    }
  },
  { immediate: true },
)
</script>

<style scoped>
.notice { margin-bottom: 16px; }
.detail-images { display: flex; flex-wrap: wrap; gap: 10px; }
</style>
