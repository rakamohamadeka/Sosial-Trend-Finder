<script setup lang="ts">
definePageMeta({ layout: false })

const auth = useAuthStore()

const state = reactive({ email: '', password: '', confirm: '' })
const loading = ref(false)
const error = ref('')
const info = ref('')

async function submit() {
  error.value = ''
  info.value = ''
  loading.value = true
  try {
    const data = await auth.signUp(state.email.trim(), state.password)
    if (data.session) {
      await navigateTo('/')
    } else {
      info.value = 'Pendaftaran berhasil. Cek email Anda untuk konfirmasi.'
    }
  } catch (e) {
    error.value = authErrorMessage(e, 'Gagal mendaftar. Coba lagi.')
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
        <h1 class="text-lg font-semibold">Daftar</h1>
      </template>

      <UForm :state="state" :validate="validateCredentials" novalidate class="space-y-4" @submit="submit">
        <UFormField label="Email" name="email">
          <UInput v-model="state.email" type="email" autocomplete="email" class="w-full" />
        </UFormField>
        <UFormField label="Password" name="password" hint="Minimal 6 karakter">
          <UInput v-model="state.password" type="password" autocomplete="new-password" class="w-full" />
        </UFormField>
        <UFormField label="Konfirmasi password" name="confirm">
          <UInput v-model="state.confirm" type="password" autocomplete="new-password" class="w-full" />
        </UFormField>

        <UAlert v-if="error" color="error" variant="subtle" :title="error" />
        <UAlert v-if="info" color="success" variant="subtle" :title="info" />

        <UButton type="submit" block :loading="loading">Daftar</UButton>
      </UForm>

      <template #footer>
        <p class="text-sm">
          Sudah punya akun?
          <NuxtLink to="/login" class="text-primary font-medium">Masuk</NuxtLink>
        </p>
      </template>
    </UCard>
  </div>
</template>
