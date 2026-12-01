<script setup lang="ts">
import type { Search } from '~/utils/search'

const { api } = useApi()
const route = useRoute()
const router = useRouter()

const state = reactive({ term: '', platform: 'youtube', time_range: 'default' })
const submitting = ref(false)
const submitError = ref('')

const jobId = computed(() => typeof route.query.job === 'string' ? route.query.job : '')
const search = ref<Search | null>(null)
const loading = ref(false)
const statusError = ref('')
let latest = 0

function validate(s: typeof state) {
  const length = [...s.term.trim().replace(/\s+/g, ' ')].length
  return length >= 1 && length <= 100 ? [] : [{ name: 'term', message: 'Keyword harus 1 sampai 100 karakter.' }]
}

async function loadStatus() {
  const request = ++latest
  statusError.value = ''
  if (search.value?.job_id !== jobId.value) search.value = null
  if (!jobId.value) return
  loading.value = true
  try {
    const res = await api<{ data: Search }>(`/search/${encodeURIComponent(jobId.value)}`)
    if (request === latest) search.value = res.data
  } catch (e) {
    if (request === latest) statusError.value = apiErrorMessage(e)
  } finally {
    if (request === latest) loading.value = false
  }
}

async function submit() {
  submitError.value = ''
  submitting.value = true
  try {
    const { data } = await api<{ data: { job_id: string } }>('/search', { method: 'POST', body: { ...state } })
    // job_id yang sama (pencarian ganda) tidak mengubah URL, jadi muat langsung.
    if (data.job_id === jobId.value) await loadStatus()
    else await router.replace({ query: { job: data.job_id } })
  } catch (e) {
    submitError.value = apiErrorMessage(e)
  } finally {
    submitting.value = false
  }
}

watch(jobId, loadStatus, { immediate: true })
</script>

<template>
  <div class="max-w-xl space-y-4">
    <UCard>
      <UForm :state="state" :validate="validate" class="space-y-4" @submit="submit">
        <UFormField label="Keyword" name="term">
          <UInput v-model="state.term" placeholder="mis. kopi susu" class="w-full" />
        </UFormField>
        <UFormField label="Platform" name="platform">
          <USelect v-model="state.platform" :items="platformItems" class="w-full" />
        </UFormField>
        <UFormField label="Rentang waktu" name="time_range">
          <USelect v-model="state.time_range" :items="timeRangeItems" class="w-full" />
        </UFormField>

        <UAlert v-if="submitError" color="error" variant="subtle" :title="submitError" />

        <UButton type="submit" icon="i-lucide-search" :loading="submitting">Cari</UButton>
      </UForm>
    </UCard>

    <UCard v-if="jobId">
      <template #header>Status pencarian</template>

      <UAlert v-if="statusError" color="error" variant="subtle" :title="statusError" class="mb-4" />
      <div v-if="loading && !search" class="space-y-2" role="status" aria-label="Memuat">
        <USkeleton v-for="n in 5" :key="n" class="h-6 w-full" />
      </div>
      <dl v-if="search" class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2" aria-live="polite">
        <dt class="text-muted">Keyword</dt>
        <dd class="break-all">{{ search.term }}</dd>
        <dt class="text-muted">Platform</dt>
        <dd>{{ itemLabel(platformItems, search.platform) }}</dd>
        <dt class="text-muted">Rentang</dt>
        <dd>{{ itemLabel(timeRangeItems, search.time_range) }}</dd>
        <dt class="text-muted">Dibuat</dt>
        <dd>{{ formatDate(search.created_at) }}</dd>
        <dt class="text-muted">Status</dt>
        <dd>
          <UBadge :color="statusBadge(search.status).color" variant="subtle">{{ statusBadge(search.status).label }}</UBadge>
        </dd>
      </dl>

      <UButton class="mt-4" color="neutral" variant="outline" icon="i-lucide-refresh-cw" :loading="loading" @click="loadStatus">
        Perbarui status
      </UButton>
    </UCard>
  </div>
</template>
