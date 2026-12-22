import type { MemoryMatchFaceItem, MemoryMatchFacePreset } from '@/services/types'

export interface LocalFacePreset extends MemoryMatchFacePreset {
  local: true
  createdAt: number
}

const PRESETS_KEY = 'mm_face_presets_v1'
const SELECTION_PREFIX = 'mm_face_selection_v1:'
const LOCAL_ID_BASE = 900001

function safeGet(key: string): string {
  try {
    return String(uni.getStorageSync(key) ?? '')
  } catch {
    return ''
  }
}

function safeSet(key: string, value: string): void {
  try {
    uni.setStorageSync(key, value)
  } catch {
    // storage unavailable
  }
}

function normalizeFaces(raw: unknown): MemoryMatchFaceItem[] | null {
  if (!Array.isArray(raw) || raw.length !== 9) return null
  const faces: MemoryMatchFaceItem[] = []
  for (let i = 0; i < raw.length; i += 1) {
    const row = raw[i] as Record<string, unknown> | null
    const imageUrl = typeof row?.imageUrl === 'string' ? row.imageUrl.trim() : ''
    if (!imageUrl) return null
    faces.push({
      patternId: i + 1,
      name: typeof row?.name === 'string' && row.name.trim() ? row.name.trim() : `图案 ${i + 1}`,
      imageUrl,
    })
  }
  return faces
}

export function loadLocalFacePresets(): LocalFacePreset[] {
  const raw = safeGet(PRESETS_KEY)
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!Array.isArray(parsed)) return []
    const result: LocalFacePreset[] = []
    for (const item of parsed) {
      if (!item || typeof item !== 'object') continue
      const row = item as Record<string, unknown>
      const presetId = Number(row.presetId)
      const name = typeof row.name === 'string' ? row.name.trim() : ''
      const faces = normalizeFaces(row.faces)
      if (!Number.isFinite(presetId) || presetId < LOCAL_ID_BASE || !name || !faces) continue
      result.push({
        presetId,
        name,
        faces,
        local: true,
        createdAt: Number(row.createdAt) || 0,
      })
    }
    return result.sort((a, b) => a.createdAt - b.createdAt)
  } catch {
    return []
  }
}

export function saveLocalFacePresets(presets: LocalFacePreset[]): void {
  safeSet(PRESETS_KEY, JSON.stringify(presets))
}

export function addLocalFacePreset(name: string, imageUrls: string[]): LocalFacePreset {
  const presets = loadLocalFacePresets()
  const maxId = presets.reduce((max, item) => Math.max(max, item.presetId), LOCAL_ID_BASE - 1)
  const preset: LocalFacePreset = {
    presetId: maxId + 1,
    name: name.trim(),
    faces: imageUrls.slice(0, 9).map((imageUrl, index) => ({
      patternId: index + 1,
      name: `图案 ${index + 1}`,
      imageUrl,
    })),
    local: true,
    createdAt: Date.now(),
  }
  presets.push(preset)
  saveLocalFacePresets(presets)
  return preset
}

export function deleteLocalFacePreset(presetId: number): void {
  saveLocalFacePresets(loadLocalFacePresets().filter((item) => item.presetId !== presetId))
}

export function getSelectedFacePresetId(configId: number): number {
  const value = Number(safeGet(`${SELECTION_PREFIX}${configId}`))
  return Number.isFinite(value) && value > 0 ? value : 0
}

export function setSelectedFacePresetId(configId: number, presetId: number): void {
  safeSet(`${SELECTION_PREFIX}${configId}`, String(presetId))
}
