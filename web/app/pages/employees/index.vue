<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import {
  CONTRACT_TYPE_NAMES,
  EMPLOYEE_STATUS_NAMES,
  type EmployeeRow,
  type EmployeeStatus,
  type Pagination,
  type SiteBrief,
} from '~~/shared/types/api'

const auth = useAuthStore()
const { request } = useApi()

const loading = ref(true)
const error = ref('')
const data = ref<Pagination<EmployeeRow> | null>(null)

const search = ref('')
const siteId = ref('')
const status = ref<EmployeeStatus | ''>('active')
const page = ref(1)

const sites = computed<SiteBrief[]>(() => auth.profile?.sites ?? [])

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await request<Pagination<EmployeeRow>>('/employees/list', {
      page: { page: page.value, page_size: 20, sort: 'e.employee_no asc' },
      search: search.value || undefined,
      site_id: siteId.value || undefined,
      status: status.value || undefined,
    })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Ачаалахад алдаа гарлаа'
  } finally {
    loading.value = false
  }
}

// Хайлт бичихэд шууд query явуулахгүй — 300мс хүлээнэ
let debounce: ReturnType<typeof setTimeout> | undefined
watch([search, siteId, status], () => {
  page.value = 1
  clearTimeout(debounce)
  debounce = setTimeout(load, 300)
})
watch(page, load)

onMounted(load)

const statusStyles: Record<EmployeeStatus, string> = {
  active: 'text-green-700',
  on_leave: 'text-amber-700',
  terminated: 'text-ink-500',
}
</script>

<template>
  <div>
    <PageHeader title="Ажилтан" subtitle="Хөдөлмөрийн гэрээ, объектын харьяалал" />

    <div class="card mb-4 flex flex-wrap items-end gap-3 p-4">
      <div class="min-w-52 flex-1">
        <label class="field-label" for="q">Хайлт</label>
        <input
          id="q"
          v-model="search"
          class="field-input"
          placeholder="Нэр, дугаар, регистр, утас…"
        />
      </div>

      <div class="w-52">
        <label class="field-label" for="site">Объект</label>
        <select id="site" v-model="siteId" class="field-input">
          <option value="">Бүгд</option>
          <option v-for="s in sites" :key="s.id" :value="s.id">{{ s.name }}</option>
        </select>
      </div>

      <div class="w-44">
        <label class="field-label" for="status">Төлөв</label>
        <select id="status" v-model="status" class="field-input">
          <option value="">Бүгд</option>
          <option v-for="(name, key) in EMPLOYEE_STATUS_NAMES" :key="key" :value="key">
            {{ name }}
          </option>
        </select>
      </div>
    </div>

    <div class="card overflow-hidden">
      <StateBlock
        :loading="loading"
        :error="error"
        :empty="!data?.items.length"
        empty-text="Ажилтан олдсонгүй"
        empty-hint="Шүүлтүүрээ өөрчлөх эсвэл ХН-ийн менежерээс ажилтан бүртгүүлнэ үү"
        @retry="load"
      >
        <div class="overflow-x-auto">
          <table class="w-full min-w-[880px]">
            <thead class="border-b border-ink-200 bg-ink-50">
              <tr>
                <th class="table-head">Дугаар</th>
                <th class="table-head">Овог нэр</th>
                <th class="table-head">Албан тушаал</th>
                <th class="table-head">Объект</th>
                <th class="table-head">Бригад</th>
                <th class="table-head">Гэрээ</th>
                <th class="table-head">Утас</th>
                <th class="table-head">Төлөв</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-100">
              <tr v-for="row in data!.items" :key="row.id" class="hover:bg-ink-50">
                <td class="table-cell font-mono text-xs">{{ row.employee_no }}</td>
                <td class="table-cell font-medium">{{ row.last_name }} {{ row.first_name }}</td>
                <td class="table-cell">{{ row.position_name || '—' }}</td>
                <td class="table-cell">{{ row.site_name || '—' }}</td>
                <td class="table-cell">{{ row.brigade_name || '—' }}</td>
                <td class="table-cell">
                  {{ row.contract_type ? CONTRACT_TYPE_NAMES[row.contract_type] : '—' }}
                </td>
                <td class="table-cell">{{ row.phone || '—' }}</td>
                <td class="table-cell" :class="statusStyles[row.status]">
                  {{ EMPLOYEE_STATUS_NAMES[row.status] }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div
          v-if="data && data.total_pages > 1"
          class="flex items-center justify-between border-t border-ink-200 px-4 py-3 text-sm"
        >
          <span class="text-ink-500">
            Нийт {{ data.total_rows }} · хуудас {{ data.page }} / {{ data.total_pages }}
          </span>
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
