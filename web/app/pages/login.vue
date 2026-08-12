<script setup lang="ts">
import { ApiError } from '~/composables/useApi'

definePageMeta({ layout: 'auth' })

const auth = useAuthStore()
const route = useRoute()

const username = ref('')
const password = ref('')
const loading = ref(false)
const errorMessage = ref('')
const fieldErrors = ref<Record<string, string>>({})

async function submit() {
  loading.value = true
  errorMessage.value = ''
  fieldErrors.value = {}

  try {
    await auth.login(username.value, password.value)

    if (auth.mustChangePassword) {
      await navigateTo('/change-password')
      return
    }
    const redirect = (route.query.redirect as string) || '/'
    await navigateTo(redirect)
  } catch (e) {
    if (e instanceof ApiError) {
      errorMessage.value = e.message
      fieldErrors.value = e.fieldErrors()
    } else {
      errorMessage.value = 'Тодорхойгүй алдаа гарлаа'
    }
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <form class="card space-y-4 p-6" @submit.prevent="submit">
    <div>
      <label class="field-label" for="username">Нэвтрэх нэр</label>
      <input
        id="username"
        v-model="username"
        class="field-input"
        autocomplete="username"
        autofocus
        required
      />
      <p v-if="fieldErrors.username" class="field-error">{{ fieldErrors.username }}</p>
    </div>

    <div>
      <label class="field-label" for="password">Нууц үг</label>
      <input
        id="password"
        v-model="password"
        type="password"
        class="field-input"
        autocomplete="current-password"
        required
      />
      <p v-if="fieldErrors.password" class="field-error">{{ fieldErrors.password }}</p>
    </div>

    <!-- Алдааг зөвхөн өнгөөр биш, текстээр ч дамжуулна (§47 хүртээмж) -->
    <p
      v-if="errorMessage"
      class="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      role="alert"
    >
      ⚠ {{ errorMessage }}
    </p>

    <button type="submit" class="btn-primary w-full" :disabled="loading">
      {{ loading ? 'Шалгаж байна…' : 'Нэвтрэх' }}
    </button>
  </form>
</template>
