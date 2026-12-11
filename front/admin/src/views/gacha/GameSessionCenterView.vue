<template>
  <div class="game-session-page">
    <PageHeader :title="$t('nav.gameSession')" :show-back="false" />
    <p class="page-sub">{{ $t('gameSession.subtitle') }}</p>

    <div class="toolbar">
      <a-select v-model:value="query.mode" :options="modeOptions" class="filter-select" @change="onModeChange" />
      <span class="filter-label">{{ $t('gameSession.state') }}</span>
      <a-select v-model:value="query.state" :options="stateOptions" class="filter-select" />
      <a-input
        v-model:value="query.requestId"
        :placeholder="$t('gameSession.requestId')"
        allow-clear
        class="filter-input"
        @press-enter="search"
      />
      <a-input-number v-model:value="query.userId" :min="0" :placeholder="$t('gameSession.userId')" class="filter-number" />
      <a-input-number v-model:value="query.poolId" :min="0" :placeholder="$t('gameSession.poolId')" class="filter-number" />
      <label class="stuck-filter">
        <a-switch v-model:checked="query.stuckOnly" size="small" />
        <span>{{ $t('gameSession.stuckOnly') }}</span>
      </label>
      <a-input-number
        v-model:value="query.stuckMinutes"
        :min="1"
        :max="10080"
        :addon-after="$t('gameSession.minutesShort')"
        class="filter-number"
      />
      <div class="toolbar-actions">
        <a-button type="primary" @click="search">{{ $t('common.query') }}</a-button>
        <a-button @click="reset">{{ $t('common.reset') }}</a-button>
        <a-button @click="load">{{ $t('common.refresh') }}</a-button>
      </div>
    </div>

    <a-table
      :data-source="sessions"
      :loading="loading"
      :pagination="pagination"
      row-key="id"
      size="middle"
      :scroll="{ x: 1200 }"
      @change="handleTableChange"
    >
      <a-table-column :title="$t('common.id')" data-index="id" width="90" align="center" />
      <a-table-column :title="$t('gameSession.mode')" width="110" align="center">
        <template #default="{ record }">
          <a-tag>{{ modeLabel(record.mode) }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column :title="$t('gameSession.state')" width="130" align="center">
        <template #default="{ record }">
          <a-tag :color="record.stuck ? 'red' : stateColor(record)">{{ stateLabel(record.mode, record.state) }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column :title="$t('gameSession.requestId')" data-index="requestId" width="220" align="center" />
      <a-table-column :title="$t('gameSession.userId')" data-index="userId" width="110" align="center" />
      <a-table-column :title="$t('gameSession.poolId')" data-index="poolId" width="100" align="center" />
      <a-table-column :title="$t('gameSession.version')" data-index="version" width="90" align="center" />
      <a-table-column :title="$t('gameSession.updatedAt')" width="180" align="center">
        <template #default="{ record }">{{ formatTime(record.updatedAt) }}</template>
      </a-table-column>
      <a-table-column :title="$t('gameSession.stuckStatus')" width="110" align="center">
        <template #default="{ record }">
          <a-tag v-if="record.stuck" color="red">{{ $t('gameSession.stuck') }}</a-tag>
          <a-tag v-else color="green">{{ $t('gameSession.normal') }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column :title="$t('common.action')" width="120" align="center" fixed="right">
        <template #default="{ record }">
          <a-button type="link" @click="openHistory(record)">{{ $t('gameSession.history') }}</a-button>
        </template>
      </a-table-column>
    </a-table>

    <a-modal
      v-model:open="historyOpen"
      :title="$t('gameSession.historyTitle')"
      :footer="null"
      width="760px"
    >
      <div v-if="selected" class="history-meta">
        <span>{{ $t('gameSession.mode') }}: {{ modeLabel(selected.mode) }}</span>
        <span>{{ $t('common.id') }}: {{ selected.id }}</span>
        <span>{{ $t('gameSession.requestId') }}: {{ selected.requestId }}</span>
        <span>{{ $t('gameSession.version') }}: {{ selected.version }}</span>
      </div>
      <a-table
        :data-source="transitions"
        :loading="historyLoading"
        row-key="id"
        size="small"
        :pagination="false"
        :locale="{ emptyText: $t('gameSession.emptyTransitions') }"
      >
        <a-table-column :title="$t('gameSession.fromState')" width="120" align="center">
          <template #default="{ record }">{{ stateLabel(record.mode, record.fromState) }}</template>
        </a-table-column>
        <a-table-column :title="$t('gameSession.toState')" width="120" align="center">
          <template #default="{ record }">{{ stateLabel(record.mode, record.toState) }}</template>
        </a-table-column>
        <a-table-column :title="$t('gameSession.event')" data-index="event" width="140" align="center" />
        <a-table-column :title="$t('gameSession.actor')" data-index="actor" width="120" align="center" />
        <a-table-column :title="$t('gameSession.time')" width="180" align="center">
          <template #default="{ record }">{{ formatTime(record.createdAt) }}</template>
        </a-table-column>
      </a-table>
      <div v-if="selected" class="history-actions">
        <a-button :loading="resyncing" @click="resyncSession">
          {{ $t('gameSession.actions.resync') }}
        </a-button>
        <a-button
          v-if="selected.stuck && selected.mode === 'gashapon'"
          danger
          :loading="resolving"
          @click="resolveSession('release_unpaid')"
        >
          {{ $t('gameSession.actions.releaseUnpaid') }}
        </a-button>
        <a-button
          v-if="selected.stuck && selected.mode === 'match'"
          danger
          :loading="resolving"
          @click="resolveSession('skip_match')"
        >
          {{ $t('gameSession.actions.skipMatch') }}
        </a-button>
      </div>
      <p class="history-hint">{{ $t('gameSession.historyHint') }}</p>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { useI18n } from 'vue-i18n'
import PageHeader from '@/components/PageHeader.vue'
import { gameSessionClient, type GameModeInfo, type GameSessionItem, type GameSessionTransitionItem } from '@/api/gameSession'

const { t, tm, locale } = useI18n()
const loading = ref(false)
const sessions = ref<GameSessionItem[]>([])
const modes = ref<GameModeInfo[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const query = reactive({
  mode: '',
  state: -1,
  requestId: '',
  userId: undefined as number | undefined,
  poolId: undefined as number | undefined,
  stuckOnly: false,
  stuckMinutes: 30,
})

const historyOpen = ref(false)
const historyLoading = ref(false)
const resolving = ref(false)
const resyncing = ref(false)
const selected = ref<GameSessionItem | null>(null)
const transitions = ref<GameSessionTransitionItem[]>([])

const modeOptions = computed(() => {
  if (modes.value.length > 0) {
    return [
      { value: '', label: t('gameSession.modeAll') },
      ...modes.value.map((mode) => ({ value: mode.code, label: modeName(mode) })),
    ]
  }
  return [
    { value: '', label: t('gameSession.modeAll') },
    { value: 'gashapon', label: t('gameSession.modes.gashapon') },
    { value: 'infinite', label: t('gameSession.modes.infinite') },
    { value: 'match', label: t('gameSession.modes.match') },
  ]
})

const stateOptions = computed(() => {
  const all = [{ value: -1, label: t('gameSession.stateAll') }]
  const info = modes.value.find((mode) => mode.code === query.mode)
  if (!info?.states?.length) return all
  return all.concat(
    info.states.map((state) => ({
      value: Number(state.state),
      label: useZh() ? state.nameZh : state.nameEn,
    })),
  )
})

function onModeChange() {
  if (!stateOptions.value.some((option) => option.value === query.state)) {
    query.state = -1
  }
  search()
}

const pagination = computed(() => ({
  current: page.value,
  pageSize: pageSize.value,
  total: total.value,
  showSizeChanger: true,
  showTotal: (value: number) => `${value}`,
}))

function useZh() {
  return String(locale.value).toLowerCase().startsWith('zh')
}

function modeName(mode: GameModeInfo) {
  return useZh() ? mode.nameZh : mode.nameEn
}

function modeLabel(mode: string) {
  const info = modes.value.find((item) => item.code === mode)
  if (info) return modeName(info)
  const key = `gameSession.modes.${mode}`
  return t(key) === key ? mode : t(key)
}

function stateLabel(mode: string, state: number | string) {
  if (Number(state) < 0) return t('gameSession.createdState')
  const info = modes.value.find((item) => item.code === mode)
  const stateInfo = info?.states?.find((item) => Number(item.state) === Number(state))
  if (stateInfo) return useZh() ? stateInfo.nameZh : stateInfo.nameEn
  const states = tm(`gameSession.states.${mode}`) as unknown
  if (Array.isArray(states)) {
    return states[Number(state)] ?? String(state)
  }
  return String(state)
}

function stateColor(record: GameSessionItem) {
  const info = modes.value.find((item) => item.code === record.mode)
  const terminal = info?.terminalStates?.map(Number) ?? []
  return terminal.includes(Number(record.state)) ? 'default' : 'blue'
}

function formatTime(value: number | string) {
  const seconds = Number(value)
  if (!seconds) return '-'
  return new Date(seconds * 1000).toLocaleString()
}

async function load() {
  loading.value = true
  try {
    const resp = await gameSessionClient.List({
      page: page.value,
      pageSize: pageSize.value,
      mode: query.mode || undefined,
      state: query.state,
      requestId: query.requestId.trim() || undefined,
      userId: query.userId || undefined,
      poolId: query.poolId || undefined,
      stuckOnly: query.stuckOnly || undefined,
      stuckMinutes: query.stuckOnly ? query.stuckMinutes : undefined,
    })
    sessions.value = resp.list ?? []
    total.value = Number(resp.total ?? 0)
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function reset() {
  query.mode = ''
  query.state = -1
  query.requestId = ''
  query.userId = undefined
  query.poolId = undefined
  query.stuckOnly = false
  query.stuckMinutes = 30
  page.value = 1
  load()
}

function handleTableChange(pag: { current?: number; pageSize?: number }) {
  page.value = pag.current ?? 1
  pageSize.value = pag.pageSize ?? 20
  load()
}

async function loadTransitions(record: GameSessionItem) {
  historyLoading.value = true
  try {
    const resp = await gameSessionClient.Transitions(record.id, { mode: record.mode, limit: 100 })
    transitions.value = resp.list ?? []
  } finally {
    historyLoading.value = false
  }
}

async function openHistory(record: GameSessionItem) {
  selected.value = record
  transitions.value = []
  historyOpen.value = true
  await loadTransitions(record)
}

function resolveSession(action: 'release_unpaid' | 'skip_match') {
  const target = selected.value
  if (!target) return
  const title = action === 'release_unpaid'
    ? t('gameSession.actions.releaseUnpaid')
    : t('gameSession.actions.skipMatch')
  Modal.confirm({
    title,
    content: t('gameSession.actions.confirm'),
    okType: 'danger',
    async onOk() {
      resolving.value = true
      try {
        const resp = await gameSessionClient.Resolve(target.id, action)
        if (resp.session) selected.value = resp.session
        message.success(t('gameSession.actions.done'))
        await load()
        if (selected.value) await loadTransitions(selected.value)
      } finally {
        resolving.value = false
      }
    },
  })
}

async function loadModes() {
  try {
    const resp = await gameSessionClient.Modes()
    modes.value = resp.list ?? []
  } catch {
    modes.value = []
  }
}

function resyncSession() {
  const target = selected.value
  if (!target) return
  Modal.confirm({
    title: t('gameSession.actions.resync'),
    content: t('gameSession.actions.resyncConfirm'),
    async onOk() {
      resyncing.value = true
      try {
        const resp = await gameSessionClient.Resync(target.id)
        if (resp.session) selected.value = resp.session
        message.success(resp.changed ? t('gameSession.actions.resyncDone') : t('gameSession.actions.resyncNoChange'))
        await load()
        if (selected.value) await loadTransitions(selected.value)
      } finally {
        resyncing.value = false
      }
    },
  })
}

onMounted(async () => {
  await loadModes()
  await load()
})
</script>

<style scoped>
.game-session-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.page-sub {
  margin: 0;
  color: #6b7280;
}

.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.filter-input {
  width: 180px;
}

.filter-select {
  width: 130px;
}

.filter-number {
  width: 100px;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
  margin-left: auto;
}

.stuck-filter {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #4b5563;
}

.filter-label {
  color: #6b7280;
  font-size: 13px;
}

.history-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 12px;
  color: #4b5563;
}

.history-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 12px;
}

.history-hint {
  margin: 12px 0 0;
  color: #9ca3af;
  font-size: 12px;
}
</style>
