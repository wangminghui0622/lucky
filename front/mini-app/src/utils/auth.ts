import { tokenStorage } from '@/utils/storage'

const TAB_PAGES = new Set(['/pages/index/index', '/pages/trade/index', '/pages/warehouse/index', '/pages/mine/index'])

/** 本地是否存在登录令牌 */
export function hasToken(): boolean {
  return !!tokenStorage.get()
}

/** 当前页面完整路径（含 query），用于登录后回跳 */
export function currentPagePath(): string {
  const pages = getCurrentPages()
  const page = pages[pages.length - 1] as any
  if (!page) return '/pages/index/index'
  const fullPath = page.$page?.fullPath
  if (typeof fullPath === 'string' && fullPath.startsWith('/')) {
    return fullPath
  }
  const route = page.route || page.$page?.route || ''
  if (!route) return '/pages/index/index'
  const options = page.options || page.$page?.options || {}
  const query = Object.keys(options)
    .filter((key) => options[key] !== undefined && options[key] !== null && options[key] !== '')
    .map((key) => `${encodeURIComponent(key)}=${encodeURIComponent(String(options[key]))}`)
    .join('&')
  return `/${route}${query ? `?${query}` : ''}`
}

/** 跳转登录页，默认记录当前页面以便登录后返回 */
export function goLogin(redirect = currentPagePath()): void {
  const target = `/pages/login/index?redirect=${encodeURIComponent(redirect)}`
  uni.navigateTo({
    url: target,
    fail: () => uni.reLaunch({ url: target }),
  })
}

/** 下单/购买前调用：未登录则跳登录并返回 false */
export function requireLogin(): boolean {
  if (hasToken()) return true
  goLogin()
  return false
}

/** 解析并校验登录回跳地址，只允许站内 /pages/ 路径 */
export function resolveLoginRedirect(raw?: string): string {
  let value = String(raw ?? '').trim()
  if (!value) return ''
  if (!value.startsWith('/')) {
    try {
      value = decodeURIComponent(value)
    } catch {
      return ''
    }
  }
  if (!value.startsWith('/pages/') || value.startsWith('//')) return ''
  return value
}

/** 登录成功后打开回跳页面；无合法回跳则回首页 */
export function openAfterLogin(redirect?: string): void {
  const target = resolveLoginRedirect(redirect)
  if (!target) {
    uni.reLaunch({ url: '/pages/index/index' })
    return
  }
  const path = target.split('?')[0] || '/pages/index/index'
  if (TAB_PAGES.has(path)) {
    uni.switchTab({ url: path, fail: () => uni.reLaunch({ url: path }) })
    return
  }
  uni.reLaunch({ url: target })
}

/** 判断错误是否为未登录/登录过期 */
export function isUnauthorizedError(err: unknown): boolean {
  const e = err as { statusCode?: number; code?: number } | null
  return e?.statusCode === 401 || e?.code === 401
}
