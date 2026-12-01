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

      <p v-if="loading">Memuat...</p>
      <UAlert v-else-if="error" color="error" variant="subtle" :title="error" />
      <p v-else-if="!keywords.length" class="text-muted">Belum ada keyword.</p>
      <ul v-else class="divide-y divide-default">
        <li v-for="keyword in keywords" :key="keyword.id" class="flex justify-between gap-4 py-2">
          <span class="break-all">{{ keyword.term }}</span>
          <span class="text-sm text-muted shrink-0">{{ formatDate(keyword.created_at) }}</span>
        </li>
      </ul>
    </UCard>

    <div class="flex gap-2">
      <UButton to="/search" icon="i-lucide-search">Cari keyword</UButton>
      <UButton v-if="error" color="neutral" variant="outline" @click="load">Coba lagi</UButton>
    </div>
  </div>
</template>
