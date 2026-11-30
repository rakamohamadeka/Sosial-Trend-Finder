const messages: Record<string, string> = {
  invalid_credentials: 'Email atau password salah.',
  email_not_confirmed: 'Email belum dikonfirmasi. Cek kotak masuk Anda.',
  user_already_exists: 'Email sudah terdaftar. Silakan masuk.',
  email_exists: 'Email sudah terdaftar. Silakan masuk.',
  email_address_invalid: 'Alamat email tidak dapat digunakan.',
  weak_password: 'Password terlalu lemah. Gunakan yang lebih panjang atau lebih rumit.',
  signup_disabled: 'Pendaftaran sedang ditutup.',
  over_request_rate_limit: 'Terlalu banyak percobaan. Coba lagi beberapa saat.',
  over_email_send_rate_limit: 'Terlalu banyak email terkirim. Coba lagi beberapa saat.',
}

export function authErrorMessage(e: unknown, fallback: string): string {
  const { code, name } = (e ?? {}) as { code?: string, name?: string }
  // Gagal jaringan tidak punya code.
  if (name === 'AuthRetryableFetchError') return 'Tidak bisa terhubung ke server. Periksa koneksi Anda.'
  return messages[code ?? ''] ?? fallback
}

// `confirm` hanya diisi di form register; login tidak memeriksa panjang password.
export function validateCredentials(state: { email: string, password: string, confirm?: string }) {
  const errors: { name: string, message: string }[] = []
  const register = state.confirm !== undefined

  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(state.email.trim())) {
    errors.push({ name: 'email', message: 'Masukkan alamat email yang valid.' })
  }
  if (!state.password) {
    errors.push({ name: 'password', message: 'Password wajib diisi.' })
  } else if (register && state.password.length < 6) {
    errors.push({ name: 'password', message: 'Password minimal 6 karakter.' })
  }
  if (register && state.confirm !== state.password) {
    errors.push({ name: 'confirm', message: 'Konfirmasi password tidak sama.' })
  }
  return errors
}
