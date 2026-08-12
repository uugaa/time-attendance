<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { ROLE_NAMES, type AuditLog, type Pagination } from '~~/shared/types/api'

const { request } = useApi()

const loading = ref(true)
const error = ref('')
const data = ref<Pagination<AuditLog> | null>(null)
const action = ref('')
const page = ref(1)

// §43 — заавал бүртгэгдэх үйлдлүүд
const actions = [
  { value: '', label: 'Бүх үйлдэл' },
  { value: 'auth.login', label: 'Нэвтэрсэн' },
  { value: 'auth.login_failed', label: 'Нэвтрэлт амжилтгүй' },
  { value: 'auth.password_changed', label: 'Нууц үг солисон' },
  { value: 'employment.create', label: 'Гэрээ үүсгэсэн' },
  { value: 'employment.update', label: 'Гэрээ өөрчилсөн' },
  { value: 'employee.terminate', label: 'Ажлаас гаргасан' },
  { value: 'user.create', label: 'Хэрэглэгч үүсгэсэн' },
  { value: 'user.update', label: 'Эрх өөрчилсөн' },
]

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await request<Pagination<AuditLog>>('/admin/audit/list', {
      page: { page: page.value, page_size: 30, sort: 'created_at desc' },
      action: action.value || undefined,
    })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Ачаалахад алдаа гарлаа'
  } finally {
    loading.value = false
  }
}

watch([action, page], load)
onMounted(load)

const fmt = (iso: string) => new Date(iso).toLocaleString('mn-MN')
const reasonOf = (log: AuditLog) => (log.meta?.reason as string) || ''
</script>

<template>
  <div>
    <PageHeader
      title="Аудитын лог"
      subtitle="Бүх чухал үйлдлийн бүртгэл — устгагдахгүй, өөрчлөгдөхгүй"
    />

    <div class="card mb-4 p-4">
      <label class="field-label" for="action">Үйлдэл</label>
      <select id="action" v-model="action" class="field-input max-w-xs">
        <option v-for="a in actions" :key="a.value" :value="a.value">{{ a.label }}</option>
      </select>
    </div>

    <div class="card overflow-hidden">
      <StateBlock
        :loading="loading"
        :error="error"
        :empty="!data?.items.length"
        empty-text="Бүртгэл байхгүй"
        @retry="load"
      >
        <div class="overflow-x-auto">
          <table class="w-full min-w-[820px]">
            <thead class="border-b border-ink-200 bg-ink-50">
              <tr>
                <th class="table-head">Цаг</th>
                <th class="table-head">Үйлдэл</th>
                <th class="table-head">Обьект</th>
                <th class="table-head">Гүйцэтгэсэн</th>
                <th class="table-head">Үр дүн</th>
                <th class="table-head">IP</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-ink-100">
              <tr v-for="log in data!.items" :key="log.id" class="hover:bg-ink-50">
                <td class="table-cell whitespace-nowrap text-xs">{{ fmt(log.created_at) }}</td>
                <td class="table-cell font-mono text-xs">{{ log.action }}</td>
                <td class="table-cell text-xs">
                  {{ log.resource }}
                  <span v-if="reasonOf(log)" class="block text-ink-500">{{ reasonOf(log) }}</span>
                </td>
                <td class="table-cell text-xs">{{ ROLE_NAMES[log.actor_role as never] || '—' }}</td>
                <td class="table-cell text-xs">
                  <span v-if="log.success" class="text-green-700">✓ Амжилттай</span>
                  <span v-else class="text-red-700">✗ Амжилтгүй</span>
                </td>
                <td class="table-cell font-mono text-xs text-ink-500">{{ log.ip_address }}</td>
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
            <button class="btn-ghost" :disabled="page >= data.total_pages" @click="page++">Дараах</button>
          </div>
        </div>
      </StateBlock>
    </div>
  </div>
</template>
