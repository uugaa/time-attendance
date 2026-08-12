<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import { SITE_TYPE_NAMES, type OrgTree } from '~~/shared/types/api'

const { request } = useApi()

const loading = ref(true)
const error = ref('')
const tree = ref<OrgTree | null>(null)

async function load() {
  loading.value = true
  error.value = ''
  try {
    tree.value = await request<OrgTree>('/org/tree')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Ачаалахад алдаа гарлаа'
  } finally {
    loading.value = false
  }
}

onMounted(load)

// Geofence-ийн товч тайлбар. Зам барилгын объект нь ШУГАМАН тул
// коридор загвар ашиглана (§12).
function geofenceLabel(site: OrgTree['sites'][number]): string {
  switch (site.geofence_type) {
    case 'circle':
      return `Тойрог ${site.geofence_radius_m} м`
    case 'corridor':
      return `Коридор ±${site.corridor_width_m} м`
    case 'polygon':
      return 'Полигон'
    default:
      return 'Тохируулаагүй'
  }
}
</script>

<template>
  <div>
    <PageHeader
      title="Байгууллагын бүтэц"
      :subtitle="tree?.organization?.name || 'Алба · объект · бригад'"
    />

    <StateBlock :loading="loading" :error="error" @retry="load">
      <div class="grid gap-6 lg:grid-cols-3">
        <section class="lg:col-span-2">
          <h2 class="mb-3 text-sm font-semibold">Объект / бригад</h2>

          <StateBlock
            :empty="!tree?.sites.length"
            empty-text="Объект бүртгэгдээгүй байна"
            empty-hint="ХН-ийн менежер объект үүсгэсний дараа энд харагдана"
          >
            <div class="space-y-3">
              <article v-for="site in tree!.sites" :key="site.id" class="card p-4">
                <div class="flex flex-wrap items-start justify-between gap-2">
                  <div class="min-w-0">
                    <h3 class="font-medium">{{ site.name }}</h3>
                    <p class="mt-0.5 text-xs text-ink-500">
                      {{ site.code }} · {{ SITE_TYPE_NAMES[site.site_type] }}
                      <template v-if="site.contract_no"> · гэрээ {{ site.contract_no }}</template>
                    </p>
                  </div>
                  <SiteStatusBadge :status="site.status" />
                </div>

                <dl class="mt-3 grid grid-cols-2 gap-3 text-xs sm:grid-cols-4">
                  <div>
                    <dt class="text-ink-500">Geofence</dt>
                    <dd class="mt-0.5 font-medium">{{ geofenceLabel(site) }}</dd>
                  </div>
                  <div>
                    <dt class="text-ink-500">Байршил</dt>
                    <dd class="mt-0.5 font-medium">
                      <template v-if="site.lat && site.lng">
                        {{ site.lat.toFixed(4) }}, {{ site.lng.toFixed(4) }}
                      </template>
                      <template v-else>—</template>
                    </dd>
                  </div>
                  <div>
                    <dt class="text-ink-500">Эхэлсэн</dt>
                    <dd class="mt-0.5 font-medium">{{ site.start_date || '—' }}</dd>
                  </div>
                  <div>
                    <dt class="text-ink-500">Бригад</dt>
                    <dd class="mt-0.5 font-medium">{{ site.brigades.length }}</dd>
                  </div>
                </dl>

                <ul v-if="site.brigades.length" class="mt-3 divide-y divide-ink-100 border-t border-ink-100">
                  <li
                    v-for="brigade in site.brigades"
                    :key="brigade.id"
                    class="flex items-center justify-between py-2 text-sm"
                  >
                    <span>{{ brigade.name }}</span>
                    <span class="text-xs text-ink-500">{{ brigade.member_count }} ажилтан</span>
                  </li>
                </ul>
              </article>
            </div>
          </StateBlock>
        </section>

        <section>
          <h2 class="mb-3 text-sm font-semibold">Алба, хэлтэс</h2>
          <div class="card p-4">
            <StateBlock :empty="!tree?.departments.length" empty-text="Алба бүртгэгдээгүй">
              <ul class="space-y-1 text-sm">
                <li v-for="dept in tree!.departments" :key="dept.id">
                  <span class="font-medium">{{ dept.name }}</span>
                  <ul v-if="dept.children?.length" class="mt-1 ml-4 space-y-1 text-ink-600">
                    <li v-for="child in dept.children" :key="child.id">· {{ child.name }}</li>
                  </ul>
                </li>
              </ul>
            </StateBlock>
          </div>
        </section>
      </div>
    </StateBlock>
  </div>
</template>
