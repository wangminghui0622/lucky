export interface SystemWindowInfo {
  statusBarHeight?: number
  windowWidth?: number
  windowHeight?: number
  screenWidth?: number
  screenHeight?: number
}

export function getWindowInfoCompat(): SystemWindowInfo {
  // #ifdef MP-WEIXIN
  const wxApi = (globalThis as unknown as { wx?: { getWindowInfo?: () => SystemWindowInfo } }).wx
  if (wxApi && typeof wxApi.getWindowInfo === 'function') {
    try {
      return wxApi.getWindowInfo()
    } catch {
      // fall through to uni compatibility API
    }
  }
  // #endif
  try {
    return uni.getSystemInfoSync() as unknown as SystemWindowInfo
  } catch {
    return {}
  }
}
