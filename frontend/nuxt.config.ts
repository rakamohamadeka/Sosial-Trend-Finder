// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },

  // Aplikasi di balik login, jadi tidak perlu SSR. Sesi Supabase
  // disimpan di browser. Server Nitro tetap aktif untuk proxy.
  ssr: false,

  modules: ['@nuxt/ui', '@pinia/nuxt'],
  css: ['~/assets/css/main.css'],

  // Default untuk ssr:false adalah API Iconify; pakai paket ikon lokal lewat Nitro.
  icon: { provider: 'server' },

  runtimeConfig: {
    // Privat: hanya terbaca di server Nuxt, tidak dikirim ke browser.
    apiBase: '',
    public: {
      supabaseUrl: '',
      supabasePublishableKey: '',
    },
  },
})