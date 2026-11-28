<script setup lang="ts">
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.signIn(email.value, password.value)
    await navigateTo('/')
  } catch (e: any) {
    error.value = e?.message ?? 'Gagal masuk'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center p-4">
    <UCard class="w-full max-w-sm">
      <template #header>
        <h1 class="text-lg font-semibold">Masuk</h1>
      </template>

      <form class="space-y-4" @submit.prevent="submit">
        <UFormField label="Email">
          <UInput v-model="email" type="email" required class="w-full" />
        </UFormField>
        <UFormField label="Password">
          <UInput v-model="password" type="password" required class="w-full" />
        </UFormField>

        <UAlert v-if="error" color="error" variant="subtle" :title="error" />

        <UButton type="submit" block :loading="loading">Masuk</UButton>
      </form>

      <template #footer>
        <p class="text-sm">
          Belum punya akun?
          <NuxtLink to="/register" class="text-primary font-medium">Daftar</NuxtLink>
        </p>
      </template>
    </UCard>
  </div>
</template>