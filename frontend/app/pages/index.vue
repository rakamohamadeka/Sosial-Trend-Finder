<script setup lang="ts">
import type { Keyword } from '~/utils/search'

const { api } = useApi()

const keywords = ref<Keyword[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    keywords.value = (await api<{ data: Keyword[] }>('/keywords', { query: { limit: 5 } })).data
  } catch (e) {
    error.value = apiErrorMessage(e)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="max-w-xl space-y-4">
    <UCard>
      <template #header>Keyword terbaru</template>

      <div v-if="loading" class="space-y-2" role="status" aria-label="Memuat">
        <USkeleton v-for="n in 5" :key="n" class="h-6 w-full" />
      </div>
      <UAlert v-else-if="error" color="error" variant="subtle" :title="error" :actions="[{ label: 'Coba lagi', onClick: load }]" />
      <UEmpty v-else-if="!keywords.length" icon="i-lucide-tags" title="Belum ada keyword." description="Keyword muncul di sini setelah Anda mencarinya." />
      <ul v-else class="divide-y divide-default">
        <li v-for="keyword in keywords" :key="keyword.id" class="flex justify-between gap-4 py-2">
          <span class="break-all">{{ keyword.term }}</span>
          <span class="text-sm text-muted shrink-0">{{ formatDate(keyword.created_at) }}</span>
        </li>
      </ul>
    </UCard>

    <UButton to="/search" icon="i-lucide-search">Cari keyword</UButton>
  </div>
</template>
