<template>
  <!-- #ifdef MP-WEIXIN -->
  <view v-if="wrap" class="horizontal-scroll horizontal-wrap">
    <slot />
  </view>
  <scroll-view v-else scroll-x class="horizontal-scroll" :show-scrollbar="false">
    <slot />
  </scroll-view>
  <!-- #endif -->
  <!-- #ifndef MP-WEIXIN -->
  <view class="horizontal-scroll" :class="{ 'horizontal-wrap': wrap }">
    <slot />
  </view>
  <!-- #endif -->
</template>

<script setup lang="ts">
// wrap=true 时退化为普通容器，由使用方通过 grid/flex-wrap 自行换行。
defineProps<{
  wrap?: boolean
}>()
</script>

<style scoped>
.horizontal-scroll {
  width: 100%;
  overflow-x: auto;
  overflow-y: hidden;
  -webkit-overflow-scrolling: touch;
  scrollbar-width: none;
}

.horizontal-wrap {
  overflow: visible;
}

.horizontal-scroll::-webkit-scrollbar {
  display: none;
  width: 0;
  height: 0;
}
</style>
