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
  <a-form-item label="冠军最低总碰数">
    <a-input-number v-model:value="config.championMinTotalPairs" :min="0" :max="2700" :precision="0" style="width: 100%" />
    <div class="field-hint">0=关闭冠军分成</div>
  </a-form-item>
  <a-form-item label="冠军分成（万分比）">
    <a-input-number v-model:value="config.championShareBps" :min="0" :max="10000" :precision="0" style="width: 100%" />
    <div class="field-hint">每次购买价按该比例累计给当前冠军，10000=100%</div>
  </a-form-item>
</template>

<script setup lang="ts">
const config = defineModel<{ roundsPerPurchase: number; maxPairCount: number; buffChanceBps: number; championMinTotalPairs: number; championShareBps: number }>({ required: true })
</script>

<style scoped>
.field-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: #8a94a6;
}
</style>
