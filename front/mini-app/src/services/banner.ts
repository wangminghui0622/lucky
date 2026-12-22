import { get } from './api'

export interface HomeBannerItem {
  id: number
  position: number
  type: string
  name: string
  imageUrl: string
  targetPoolId?: number
}

export interface HomeBannersResponse {
  items: HomeBannerItem[]
  total: number
}

export function listBanners(): Promise<HomeBannersResponse> {
  return get('/banners')
}

export interface HomeQuickEntry {
  id: number
  key: string
  name: string
  icon: string
  iconUrl: string
  background: string
  action: string
  path: string
  sort: number
}

export interface HomeEntriesResponse {
  items: HomeQuickEntry[]
  total: number
}

export function listHomeEntries(): Promise<HomeEntriesResponse> {
  return get('/home/entries')
}
