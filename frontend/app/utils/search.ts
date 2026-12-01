export interface Keyword {
  id: string
  term: string
  region: string
  created_at: string
}

// job_id dan status kosong bila job-nya sudah dihapus.
export interface Search {
  job_id: string
  status: string
  keyword_id: string
  term: string
  platform: string
  time_range: string
  created_at: string
}

// Nilai harus sama dengan validasi POST /search di backend.
export const platformItems = [
  { label: 'YouTube', value: 'youtube' },
  { label: 'Wikipedia', value: 'wikipedia' },
]

export const timeRangeItems = [
  { label: 'Bawaan', value: 'default' },
  { label: '7 hari', value: '7d' },
  { label: '30 hari', value: '30d' },
  { label: '90 hari', value: '90d' },
]

export function itemLabel(items: { label: string, value: string }[], value: string) {
  return items.find(item => item.value === value)?.label ?? value
}

const statuses = {
  pending: { label: 'Menunggu', color: 'warning' },
  running: { label: 'Diproses', color: 'info' },
  done: { label: 'Selesai', color: 'success' },
  failed: { label: 'Gagal', color: 'error' },
} as const

export function statusBadge(status: string) {
  return statuses[status as keyof typeof statuses] ?? { label: '-', color: 'neutral' as const }
}

export function formatDate(value: string) {
  return new Date(value).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' })
}
