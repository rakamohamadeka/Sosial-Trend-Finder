export function useApi() {
  const auth = useAuthStore()
  const toast = useToast()

  async function api<T>(path: string, opts: Record<string, any> = {}): Promise<T> {
    const token = await auth.getAccessToken()

    try {
      return await $fetch<T>(`/api/v1${path}`, {
        ...opts,
        headers: {
          ...(opts.headers ?? {}),
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
      })
    } catch (e: any) {
      const expired = e?.statusCode === 401
      const title = expired ? 'Sesi berakhir, silakan masuk lagi.' : apiErrorMessage(e)
      // id = pesan, agar beberapa request yang gagal bersamaan tidak menumpuk toast.
      toast.add({ id: title, title, color: 'error' })
      // Pengalihan ke /login ditangani store lewat event SIGNED_OUT.
      if (expired) await auth.signOut()
      throw e
    }
  }

  return { api }
}
