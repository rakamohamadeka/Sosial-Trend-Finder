<script setup lang="ts">
const auth = useAuthStore()
const { api } = useApi()

const me = ref<unknown>(null)
const error = ref('')
const loading = ref(false)

async function loadMe() {
  error.value = ''
  loading.value = true
  try {
    me.value = await api('/me')
  } catch (e: any) {
    error.value = e?.statusMessage ?? e?.message ?? 'Gagal memanggil API'
  } finally {
    loading.value = false
  }
}

async function logout() {
  await auth.signOut()
  await navigateTo('/login')
}

onMounted(loadMe)
</script>

<template>
  <div class="max-w-xl mx-auto p-6 space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-semibold">Social Trend Finder</h1>
      <UButton color="neutral" variant="outline" @click="logout">Keluar</UButton>
    </div>

    <UCard>
      <template #header>Respons GET /api/v1/me</template>
      <p v-if="loading">Memuat...</p>
      <UAlert v-else-if="error" color="error" variant="subtle" :title="error" />
      <pre v-else class="text-sm overflow-x-auto">{{ me }}</pre>
    </UCard>

    <UButton :loading="loading" @click="loadMe">Muat ulang</UButton>
  </div>
</template>