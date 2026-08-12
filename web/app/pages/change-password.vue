<script setup lang="ts">
import { ApiError } from '~/composables/useApi'

definePageMeta({ layout: 'auth' })

const auth = useAuthStore()

const oldPassword = ref('')
const newPassword = ref('')
const confirm = ref('')
const loading = ref(false)
const errorMessage = ref('')
const done = ref(false)

async function submit() {
  errorMessage.value = ''

  if (newPassword.value !== confirm.value) {
    errorMessage.value = 'Шинэ нууц үг хоёр таарахгүй байна'
    return
  }

  loading.value = true
  try {
    await auth.changePassword(oldPassword.value, newPassword.value)
    done.value = true
    // Сервер токеныг хүчингүй болгосон — дахин нэвтэрнэ
    setTimeout(() => navigateTo('/login'), 1500)
  } catch (e) {
    errorMessage.value = e instanceof ApiError ? e.message : 'Алдаа гарлаа'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="card p-6">
    <div v-if="done" class="text-center">
      <p class="text-2xl">✓</p>
      <p class="mt-2 text-sm">Нууц үг солигдлоо. Дахин нэвтэрнэ үү…</p>
    </div>

    <form v-else class="space-y-4" @submit.prevent="submit">
      <div>
        <h2 class="text-base font-semibold">Нууц үг солих</h2>
        <p class="mt-1 text-sm text-ink-500">
          Админ тавьсан анхны нууц үгийг солих шаардлагатай.
        </p>
      </div>

      <div>
        <label class="field-label" for="old">Одоогийн нууц үг</label>
        <input
          id="old"
          v-model="oldPassword"
          type="password"
          class="field-input"
          autocomplete="current-password"
          required
        />
      </div>

      <div>
        <label class="field-label" for="new">Шинэ нууц үг</label>
        <input
          id="new"
          v-model="newPassword"
          type="password"
          class="field-input"
          autocomplete="new-password"
          minlength="8"
          required
        />
        <p class="mt-1 text-xs text-ink-500">8-аас доошгүй тэмдэгт, үсэг ба тоо агуулсан</p>
      </div>

      <div>
        <label class="field-label" for="confirm">Шинэ нууц үг давтах</label>
        <input
          id="confirm"
          v-model="confirm"
          type="password"
          class="field-input"
          autocomplete="new-password"
          required
        />
      </div>

      <p
        v-if="errorMessage"
        class="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
        role="alert"
      >
        ⚠ {{ errorMessage }}
      </p>

      <button type="submit" class="btn-primary w-full" :disabled="loading">
        {{ loading ? 'Хадгалж байна…' : 'Солих' }}
      </button>
    </form>
  </div>
</template>
