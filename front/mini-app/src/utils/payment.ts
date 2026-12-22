export interface PaymentInfoLike {
  method?: string
  provider?: string
  payUrl?: string
  payParams?: string
  expireAt?: number
}

export interface PaymentLaunchOptions {
  onSuccess?: () => void
  onFail?: () => void
  copiedText?: string
}

/**
 * 拉起外部支付：
 * - 微信小程序且返回了 payParams 时调用 wx.requestPayment
 * - 否则打开/复制支付链接（H5 新窗口打开，小程序复制链接）
 */
export function launchExternalPayment(payment: PaymentInfoLike | null | undefined, options: PaymentLaunchOptions = {}): boolean {
  if (!payment) return false
  const method = String(payment.method || payment.provider || '').toUpperCase()
  // #ifdef MP-WEIXIN
  if (method.includes('WECHAT') && payment.payParams) {
    try {
      const p = JSON.parse(payment.payParams) as Record<string, string>
      if (p.timeStamp && p.nonceStr && p.package && p.paySign) {
        uni.requestPayment({
          provider: 'wxpay',
          timeStamp: p.timeStamp,
          nonceStr: p.nonceStr,
          package: p.package,
          signType: p.signType || 'RSA',
          paySign: p.paySign,
          success: () => options.onSuccess?.(),
          fail: () => {
            options.onFail?.()
            uni.showToast({ title: '支付未完成，可稍后重试', icon: 'none' })
          },
        } as any)
        return true
      }
    } catch {
      // payParams 非法时降级到 payUrl
    }
  }
  // #endif
  if (!payment.payUrl) return false
  // #ifdef H5
  window.open(payment.payUrl, '_blank')
  // #endif
  // #ifndef H5
  uni.setClipboardData({
    data: payment.payUrl,
    success: () => uni.showToast({ title: options.copiedText || '支付链接已复制', icon: 'none' }),
  })
  // #endif
  return true
}
