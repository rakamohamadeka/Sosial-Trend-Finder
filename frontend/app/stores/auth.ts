import { defineStore } from 'pinia'
import type { Session, User } from '@supabase/supabase-js'

export const useAuthStore = defineStore('auth', () => {
  const { $supabase } = useNuxtApp()

  const session = ref<Session | null>(null)
  const ready = ref(false)

  const user = computed<User | null>(() => session.value?.user ?? null)
  const isAuthenticated = computed(() => !!session.value)

  async function init() {
    if (ready.value) return
    const { data } = await $supabase.auth.getSession()
    session.value = data.session
    $supabase.auth.onAuthStateChange((_event, s) => {
      session.value = s
    })
    ready.value = true
  }

  async function signIn(email: string, password: string) {
    const { error } = await $supabase.auth.signInWithPassword({ email, password })
    if (error) throw error
  }

  async function signUp(email: string, password: string) {
    const { data, error } = await $supabase.auth.signUp({ email, password })
    if (error) throw error
    return data
  }

  async function signOut() {
    await $supabase.auth.signOut()
  }

  // Selalu ambil token terbaru (otomatis di-refresh bila perlu).
  async function getAccessToken() {
    const { data } = await $supabase.auth.getSession()
    return data.session?.access_token ?? null
  }

  return { session, user, ready, isAuthenticated, init, signIn, signUp, signOut, getAccessToken }
})