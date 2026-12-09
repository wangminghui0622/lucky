const PREFIX = 'lucky_draw_agreement_v1:'

function storageKey(userId?: number | string | null): string {
  const id = userId === null || userId === undefined ? '' : String(userId).trim()
  return PREFIX + (id || 'anon')
}

// 抽赏支付页的 18 岁/协议勾选：同一用户确认过一次后，后续开支付页默认勾选。
export function hasAcceptedDrawAgreement(userId?: number | string | null): boolean {
  try {
    return uni.getStorageSync(storageKey(userId)) === '1'
  } catch {
    return false
  }
}

export function acceptDrawAgreement(userId?: number | string | null): void {
  try {
    uni.setStorageSync(storageKey(userId), '1')
  } catch {
    // 本地存储不可用时忽略；下次仍需勾选
  }
}
