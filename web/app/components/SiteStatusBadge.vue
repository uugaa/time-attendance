<script setup lang="ts">
import { SITE_STATUS_NAMES, type SiteStatus } from '~~/shared/types/api'

const props = defineProps<{ status: SiteStatus }>()

// Чухал мэдээллийг зөвхөн ӨНГӨӨР дамжуулахгүй — текст үргэлж хамт (§47).
const styles: Record<SiteStatus, string> = {
  planning: 'bg-ink-100 text-ink-600 border-ink-300',
  active: 'bg-green-50 text-green-700 border-green-300',
  suspended: 'bg-amber-50 text-amber-700 border-amber-300',
  completed: 'bg-blue-50 text-blue-700 border-blue-300',
}

const label = computed(() => SITE_STATUS_NAMES[props.status] ?? props.status)
const cls = computed(() => styles[props.status] ?? styles.planning)
</script>

<template>
  <span class="shrink-0 rounded-full border px-2 py-0.5 text-xs font-medium" :class="cls">
    {{ label }}
  </span>
</template>
