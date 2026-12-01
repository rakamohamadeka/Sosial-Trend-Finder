// Daftar berhalaman; nomor halaman disimpan di ?page= agar bertahan saat refresh.
export function usePagedList<T>(path: string, limit = 20) {
  const { api } = useApi()
  const route = useRoute()
  const router = useRouter()

  const page = computed({
    get: () => Math.max(1, Math.trunc(Number(route.query.page)) || 1),
    set: value => router.push({ query: { ...route.query, page: value } }),
  })

  const items = shallowRef<T[]>([])
  const total = ref(0)
  const loading = ref(false)
  const error = ref('')
  let latest = 0

  async function load() {
    const request = ++latest
    loading.value = true
    error.value = ''
    try {
      const res = await api<{ data: T[], meta: { total: number } }>(path, { query: { page: page.value, limit } })
      // Abaikan balasan lama bila halaman sudah berganti.
      if (request !== latest) return
      // ?page= melewati halaman terakhir: pindah ke sana, jangan tampilkan daftar kosong.
      const last = Math.ceil(res.meta.total / limit)
      if (last && page.value > last) {
        await router.replace({ query: { ...route.query, page: last } })
        return
      }
      items.value = res.data
      total.value = res.meta.total
    } catch (e) {
      if (request !== latest) return
      items.value = []
      error.value = apiErrorMessage(e)
    } finally {
      if (request === latest) loading.value = false
    }
  }

  watch(page, load, { immediate: true })

  return { items, total, page, limit, loading, error, load }
}
