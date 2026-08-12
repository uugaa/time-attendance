<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { OrgTree, EmployeeRow, Pagination } from '~~/shared/types/api'

const auth = useAuthStore()
const { request } = useApi()

const loading = ref(true)
const error = ref('')
const tree = ref<OrgTree | null>(null)
const employeeCount = ref(0)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [orgTree, employees] = await Promise.all([
      request<OrgTree>('/org/tree'),
      request<Pagination<EmployeeRow>>('/employees/list', { page: { page: 1, page_size: 1 } }).catch(
        () => null,
      ),
    ])
    tree.value = orgTree
    employeeCount.value = employees?.total_rows ?? 0
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Ачаалахад алдаа гарлаа'
  } finally {
    loading.value = false
  }
}

onMounted(load)

const activeSites = computed(
  () => tree.value?.sites.filter((s) => s.status === 'active').length ?? 0,
)
const brigadeCount = computed(
  () => tree.value?.sites.reduce((sum, s) => sum + s.brigades.length, 0) ?? 0,
)
</script>

<template>
  <div>
    <PageHeader
      :title="`Сайн байна уу, ${auth.displayName}`"
      :subtitle="auth.profile?.role_name"
    />

    <StateBlock :loading="loading" :error="error" @retry="load">
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="card p-4">
          <p class="text-xs font-medium tracking-wide text-ink-500 uppercase">Ажилтан</p>
          <p class="mt-2 text-3xl font-semibold">{{ employeeCount }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium tracking-wide text-ink-500 uppercase">Идэвхтэй объект</p>
          <p class="mt-2 text-3xl font-semibold">{{ activeSites }}</p>
          <p class="mt-1 text-xs text-ink-500">нийт {{ tree?.sites.length ?? 0 }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium tracking-wide text-ink-500 uppercase">Бригад</p>
          <p class="mt-2 text-3xl font-semibold">{{ brigadeCount }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium tracking-wide text-ink-500 uppercase">Алба, хэлтэс</p>
          <p class="mt-2 text-3xl font-semibold">{{ tree?.departments.length ?? 0 }}</p>
        </div>
      </div>

      <!-- Ирцийн самбар нь Үе 2-т нээгдэнэ. Хоосон хайрцаг харуулахын оронд
           юу хийгдэж байгааг ил хэлнэ (§47 UX төлөв). -->
      <div class="card mt-6 border-dashed p-6">
        <h2 class="text-sm font-semibold">Өнөөдрийн ирц</h2>
        <p class="mt-2 text-sm text-ink-500">
          Ирцийн бүртгэл <strong>Үе 2</strong>-т нээгдэнэ: event ledger, дүрмийн хөдөлгүүр,
          бригадирын өдрийн табель. Одоогоор байгууллагын бүтэц ба ажилтны бүртгэл ажиллаж байна.
        </p>
      </div>

      <div v-if="tree?.sites.length" class="mt-6">
        <h2 class="mb-3 text-sm font-semibold">Объектууд</h2>
        <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="site in tree.sites" :key="site.id" class="card p-4">
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate font-medium">{{ site.name }}</p>
                <p class="text-xs text-ink-500">{{ site.code }}</p>
              </div>
              <SiteStatusBadge :status="site.status" />
            </div>
            <p class="mt-3 text-xs text-ink-500">
              {{ site.brigades.length }} бригад ·
              {{ site.brigades.reduce((s, b) => s + b.member_count, 0) }} ажилтан
            </p>
          </div>
        </div>
      </div>
    </StateBlock>
  </div>
</template>
