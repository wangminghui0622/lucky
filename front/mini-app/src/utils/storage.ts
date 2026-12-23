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

const REFRESH_TOKEN_KEY = 'gacha_refresh_token'
const ACCESS_EXPIRES_KEY = 'gacha_access_expires_at'
const REFRESH_EXPIRES_KEY = 'gacha_refresh_expires_at'
const CLIENT_FINGERPRINT_KEY = 'gacha_client_fingerprint'

export const refreshTokenStorage = {
  get(): string {
    try {
      return uni.getStorageSync(REFRESH_TOKEN_KEY) || ''
    } catch {
      return ''
    }
  },
  set(token: string) {
    uni.setStorageSync(REFRESH_TOKEN_KEY, token)
  },
  remove() {
    uni.removeStorageSync(REFRESH_TOKEN_KEY)
  },
}

export const tokenExpiryStorage = {
  getAccessExpiresAt(): number {
    try {
      return Number(uni.getStorageSync(ACCESS_EXPIRES_KEY)) || 0
    } catch {
      return 0
    }
  },
  setAccessExpiresAt(unixSeconds: number) {
    uni.setStorageSync(ACCESS_EXPIRES_KEY, String(unixSeconds))
  },
  getRefreshExpiresAt(): number {
    try {
      return Number(uni.getStorageSync(REFRESH_EXPIRES_KEY)) || 0
    } catch {
      return 0
    }
  },
  setRefreshExpiresAt(unixSeconds: number) {
    uni.setStorageSync(REFRESH_EXPIRES_KEY, String(unixSeconds))
  },
  clear() {
    try {
      uni.removeStorageSync(ACCESS_EXPIRES_KEY)
      uni.removeStorageSync(REFRESH_EXPIRES_KEY)
    } catch {
      // 忽略存储异常
    }
  },
}

/** 小程序客户端稳定指纹，登录与刷新 token 必须保持一致 */
export function getClientFingerprint(): string {
  try {
    const existing = uni.getStorageSync(CLIENT_FINGERPRINT_KEY)
    if (existing) return String(existing)
    const fingerprint = `miniapp-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
    uni.setStorageSync(CLIENT_FINGERPRINT_KEY, fingerprint)
    return fingerprint
  } catch {
    return 'miniapp'
  }
}

export function saveAuthTokens(tokens: {
  refreshToken?: string
  accessExpiresAt?: number
  refreshExpiresAt?: number
}): void {
  if (tokens.refreshToken) {
    refreshTokenStorage.set(tokens.refreshToken)
  } else {
    refreshTokenStorage.remove()
  }
  if (tokens.accessExpiresAt && tokens.accessExpiresAt > 0) {
    tokenExpiryStorage.setAccessExpiresAt(tokens.accessExpiresAt)
  } else {
    try {
      uni.removeStorageSync(ACCESS_EXPIRES_KEY)
    } catch {
      // 忽略存储异常
    }
  }
  if (tokens.refreshExpiresAt && tokens.refreshExpiresAt > 0) {
    tokenExpiryStorage.setRefreshExpiresAt(tokens.refreshExpiresAt)
  } else {
    try {
      uni.removeStorageSync(REFRESH_EXPIRES_KEY)
    } catch {
      // 忽略存储异常
    }
  }
}

export function clearAuthTokens(): void {
  tokenStorage.remove()
  refreshTokenStorage.remove()
  tokenExpiryStorage.clear()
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

const SKIP_DRAW_ANIMATION_KEY = 'lucky_skip_draw_animation_v1'

// 跳过抽赏动画开关：用户勾选一次后长期记住，后续支付页默认保持勾选。
export function isSkipDrawAnimationEnabled(): boolean {
  try {
    return uni.getStorageSync(SKIP_DRAW_ANIMATION_KEY) === '1'
  } catch {
    return false
  }
}

export function setSkipDrawAnimation(enabled: boolean): void {
  try {
    if (enabled) {
      uni.setStorageSync(SKIP_DRAW_ANIMATION_KEY, '1')
    } else {
      uni.removeStorageSync(SKIP_DRAW_ANIMATION_KEY)
    }
  } catch {
    // 本地存储不可用时忽略
  }
}
