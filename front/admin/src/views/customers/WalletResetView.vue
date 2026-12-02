<template>
  <section class="wallet-reset console-list-page">
    <div class="reset-toolbar">
      <span class="filter-label">关：</span>
      <a-switch v-model:checked="enabled" :loading="saving" @change="toggleEnabled" />
      <span class="filter-label amount-label">重置金额：</span>
      <a-input-number v-model:value="amountYuan" :min="0" :precision="2" :controls="false" class="amount-input" />
      <a-button :loading="saving" @click="saveAmount">修 改</a-button>
      <span class="filter-label user-label">用户id：</span>
      <a-input v-model:value="userIds" class="user-input" placeholder="多个id通过;号分隔" allow-clear @press-enter="addUsers" />
      <a-button type="primary" :loading="adding" @click="addUsers">添 加</a-button>
    </div>

    <div class="table-fill">
      <a-table
        :data-source="users"
        :columns="columns"
        :loading="loading"
        :pagination="false"
        row-key="userId"
        size="middle"
        :scroll="{ x: 1000 }"
        class="reset-table"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'avatar'">
            <a-avatar :size="30" class="user-avatar">{{ avatarText(record.nickname) }}</a-avatar>
          </template>
          <template v-else-if="column.key === 'balance'">{{ money(record.balanceFen) }}</template>
          <template v-else-if="column.key === 'action'">
            <a-button type="link" danger :loading="removingId === record.userId" @click="removeUser(record)">移除</a-button>
          </template>
        </template>
      </a-table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import {
  addWalletResetUsers,
  getWalletResetTask,
  removeWalletResetUser,
  updateWalletResetConfig,
  type WalletResetUser,
} from '@/api/walletReset'

const enabled = ref(false)
const amountYuan = ref(0)
const userIds = ref('')
const users = ref<WalletResetUser[]>([])
const loading = ref(false)
const saving = ref(false)
const adding = ref(false)
const removingId = ref('')

const columns = [
  { title: 'id', dataIndex: 'userId', key: 'userId', width: 220, align: 'center' as const },
  { title: '昵称', dataIndex: 'nickname', key: 'nickname', minWidth: 240, align: 'center' as const },
  { title: '头像', key: 'avatar', width: 180, align: 'center' as const },
  { title: '余额', key: 'balance', width: 180, align: 'center' as const },
  { title: '操作', key: 'action', width: 180, align: 'center' as const },
]

const resetAmountFen = computed(() => Math.max(0, Math.round(Number(amountYuan.value ?? 0) * 100)))

function money(value?: number) {
  return (Number(value ?? 0) / 100).toFixed(2)
}

function avatarText(nickname?: string) {
  const value = String(nickname ?? '').trim()
  return value ? value.slice(0, 1) : '?'
}

async function load() {
  loading.value = true
  try {
    const task = await getWalletResetTask()
    enabled.value = task.enabled === true
    amountYuan.value = Number(task.resetAmountFen ?? 0) / 100
    users.value = task.users ?? []
  } catch {
    message.error('钱包重置任务查询失败')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  const task = await updateWalletResetConfig({
    enabled: enabled.value,
    resetAmountFen: resetAmountFen.value,
  })
  enabled.value = task.enabled === true
  amountYuan.value = Number(task.resetAmountFen ?? 0) / 100
  users.value = task.users ?? []
}

async function toggleEnabled(value: boolean) {
  saving.value = true
  try {
    await updateWalletResetConfig({ enabled: value, resetAmountFen: resetAmountFen.value })
    message.success(value ? '任务已开启' : '任务已关闭')
  } finally {
    saving.value = false
  }
}

async function saveAmount() {
  saving.value = true
  try {
    await saveConfig()
    message.success('重置金额已修改')
  } finally {
    saving.value = false
  }
}

async function addUsers() {
  const value = userIds.value.trim()
  if (!value) {
    message.warning('请输入用户id')
    return
  }
  adding.value = true
  try {
    const task = await addWalletResetUsers(value)
    users.value = task.users ?? []
    userIds.value = ''
    message.success('用户已添加')
  } finally {
    adding.value = false
  }
}

async function removeUser(record: WalletResetUser) {
  if (!record.userId) return
  removingId.value = record.userId
  try {
    const task = await removeWalletResetUser(record.userId)
    users.value = task.users ?? []
    message.success('用户已移除')
  } finally {
    removingId.value = ''
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.wallet-reset {
  display: flex;
  flex-direction: column;
}

.reset-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}

.filter-label {
  color: #303133;
  font-size: 14px;
  white-space: nowrap;
}

.amount-label {
  margin-left: 16px;
}

.amount-input {
  width: 100px;
}

.user-label {
  margin-left: 16px;
}

.user-input {
  width: 300px;
}

.table-fill {
  flex: 1;
  min-height: 0;
}

.reset-table {
  :deep(.ant-table-thead > tr > th) {
    background: #fafafa;
    color: #303133;
    font-weight: 600;
    font-size: 14px;
  }

  :deep(.ant-table-tbody > tr > td) {
    font-size: 13px;
    color: #595959;
    padding-top: 12px;
    padding-bottom: 12px;
  }
}

.user-avatar {
  background: #e6f4ff;
  color: #1677ff;
}
</style>
