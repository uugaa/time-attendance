<script setup lang="ts">
/**
 * Ачаалж байна / хоосон / алдаа гэсэн гурван төлөвийг нэг дор зохицуулна.
 * Дэлгэц бүр эдгээрийг заавал харуулна — happy path төдийгүй (§47).
 */
defineProps<{
  loading?: boolean
  error?: string
  empty?: boolean
  emptyText?: string
  emptyHint?: string
}>()

const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="loading" class="flex items-center justify-center gap-3 py-12 text-sm text-ink-500">
    <span
      class="h-4 w-4 animate-spin rounded-full border-2 border-ink-300 border-t-brand-600"
      aria-hidden="true"
    />
    Ачаалж байна…
  </div>

  <div v-else-if="error" class="py-10 text-center" role="alert">
    <p class="text-sm text-red-700">⚠ {{ error }}</p>
    <button class="btn-ghost mt-3" @click="emit('retry')">Дахин оролдох</button>
  </div>

  <div v-else-if="empty" class="py-12 text-center">
    <p class="text-3xl" aria-hidden="true">📭</p>
    <p class="mt-2 text-sm font-medium">{{ emptyText || 'Мэдээлэл байхгүй байна' }}</p>
    <p v-if="emptyHint" class="mt-1 text-xs text-ink-500">{{ emptyHint }}</p>
  </div>

  <slot v-else />
</template>
