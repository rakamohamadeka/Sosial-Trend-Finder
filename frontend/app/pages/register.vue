<script setup lang="ts">
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')
const info = ref('')

async function submit() {
  error.value = ''
  info.value = ''
  loading.value = true
  try {
    const data = await auth.signUp(email.value, password.value)
    if (data.session) {
      await navigateTo('/')
    } else {
      info.value = 'Pendaftaran berhasil. Cek email Anda untuk konfirmasi.'
    }
  } catch (e: any) {
    error.value = e?.message ?? 'Gagal mendaftar'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center p-4">
    <UCard class="w-full max-w-sm">
      <template #header>
        <h1 class="text-lg font-semibold">Daftar</h1>
      </template>

      <form class="space-y-4" @submit.prevent="submit">
        <UFormField label="Email">
          <UInput v-model="email" type="email" required class="w-full" />
        </UFormField>
        <UFormField label="Password" hint="Minimal 6 karakter">
          <UInput v-model="password" type="password" required minlength="6" class="w-full" />
        </UFormField>

        <UAlert v-if="error" color="error" variant="subtle" :title="error" />
        <UAlert v-if="info" color="success" variant="subtle" :title="info" />

        <UButton type="submit" block :loading="loading">Daftar</UButton>
      </form>

      <template #footer>
        <p class="text-sm">
          Sudah punya akun?
          <NuxtLink to="/login" class="text-primary font-medium">Masuk</NuxtLink>
        </p>
      </template>
    </UCard>
  </div>
</template>