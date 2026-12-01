<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { Keyword } from '~/utils/search'

const { items, total, page, limit, loading, error, load } = usePagedList<Keyword>('/keywords')

const columns: TableColumn<Keyword>[] = [
  { accessorKey: 'term', header: 'Keyword' },
  { accessorKey: 'region', header: 'Region' },
  { accessorKey: 'created_at', header: 'Dibuat' },
]
</script>

<template>
  <div class="space-y-4">
    <UAlert v-if="error" color="error" variant="subtle" :title="error" :actions="[{ label: 'Coba lagi', onClick: load }]" />

    <UTable v-else :data="items" :columns="columns" :loading="loading" empty="Belum ada keyword.">
      <template #created_at-cell="{ row }">{{ formatDate(row.original.created_at) }}</template>
    </UTable>

    <UPagination v-if="total > limit" v-model:page="page" :total="total" :items-per-page="limit" />
  </div>
</template>
