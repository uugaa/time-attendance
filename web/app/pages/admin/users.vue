<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { ROLE_NAMES, type Pagination, type Role } from '~~/shared/types/api'

interface UserRow {
  id: string
  username: string
  role: Role
  email: string
  is_active: boolean
  last_login_at: string | null
  must_change_password: boolean
  employee?: { last_name: string; first_name: string } | null
}

const { request } = useApi()

const loading = ref(true)
const error = ref('')
const data = ref<Pagination<UserRow> | null>(null)
const search = ref('')
const page = ref(1)

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await request<Pagination<UserRow>>('/admin/users/list', {
      page: { page: page.value, page_size: 20, sort: 'username asc' },
      search: search.value || undefined,
    })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Ачаалахад алдаа гарлаа'
  } finally {
    loading.value = false
  }
}

let debounce: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  page.value = 1
  clearTimeout(debounce)
  debounce = setTimeout(load, 300)
})
watch(page, load)
onMounted(load)

const fmt = (iso: string | null) => (iso ? new Date(iso).toLocaleString('mn-MN') : 'Хэзээ ч үгүй')
</script>

<template>
  <div>
    <PageHeader title="Хэрэглэгч" subtitle="Системд нэвтрэх эрх ба роль" />

    <div class="card mb-4 p-4">
      <label class="field-label" for="q">Хайлт</label>
      <input id="q" v-model="search" class="field-input max-w-sm" placeholder="Нэвтрэх нэр…" />
    </div>

    <div class="card overflow-hidden">
      <StateBlock
        :loading="loading"
        :error="error"
        :empty="!data?.items.length"
        empty-text="Хэрэглэгч олдсонгүй"
        @retry="load"
      >
        <div class="overflow-x-auto">
          <table class="w-full min-w-[720px]">
            <thead class="border-b border-ink-200 bg-ink-50">
              <tr>
                <th class="table-head">Нэвтрэх нэр</th>
                <th class="table-head">Ажилтан</th>
                <th class="table-head">Роль</th>
                <th class="table-head">Сүүлд нэвтэрсэн</th>
                <th class="table-head">Төлөв</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-100">
              <tr v-for="u in data!.items" :key="u.id" class="hover:bg-ink-50">
                <td class="table-cell font-medium">{{ u.username }}</td>
                <td class="table-cell">
                  {{ u.employee ? `${u.employee.last_name} ${u.employee.first_name}` : '—' }}
                </td>
                <td class="table-cell">{{ ROLE_NAMES[u.role] || u.role }}</td>
                <td class="table-cell text-xs text-ink-500">{{ fmt(u.last_login_at) }}</td>
                <td class="table-cell">
                  <!-- Төлөвийг зөвхөн өнгөөр биш, тэмдэглэгээ + текстээр (§47) -->
                  <span v-if="!u.is_active" class="text-ink-500">⊘ Идэвхгүй</span>
                  <span v-else-if="u.must_change_password" class="text-amber-700">
                    ⚠ Нууц үг солиогүй
                  </span>
                  <span v-else class="text-green-700">✓ Идэвхтэй</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div
          v-if="data && data.total_pages > 1"
          class="flex items-center justify-between border-t border-ink-200 px-4 py-3 text-sm"
        >
          <span class="text-ink-500">Нийт {{ data.total_rows }}</span>
          <div class="flex gap-2">
            <button class="btn-ghost" :disabled="page <= 1" @click="page--">Өмнөх</button>
            <button class="btn-ghost" :disabled="page >= data.total_pages" @click="page++">
              Дараах
            </button>
          </div>
        </div>
      </StateBlock>
    </div>
  </div>
</template>
