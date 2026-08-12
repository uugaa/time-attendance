<script setup lang="ts">
const auth = useAuthStore()
const route = useRoute()

/**
 * Цэс. `roles` хоосон бол бүх нэвтэрсэн хэрэглэгчид харагдана.
 * Дараагийн үе шатуудад цэс нэмэгдэнэ (ирц, табель, машин, тайлан).
 */
interface NavItem {
  label: string
  to: string
  icon: string
  roles?: string[]
  phase?: number
}

const navigation: NavItem[] = [
  { label: 'Хяналтын самбар', to: '/', icon: '▦' },
  { label: 'Ажилтан', to: '/employees', icon: '👷', roles: ['super', 'hr', 'site_manager', 'foreman', 'accountant', 'mechanic'] },
  { label: 'Байгууллагын бүтэц', to: '/org', icon: '🏗' },
  { label: 'Хэрэглэгч', to: '/admin/users', icon: '🔑', roles: ['super'] },
  { label: 'Аудит', to: '/admin/audit', icon: '📋', roles: ['super', 'hr'] },
]

const visibleNav = computed(() =>
  navigation.filter((item) => !item.roles || (auth.role && item.roles.includes(auth.role))),
)

// Дараагийн үе шатуудад нээгдэх хэсгүүд — юу хийгдэж байгааг ил харуулна
const upcoming = [
  { label: 'Ирц', phase: 2 },
  { label: 'Табель / Т-12', phase: 5 },
  { label: 'Хуваарь, чөлөө', phase: 5 },
  { label: 'Машин механизм', phase: 6 },
  { label: 'Тайлан, өртөг', phase: 7 },
]

const isActive = (to: string) => (to === '/' ? route.path === '/' : route.path.startsWith(to))
</script>

<template>
  <div class="flex min-h-screen">
    <aside class="hidden w-64 shrink-0 flex-col bg-ink-900 text-ink-200 lg:flex">
      <div class="flex items-center gap-3 border-b border-ink-800 px-5 py-4">
        <div
          class="flex h-9 w-9 items-center justify-center rounded-lg bg-brand-500 text-sm font-bold text-ink-900"
        >
          ЦБ
        </div>
        <div class="min-w-0">
          <p class="truncate text-sm font-semibold text-white">Цаг бүртгэл</p>
          <p class="truncate text-xs text-ink-500">Зам барилга</p>
        </div>
      </div>

      <nav class="flex-1 space-y-1 overflow-y-auto p-3">
        <NuxtLink
          v-for="item in visibleNav"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors"
          :class="
            isActive(item.to)
              ? 'bg-brand-500 font-medium text-ink-900'
              : 'text-ink-300 hover:bg-ink-800 hover:text-white'
          "
        >
          <span aria-hidden="true">{{ item.icon }}</span>
          <span>{{ item.label }}</span>
        </NuxtLink>

        <div class="pt-5">
          <p class="px-3 pb-2 text-xs font-semibold tracking-wide text-ink-600 uppercase">
            Дараагийн үе шатууд
          </p>
          <div
            v-for="item in upcoming"
            :key="item.label"
            class="flex items-center justify-between px-3 py-1.5 text-sm text-ink-600"
          >
            <span>{{ item.label }}</span>
            <span class="rounded bg-ink-800 px-1.5 py-0.5 text-[10px]">Үе {{ item.phase }}</span>
          </div>
        </div>
      </nav>

      <div class="border-t border-ink-800 p-3">
        <div class="px-2 py-1">
          <p class="truncate text-sm font-medium text-white">{{ auth.displayName }}</p>
          <p class="truncate text-xs text-ink-500">{{ auth.profile?.role_name }}</p>
        </div>
        <button
          class="mt-2 w-full rounded-md px-3 py-2 text-left text-sm text-ink-300 hover:bg-ink-800 hover:text-white"
          @click="auth.logout()"
        >
          Гарах
        </button>
      </div>
    </aside>

    <div class="flex min-w-0 flex-1 flex-col">
      <header class="flex items-center justify-between border-b border-ink-200 bg-white px-6 py-3 lg:hidden">
        <span class="font-semibold">Цаг бүртгэл</span>
        <button class="text-sm text-ink-500" @click="auth.logout()">Гарах</button>
      </header>

      <main class="flex-1 overflow-x-hidden p-6">
        <slot />
      </main>
    </div>
  </div>
</template>
