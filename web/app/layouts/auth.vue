<template>
  <div class="flex min-h-screen items-center justify-center bg-ink-900 p-4">
    <div class="w-full max-w-sm">
      <div class="mb-8 text-center">
        <div
          class="mx-auto flex h-14 w-14 items-center justify-center rounded-xl bg-brand-500 text-2xl font-bold text-ink-900"
        >
          ЦБ
        </div>
        <h1 class="mt-4 text-xl font-semibold text-white">Цаг бүртгэлийн систем</h1>
        <p class="mt-1 text-sm text-ink-400">Зам барилга · машин механизм</p>
      </div>

      <slot />

      <p class="mt-6 text-center text-xs text-ink-500">
        Асуудал гарвал системийн администратортой холбогдоно уу
      </p>
    </div>
  </div>
</template>
