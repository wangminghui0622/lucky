import { http } from '@/utils/request'

export type IntLike = number | string

export interface GameSessionItem {
  id: IntLike
  mode: string
  requestId: string
  userId: IntLike
  poolId: IntLike
  state: IntLike
  stateBlob: string
  version: IntLike
  createdAt: IntLike
  updatedAt: IntLike
  stuck: boolean
}

export interface ListGameSessionsResp {
  list?: GameSessionItem[]
  total?: IntLike
}

export interface GameSessionTransitionItem {
  id: IntLike
  mode: string
  sessionId: IntLike
  requestId: string
  fromState: IntLike
  toState: IntLike
  event: string
  actor: string
  createdAt: IntLike
}

export interface ListGameSessionTransitionsResp {
  list?: GameSessionTransitionItem[]
}

export interface ResolveGameSessionResp {
  session?: GameSessionItem
  changed?: boolean
}

export interface GameModeState {
  state: IntLike
  nameZh: string
  nameEn: string
}

export interface GameModeInfo {
  code: string
  nameZh: string
  nameEn: string
  initialState: IntLike
  terminalStates?: IntLike[]
  states?: GameModeState[]
}

export interface ListGameModesResp {
  list?: GameModeInfo[]
}

export interface ListGameSessionsParams {
  page: number
  pageSize: number
  mode?: string
  state?: number
  requestId?: string
  userId?: number
  poolId?: number
  stuckOnly?: boolean
  stuckMinutes?: number
}

export const gameSessionClient = {
  Modes(): Promise<ListGameModesResp> {
    return http.get('/console/v2/api/gacha/session-modes')
  },
  List(params: ListGameSessionsParams): Promise<ListGameSessionsResp> {
    return http.get('/console/v2/api/gacha/sessions', { params })
  },
  Transitions(sessionId: IntLike, params: { mode?: string; limit?: number } = {}): Promise<ListGameSessionTransitionsResp> {
    return http.get(`/console/v2/api/gacha/sessions/${encodeURIComponent(String(sessionId))}/transitions`, { params })
  },
  Resolve(sessionId: IntLike, action: 'release_unpaid' | 'skip_match'): Promise<ResolveGameSessionResp> {
    return http.post(`/console/v2/api/gacha/sessions/${encodeURIComponent(String(sessionId))}/actions`, { action })
  },
  Resync(sessionId: IntLike): Promise<ResolveGameSessionResp> {
    return http.post(`/console/v2/api/gacha/sessions/${encodeURIComponent(String(sessionId))}/resync`, {})
  },
}
