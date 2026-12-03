// 幂等键生成：mp-weixin 无 crypto.randomUUID，本地随机 v4 兜底（幂等只需碰撞概率可忽略）
export function randomUUID(): string {
  // #ifdef H5
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  // #endif
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}

/** 生成 32 字节开奖种子（64 位十六进制），同一次购买重试必须复用。 */
export function randomSeedHex(): string {
  const bytes = new Uint8Array(32)
  // #ifdef H5
  if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
    crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i += 1) bytes[i] = (Math.random() * 256) | 0
  }
  // #endif
  // #ifndef H5
  for (let i = 0; i < bytes.length; i += 1) bytes[i] = (Math.random() * 256) | 0
  // #endif
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}
