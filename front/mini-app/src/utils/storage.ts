// tokenStorage：认证令牌唯一存取门面（规范 04-state-routing 第 3 条）
// 统一 key 与存取逻辑；小程序形态用 uni storage 替代 web 的 js-cookie
const TOKEN_KEY = 'gacha_token'

export const tokenStorage = {
  get(): string {
    try {
      return uni.getStorageSync(TOKEN_KEY) || ''
    } catch {
      return ''
    }
  },
  set(token: string) {
    uni.setStorageSync(TOKEN_KEY, token)
  },
  remove() {
    uni.removeStorageSync(TOKEN_KEY)
  },
}

const DRAW_AGREEMENT_PREFIX = 'lucky_draw_agreement_v1:'

function drawAgreementKey(userId?: number | string | null): string {
  const id = userId === null || userId === undefined ? '' : String(userId).trim()
  return DRAW_AGREEMENT_PREFIX + (id || 'anon')
}

// 抽赏支付页的 18 岁/协议勾选：同一用户确认过一次后，后续开支付页默认勾选。
export function hasAcceptedDrawAgreement(userId?: number | string | null): boolean {
  try {
    return uni.getStorageSync(drawAgreementKey(userId)) === '1'
  } catch {
    return false
  }
}

export function acceptDrawAgreement(userId?: number | string | null): void {
  try {
    uni.setStorageSync(drawAgreementKey(userId), '1')
  } catch {
    // 本地存储不可用时忽略；下次仍需勾选
  }
}
