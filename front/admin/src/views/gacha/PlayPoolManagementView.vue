<template>
  <div class="pool-page">
    <div class="pool-toolbar">
      <a-input v-model:value="filters.keyword" class="filter-keyword" :placeholder="$t('poolAdmin.keywordPlaceholder')" allow-clear @press-enter="search" />
      <a-select v-model:value="filters.mode" class="filter-select" :placeholder="$t('poolAdmin.modePlaceholder')" :options="modeOptions" allow-clear />
      <a-select v-model:value="filters.ipId" class="filter-select" :placeholder="$t('poolAdmin.ipPlaceholder')" :options="ipOptions" allow-clear show-search option-filter-prop="label" />
      <a-select v-model:value="filters.status" class="filter-select" :placeholder="$t('poolAdmin.statusPlaceholder')" :options="statusOptions" allow-clear />
      <a-input v-model:value="filters.tag" class="filter-tag" :placeholder="$t('poolAdmin.tagPlaceholder')" allow-clear @press-enter="search" />
      <a-select v-model:value="filters.sortOrder" class="filter-sort" :options="sortOptions" />
      <a-button class="btn-query" type="primary" :loading="loading" @click="search">{{ $t('poolAdmin.query') }}</a-button>
      <a-button class="btn-plain" @click="openReference">{{ $t('poolAdmin.referenceQuery') }}</a-button>
      <a-button v-if="!isVoidView && canCreate" class="btn-plain" @click="openCreate">{{ $t('poolAdmin.create') }}</a-button>
      <a-button v-if="!isVoidView && canWrite" class="btn-plain" @click="saveWeights">{{ $t('poolAdmin.saveSort') }}</a-button>
      <a-button v-if="!isVoidView && canWrite" class="btn-plain" @click="deleteSelected">{{ $t('poolAdmin.deletePools') }}</a-button>
      <a-button v-if="!isVoidView && canWrite" class="btn-plain" :loading="publishingSelected" @click="publishSelected">{{ $t('poolAdmin.publishSelected') }}</a-button>
      <a-button v-if="!isVoidView && canWrite" class="btn-plain" :loading="retiringSelected" @click="retireSelected">{{ $t('poolAdmin.retireSelected') }}</a-button>
      <a-button v-if="!isVoidView && canWrite" class="btn-plain" danger :loading="voidingSelected" @click="openVoid">{{ $t('poolAdmin.voidSelected') }}</a-button>
      <a-button v-if="canWrite" class="btn-plain void-list-btn" @click="toggleVoidList">
        {{ filters.status === 'void' ? $t('poolAdmin.normalList') : $t('poolAdmin.voidList') }}
      </a-button>
    </div>

    <a-table
      :data-source="items"
      :loading="loading"
      :pagination="false"
      :row-key="(record: AdminPlayPool) => `${record.mode ?? ''}-${record.poolId ?? ''}`"
      :row-selection="rowSelection"
      size="middle"
      table-layout="fixed"
      class="pool-list-table"
      :class="{ 'is-void-view': isVoidView }"
      :scroll="{ x: 1260 }"
    >
      <a-table-column :title="$t('poolAdmin.id')" width="90" align="center">
        <template #default="{ record }">
          <span :class="{ 'void-strike': isVoidView }">{{ record.poolId }}</span>
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.name')" width="180" align="left" :ellipsis="true">
        <template #default="{ record }">
          <span :class="{ 'void-strike': isVoidView }">{{ record.name }}</span>
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.price')" width="60" align="left">
        <template #default="{ record }">{{ formatPrice(record.priceFen) }}</template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.time')" width="160" align="center">
        <template #default="{ record }">
          <div class="pool-time-lines">
            <span>{{ $t('poolAdmin.createdAt') }}：{{ formatTime(record.createdAt) || '-' }}</span>
            <span :class="{ 'time-line-live': isPoolLive(record) }">{{ $t('poolAdmin.publishedAt') }}：{{ formatTime(record.publishedAt) || '-' }}</span>
            <span :class="{ 'time-line-offline': isPoolOffline(record) }">{{ poolDownLabel(record) }}：{{ poolDownTime(record) }}</span>
          </div>
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.status')" width="80" align="center">
        <template #default="{ record }">
          <a-tag :color="statusColor(record.status)">{{ statusText(record.status) }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column v-if="!isVoidView" :title="$t('poolAdmin.shelfSwitch')" width="90" align="center">
        <template #default="{ record }">
          <a-switch
            :checked="isPoolLive(record)"
            :checked-children="$t('poolAdmin.onShelf')"
            :un-checked-children="$t('poolAdmin.offShelf')"
            :loading="statusUpdatingId === record.poolId"
            :disabled="Number(record.status) === 5"
            @change="(checked: boolean) => togglePoolStatus(record, checked)"
          />
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.gameType')" width="90" align="center">
        <template #default="{ record }">
          <a
            v-if="record.mode === 'memorymatch'"
            class="match-type-link"
            @click="openMatch(record)"
          >{{ modeText(record.mode) }}</a>
          <span v-else>{{ modeText(record.mode) }}</span>
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.tags')" width="130" align="center">
        <template #default="{ record }">
          <a-space :size="4" wrap>
            <a-tag v-for="tag in record.tags ?? []" :key="tag" class="pool-tag">{{ tag }}</a-tag>
          </a-space>
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.periods')" data-index="periods" width="60" align="center" />
      <a-table-column :title="$t('poolAdmin.weight')" width="80" align="center">
        <template #default="{ record }">
          <a-input-number
            :value="weightOf(record)"
            :controls="false"
            :min="0"
            :precision="0"
            class="weight-input"
            @change="(value: number | null) => setWeight(record, value)"
          />
        </template>
      </a-table-column>
      <a-table-column :title="$t('poolAdmin.action')" width="190" align="center">
        <template #default="{ record }">
          <a-space :size="4">
            <template v-if="isVoidView">
              <a-button v-if="canCreate" type="primary" size="small" @click="rebuildPool(record)">
                {{ $t('poolAdmin.rebuild') }}
              </a-button>
            </template>
            <template v-else>
              <template v-if="record.mode === 'box'">
                <a-button
                  v-if="canCreate"
                  class="btn-copy"
                  size="small"
                  :loading="infiniteActionId === record.poolId"
                  @click="copyInfiniteRow(record)"
                >{{ $t('poolAdmin.copy') }}</a-button>
                <a-button
                  v-if="canWrite"
                  class="btn-edit"
                  size="small"
                  :loading="infiniteActionId === record.poolId"
                  @click="editInfiniteRow(record)"
                >{{ $t('poolAdmin.edit') }}</a-button>
              </template>
              <a-button v-if="canCreate && record.mode !== 'box'" class="btn-copy" size="small" :loading="copyingId === record.poolId" @click="copyPool(record)">{{ $t('poolAdmin.copy') }}</a-button>
              <a-button v-if="canWrite && record.mode !== 'box'" class="btn-edit" size="small" @click="openEdit(record)">{{ $t('poolAdmin.edit') }}</a-button>
            </template>
            <a-button type="link" size="small" @click="openHistory(record)">{{ $t('poolAdmin.history') }}</a-button>
            <a-button
              v-if="!isVoidView && Number(record.status) !== 4"
              type="link"
              danger
              size="small"
              @click="voidPool(record)"
            >{{ $t('poolAdmin.voidAction') }}</a-button>
          </a-space>
        </template>
      </a-table-column>
    </a-table>

    <div class="pool-footer">
      <a-pagination
        :current="page"
        :page-size="pageSize"
        :total="total"
        :page-size-options="pageSizeOptions"
        :locale="paginationLocale"
        show-size-changer
        show-less-items
        @change="onPageChange"
        @show-size-change="onPageSizeChange"
      />
      <span class="pool-total">{{ $t('common.totalItems', { total }) }}</span>
    </div>

    <a-modal
      v-if="createModalOpen"
      v-model:open="createModalOpen"
      centered
      :width="createModalWidth"
      :wrap-style="createModalWrapStyle"
      :footer="null"
      :destroy-on-close="true"
      :body-style="{ maxHeight: 'calc(100vh - 150px)', overflowY: 'auto' }"
      @cancel="onCreateCancel"
    >
      <template #title>
        <div class="create-pool-title">
          <span class="create-pool-title-text">
            {{ rebuildFromVoid ? $t('poolAdmin.rebuildTitle') : (createInitial?.poolId ? $t('poolAdmin.editTitle') : $t('poolAdmin.createTitle')) }}
          </span>
          <span v-if="rebuildFromVoid" class="create-pool-title-hint">
            {{ $t('poolAdmin.rebuildKeepSource') }}
          </span>
        </div>
      </template>
      <PlayPoolCreateForm
        :key="createFormKey"
        :initial="createInitial"
        @success="onCreateSuccess"
        @cancel="onCreateCancel"
      />
    </a-modal>

    <a-modal v-model:open="createOpen" :title="$t('poolAdmin.createTitle')" :confirm-loading="creating" width="760px" @ok="submitCreate">
      <a-form :label-col="{ span: 5 }" :wrapper-col="{ span: 18 }">
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item :label="$t('poolAdmin.modeLabel')" required>
              <a-select v-model:value="createForm.mode" :options="modeOptions" @change="resetSkeleton" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item :label="$t('poolAdmin.nameLabel')" required>
              <a-input v-model:value="createForm.name" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item :label="$t('poolAdmin.priceLabel')">
              <a-input-number v-model:value="createForm.priceYuan" :min="0" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item :label="$t('poolAdmin.ipLabel')">
              <a-select v-model:value="createForm.ipId" :options="ipOptions" allow-clear show-search option-filter-prop="label" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item :label="$t('poolAdmin.tagsLabel')">
              <a-select v-model:value="createForm.tags" mode="tags" :token-separators="[',']" />
            </a-form-item>
          </a-col>
          <a-col :span="6">
            <a-form-item :label="$t('poolAdmin.periodsLabel')" :label-col="{ span: 10 }" :wrapper-col="{ span: 13 }">
              <a-input-number v-model:value="createForm.periods" :min="0" :precision="0" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="6">
            <a-form-item :label="$t('poolAdmin.weightLabel')" :label-col="{ span: 10 }" :wrapper-col="{ span: 13 }">
              <a-input-number v-model:value="createForm.weight" :min="0" :precision="0" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item :label="$t('poolAdmin.configJson')">
          <a-textarea v-model:value="createForm.configJson" :rows="4" spellcheck="false" />
        </a-form-item>
        <a-form-item :label="$t('poolAdmin.prizesJson')">
          <a-textarea v-model:value="createForm.prizesJson" :rows="9" spellcheck="false" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="editOpen" :title="$t('poolAdmin.editTitle')" :confirm-loading="editingSaving" width="620px" @ok="submitEdit">
      <a-form :label-col="{ span: 6 }" :wrapper-col="{ span: 17 }">
        <a-form-item :label="$t('poolAdmin.nameLabel')" required>
          <a-input v-model:value="editForm.name" />
        </a-form-item>
        <a-form-item :label="$t('poolAdmin.priceLabel')">
          <a-input-number v-model:value="editForm.priceYuan" :min="0" :precision="2" style="width: 100%" />
        </a-form-item>
        <template v-if="!liveMetaOnly">
          <a-form-item :label="$t('poolAdmin.ipLabel')">
            <a-select v-model:value="editForm.ipId" :options="ipOptions" allow-clear show-search option-filter-prop="label" />
          </a-form-item>
          <a-form-item :label="$t('poolAdmin.tagsLabel')">
            <a-select v-model:value="editForm.tags" mode="tags" :token-separators="[',']" />
          </a-form-item>
          <a-row :gutter="16">
            <a-col :span="12">
              <a-form-item :label="$t('poolAdmin.periodsLabel')" :label-col="{ span: 10 }" :wrapper-col="{ span: 13 }">
                <a-input-number v-model:value="editForm.periods" :min="0" :precision="0" style="width: 100%" />
              </a-form-item>
            </a-col>
            <a-col :span="12">
              <a-form-item :label="$t('poolAdmin.weightLabel')" :label-col="{ span: 10 }" :wrapper-col="{ span: 13 }">
                <a-input-number v-model:value="editForm.weight" :min="0" :precision="0" style="width: 100%" />
              </a-form-item>
            </a-col>
          </a-row>
        </template>
      </a-form>
    </a-modal>

    <a-modal
      v-model:open="referenceOpen"
      :title="$t('poolAdmin.referenceTitle')"
      :footer="null"
      centered
      :width="createModalWidth"
      :wrap-style="createModalWrapStyle"
      :body-style="{ height: '1019px', maxHeight: 'calc(100vh - 150px)', overflowY: 'auto' }"
    >
      <div class="reference-toolbar">
        <a-input
          v-model:value="referenceId"
          class="reference-input"
          placeholder="输入商品ID或池子ID"
          allow-clear
          @press-enter="queryReference"
        />
      </div>

      <a-table
        :data-source="referenceResults"
        :columns="referenceColumns"
        :row-key="referenceRowKey"
        :loading="referenceLoading"
        :pagination="false"
        size="middle"
        :scroll="{ x: 1180 }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <a-tag :color="referenceStatusColor(record.status)">{{ referenceStatusText(record.status) }}</a-tag>
          </template>
          <template v-else-if="column.key === 'tags'">
            <a-tag v-for="tag in record.tags ?? []" :key="tag">{{ tag }}</a-tag>
            <span v-if="!(record.tags ?? []).length">-</span>
          </template>
          <template v-else-if="column.key === 'refType'">
            {{ Number(record.refType) === 2 ? '池子ID' : '商品ID' }}
          </template>
          <template v-else-if="column.key === 'mode'">
            {{ modeText(record.mode) }}
          </template>
          <template v-else-if="column.key === 'periods'">
            {{ Number(record.periods ?? 0) }}
          </template>
          <template v-else-if="column.key === 'quantity'">
            {{ Number(record.quantity ?? 0) }}
          </template>
        </template>
        <template #emptyText>
          <a-empty :description="referenceEmptyText" />
        </template>
      </a-table>
    </a-modal>

    <a-modal
      v-model:open="voidOpen"
      :title="$t('poolAdmin.voidSelected')"
      :confirm-loading="voidingSelected"
      :ok-text="$t('poolAdmin.voidSelected')"
      :cancel-text="$t('poolAdmin.cancel')"
      ok-type="danger"
      @ok="confirmVoid"
    >
      <p>{{ $t('poolAdmin.voidConfirm', { n: voidTargets.length }) }}</p>
      <a-textarea
        v-model:value="voidReason"
        :placeholder="$t('poolAdmin.voidReasonPlaceholder')"
        :rows="3"
        :maxlength="255"
      />
    </a-modal>

    <a-modal
      v-model:open="historyOpen"
      :title="historyTitle"
      :footer="null"
      width="920px"
      :destroy-on-close="true"
    >
      <a-table
        :data-source="historyItems"
        :loading="historyLoading"
        :pagination="false"
        row-key="id"
        size="small"
        :scroll="{ y: 460 }"
        :row-expandable="(record: PlayPoolHistoryItem) => Boolean(record.beforeJson || record.afterJson)"
      >
        <a-table-column :title="$t('poolAdmin.historyTime')" width="150">
          <template #default="{ record }">{{ historyTime(record.createdAt) }}</template>
        </a-table-column>
        <a-table-column :title="$t('poolAdmin.historyAction')" width="110">
          <template #default="{ record }">{{ historyActionText(record.action) }}</template>
        </a-table-column>
        <a-table-column :title="$t('poolAdmin.historyReason')" data-index="reason" />
        <a-table-column :title="$t('poolAdmin.historyOperator')" width="100">
          <template #default="{ record }">
            {{ record.operatorId && String(record.operatorId) !== '0' ? record.operatorId : '-' }}
          </template>
        </a-table-column>
        <template #expandedRowRender="{ record }">
          <div class="history-json">
            <div v-if="record.beforeJson">
              <div class="history-json-title">before</div>
              <pre>{{ prettyJson(record.beforeJson) }}</pre>
            </div>
            <div v-if="record.afterJson">
              <div class="history-json-title">after</div>
              <pre>{{ prettyJson(record.afterJson) }}</pre>
            </div>
          </div>
        </template>
      </a-table>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { useI18n } from 'vue-i18n'

import { allows } from '@/access/grants'
import { useSessionStore } from '@/stores/session'
import { useRouter } from 'vue-router'
import type { IpItem } from '@/api/catalog'
import {
  playPoolClient,
  type AdminPlayPool,
  type PlayPoolCreateInitial,
  type PlayPoolHistoryItem,
  type PlayPoolPrize,
  type PlayPoolReferenceItem,
} from '@/api/playPool'
import { infiniteClient, type InfinitePrize } from '@/api/infinite'
import { gachaMatchClient } from '@/api/gachaMatch'
import PlayPoolCreateForm from '@/views/gacha/PlayPoolCreateForm.vue'

const session = useSessionStore()
const router = useRouter()

const { t } = useI18n()
const canCreate = computed(() => allows(session.permissionNodes, 'gacha.pool', 'create'))
const canWrite = computed(() => allows(session.permissionNodes, 'gacha.pool', 'write'))

const filters = reactive({
  keyword: '',
  mode: undefined as string | undefined,
  ipId: undefined as string | undefined,
  status: undefined as string | undefined,
  tag: '',
  sortOrder: 'desc',
})
const items = ref<AdminPlayPool[]>([])
const ips = ref<IpItem[]>([])
const page = ref(1)
const pageSize = ref(15)
const total = ref(0)
const loading = ref(false)
const copyingId = ref<string | undefined>(undefined)
const infiniteActionId = ref<string | undefined>(undefined)
const pageSizeOptions = ['15', '30', '50']
const paginationLocale = computed(() => ({ items_per_page: t('poolAdmin.itemsPerPage') }))
const isVoidView = computed(() => filters.status === 'void')
const weights = reactive<Record<string, number>>({})

const modeOptions = computed(() => [
  { label: t('poolAdmin.modeGashapon'), value: 'gashapon' },
  { label: t('nav.gachaBoxes'), value: 'box' },
  { label: t('poolAdmin.modeMemorymatch'), value: 'memorymatch' },
])
const statusOptions = computed(() => [
  { label: t('poolAdmin.statusDraft'), value: 'draft' },
  { label: t('poolAdmin.statusPublished'), value: 'published' },
  { label: t('poolAdmin.statusSoldOut'), value: 'soldout' },
  { label: t('poolAdmin.statusRetired'), value: 'retired' },
  { label: t('poolAdmin.statusVoid'), value: 'void' },
])
const sortOptions = computed(() => [
  { label: t('poolAdmin.sortDesc'), value: 'desc' },
  { label: t('poolAdmin.sortAsc'), value: 'asc' },
])
const ipOptions = computed(() => ips.value.filter((item) => item.ipId && item.name).map((item) => ({ label: item.name as string, value: item.ipId as string })))

const selectedRowKeys = ref<string[]>([])
const statusUpdatingId = ref<string | undefined>(undefined)
const publishingSelected = ref(false)
const retiringSelected = ref(false)
const voidingSelected = ref(false)
const voidOpen = ref(false)
const voidReason = ref('')
const voidTargets = ref<AdminPlayPool[]>([])
const historyOpen = ref(false)
const historyLoading = ref(false)
const historyItems = ref<PlayPoolHistoryItem[]>([])
const historyPool = ref<AdminPlayPool | null>(null)
const historyTitle = computed(() =>
  historyPool.value?.name
    ? `${t('poolAdmin.history')} - ${historyPool.value.name}`
    : t('poolAdmin.history'),
)
const rowSelection = computed(() => ({
  selectedRowKeys: selectedRowKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedRowKeys.value = keys.map((key) => String(key))
  },
}))

const createModalOpen = ref(false)
const rebuildFromVoid = ref(false)
const createInitial = ref<PlayPoolCreateInitial | null>(null)
const createFormKey = ref(0)
const createModalWidth = ref('96vw')
const createModalWrapStyle = ref<Record<string, string>>({})
const createModalTop = ref<number | null>(null)
const createModalHeight = ref<number | null>(null)
const createOpen = ref(false)
const creating = ref(false)
const createForm = reactive({
  mode: 'gashapon',
  name: '',
  priceYuan: 100,
  ipId: undefined as string | undefined,
  tags: [] as string[],
  periods: 0,
  weight: 0,
  configJson: '{}',
  prizesJson: '[]',
})

const editOpen = ref(false)
const editingSaving = ref(false)
const editing = ref<AdminPlayPool | null>(null)
const liveMetaOnly = ref(false)
const editForm = reactive({
  name: '',
  priceYuan: 0,
  ipId: undefined as string | undefined,
  tags: [] as string[],
  periods: 0,
  weight: 0,
})

const referenceOpen = ref(false)
const referenceLoading = ref(false)
const referenceId = ref('')
const referenceResults = ref<PlayPoolReferenceItem[]>([])
let referenceTimer: ReturnType<typeof setTimeout> | undefined
let referenceSeq = 0

const referenceEmptyText = computed(() => {
  const id = referenceId.value.trim()
  return id ? t('poolAdmin.referenceNotFound', { id }) : t('poolAdmin.referenceAutoHint')
})

const referenceColumns = [
  { title: '池子ID', dataIndex: 'poolId', key: 'poolId', width: 90 },
  { title: '池子名称', dataIndex: 'poolName', key: 'poolName' },
  { title: '玩法', key: 'mode', width: 100 },
  { title: '期数', key: 'periods', width: 80, align: 'center' as const },
  { title: '状态', key: 'status', width: 100, align: 'center' as const },
  { title: '标签', key: 'tags', width: 160 },
  { title: '来源', dataIndex: 'source', key: 'source', width: 100 },
  { title: '引用类型', key: 'refType', width: 100, align: 'center' as const },
  { title: '引用ID', dataIndex: 'refId', key: 'refId', width: 100, align: 'center' as const },
  { title: '赏级', dataIndex: 'prizeGrade', key: 'prizeGrade', width: 100 },
  { title: '数量', key: 'quantity', width: 80, align: 'center' as const },
]

const configSkeleton: Record<string, string> = {
  gashapon: '{}',
  fullcar: '{"seatCount":4}',
  combochain: '{"ticketsPerCar":2,"totalCars":10,"tierTriggerProbabilityBps":300}',
  dig: '{"cellCount":9}',
  groupbuy: '{"targetBetCount":3,"perBetAwardLimit":0}',
  memorymatch: '{"roundsPerPurchase":3,"maxPairCount":3,"patternWeights":[1,1,1,1,1,1,1,1,1],"facePresets":[{"presetId":1,"name":"默认","faces":[]}],"backPresets":[{"presetId":1,"name":"默认","backImageUrl":"","faceBackgroundImageUrl":""}]}',
}
const prizeSkeleton: Record<string, unknown[]> = {
  gashapon: [
    { prizeIndex: 0, prizeType: 1, name: '普通赏', weight: 10, quantity: 10, isPrize: true },
    { prizeIndex: 1, prizeType: 1, name: 'LAST赏', specialKind: 'LAST', cashFen: 500, quantity: 1, isPrize: true },
  ],
  fullcar: [
    { prizeIndex: 0, prizeType: 1, name: '谢谢参与', weight: 30, quantity: -1, isPrize: false },
    { prizeIndex: 1, prizeType: 2, name: '实物手办', skuId: 1, weight: 10, quantity: 5, isPrize: true },
    { prizeIndex: 2, prizeType: 1, name: '整车结算', specialKind: 'SETTLEMENT', targetValue: 1, weight: 1, cashFen: 500, quantity: 0 },
  ],
  combochain: [
    { prizeIndex: 0, prizeType: 1, name: '全局奖', specialKind: 'GLOBAL', targetValue: 0, cashFen: 100, quantity: 1, isPrize: true },
    { prizeIndex: 1, prizeType: 1, name: '连击奖', specialKind: 'COMBO_TIER', weight: 1, quantity: 1, cashFen: 100, isPrize: true, extraJson: '{"tierWeight":1}' },
  ],
  dig: [
    { prizeIndex: 0, prizeType: 1, name: '现金奖', targetValue: 0, cashFen: 50, isPrize: true },
    { prizeIndex: 1, prizeType: 1, name: '空奖', targetValue: 1, isPrize: false },
  ],
  groupbuy: [
    { prizeIndex: 0, prizeType: 1, name: '普通奖', weight: 10, quantity: 2, isPrize: true },
    { prizeIndex: 1, prizeType: 1, name: '幸运奖', specialKind: 'LUCKY', cashFen: 500, quantity: 1, isPrize: true },
  ],
  memorymatch: [
    { prizeIndex: 0, prizeType: 1, name: '现金奖', targetValue: 3, weight: 1, cashFen: 500, quantity: 10, isPrize: true },
    { prizeIndex: 1, prizeType: 1, name: '谢谢参与', targetValue: 0, weight: 1, quantity: -1, isPrize: false },
  ],
}

function resetSkeleton() {
  createForm.configJson = configSkeleton[createForm.mode] ?? '{}'
  createForm.prizesJson = JSON.stringify(prizeSkeleton[createForm.mode] ?? [], null, 2)
}

async function loadOptions() {
  // IP 目录属于后续原生 catalog 能力，当前赏池页先保持空选项。
  ips.value = []
}

async function load() {
  loading.value = true
  try {
    const reply = await playPoolClient.AdminList({
      keyword: filters.keyword.trim(),
      mode: filters.mode ?? '',
      ipId: filters.ipId ?? '',
      status: filters.status ?? '',
      tag: filters.tag.trim(),
      sortOrder: filters.sortOrder,
      page: page.value,
      pageSize: pageSize.value,
    })
    items.value = reply.items ?? []
    total.value = Number(reply.total ?? 0)
    page.value = Number(reply.page ?? page.value)
    pageSize.value = Number(reply.pageSize ?? pageSize.value)
    for (const item of items.value) {
      if (item.poolId) weights[item.poolId] = Number(item.weight ?? 0)
    }
    selectedRowKeys.value = []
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

function onPageSizeChange(_current: number, size: number) {
  pageSize.value = size
  page.value = 1
  void load()
}

function weightOf(record: AdminPlayPool): number {
  return record.poolId ? weights[record.poolId] ?? 0 : 0
}

function setWeight(record: AdminPlayPool, value: number | null) {
  if (!record.poolId) return
  weights[record.poolId] = Math.max(0, Math.trunc(value ?? 0))
}

function captureCreateModalBox() {
  const modal = document.querySelector('.ant-modal')
  if (!modal) return
  const rect = modal.getBoundingClientRect()
  if (rect.height > 0) {
    createModalTop.value = Math.round(rect.top)
    createModalHeight.value = Math.round(rect.height)
  }
}

function syncCreateModalLayout() {
  const content = document.querySelector('.content')
  if (!content) return
  const sider = document.querySelector('.desktop-sider')
  const siderRect = sider?.getBoundingClientRect()
  const leftBound = siderRect && siderRect.width > 0 ? siderRect.right : 0
  const gap = window.innerWidth <= 767 ? 12 : 16
  const viewportRight = document.body.clientWidth || document.documentElement.clientWidth
  const scrollbar = Math.max(0, window.innerWidth - viewportRight)
  createModalWrapStyle.value = {
    left: `${Math.round(leftBound)}px`,
    right: `${scrollbar}px`,
  }
  createModalWidth.value = `${Math.max(320, Math.round(viewportRight - leftBound - gap * 2))}px`
}

function onWindowResize() {
  if (createModalOpen.value || referenceOpen.value) syncCreateModalLayout()
  if (createModalOpen.value) {
    requestAnimationFrame(captureCreateModalBox)
  } else if (referenceOpen.value && createModalHeight.value) {
    createModalTop.value = Math.max(0, Math.round((window.innerHeight - createModalHeight.value) / 2))
  }
}

function openCreate() {
  rebuildFromVoid.value = false
  createInitial.value = null
  createFormKey.value += 1
  syncCreateModalLayout()
  createModalOpen.value = true
  void nextTick(() => {
    syncCreateModalLayout()
    requestAnimationFrame(() => {
      syncCreateModalLayout()
      captureCreateModalBox()
    })
  })
}

function onCreateSuccess() {
  createModalOpen.value = false
  if (rebuildFromVoid.value) {
    filters.status = undefined
    rebuildFromVoid.value = false
  }
  page.value = 1
  void load()
}

function onCreateCancel() {
  createModalOpen.value = false
  rebuildFromVoid.value = false
}

type PoolFormKind = 'copy' | 'edit' | 'rebuild'

function infinitePrizeToPlayPoolPrize(prize: InfinitePrize): PlayPoolPrize {
  const prizeKind = Number(prize.prizeKind ?? 0)
  return {
    prizeIndex: Number(prize.prizeIndex ?? 0),
    prizeGrade: prize.grade ?? '',
    prizeType: prizeKind === 5 ? 3 : prizeKind === 4 ? 2 : 0,
    name: prize.name ?? '',
    skuId: Number(prize.skuId ?? 0),
    boxTemplateId: Number(prize.boxTemplateId ?? 0),
    weight: Number(prize.weight ?? 0),
    quantity: Number(prize.quantity ?? 1),
    remaining: Number(prize.remaining ?? prize.quantity ?? 1),
    isPrize: prize.isPrize !== false,
    cashFen: Number(prize.cashFen ?? 0),
    pointsAmount: Number(prize.pointsAmount ?? 0),
    couponTemplateNo: prize.couponTemplateNo ?? '',
    groupCode: prize.groupCode ?? '',
  }
}

async function openInfinitePoolForm(record: AdminPlayPool, kind: PoolFormKind) {
  if (!record.poolId) return
  infiniteActionId.value = record.poolId
  try {
    const pool = await infiniteClient.GetPool(record.poolId)
    let config: Record<string, unknown> = {}
    try {
      config = JSON.parse(pool.configJson || '{}') as Record<string, unknown>
    } catch {
      config = {}
    }
    const asString = (value: unknown): string => (typeof value === 'string' ? value : '')
    const asBool = (value: unknown): boolean => value === true || value === 'true' || value === 1
    const asNumber = (value: unknown, fallback: number): number => {
      const parsed = Number(value)
      return Number.isFinite(parsed) ? parsed : fallback
    }
    const tags = Array.isArray(config.tags)
      ? config.tags.filter((tag): tag is string => typeof tag === 'string')
      : []
    const suffix = kind === 'copy' ? t('poolAdmin.copySuffix') : ''
    createInitial.value = {
      poolId: kind === 'copy' || kind === 'rebuild' ? undefined : record.poolId,
      mode: 'box',
      name: `${pool.name ?? record.name ?? ''}${suffix}`,
      priceYuan: Number(pool.priceFen ?? 0) / 100,
      ipId: asNumber(config.ipId, 0) > 0 ? String(config.ipId) : record.ipId || undefined,
      tags,
      periods: asNumber(config.periods ?? record.periods, 1),
      weight: asNumber(config.sortWeight ?? record.weight, 0),
      configJson: pool.configJson || '{}',
      prizes: (pool.prizes ?? []).map(infinitePrizeToPlayPoolPrize),
      groups: (pool.groups ?? []).map((group) => ({ ...group })),
      coverImage: asString(config.coverImage),
      coverThumb: asString(config.coverThumb),
      startAt: asString(config.startAt) || unixToDateTime(record.startAt),
      endAt: asString(config.endAt),
      discount: asNumber(config.discount, 0),
      isOnSale: asBool(config.isOnSale),
      isNew: asBool(config.isNew),
      isRecommended: asBool(config.isRecommended),
      isBargain: asBool(config.isBargain),
      isPresale: asBool(config.isPresale),
      isMiniapp: asBool(config.isMiniapp),
      isWelfare: asBool(config.isWelfare),
      excludeTask: asBool(config.excludeTask),
      allowBoxInBox: asBool(config.allowBoxInBox),
    }
    createFormKey.value += 1
    syncCreateModalLayout()
    createModalOpen.value = true
    void nextTick(() => {
      syncCreateModalLayout()
      requestAnimationFrame(() => {
        syncCreateModalLayout()
        captureCreateModalBox()
      })
    })
  } catch {
    message.error(t('poolAdmin.detailLoadFailed'))
  } finally {
    infiniteActionId.value = undefined
  }
}

async function openMatchPoolForm(record: AdminPlayPool, kind: PoolFormKind) {
  if (!record.poolId) return
  if (kind === 'edit' && Number(record.status) === 2) {
    message.warning('进行中的对对碰赏池请先下线，再编辑')
    return
  }
  infiniteActionId.value = record.poolId
  try {
    const pool = await gachaMatchClient.GetPool(record.poolId)
    let config: Record<string, unknown> = {}
    try {
      config = JSON.parse(pool.configJson || '{}') as Record<string, unknown>
    } catch {
      config = {}
    }
    const suffix = kind === 'copy' ? t('poolAdmin.copySuffix') : ''
    createInitial.value = {
      poolId: kind === 'copy' || kind === 'rebuild' ? undefined : record.poolId,
      mode: 'memorymatch',
      name: `${pool.name ?? record.name ?? ''}${suffix}`,
      priceYuan: Number(pool.priceFen ?? 0) / 100,
      periods: 1,
      weight: 0,
      configJson: JSON.stringify({
        ...config,
        roundsPerPurchase: Number(pool.roundsPerPurchase ?? 3),
        maxPairCount: Number(pool.maxPairCount ?? 3),
      }),
      prizes: (pool.prizes ?? []).map((prize) => ({
        prizeIndex: Number(prize.prizeIndex ?? 0),
        prizeGrade: prize.grade || 'PairCard',
        prizeType: Number(prize.prizeKind ?? 0) === 4 ? 2 : 0,
        name: prize.name ?? '',
        skuId: Number(prize.skuId ?? 0),
        weight: 1,
        quantity: 1,
        remaining: 1,
        isPrize: Number(prize.prizeKind ?? 0) !== 0,
        targetValue: Number(prize.totalPairCount ?? 0),
        cashFen: Number(prize.cashFen ?? 0),
        pointsAmount: Number(prize.pointsAmount ?? 0),
        couponTemplateNo: prize.couponTemplateNo ?? '',
        imageUrl: prize.imageUrl ?? '',
      })),
    }
    createFormKey.value += 1
    syncCreateModalLayout()
    createModalOpen.value = true
    void nextTick(() => {
      syncCreateModalLayout()
      requestAnimationFrame(() => {
        syncCreateModalLayout()
        captureCreateModalBox()
      })
    })
  } catch {
    message.error(t('poolAdmin.detailLoadFailed'))
  } finally {
    infiniteActionId.value = undefined
  }
}

function copyInfiniteRow(record: AdminPlayPool) {
  void openInfinitePoolForm(record, 'copy')
}

function editInfiniteRow(record: AdminPlayPool) {
  void openInfinitePoolForm(record, 'edit')
}

async function openPoolForm(record: AdminPlayPool, kind: PoolFormKind) {
  if (!record.poolId) return
  if (record.mode === 'box') {
    await openInfinitePoolForm(record, kind)
    return
  }
  if (record.mode === 'memorymatch') {
    await openMatchPoolForm(record, kind)
    return
  }
  copyingId.value = record.poolId
  try {
    const detail = record.poolId
      ? await playPoolClient.Get({ poolId: record.poolId })
      : null
    const mode = record.mode ?? detail?.mode ?? 'gashapon'
    const suffix = kind === 'copy' ? t('poolAdmin.copySuffix') : ''
    let adminExtras: Record<string, unknown> = {}
    try {
      adminExtras = JSON.parse(detail?.adminJson || '{}')
    } catch {
      adminExtras = {}
    }
    const initialPrizes = (
      detail?.prizes ?? (prizeSkeleton[mode] as PlayPoolPrize[] | undefined) ?? []
    ).map((prize) => ({
      ...prize,
      // 旧数据里 LUCKY/LAST/MVP 的赏别可能是空的，进入编辑时统一回填到赏别下拉。
      prizeGrade: prize.specialKind ? prize.specialKind : prize.prizeGrade,
    }))
    createInitial.value = {
      poolId: kind === 'copy' || kind === 'rebuild' ? undefined : record.poolId,
      mode,
      name: `${record.name ?? ''}${suffix}`,
      priceYuan: Number(detail?.priceFen ?? record.priceFen ?? 0) / 100,
      ipId: record.ipId || undefined,
      tags: [...(record.tags ?? [])],
      periods: Number(record.periods ?? 0),
      weight: Number(record.weight ?? 0),
      configJson: detail?.configJson ?? configSkeleton[mode] ?? '{}',
      prizes: initialPrizes,
      coverImage: typeof adminExtras.coverImage === 'string' ? adminExtras.coverImage : '',
      coverThumb: typeof adminExtras.coverThumb === 'string' ? adminExtras.coverThumb : '',
    }
    createFormKey.value += 1
    syncCreateModalLayout()
    createModalOpen.value = true
    void nextTick(() => {
      syncCreateModalLayout()
      requestAnimationFrame(() => {
        syncCreateModalLayout()
        captureCreateModalBox()
      })
    })
  } catch {
    message.error(t('poolAdmin.detailLoadFailed'))
  } finally {
    copyingId.value = undefined
  }
}

function copyPool(record: AdminPlayPool) {
  void openPoolForm(record, 'copy')
}

function rebuildPool(record: AdminPlayPool) {
  rebuildFromVoid.value = true
  void openPoolForm(record, 'rebuild')
}

async function submitCreate() {
  if (!createForm.name.trim()) {
    message.warning(t('poolAdmin.nameRequired'))
    return
  }
  let prizes: unknown[]
  try {
    prizes = JSON.parse(createForm.prizesJson)
    if (!Array.isArray(prizes) || prizes.length === 0) throw new Error('empty')
    JSON.parse(createForm.configJson || '{}')
  } catch {
    message.error(t('poolAdmin.jsonInvalid'))
    return
  }
  creating.value = true
  try {
    await playPoolClient.CreateDraft({
      idempotencyKey: crypto.randomUUID(),
      mode: createForm.mode,
      name: createForm.name.trim(),
      priceFen: Math.round((createForm.priceYuan || 0) * 100),
      configJson: createForm.configJson || '{}',
      prizes: prizes as PlayPoolPrize[],
      ipId: createForm.ipId ?? '',
      tags: createForm.tags,
      periods: createForm.periods,
      weight: createForm.weight,
    })
    message.success(t('poolAdmin.created'))
    createOpen.value = false
    page.value = 1
    await load()
  } catch {
    message.error(t('poolAdmin.createFailed'))
  } finally {
    creating.value = false
  }
}

function openEdit(record: AdminPlayPool) {
  // 进行中的吉祥赏只允许改名称/价格，避免改动票数、桶和奖品影响已售库存。
  if (record.mode === 'gashapon' && Number(record.status) === 2) {
    liveMetaOnly.value = true
    editing.value = record
    editForm.name = record.name ?? ''
    editForm.priceYuan = Number(record.priceFen ?? 0) / 100
    editForm.ipId = record.ipId || undefined
    editForm.tags = [...(record.tags ?? [])]
    editForm.periods = Number(record.periods ?? 0)
    editForm.weight = Number(record.weight ?? 0)
    editOpen.value = true
    return
  }
  liveMetaOnly.value = false
  void openPoolForm(record, 'edit')
}

async function submitEdit() {
  if (!editing.value?.poolId) return
  if (!editForm.name.trim()) {
    message.warning(t('poolAdmin.nameRequired'))
    return
  }
  editingSaving.value = true
  try {
    await playPoolClient.AdminUpdate(editing.value.poolId, {
      name: editForm.name.trim(),
      ipId: editForm.ipId ?? '',
      tags: editForm.tags,
      periods: editForm.periods,
      weight: editForm.weight,
      priceFen: Math.round((editForm.priceYuan || 0) * 100),
    })
    message.success(t('poolAdmin.updated'))
    editOpen.value = false
    await load()
  } catch {
    message.error(t('poolAdmin.updateFailed'))
  } finally {
    editingSaving.value = false
  }
}

async function saveWeights() {
  const payload = items.value
    .filter((item) => item.poolId && item.mode !== 'box')
    .map((item) => ({ poolId: item.poolId as string, weight: weights[item.poolId as string] ?? 0 }))
  if (payload.length === 0) return
  try {
    await playPoolClient.SaveAdminWeights(payload)
    message.success(t('poolAdmin.weightsSaved'))
  } catch {
    message.error(t('poolAdmin.weightsSaveFailed'))
  }
}

function deleteSelected() {
  if (selectedRowKeys.value.length === 0) {
    message.warning(t('poolAdmin.selectToDelete'))
    return
  }
  const pools = selectedPools()
  const deletable = pools.filter((pool) => pool.mode !== 'box' && pool.mode !== 'memorymatch' && pool.poolId && Number(pool.status) !== 2)
  if (deletable.length === 0) {
    message.warning(t('poolAdmin.deleteLiveBlocked'))
    return
  }
  if (deletable.length !== pools.length) {
    message.warning(t('poolAdmin.deleteLiveBlocked'))
  }
  Modal.confirm({
    title: t('poolAdmin.deletePools'),
    content: t('poolAdmin.deleteConfirm'),
    okText: t('common.delete'),
    cancelText: t('poolAdmin.cancel'),
    okType: 'danger',
    onOk: async () => {
      await playPoolClient.VoidAdminPools(
        deletable.map((pool) => ({ poolId: pool.poolId as string, mode: pool.mode ?? '' })),
      )
      message.success(t('poolAdmin.deleted'))
      selectedRowKeys.value = []
      await load()
    },
  })
}

function selectedPools(): AdminPlayPool[] {
  const keys = new Set(selectedRowKeys.value)
  return items.value.filter((item) => {
    if (!item.poolId) return false
    return keys.has(`${item.mode ?? ''}-${item.poolId}`)
  })
}

async function runPoolBatch(pools: AdminPlayPool[], action: (pool: AdminPlayPool) => Promise<unknown>): Promise<number> {
  let failed = 0
  for (const pool of pools) {
    try {
      await action(pool)
    } catch {
      failed += 1
    }
  }
  return failed
}

function publishSelected() {
  const pools = selectedPools()
  if (pools.length === 0) {
    message.warning(t('poolAdmin.selectToPublish'))
    return
  }
  const publishable = pools.filter((pool) => {
    const status = Number(pool.status)
    return (status === 1 || status === 3) && pool.poolId
  })
  if (publishable.length === 0) {
    message.warning(t('poolAdmin.noPublishablePool'))
    return
  }
  Modal.confirm({
    title: t('poolAdmin.publishSelected'),
    content: t('poolAdmin.publishConfirm', { n: publishable.length }),
    okText: t('poolAdmin.publishSelected'),
    cancelText: t('poolAdmin.cancel'),
    onOk: async () => {
      publishingSelected.value = true
      try {
        const failed = await runPoolBatch(publishable, (pool) => {
          if (pool.mode === 'box') return infiniteClient.PublishPool(pool.poolId as string)
          if (pool.mode === 'memorymatch') return gachaMatchClient.PublishPool(pool.poolId as string)
          return playPoolClient.Publish({ poolId: pool.poolId as string })
        })
        const succeeded = publishable.length - failed
        if (succeeded > 0) message.success(t('poolAdmin.publishedCount', { n: succeeded }))
        if (failed > 0) message.error(t('poolAdmin.publishFailedCount', { n: failed }))
        selectedRowKeys.value = []
        await load()
      } finally {
        publishingSelected.value = false
      }
    },
  })
}

function retireSelected() {
  const pools = selectedPools()
  if (pools.length === 0) {
    message.warning(t('poolAdmin.selectToRetire'))
    return
  }
  const published = pools.filter((pool) => Number(pool.status) === 2 && pool.poolId)
  if (published.length === 0) {
    message.warning(t('poolAdmin.noPublishedToRetire'))
    return
  }
  Modal.confirm({
    title: t('poolAdmin.retireSelected'),
    content: t('poolAdmin.retireConfirm', { n: published.length }),
    okText: t('poolAdmin.retireSelected'),
    cancelText: t('poolAdmin.cancel'),
    okType: 'danger',
    onOk: async () => {
      retiringSelected.value = true
      try {
        const failed = await runPoolBatch(published, (pool) => {
          if (pool.mode === 'box') return infiniteClient.OfflinePool(pool.poolId as string)
          if (pool.mode === 'memorymatch') return gachaMatchClient.OfflinePool(pool.poolId as string)
          return playPoolClient.Retire({ poolId: pool.poolId as string })
        })
        const succeeded = published.length - failed
        if (succeeded > 0) message.success(t('poolAdmin.retiredCount', { n: succeeded }))
        if (failed > 0) message.error(t('poolAdmin.retireFailedCount', { n: failed }))
        selectedRowKeys.value = []
        await load()
      } finally {
        retiringSelected.value = false
      }
    },
  })
}

function toggleVoidList() {
  filters.status = filters.status === 'void' ? undefined : 'void'
  page.value = 1
  void load()
}

function isPoolLive(record: AdminPlayPool): boolean {
  return Number(record.status) === 2
}

function isPoolOffline(record: AdminPlayPool): boolean {
  return Number(record.status) === 3
}

async function togglePoolStatus(record: AdminPlayPool, checked: boolean) {
  if (!record.poolId || statusUpdatingId.value) return
  statusUpdatingId.value = record.poolId
  try {
    if (checked) {
      if (record.mode === 'box') {
        await infiniteClient.PublishPool(record.poolId)
      } else if (record.mode === 'memorymatch') {
        await gachaMatchClient.PublishPool(record.poolId)
      } else {
        await playPoolClient.Publish({ poolId: record.poolId })
      }
      message.success(t('poolAdmin.poolOnShelf'))
    } else {
      if (record.mode === 'box') {
        await infiniteClient.OfflinePool(record.poolId)
      } else if (record.mode === 'memorymatch') {
        await gachaMatchClient.OfflinePool(record.poolId)
      } else {
        await playPoolClient.Retire({ poolId: record.poolId })
      }
      message.success(t('poolAdmin.poolOffShelf'))
    }
    await load()
  } catch {
    message.error(t('poolAdmin.statusUpdateFailed'))
  } finally {
    statusUpdatingId.value = undefined
  }
}

function voidPool(record: AdminPlayPool) {
  if (!record.poolId) return
  Modal.confirm({
    title: t('poolAdmin.voidAction'),
    content: t('poolAdmin.voidOneConfirm', { name: record.name ?? record.poolId }),
    okText: t('poolAdmin.voidAction'),
    cancelText: t('poolAdmin.cancel'),
    okType: 'danger',
    onOk: async () => {
      await playPoolClient.VoidAdminPools([{ poolId: record.poolId as string, mode: record.mode ?? '' }])
      message.success(t('poolAdmin.voidedCount', { n: 1 }))
      await load()
    },
  })
}

function openVoid() {
  const pools = selectedPools()
  if (pools.length === 0) {
    message.warning(t('poolAdmin.selectToVoid'))
    return
  }
  const voidable = pools.filter((pool) => pool.poolId && Number(pool.status) !== 4)
  if (voidable.length === 0) {
    message.warning(t('poolAdmin.noVoidable'))
    return
  }
  voidTargets.value = voidable
  voidReason.value = ''
  voidOpen.value = true
}

async function confirmVoid() {
  voidingSelected.value = true
  try {
    const reply = await playPoolClient.VoidAdminPools(
      voidTargets.value.map((pool) => ({ poolId: pool.poolId as string, mode: pool.mode ?? '' })),
    )
    const succeeded = Number(reply.voided ?? 0)
    if (succeeded > 0) message.success(t('poolAdmin.voidedCount', { n: succeeded }))
    voidOpen.value = false
    selectedRowKeys.value = []
    await load()
  } finally {
    voidingSelected.value = false
  }
}

async function openHistory(record: AdminPlayPool) {
  if (!record.poolId) return
  historyPool.value = record
  historyItems.value = []
  historyOpen.value = true
  historyLoading.value = true
  try {
    const resp = await playPoolClient.History({ poolId: record.poolId })
    historyItems.value = resp.items ?? []
  } catch {
    message.error(t('poolAdmin.historyLoadFailed'))
  } finally {
    historyLoading.value = false
  }
}

function historyTime(value?: string | number): string {
  const seconds = Number(value ?? 0)
  if (!seconds) return '-'
  return new Date(seconds * 1000).toLocaleString()
}

function historyActionText(action?: string): string {
  switch (action) {
    case 'CREATE': return t('poolAdmin.historyActionCreate')
    case 'UPDATE': return t('poolAdmin.historyActionUpdate')
    case 'PUBLISH': return t('poolAdmin.historyActionPublish')
    case 'OFFLINE': return t('poolAdmin.historyActionOffline')
    case 'VOID': return t('poolAdmin.historyActionVoid')
    case 'SOLD_OUT': return t('poolAdmin.historyActionSoldOut')
    case 'STATUS': return t('poolAdmin.historyActionStatus')
    default: return action || '-'
  }
}

function prettyJson(raw?: string): string {
  if (!raw) return ''
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

function openReference() {
  clearTimeout(referenceTimer)
  referenceSeq++
  referenceId.value = ''
  referenceResults.value = []
  referenceLoading.value = false
  syncCreateModalLayout()
  referenceOpen.value = true
  void nextTick(() => {
    syncCreateModalLayout()
    requestAnimationFrame(syncCreateModalLayout)
  })
}

function referenceRowKey(record: PlayPoolReferenceItem): string {
  return `${record.poolId}-${record.refId}-${record.prizeGrade}-${record.quantity}`
}

function referenceStatusText(status?: string | number): string {
  switch (Number(status)) {
    case 1: return '初始化'
    case 2: return '进行中'
    case 3: return '已下线'
    case 4: return '已作废'
    default: return '-'
  }
}

function referenceStatusColor(status?: string | number): string {
  switch (Number(status)) {
    case 1: return 'default'
    case 2: return 'green'
    case 3: return 'orange'
    case 4: return 'red'
    default: return 'default'
  }
}

// 输入即查询：300ms 防抖，自动同时匹配商品ID和池子ID。
watch(referenceId, (value) => {
  clearTimeout(referenceTimer)
  const id = Number(value.trim())
  if (!Number.isFinite(id) || id <= 0) {
    referenceSeq++
    referenceResults.value = []
    referenceLoading.value = false
    return
  }
  referenceTimer = setTimeout(() => {
    void queryReference()
  }, 300)
})

async function queryReference() {
  const id = Number(referenceId.value.trim())
  if (!Number.isFinite(id) || id <= 0) return
  const seq = ++referenceSeq
  referenceLoading.value = true
  try {
    const [productReply, poolReply] = await Promise.allSettled([
      playPoolClient.QueryReferences({ refType: 1, refId: id, page: 1, pageSize: 50 }),
      playPoolClient.QueryReferences({ refType: 2, refId: id, page: 1, pageSize: 50 }),
    ])
    if (seq !== referenceSeq) return
    const items: PlayPoolReferenceItem[] = []
    if (productReply.status === 'fulfilled') items.push(...(productReply.value.items ?? []))
    if (poolReply.status === 'fulfilled') items.push(...(poolReply.value.items ?? []))
    referenceResults.value = items
  } catch {
    if (seq === referenceSeq) referenceResults.value = []
  } finally {
    if (seq === referenceSeq) referenceLoading.value = false
  }
}

function openMatch(_record: AdminPlayPool) {
  router.push('/gacha/match')
}

function modeText(mode?: string): string {
  switch (mode) {
    case 'gashapon': return t('poolAdmin.modeGashapon')
    case 'fullcar': return t('poolAdmin.modeFullcar')
    case 'combochain': return t('poolAdmin.modeCombochain')
    case 'dig': return t('poolAdmin.modeDig')
    case 'groupbuy': return t('poolAdmin.modeGroupbuy')
    case 'memorymatch': return t('poolAdmin.modeMemorymatch')
    case 'box': return t('nav.gachaBoxes')
    default: return mode || '-'
  }
}

function statusText(status?: string | number): string {
  switch (String(status ?? '')) {
    case '2': return t('poolAdmin.statusPublished')
    case '3': return t('poolAdmin.statusRetired')
    case '4': return t('poolAdmin.statusVoid')
    case '5': return t('poolAdmin.statusSoldOut')
    default: return t('poolAdmin.statusDraft')
  }
}

function statusColor(status?: string | number): string {
  switch (String(status ?? '')) {
    case '2': return 'green'
    case '3': return 'red'
    case '5': return 'gold'
    case '4': return 'default'
    default: return 'blue'
  }
}

function formatPrice(value?: string): string {
  return String(Number(value ?? 0) / 100)
}

function unixToDateTime(value?: string | number): string {
  const seconds = Number(value ?? 0)
  if (!seconds) return ''
  const date = new Date(seconds * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

function formatTime(value?: string): string {
  const seconds = Number(value ?? 0)
  if (!seconds) return ''
  return new Date(seconds * 1000).toLocaleString()
}

function poolDownLabel(record: AdminPlayPool): string {
  const status = Number(record.status)
  return status === 5 ? t('poolAdmin.offlineExpired') : t('poolAdmin.offlineAt')
}

function poolDownTime(record: AdminPlayPool): string {
  const status = Number(record.status)
  if (![3, 4, 5].includes(status)) return '-'
  return formatTime(record.updatedAt) || '-'
}

onMounted(async () => {
  window.addEventListener('resize', onWindowResize)
  await loadOptions()
  await load()
})

onBeforeUnmount(() => {
  clearTimeout(referenceTimer)
  window.removeEventListener('resize', onWindowResize)
})
</script>

<style scoped lang="scss">
.create-pool-title {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 24px;
}

.create-pool-title-text {
  position: relative;
  z-index: 1;
}

.create-pool-title-hint {
  position: absolute;
  top: 50%;
  left: calc(50% + 58px);
  max-width: calc(50% - 72px);
  color: #8c8c8c;
  font-size: 12px;
  font-weight: 400;
  line-height: 1.4;
  text-align: left;
  transform: translateY(-50%);
}

.pool-page {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 132px);
  padding: 14px 16px 18px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.pool-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
}

.void-list-btn {
  margin-left: auto;
}

.filter-keyword { width: 180px; }
.filter-select { width: 150px; }
.filter-tag { width: 150px; }
.filter-sort { width: 160px; }

.btn-query {
  background: #42b983 !important;
  border-color: #42b983 !important;
}

.btn-query:hover {
  background: #36a374 !important;
  border-color: #36a374 !important;
}

.btn-plain {
  color: #606266;
  border-color: #dcdfe6;
  background: #fff;
}

.btn-plain:hover {
  color: #409eff;
  border-color: #409eff;
}

.pool-tag {
  color: #e6a23c;
  border-color: #f3d19e;
  background: #fdf6ec;
}

.weight-input {
  width: 84px;
}

.btn-copy {
  color: #606266;
  border-color: #dcdfe6;
  background: #fff;
}

.btn-edit {
  min-width: 54px;
  background: #ff9f1a !important;
  border-color: #ff9f1a !important;
  color: #fff !important;
}

.btn-edit:hover {
  background: #f2940f !important;
  border-color: #f2940f !important;
}

.pool-list-table :deep(colgroup col:nth-child(1)) { width: 32px; }
.pool-list-table :deep(colgroup col:nth-child(2)) { width: 90px; }
.pool-list-table :deep(colgroup col:nth-child(3)) { width: 140px; }
.pool-list-table :deep(colgroup col:nth-child(4)) { width: 60px; }
.pool-list-table :deep(colgroup col:nth-child(5)) { width: 140px; }
.pool-list-table :deep(colgroup col:nth-child(6)) { width: 75px; }
.pool-list-table :deep(colgroup col:nth-child(7)) { width: 85px; }
.pool-list-table :deep(colgroup col:nth-child(8)) { width: 90px; }
.pool-list-table :deep(colgroup col:nth-child(9)) { width: 100px; }
.pool-list-table :deep(colgroup col:nth-child(10)) { width: 55px; }
.pool-list-table :deep(colgroup col:nth-child(11)) { width: 75px; }
.pool-list-table :deep(colgroup col:nth-child(12)) { width: 170px; }

.pool-list-table.is-void-view :deep(colgroup col:nth-child(7)) { width: 90px; }
.pool-list-table.is-void-view :deep(colgroup col:nth-child(8)) { width: 100px; }
.pool-list-table.is-void-view :deep(colgroup col:nth-child(9)) { width: 55px; }
.pool-list-table.is-void-view :deep(colgroup col:nth-child(10)) { width: 75px; }
.pool-list-table.is-void-view :deep(colgroup col:nth-child(11)) { width: 170px; }

.pool-time-lines {
  display: flex;
  flex-direction: column;
  gap: 2px;
  align-items: flex-start;
  width: fit-content;
  margin: 0 auto;
  color: #595959;
  font-size: 12px;
  line-height: 1.45;
  text-align: left;
}

.time-line-live {
  color: #52c41a;
  font-weight: 600;
}

.time-line-offline {
  color: #cf1322;
  font-weight: 600;
}

.void-strike {
  text-decoration: line-through;
  text-decoration-thickness: 2px;
}

.match-type-link {
  color: #1677ff;
  cursor: pointer;
  text-decoration: underline;
}

.match-type-link:hover {
  color: #4096ff;
}

.pool-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 16px;
  margin-top: auto;
  padding-top: 16px;
}

.pool-total {
  color: #606266;
  font-size: 14px;
  white-space: nowrap;
}

.reference-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.reference-input {
  width: 360px;
}

.history-json {
  display: grid;
  gap: 12px;
}

.history-json-title {
  margin-bottom: 4px;
  font-size: 12px;
  font-weight: 600;
  color: #606266;
}

.history-json pre {
  max-height: 260px;
  margin: 0;
  padding: 10px 12px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.5;
  background: #f7f9fc;
  border: 1px solid #e6ebf2;
  border-radius: 6px;
}
</style>
