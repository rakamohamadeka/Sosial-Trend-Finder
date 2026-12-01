<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui'

const auth = useAuthStore()
const route = useRoute()

const items: NavigationMenuItem[] = [
  { label: 'Dashboard', icon: 'i-lucide-layout-dashboard', to: '/' },
  { label: 'Pencarian', icon: 'i-lucide-search', to: '/search' },
  { label: 'Keyword', icon: 'i-lucide-tags', to: '/keywords' },
  { label: 'Riwayat', icon: 'i-lucide-history', to: '/history' },
]
const title = computed(() => items.find(item => item.to === route.path)?.label)

async function logout() {
  await auth.signOut()
  await navigateTo('/login')
}
</script>

<template>
  <UDashboardGroup>
    <UDashboardSidebar>
      <template #header>
        <span class="font-semibold">Social Trend Finder</span>
      </template>

      <UNavigationMenu :items="items" orientation="vertical" />

      <template #footer>
        <div class="w-full space-y-2">
          <p class="text-sm text-muted truncate">{{ auth.user?.email }}</p>
          <UButton color="neutral" variant="outline" icon="i-lucide-log-out" block @click="logout">Keluar</UButton>
        </div>
      </template>
    </UDashboardSidebar>

    <UDashboardPanel>
      <template #header>
        <UDashboardNavbar :title="title">
          <template #right>
            <UColorModeButton />
          </template>
        </UDashboardNavbar>
      </template>

      <template #body>
        <slot />
      </template>
    </UDashboardPanel>
  </UDashboardGroup>
</template>
