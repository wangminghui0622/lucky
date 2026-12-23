import { ApiError, apiUrl, get, post, put } from './api'
import { getClientFingerprint, tokenStorage } from '@/utils/storage'
import type {
  AuthResponse,
  LoginRequest,
  PhoneCodeRequest,
  PhoneCodeResponse,
  PhoneLoginRequest,
  BindInviteResult,
  InviteInfo,
  InviteRecordsResponse,
  RechargeResponse,
  RegisterRequest,
  UserProfile,
  WeChatLoginRequest,
} from './types'

// 用户域服务：直接使用 lucky 网关的 /user/*。

interface ApiProfile {
  userId: number
  publicUserId?: string
  username: string
  nickname: string
  avatarUrl?: string
  balanceFen: number
}

interface ApiBalance {
  balanceFen: number
}

function yuan(fen: number): string {
  return (fen / 100).toFixed(2)
}

function mapProfile(profile: ApiProfile): UserProfile {
  return {
    userId: profile.userId,
    publicUserId: profile.publicUserId,
    username: profile.username,
    nickname: profile.nickname,
    avatarUrl: profile.avatarUrl || '',
    balance: yuan(profile.balanceFen),
  }
}

/** 用户注册（公开） */
export function register(data: RegisterRequest): Promise<{ userId: number; publicUserId?: string }> {
  return post<{ userId: number; publicUserId?: string }>('/user/register', data)
}

/** 用户登录（公开），返回 token 与 userId */
export function login(data: LoginRequest): Promise<AuthResponse> {
  return post<AuthResponse>('/user/login', data)
}

/** 手机号登录验证码（公开，M15a） */
export function requestPhoneCode(data: PhoneCodeRequest): Promise<PhoneCodeResponse> {
  return post<PhoneCodeResponse>('/auth/phone/code', data)
}

/** 手机号验证码登录（公开，M15a） */
export function phoneLogin(data: PhoneLoginRequest): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/phone/login', {
    ...data,
    clientFingerprint: data.clientFingerprint || getClientFingerprint(),
  })
}

/** 微信登录（公开，M15a；生产由小程序/App 取 code，web 调试用） */
export function wechatLogin(data: WeChatLoginRequest): Promise<AuthResponse> {
  return post<AuthResponse>('/auth/wechat/login', {
    ...data,
    clientFingerprint: data.clientFingerprint || getClientFingerprint(),
  })
}

/** 当前用户信息（含余额） */
export function getProfile(): Promise<UserProfile> {
  return get<ApiProfile>('/user/profile').then(mapProfile)
}

/** 修改昵称 */
export function updateNickname(nickname: string): Promise<UserProfile> {
  return put<ApiProfile>('/user/profile', { nickname }).then(mapProfile)
}

function parseUploadProfile(statusCode: number, raw: unknown): UserProfile {
  let body: unknown = raw
  if (typeof raw === 'string') {
    try {
      body = JSON.parse(raw)
    } catch {
      body = raw
    }
  }
  if (statusCode === 401) {
    throw new ApiError('未登录或登录已过期', { statusCode: 401 })
  }
  if (body && typeof body === 'object' && 'code' in body && typeof (body as { code?: unknown }).code === 'number') {
    const envelope = body as { code: number; msg?: string; message?: string; data?: ApiProfile }
    if (envelope.code === 0 && envelope.data) {
      return mapProfile(envelope.data)
    }
    if (envelope.code === 401) {
      throw new ApiError('未登录或登录已过期', { code: 401, statusCode: 401 })
    }
    throw new ApiError(envelope.msg || envelope.message || '头像上传失败', { code: envelope.code })
  }
  if (statusCode < 200 || statusCode >= 300) {
    const message =
      body && typeof body === 'object'
        ? (body as { msg?: string; message?: string; error?: string }).msg ||
          (body as { message?: string }).message ||
          (body as { error?: string }).error ||
          ''
        : ''
    throw new ApiError(message || '头像上传失败', { statusCode })
  }
  return mapProfile(body as ApiProfile)
}

/** 上传头像并更新资料 */
export function uploadAvatar(filePath: string): Promise<UserProfile> {
  return new Promise<UserProfile>((resolve, reject) => {
    const token = tokenStorage.get()
    uni.uploadFile({
      url: apiUrl('/user/avatar'),
      filePath,
      name: 'file',
      header: token ? { Authorization: `Bearer ${token}` } : {},
      success: (res) => {
        try {
          resolve(parseUploadProfile(res.statusCode, res.data))
        } catch (err) {
          reject(err)
        }
      },
      fail: () => {
        reject(new ApiError('网络异常，请检查网络连接', { network: true }))
      },
    })
  })
}

/** 查询余额 */
export function getBalance(): Promise<string> {
  return get<ApiBalance>('/user/balance').then((r) => yuan(r.balanceFen))
}

/** 充值（mock，直接加款）；金额从元转分提交 */
export function recharge(amount: string, idempotencyKey: string): Promise<RechargeResponse> {
  return post<ApiBalance>('/user/recharge', { amountFen: Math.round(Number(amount) * 100) }, {
    headers: { 'Idempotency-Key': idempotencyKey },
  }).then((res) => ({ balance: yuan(res.balanceFen) }))
}

export interface RechargePaymentOrder {
  orderId: string
  orderNo: string
  amountFen: number
  status: string
  paid: boolean
  paymentMethod?: string
  payUrl?: string
  payParams?: string
  balanceFen?: number
}

/** 创建支付宝充值订单并获取支付链接 */
export function createRechargeOrder(amount: string, idempotencyKey: string): Promise<RechargePaymentOrder> {
  return post<RechargePaymentOrder>(
    '/user/recharge/orders',
    { amountFen: Math.round(Number(amount) * 100) },
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
}

/** 查询充值订单支付状态（支付成功后自动完成钱包入账） */
export function getRechargeOrder(orderNo: string): Promise<RechargePaymentOrder> {
  return get<RechargePaymentOrder>(`/user/recharge/orders/${encodeURIComponent(orderNo)}`)
}

// ── 邀请关系 ──
/** 我的邀请码/邀请统计 */
export function getInviteInfo(): Promise<InviteInfo> {
  return get<InviteInfo>('/user/invite')
}

/** 绑定邀请码（登录后调用；被邀请人只能绑定一次） */
export function bindInviteCode(code: string): Promise<BindInviteResult> {
  return post<BindInviteResult>('/user/invite/bind', { code })
}

/** 我的邀请记录 */
export function listInviteRecords(): Promise<InviteRecordsResponse> {
  return get<InviteRecordsResponse>('/user/invite/records')
}

export interface AfterSaleLimits {
  refundLimitFen: number
  refundLimitCount: number
  effectiveLimitFen: number
  effectiveLimitCount: number
  usedAmountFen: number
  usedCount: number
  remainingAmountFen: number
  remainingCount: number
}

export interface AfterSaleRequest {
  requestId: string
  orderNo: string
  amountFen: number
  status: number
  statusText: string
  source: string
  applyReason: string
  autoApproved: boolean
  autoApproveAtUnixMillis: number
  auditRemark: string
  errorMessage: string
  createdAt: number
  updatedAt: number
}

export interface AfterSaleOrder {
  orderNo: string
  amountFen: number
  currency: string
  status: number
  statusText: string
  paidAtUnixMillis: number
  createdAtUnixMillis: number
  canApply: boolean
  request?: AfterSaleRequest
}

export interface AfterSaleOverview {
  limits: AfterSaleLimits
  orders: AfterSaleOrder[]
  requests: AfterSaleRequest[]
}

export function getAfterSaleOverview(): Promise<AfterSaleOverview> {
  return get<AfterSaleOverview>('/user/after-sales')
}

export function createAfterSaleRequest(orderNo: string, reason: string): Promise<AfterSaleRequest> {
  return post<AfterSaleRequest>('/user/after-sales', { orderNo, reason })
}
