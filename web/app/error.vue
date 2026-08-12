<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{ error: NuxtError }>()

const title = computed(() => {
  if (props.error?.statusCode === 404) return 'Хуудас олдсонгүй'
  return 'Алдаа гарлаа'
})
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-ink-100 p-6">
    <div class="card w-full max-w-md p-8 text-center">
      <p class="text-5xl font-bold text-brand-600">{{ error?.statusCode || 500 }}</p>
      <h1 class="mt-4 text-lg font-semibold">{{ title }}</h1>
      <p class="mt-2 text-sm text-ink-500">{{ error?.message }}</p>
      <button class="btn-primary mt-6" @click="clearError({ redirect: '/' })">
        Нүүр хуудас руу
      </button>
    </div>
  </div>
</template>
