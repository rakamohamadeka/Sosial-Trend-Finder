<script setup lang="ts">
const { api } = useApi()

const me = ref<unknown>(null)
const error = ref('')
const loading = ref(false)

async function loadMe() {
  error.value = ''
  loading.value = true
  try {
    me.value = await api('/me')
  } catch (e) {
    error.value = apiErrorMessage(e)
  } finally {
    loading.value = false
  }
}

onMounted(loadMe)
</script>

<template>
  <div class="max-w-xl space-y-4">
    <UCard>
      <template #header>Respons GET /api/v1/me</template>
      <p v-if="loading">Memuat...</p>
      <UAlert v-else-if="error" color="error" variant="subtle" :title="error" />
      <pre v-else class="text-sm overflow-x-auto">{{ me }}</pre>
    </UCard>

    <UButton :loading="loading" @click="loadMe">Muat ulang</UButton>
  </div>
</template>