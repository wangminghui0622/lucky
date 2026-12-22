<template>
  <view v-if="open" class="trade-rules-mask" @click="$emit('update:open', false)">
    <view class="trade-rules-panel" @click.stop>
      <view class="trade-rules-head">
        <text class="trade-rules-title">交易规则</text>
        <text class="trade-rules-close" @click="$emit('update:open', false)">×</text>
      </view>
      <view class="trade-rules-body">
        <text class="trade-rules-text">
          1. 吉市仅支持使用吉仓中的赏品发布交易，发布后对应赏品会被锁定，取消或过期后自动释放。
          2. 支持一口价、可议价、以物易物、混合四种类型：一口价需按标价出价；可议价需在平台设定的要价比例区间内出价；以物易物需提供吉仓赏品交换；混合类型可现金、赏品或两者组合出价（现金部分同样需在比例区间内）。
          3. 出价后等待卖家确认，卖家接受后系统自动完成钱款与赏品交割；被拒绝或撤回的出价赏品会自动释放。
          4. 禁止发布钓鱼、欺诈、广告等违规信息，违规将封禁交易功能。
          5. 所有出价物品为总价，非单价，请仔细核对交易信息。
          6. 交易成功后请及时关注赏品发货与物流信息。
        </text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
defineProps<{ open: boolean }>()
defineEmits<{ (e: 'update:open', value: boolean): void }>()
</script>

<style scoped lang="scss">
.trade-rules-mask {
  position: fixed;
  inset: 0;
  z-index: 260;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 48rpx;
  background: rgba(0, 0, 0, 0.68);
}

.trade-rules-panel {
  width: 100%;
  max-height: 76vh;
  overflow: hidden;
  border-radius: 28rpx;
  background: linear-gradient(180deg, #1d221d 0%, #121512 100%);
  border: 1rpx solid rgba(255, 255, 255, 0.08);
  box-shadow: 0 24rpx 60rpx rgba(0, 0, 0, 0.5);
}

.trade-rules-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 30rpx 32rpx;
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.06);
}

.trade-rules-title {
  color: #f4f6f2;
  font-size: 32rpx;
  font-weight: 700;
}

.trade-rules-close {
  color: #8b918b;
  font-size: 44rpx;
  line-height: 1;
}

.trade-rules-body {
  max-height: calc(76vh - 104rpx);
  overflow-y: auto;
  padding: 28rpx 32rpx 36rpx;
}

.trade-rules-text {
  display: block;
  color: #c8cfc5;
  font-size: 26rpx;
  line-height: 1.8;
  white-space: pre-wrap;
}
</style>
