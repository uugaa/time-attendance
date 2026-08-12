<script setup lang="ts">
// Апп ачаалахад нэг удаа: хадгалагдсан токеныг сэргээж профайл татна.
const auth = useAuthStore()
await auth.init()
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
