<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { Search } from '~/utils/search'

const { items, total, page, limit, loading, error, load } = usePagedList<Search>('/history')

const columns: TableColumn<Search>[] = [
  { accessorKey: 'term', header: 'Keyword' },
  { accessorKey: 'platform', header: 'Platform' },
  { accessorKey: 'time_range', header: 'Rentang' },
  { accessorKey: 'status', header: 'Status' },
  { accessorKey: 'created_at', header: 'Waktu' },
]
</script>

<template>
  <div class="space-y-4">
    <UAlert v-if="error" color="error" variant="subtle" :title="error" :actions="[{ label: 'Coba lagi', onClick: load }]" />

    <UTable v-else :data="items" :columns="columns" :loading="loading" empty="Belum ada riwayat pencarian.">
      <template #loading>
        <div class="space-y-2" role="status" aria-label="Memuat">
          <USkeleton v-for="n in 5" :key="n" class="h-6 w-full" />
        </div>
      </template>
      <template #term-cell="{ row }">
        <ULink v-if="row.original.job_id" :to="{ path: '/search', query: { job: row.original.job_id } }" class="text-primary">
          {{ row.original.term }}
        </ULink>
        <template v-else>{{ row.original.term }}</template>
      </template>
      <template #platform-cell="{ row }">{{ itemLabel(platformItems, row.original.platform) }}</template>
      <template #time_range-cell="{ row }">{{ itemLabel(timeRangeItems, row.original.time_range) }}</template>
      <template #status-cell="{ row }">
        <UBadge :color="statusBadge(row.original.status).color" variant="subtle">{{ statusBadge(row.original.status).label }}</UBadge>
      </template>
      <template #created_at-cell="{ row }">{{ formatDate(row.original.created_at) }}</template>
    </UTable>

    <UPagination v-if="total > limit" v-model:page="page" :total="total" :items-per-page="limit" />
  </div>
</template>
