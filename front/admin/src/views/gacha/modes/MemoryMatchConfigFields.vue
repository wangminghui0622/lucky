<template>
  <a-form-item label="回合数" required>
    <a-input-number v-model:value="config.roundsPerPurchase" :min="1" :max="100" :precision="0" style="width: 100%" />
  </a-form-item>
  <a-form-item label="每回合最大碰数" required>
    <a-input-number v-model:value="config.maxPairCount" :min="1" :max="27" :precision="0" style="width: 100%" />
    <div class="field-hint">总碰数上限：{{ config.roundsPerPurchase * config.maxPairCount }}</div>
  </a-form-item>
  <a-form-item label="超吉BUFF概率">
    <a-input-number v-model:value="config.buffChanceBps" :min="0" :max="10000" :precision="0" style="width: 100%" />
    <div class="field-hint">万分比：10000=必出，0=不出</div>
  </a-form-item>
  <a-form-item label="吉王赏档位（碰数）">
    <a-input-number v-model:value="config.kingPrizeTotalPairCount" :min="0" :max="2700" :precision="0" style="width: 100%" />
    <div class="field-hint">抽中该碰数奖档即成为吉王；0=自动使用最高奖档</div>
  </a-form-item>
  <a-form-item label="吉王单抽奖励（吉祥值）">
    <a-input-number v-model:value="kingRewardYuan" :min="0" :max="10000" :step="0.01" :precision="2" style="width: 100%" />
    <div class="field-hint">每抽累计给当前吉王；默认 1.39 吉祥值。按最保守口径需低于赏池售价。</div>
  </a-form-item>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const config = defineModel<{
  roundsPerPurchase: number
  maxPairCount: number
  buffChanceBps: number
  kingPrizeTotalPairCount: number
  kingRewardCentiPoints: number
}>({ required: true })

const kingRewardYuan = computed({
  get: () => Math.max(0, Number(config.value.kingRewardCentiPoints || 0) / 100),
  set: (value: number) => {
    config.value.kingRewardCentiPoints = Math.max(0, Math.round(Number(value || 0) * 100))
  },
})
</script>

<style scoped>
.field-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: #8a94a6;
}
</style>
