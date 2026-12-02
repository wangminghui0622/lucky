import { http } from '@/utils/request'

export interface WalletResetUser {
  userId?: string
  nickname?: string
  avatar?: string
  balanceFen?: number
}

export interface WalletResetTask {
  enabled?: boolean
  resetAmountFen?: number
  users?: WalletResetUser[]
}

export function getWalletResetTask(): Promise<WalletResetTask> {
  return http.get('/console/v2/api/wallet-reset')
}

export function updateWalletResetConfig(payload: { enabled: boolean; resetAmountFen: number }): Promise<WalletResetTask> {
  return http.put('/console/v2/api/wallet-reset/config', payload)
}

export function addWalletResetUsers(userIds: string): Promise<WalletResetTask> {
  return http.post('/console/v2/api/wallet-reset/users', { userIds })
}

export function removeWalletResetUser(userId: string): Promise<WalletResetTask> {
  return http.delete(`/console/v2/api/wallet-reset/users/${encodeURIComponent(userId)}`)
}
