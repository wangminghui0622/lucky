import {
  clearAuthTokens,
  getClientFingerprint,
  refreshTokenStorage,
  saveAuthTokens,
  tokenExpiryStorage,
  tokenStorage,
} from '@/utils/storage'

import type { ApiResponse } from './types'

// uni.request Promise 适配器（规范 05-api-layer）：services/ 是唯一发起请求的位置
// 语义与 web 版 api.ts 逐条对齐：信封判定（code===0 返回 data）、401 自动续期/清理、HTTP 状态码中文文案

// 小程序/H5 的 baseURL 差异：mp-weixin 必须绝对地址，H5 用相对路径走 vite 代理
// 生产环境在 .env.production 配 VITE_API_BASE_URL=https 域名（微信后台 request 合法域名白名单）
// 写法用 let+双赋值：条件编译只留一个赋值，且 vue-tsc 双分支语法合法
let DEFAULT_BASE_URL: string
// #ifdef H5
DEFAULT_BASE_URL = '/gacha/api/v1'
// #endif
// #ifndef H5
DEFAULT_BASE_URL = import.meta.env.VITE_MP_API_BASE_URL || 'http://192.168.1.51:9310/gacha/api/v1'
// #endif

const BASE_URL = import.meta.env.VITE_API_BASE_URL || DEFAULT_BASE_URL

// HTTP 状态码中文文案表（业务码 msg 优先；网关恒 200，此表兜底代理层错误）
const httpStatusMessages: Record<number, string> = {
  400: '请求参数有误',
  401: '未登录或登录已过期',
  403: '没有权限执行此操作',
  404: '接口不存在',
  408: '请求超时，请重试',
  429: '操作太频繁，请稍后再试',
  500: '服务器开小差了，请稍后再试',
  502: '网关异常，请稍后再试',
  503: '服务暂不可用，请稍后再试',
}

// GET 参数序列化为 query string（axios params 同款行为：空值剔除）
function buildQuery(params?: unknown): string {
  if (!params || typeof params !== 'object') return ''
  const qs = Object.entries(params as Record<string, unknown>)
    .filter(([, v]) => v !== undefined && v !== null && v !== '')
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`)
    .join('&')
  return qs ? `?${qs}` : ''
}

export interface RequestConfig {
  headers?: Record<string, string>
}

// ApiError 保留 HTTP 状态码/业务码，页面可区分“确定失败”和“结果未知”。
export class ApiError extends Error {
  readonly statusCode?: number
  readonly code?: number
  readonly network: boolean

  constructor(message: string, options: { statusCode?: number; code?: number; network?: boolean } = {}) {
    super(message)
    this.name = 'ApiError'
    this.statusCode = options.statusCode
    this.code = options.code
    this.network = options.network ?? false
  }
}

interface RawResponse {
  statusCode: number
  data: unknown
}

function rawRequest(
  method: 'GET' | 'POST' | 'PUT',
  url: string,
  params?: unknown,
  config?: RequestConfig,
): Promise<RawResponse> {
  return new Promise<RawResponse>((resolve, reject) => {
    const token = tokenStorage.get()
    const options: UniApp.RequestOptions = {
      url: BASE_URL + url + (method === 'GET' ? buildQuery(params) : ''),
      method,
      timeout: 30000,
      header: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(config?.headers ?? {}),
      },
      success: (res) => resolve({ statusCode: res.statusCode, data: res.data }),
      fail: () => reject(new ApiError('网络异常，请检查网络连接', { network: true })),
    }
    if (method !== 'GET') {
      options.data = params as Record<string, unknown>
    }
    uni.request(options)
  })
}

interface SessionTokens {
  token: string
  refreshToken?: string
  accessExpiresAt?: number
  refreshExpiresAt?: number
}

function parseSessionTokens(data: unknown, statusCode: number): SessionTokens | null {
  if (!data || typeof data !== 'object') return null
  const body = data as { code?: number; data?: unknown; token?: string }
  let payload: unknown = data
  if ('code' in body && typeof body.code === 'number') {
    if (body.code !== 0) return null
    payload = body.data
  } else if (statusCode < 200 || statusCode >= 300) {
    return null
  }
  if (!payload || typeof payload !== 'object') return null
  const record = payload as Record<string, unknown>
  const token = typeof record.token === 'string' ? record.token : ''
  if (!token) return null
  return {
    token,
    refreshToken: typeof record.refreshToken === 'string' ? record.refreshToken : undefined,
    accessExpiresAt: Number(record.accessExpiresAt) || undefined,
    refreshExpiresAt: Number(record.refreshExpiresAt) || undefined,
  }
}

function isInvalidRefreshResponse(res: RawResponse): boolean {
  if (res.statusCode === 400 || res.statusCode === 401 || res.statusCode === 403) return true
  const body = res.data as { message?: string; msg?: string } | string | undefined
  const message = typeof body === 'string' ? body : body?.msg || body?.message || ''
  return /invalid refresh|expired|revoked|session not found|mismatch/i.test(message)
}

let refreshPromise: Promise<boolean> | null = null

function refreshAccessToken(): Promise<boolean> {
  if (refreshPromise) return refreshPromise
  refreshPromise = (async () => {
    const refreshToken = refreshTokenStorage.get()
    if (!refreshToken) return false
    const refreshExpiresAt = tokenExpiryStorage.getRefreshExpiresAt()
    if (refreshExpiresAt > 0 && Math.floor(Date.now() / 1000) >= refreshExpiresAt) {
      clearAuthTokens()
      return false
    }
    try {
      const res = await rawRequest('POST', '/auth/refresh', {
        refreshToken,
        clientFingerprint: getClientFingerprint(),
      })
      const tokens = parseSessionTokens(res.data, res.statusCode)
      if (!tokens) {
        if (isInvalidRefreshResponse(res)) clearAuthTokens()
        return false
      }
      tokenStorage.set(tokens.token)
      saveAuthTokens({
        refreshToken: tokens.refreshToken ?? refreshToken,
        accessExpiresAt: tokens.accessExpiresAt,
        refreshExpiresAt: tokens.refreshExpiresAt,
      })
      return true
    } catch {
      return false
    } finally {
      refreshPromise = null
    }
  })()
  return refreshPromise
}

function isAuthEndpoint(url: string): boolean {
  return url.startsWith('/auth/') || url === '/user/login' || url === '/user/register'
}

function shouldRefreshBeforeRequest(): boolean {
  if (!tokenStorage.get() || !refreshTokenStorage.get()) return false
  const expiresAt = tokenExpiryStorage.getAccessExpiresAt()
  if (expiresAt <= 0) return false
  return Math.floor(Date.now() / 1000) >= expiresAt - 120
}

function isUnauthorizedError(err: unknown): boolean {
  const error = err as { statusCode?: number; code?: number } | null
  return error?.statusCode === 401 || error?.code === 401
}

async function sendOnce<T>(
  method: 'GET' | 'POST' | 'PUT',
  url: string,
  params?: unknown,
  config?: RequestConfig,
): Promise<T> {
  const res = await rawRequest(method, url, params, config)
  const body = res.data
  if (body && typeof body === 'object' && 'code' in body && typeof (body as { code?: unknown }).code === 'number') {
    const envelope = body as ApiResponse<unknown> & { message?: string; error?: string }
    if (envelope.code === 0) {
      return envelope.data as T
    }
    if (envelope.code === 401) {
      throw new ApiError('未登录或登录已过期', { code: envelope.code, statusCode: 401 })
    }
    const message = envelope.msg || envelope.message || envelope.error
    throw new ApiError(message || httpStatusMessages[envelope.code] || '请求失败', { code: envelope.code })
  }
  // lucky 网关返回裸 JSON + HTTP 状态码；2xx 直接作为 data。
  if (res.statusCode >= 200 && res.statusCode < 300) {
    return body as T
  }
  if (res.statusCode === 401) {
    throw new ApiError('未登录或登录已过期', { statusCode: 401 })
  }
  const raw = body as { message?: string; error?: string } | string | undefined
  const serverMessage = typeof raw === 'string' ? raw : raw?.message || raw?.error
  throw new ApiError(serverMessage || httpStatusMessages[res.statusCode] || `请求失败（${res.statusCode}）`, {
    statusCode: res.statusCode,
  })
}

// 核心请求：GET 参数进 query string，POST/PUT 进 body；信封解包（code===0 → data）
async function request<T>(
  method: 'GET' | 'POST' | 'PUT',
  url: string,
  params?: unknown,
  config?: RequestConfig,
): Promise<T> {
  const skipRefresh = isAuthEndpoint(url)
  if (!skipRefresh && shouldRefreshBeforeRequest()) {
    await refreshAccessToken()
  }
  const tokenUsed = tokenStorage.get()
  try {
    return await sendOnce<T>(method, url, params, config)
  } catch (err) {
    if (skipRefresh || !isUnauthorizedError(err)) throw err
    // Access Token 过期：用 Refresh Token 自动续期并重试一次原请求
    if (refreshTokenStorage.get()) {
      if (tokenStorage.get() === tokenUsed) {
        const refreshed = await refreshAccessToken()
        if (!refreshed) {
          if (!refreshTokenStorage.get()) clearAuthTokens()
          throw err
        }
      } else if (!tokenStorage.get()) {
        throw err
      }
      try {
        return await sendOnce<T>(method, url, params, config)
      } catch (retryErr) {
        if (isUnauthorizedError(retryErr)) clearAuthTokens()
        throw retryErr
      }
    }
    clearAuthTokens()
    throw err
  }
}

// 类型化便捷方法：业务代码只用 get/post/put（返回已解包的 data）
export function get<T>(url: string, params?: unknown, config?: RequestConfig): Promise<T> {
  return request<T>('GET', url, params, config)
}

export function post<T>(url: string, data?: unknown, config?: RequestConfig): Promise<T> {
  return request<T>('POST', url, data, config)
}

export function put<T>(url: string, data?: unknown, config?: RequestConfig): Promise<T> {
  return request<T>('PUT', url, data, config)
}

/** 接口地址拼接（用于 uni.uploadFile 等不经过 request 封装的调用） */
export function apiUrl(path: string): string {
  return BASE_URL + path
}

/** 图片/二维码等非 JSON 资源地址（H5 相对路径，小程序绝对地址） */
export function apiAssetUrl(path: string): string {
  return BASE_URL + path
}

/** 将接口返回的图片地址转为当前端可加载地址；COS/静态资源等绝对地址原样返回 */
export function resolveAssetUrl(raw?: string): string {
  const value = String(raw ?? '').trim()
  if (!value) return ''
  if (/^(https?:|data:|blob:|wxfile:|file:|\/static\/)/i.test(value)) return value
  const originMatch = /^(https?:\/\/[^/]+)/i.exec(BASE_URL)
  const origin = originMatch ? originMatch[1] : ''
  if (value.startsWith('/gacha/api/v1/')) {
    return origin ? origin + value : value
  }
  if (value.startsWith('/gacha/api/')) {
    return value
  }
  if (value.startsWith('/')) {
    return origin ? origin + value : value
  }
  return origin ? `${origin}/${value}` : `${BASE_URL.replace(/\/$/, '')}/${value}`
}
