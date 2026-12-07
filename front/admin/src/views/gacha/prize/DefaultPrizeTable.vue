<template>
  <PrizeTableBase
    :data="data"
    :probability="probability"
    :custom-row="customRow"
    :show-target="showTarget"
    :show-special="showSpecial"
    :show-reward="showReward"
    :show-record="showRecord"
    :show-quantity-input="showQuantityInput"
    :quantity-editable="quantityEditable"
    :quantity-min="quantityMin"
    :show-lucky-stage="showLuckyStage"
    :special-editable="specialEditable"
    :grade-editable="gradeEditable"
    :grade-options="gradeOptions"
    :paginate="paginate"
    :selectable="selectable"
    :selected-row-keys="selectedRowKeys"
    :actions-width="100"
    @toggle="emit('toggle', $event)"
    @target-change="(record, value) => emit('targetChange', record, value)"
    @record-change="(record, value) => emit('recordChange', record, value)"
    @quantity-change="(record, value) => emit('quantityChange', record, value)"
    @special-change="(record, value) => emit('specialChange', record, value)"
    @grade-change="(record, value) => emit('gradeChange', record, value)"
    @selection-change="(keys) => emit('selectionChange', keys)"
  >
    <template #actions="{ record }">
      <a-button class="prize-action-link" type="link" danger size="small" @click.stop="emit('remove', record)">删除</a-button>
    </template>
  </PrizeTableBase>
</template>

<script setup lang="ts">
import PrizeTableBase from './PrizeTableBase.vue'
import type { DisplayPrize } from './prizeTypes'

defineProps<{
  data: DisplayPrize[]
  probability: (prize: DisplayPrize) => string
  customRow: (record: DisplayPrize) => Record<string, unknown>
  showTarget?: boolean
  showSpecial?: boolean
  showReward?: boolean
  showRecord?: boolean
  showQuantityInput?: boolean
  quantityEditable?: boolean
  quantityMin?: number
  showLuckyStage?: boolean
  specialEditable?: boolean
  gradeEditable?: boolean
  gradeOptions?: Array<{ label: string; value: string }>
  paginate?: boolean
  selectable?: boolean
  selectedRowKeys?: string[]
}>()

const emit = defineEmits<{
  toggle: [prize: DisplayPrize]
  remove: [prize: DisplayPrize]
  targetChange: [record: DisplayPrize, value: number | null]
  recordChange: [record: DisplayPrize, value: boolean]
  quantityChange: [record: DisplayPrize, value: number | null]
  specialChange: [record: DisplayPrize, value: string]
  gradeChange: [record: DisplayPrize, value: string]
  selectionChange: [keys: string[]]
}>()
</script>

<style scoped>
.prize-action-link {
  font-size: 17px !important;
}
</style>
