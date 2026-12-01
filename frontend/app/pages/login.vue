<script setup lang="ts">
definePageMeta({ layout: false })

const auth = useAuthStore()

const state = reactive({ email: '', password: '' })
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.signIn(state.email.trim(), state.password)
    await navigateTo('/')
  } catch (e) {
    error.value = authErrorMessage(e, 'Gagal masuk. Coba lagi.')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center p-4">
    <UColorModeButton class="fixed top-4 right-4" />
    <UCard class="w-full max-w-sm">
      <template #header>
        <h1 class="text-lg font-semibold">Masuk</h1>
      </template>

      <UForm :state="state" :validate="validateCredentials" novalidate class="space-y-4" @submit="submit">
        <UFormField label="Email" name="email">
          <UInput v-model="state.email" type="email" autocomplete="email" class="w-full" />
        </UFormField>
        <UFormField label="Password" name="password">
          <UInput v-model="state.password" type="password" autocomplete="current-password" class="w-full" />
        </UFormField>

        <UAlert v-if="error" color="error" variant="subtle" :title="error" />

        <UButton type="submit" block :loading="loading">Masuk</UButton>
      </UForm>

      <template #footer>
        <p class="text-sm">
          Belum punya akun?
          <NuxtLink to="/register" class="text-primary font-medium">Daftar</NuxtLink>
        </p>
      </template>
    </UCard>
  </div>
</template>
