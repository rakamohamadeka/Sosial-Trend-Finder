// Backend mengirim {"error":{"code","message"}}; pesan 4xx-nya aman ditampilkan.
export function apiErrorMessage(e: unknown): string {
  const { statusCode, data } = (e ?? {}) as { statusCode?: number, data?: { error?: { message?: string } } }
  if (!statusCode) return 'Tidak bisa terhubung ke server. Periksa koneksi Anda.'
  const message = statusCode < 500 ? data?.error?.message : undefined
  return message ?? 'Terjadi kesalahan di server. Coba lagi nanti.'
}
