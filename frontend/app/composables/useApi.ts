export function useApi() {
  const auth = useAuthStore()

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
      if (e?.statusCode === 401 || e?.response?.status === 401) {
        await auth.signOut()
        await navigateTo('/login')
      }
      throw e
    }
  }

  return { api }
}